package plugin

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	hwsensorsservice "github.com/moeilijk/streamdeck-core/service"
)

const (
	defaultEndpoint = "http://127.0.0.1:8085/data.json"
)

// node mirrors the structure returned by LHM's data.json endpoint.
type node struct {
	Text     string `json:"Text"`
	Min      string `json:"Min"`
	Value    string `json:"Value"`
	Max      string `json:"Max"`
	SensorID string `json:"SensorId"`
	Type     string `json:"Type"`
	ImageURL string `json:"ImageURL"`
	Children []node `json:"Children"`
}

// reading matches the exposed hardware reading.
type reading struct {
	path            string
	id              int32
	label           string
	unit            string
	typ             string
	typeI           hwsensorsservice.ReadingType
	value           float64
	normalizedValue float64
	min             float64
	max             float64
	average         float64
}

func (r *reading) ID() int32                { return r.id }
func (r *reading) TypeI() int32             { return int32(r.typeI) }
func (r *reading) Type() string             { return r.typ }
func (r *reading) Label() string            { return r.label }
func (r *reading) Unit() string             { return r.unit }
func (r *reading) Value() float64           { return r.value }
func (r *reading) ValueNormalized() float64 { return r.normalizedValue }
func (r *reading) ValueMin() float64        { return r.min }
func (r *reading) ValueMax() float64        { return r.max }
func (r *reading) ValueAvg() float64        { return r.average }

type sensor struct {
	id   string
	name string
}

func (s *sensor) ID() string   { return s.id }
func (s *sensor) Name() string { return s.name }

// SourceID is always the primary source: one bridge serves one endpoint, and
// the plugin qualifies the UIDs with the source profile.
func (s *sensor) SourceID() string { return hwsensorsservice.LocalSourceID }

// Category is the category by the kind of hardware in the sensor id.
func (s *sensor) Category() string { return categoryOfHardwareID(s.id) }

// Service polls Libre Hardware Monitor and provides cached sensor data.
type Service struct {
	url    string
	client *http.Client

	mu          sync.RWMutex
	fetchMu     sync.Mutex
	pollTime    uint64
	sensors     map[string]*sensor
	sensorOrder []string
	readings    map[string][]*reading
	ready       bool
}

// StartService initializes the Libre Hardware Monitor bridge.
func StartService() *Service {
	url := os.Getenv("LHM_ENDPOINT")
	if url == "" {
		url = defaultEndpoint
	}

	return &Service{
		url:    url,
		client: &http.Client{Timeout: 2 * time.Second},
	}
}

// NewHTTPService creates a Plugin that polls the given LHM/companion HTTP endpoint.
// Used on Linux for remote source profiles so no bridge subprocess is needed.
func NewHTTPService(url string) *Plugin {
	return &Plugin{Service: &Service{
		url:    url,
		client: &http.Client{Timeout: 2 * time.Second},
	}}
}

// Recv pulls the latest snapshot from Libre Hardware Monitor.
func (s *Service) Recv() error {
	resp, err := s.client.Get(s.url)
	if err != nil {
		return fmt.Errorf("request LHM data: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("request LHM data: status %s", resp.Status)
	}

	var root node
	if err := json.NewDecoder(resp.Body).Decode(&root); err != nil {
		return fmt.Errorf("decode LHM response: %w", err)
	}
	// Decode may stop before HTTP EOF when the response has trailing whitespace.
	if _, err := io.Copy(io.Discard, resp.Body); err != nil {
		return fmt.Errorf("finish LHM response: %w", err)
	}

	sensors, order, readings := buildSnapshot(&root)

	s.mu.Lock()
	s.pollTime = uint64(time.Now().UnixNano())
	s.sensors = sensors
	s.sensorOrder = order
	s.readings = readings
	s.ready = true
	s.mu.Unlock()

	return nil
}

// refresh serializes snapshot fetches so concurrent RPC calls do not all hit LHM.
func (s *Service) refresh() error {
	s.fetchMu.Lock()
	defer s.fetchMu.Unlock()
	return s.Recv()
}

// ensureReady loads an initial snapshot when no cache exists yet.
func (s *Service) ensureReady() error {
	s.mu.RLock()
	ready := s.ready
	s.mu.RUnlock()
	if ready {
		return nil
	}
	return s.refresh()
}

// PollTime returns the last time we updated the cache.
func (s *Service) PollTime() (uint64, error) {
	// PollTime is called by the plugin ticker and acts as the single poll trigger.
	if err := s.refresh(); err != nil {
		return 0, err
	}

	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.ready {
		return 0, fmt.Errorf("LHM data unavailable")
	}
	return s.pollTime, nil
}

// SensorsSnapshot returns the currently cached sensors.
func (s *Service) SensorsSnapshot() ([]*sensor, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.ready || len(s.sensorOrder) == 0 {
		return nil, fmt.Errorf("LHM data unavailable")
	}
	out := make([]*sensor, 0, len(s.sensorOrder))
	for _, id := range s.sensorOrder {
		out = append(out, &sensor{
			id:   id,
			name: s.sensors[id].name,
		})
	}
	return out, nil
}

// ReadingsBySensorID returns readings associated with the provided sensor id.
func (s *Service) ReadingsBySensorID(id string) ([]*reading, error) {
	if err := s.ensureReady(); err != nil {
		return nil, err
	}

	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.ready {
		return nil, fmt.Errorf("LHM data unavailable")
	}
	rs, ok := s.readings[id]
	if !ok {
		return nil, fmt.Errorf("sensor %s not found", id)
	}
	out := make([]*reading, len(rs))
	copy(out, rs)
	return out, nil
}

func buildSnapshot(root *node) (map[string]*sensor, []string, map[string][]*reading) {
	sensors := make(map[string]*sensor)
	sensorOrder := make([]string, 0)
	readings := make(map[string][]*reading)
	usedIDs := make(map[string]map[int32]bool)

	var walk func(n *node, ancestors []*node)
	walk = func(n *node, ancestors []*node) {
		if n.SensorID != "" {
			sid := sensorIDFromReading(n.SensorID)
			if sid == "" {
				sid = n.SensorID
			}
			if _, ok := sensors[sid]; !ok {
				name := cleanName(determineSensorName(ancestors))
				sensors[sid] = &sensor{id: sid, name: name}
				sensorOrder = append(sensorOrder, sid)
			}
			if r := newReading(sid, n); r != nil {
				if usedIDs[sid] == nil {
					usedIDs[sid] = make(map[int32]bool)
				}
				// Workaround for LibreHardwareMonitor bug #1441: NVIDIA exposes
				// two distinct Load readings ("GPU Memory" and "GPU Bus") with an
				// identical SensorId (/gpu-nvidia/0/load/3, the hardcoded index 3
				// in NvidiaGpu.cs collides with the bus interface utilization), so
				// makeReadingID produces the same id and the second reading becomes
				// unselectable. Keep the first occurrence canonical (backward
				// compatible with already-saved button settings) and derive a
				// stable, distinct id for later duplicates from the label.
				// Remove once LHM ships the upstream fix (>= v0.9.7) and duplicate
				// SensorIds no longer occur.
				if usedIDs[sid][r.id] {
					// n.Text and not the cleaned label: the id must stay what it was.
					r.id = disambiguateReadingID(sid, n.SensorID, n.Text, usedIDs[sid])
				}
				usedIDs[sid][r.id] = true
				readings[sid] = append(readings[sid], r)
			}
			return
		}
		nextAncestors := append(ancestors, n)
		for i := range n.Children {
			walk(&n.Children[i], nextAncestors)
		}
	}

	walk(root, nil)

	return sensors, sensorOrder, readings
}

func sensorIDFromReading(id string) string {
	id = strings.TrimSpace(id)
	if id == "" {
		return ""
	}
	trimmed := strings.Trim(id, "/")
	if trimmed == "" {
		return ""
	}
	parts := strings.Split(trimmed, "/")
	for i, part := range parts {
		if i > 0 && isReadingTypePathPart(part) {
			return "/" + strings.Join(parts[:i], "/")
		}
	}
	switch len(parts) {
	case 0:
		return ""
	case 1:
		return "/" + parts[0]
	case 2:
		return "/" + parts[0]
	default:
		return "/" + strings.Join(parts[:len(parts)-2], "/")
	}
}

func isReadingTypePathPart(part string) bool {
	switch strings.ToLower(part) {
	case "temperature", "temperatures",
		"fan", "fans",
		"voltage", "voltages",
		"power",
		"current",
		"clock", "clocks",
		"load",
		"data",
		"throughput",
		"control",
		"level":
		return true
	default:
		return false
	}
}

func determineSensorName(ancestors []*node) string {
	for i := len(ancestors) - 1; i >= 0; i-- {
		if isDeviceNode(ancestors[i]) && ancestors[i].Text != "" {
			return ancestors[i].Text
		}
	}
	for i := len(ancestors) - 1; i >= 0; i-- {
		if ancestors[i].Text != "" {
			return ancestors[i].Text
		}
	}
	return "Unknown Sensor"
}

func isDeviceNode(n *node) bool {
	if n == nil || len(n.Children) == 0 {
		return false
	}
	for i := range n.Children {
		if len(n.Children[i].Children) > 0 {
			return true
		}
	}
	return false
}

func newReading(sensorID string, n *node) *reading {
	val, unit := parseValue(n.Value)
	min, _ := parseValue(n.Min)
	max, _ := parseValue(n.Max)

	rt := mapReadingType(n.Type)
	normalizedVal := hwsensorsservice.NormalizeToBytes(val, unit)

	return &reading{
		id:              makeReadingID(sensorID, n.SensorID),
		path:            n.SensorID,
		label:           cleanName(n.Text),
		unit:            unit,
		typ:             n.Type,
		typeI:           rt,
		value:           val,
		normalizedValue: normalizedVal,
		min:             min,
		max:             max,
		average:         val,
	}
}

func parseValue(v string) (float64, string) {
	v = strings.TrimSpace(v)
	if v == "" || v == "-" {
		return 0, ""
	}
	fields := strings.Fields(v)
	if len(fields) == 0 {
		return 0, ""
	}
	num := strings.ReplaceAll(fields[0], ",", ".")
	num = strings.TrimSpace(num)
	f, err := strconv.ParseFloat(num, 64)
	if err != nil {
		return 0, strings.TrimSpace(strings.TrimPrefix(v, fields[0]))
	}
	unit := strings.TrimSpace(strings.TrimPrefix(v, fields[0]))
	return f, unit
}

func makeReadingID(sensorID, readingID string) int32 {
	h := fnv.New32a()
	_, _ = h.Write([]byte(sensorID))
	_, _ = h.Write([]byte(readingID))
	return int32(h.Sum32() & 0x7fffffff)
}

// disambiguateReadingID derives a stable reading id that does not collide with
// ids already used within the same sensor. It mixes the reading label into the
// hash so distinct readings sharing one SensorId (see LHM bug #1441) get
// distinct ids, falling back to an incrementing suffix if a collision remains.
func disambiguateReadingID(sensorID, readingID, label string, used map[int32]bool) int32 {
	for attempt := 0; ; attempt++ {
		h := fnv.New32a()
		_, _ = h.Write([]byte(sensorID))
		_, _ = h.Write([]byte(readingID))
		_, _ = h.Write([]byte{0})
		_, _ = h.Write([]byte(label))
		if attempt > 0 {
			_, _ = h.Write([]byte{0})
			_, _ = h.Write([]byte(strconv.Itoa(attempt)))
		}
		id := int32(h.Sum32() & 0x7fffffff)
		if !used[id] {
			return id
		}
	}
}

func mapReadingType(t string) hwsensorsservice.ReadingType {
	switch strings.ToLower(t) {
	case "temperature":
		return hwsensorsservice.ReadingTypeTemp
	case "voltage":
		return hwsensorsservice.ReadingTypeVolt
	case "fan":
		return hwsensorsservice.ReadingTypeFan
	case "power":
		return hwsensorsservice.ReadingTypePower
	case "clock":
		return hwsensorsservice.ReadingTypeClock
	case "current":
		return hwsensorsservice.ReadingTypeCurrent
	case "load", "control", "level":
		return hwsensorsservice.ReadingTypeUsage
	default:
		return hwsensorsservice.ReadingTypeOther
	}
}
