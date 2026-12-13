package product

import (
	"encoding/json"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	core "github.com/moeilijk/streamdeck-core/plugin"
	hwsensorsservice "github.com/moeilijk/streamdeck-core/service"
	"github.com/moeilijk/streamdeck-core/streamdeck/sdtest"
)

// profileHW is the bridge of one source profile in these tests.
type profileHW struct {
	name     string
	pollTime uint64
	delay    time.Duration // a bridge that answers this late
	mu       sync.Mutex
	asked    []string // sensor ids asked for readings
	polls    int      // poll times asked (each one fetches a snapshot)
}

func (h *profileHW) wait() {
	if h.delay > 0 {
		time.Sleep(h.delay)
	}
}

func (h *profileHW) PollTime() (uint64, error) {
	h.wait()
	h.mu.Lock()
	h.polls++
	h.mu.Unlock()
	return h.pollTime, nil
}

func (h *profileHW) Sensors() ([]hwsensorsservice.Sensor, error) {
	h.wait()
	return []hwsensorsservice.Sensor{stubSensor{id: "/cpu", name: h.name + " CPU", category: hwsensorsservice.CategoryCPU}}, nil
}

func (h *profileHW) ReadingsForSensorID(id string) ([]hwsensorsservice.Reading, error) {
	h.wait()
	h.mu.Lock()
	h.asked = append(h.asked, id)
	h.mu.Unlock()
	return []hwsensorsservice.Reading{lhmReading{id: 1, typ: "Load", label: h.name, unit: "%"}}, nil
}

func (h *profileHW) Sources() ([]hwsensorsservice.Source, error) { return nil, nil }

type stubSensor struct{ id, name, category string }

func (s stubSensor) ID() string       { return s.id }
func (s stubSensor) Name() string     { return s.name }
func (s stubSensor) SourceID() string { return "" }
func (s stubSensor) Category() string { return s.category }

// lhmReading is a reading a bridge of these tests returns.
type lhmReading struct {
	id    int32
	typ   string
	label string
	unit  string
}

func (r lhmReading) ID() int32                { return r.id }
func (r lhmReading) TypeName() string         { return "" }
func (r lhmReading) Type() string             { return r.typ }
func (r lhmReading) Label() string            { return r.label }
func (r lhmReading) Unit() string             { return r.unit }
func (r lhmReading) Value() float64           { return 0 }
func (r lhmReading) ValueNormalized() float64 { return 0 }
func (r lhmReading) ValueMin() float64        { return 0 }
func (r lhmReading) ValueMax() float64        { return 0 }
func (r lhmReading) ValueAvg() float64        { return 0 }

// newProfilesDeck returns a deck whose global settings hold profiles, with
// defaultID as the default, and the recorder of what it sends.
func newProfilesDeck(t *testing.T, interval time.Duration, profiles []lhmSourceProfile, defaultID string) (*core.TestDeck, *sdtest.Recorder) {
	t.Helper()
	stored, err := json.Marshal(lhmGlobalSettings{SourceProfiles: profiles, DefaultSourceProfileID: defaultID})
	if err != nil {
		t.Fatal(err)
	}
	rec := sdtest.NewRecorder(t)
	d, err := core.NewTestDeck(rec.SD(), interval, string(stored))
	if err != nil {
		t.Fatal(err)
	}
	return d, rec
}

// showTile puts a tile on the deck from its stored settings.
func showTile(t *testing.T, d *core.TestDeck, kind core.TileKind, context, stored string) {
	t.Helper()
	if _, err := d.ShowTile(kind, context, stored); err != nil {
		t.Fatalf("stored settings of %s: %v", context, err)
	}
}

// newBackendDeck has the profiles "default" (the default) and "pc2", both
// with a running bridge.
func newBackendDeck(t *testing.T) (*core.TestDeck, *profileBackend, map[string]*profileHW, *sdtest.Recorder) {
	t.Helper()
	profiles := []lhmSourceProfile{
		{ID: "default", Name: "This PC", Host: "127.0.0.1", Port: 8085},
		{ID: "pc2", Name: "PC 2", Host: "192.168.1.20", Port: 8085},
	}
	d, rec := newProfilesDeck(t, 2*time.Second, profiles, "default")
	b := newProfileBackend(d.Plugin())
	hws := map[string]*profileHW{
		"default": {name: "This PC", pollTime: 100},
		"pc2":     {name: "PC 2", pollTime: 200},
	}
	for _, prof := range profiles {
		b.runtimes[prof.ID] = &sourceRuntime{profile: prof, hw: hws[prof.ID]}
	}
	d.SetBackend(b)
	return d, b, hws, rec
}

func newBackendPlugin(t *testing.T) (*core.TestDeck, *profileBackend, map[string]*profileHW) {
	t.Helper()
	d, b, hws, _ := newBackendDeck(t)
	return d, b, hws
}

func sourceSummary(sources []hwsensorsservice.Source) string {
	var out []string
	for _, s := range sources {
		out = append(out, s.ID()+"="+s.Name())
	}
	return strings.Join(out, ", ")
}

// useSource puts a tile on the deck that reads uid.
func useSource(t *testing.T, d *core.TestDeck, uid string) {
	t.Helper()
	showTile(t, d, core.CompositeTile, "uses-"+uid, `{"slotCount":2,"slots":[{"sensorUid":"`+uid+`"}]}`)
}

// The primary source comes first and is the default profile, which is not
// listed a second time under its own id; every other profile is listed under
// its id, and the poll period is the plugin interval.
func TestProfileBackendSources(t *testing.T) {
	d, b, _ := newBackendPlugin(t)
	useSource(t, d, "pc2::/cpu")

	sources, err := b.Sources(time.Second)
	if err != nil {
		t.Fatalf("Sources: %v", err)
	}
	if got := sourceSummary(sources); got != "=Default, pc2=PC 2" {
		t.Fatalf("sources %q", got)
	}
	if sources[0].PollTime() != 100 || sources[1].PollTime() != 200 {
		t.Fatalf("poll times %d and %d, want those of the default profile and pc2", sources[0].PollTime(), sources[1].PollTime())
	}
	for _, s := range sources {
		if s.PollPeriod() != 2*time.Second {
			t.Fatalf("%s poll period %v, want the plugin interval", s.ID(), s.PollPeriod())
		}
	}
}

// With one profile there is one source, so the inspectors have nothing to
// choose and hide the source rows.
func TestProfileBackendOneProfileIsOneSource(t *testing.T) {
	d, b, _ := newBackendPlugin(t)
	changeSourceProfiles(d.Plugin(), func(s *lhmGlobalSettings) { s.SourceProfiles = s.SourceProfiles[:1] })

	sources, err := b.Sources(time.Second)
	if err != nil {
		t.Fatalf("Sources: %v", err)
	}
	if got := sourceSummary(sources); got != "=Default" {
		t.Fatalf("sources %q, want the primary source only", got)
	}
	sensors, err := b.Sensors(time.Second)
	if err != nil {
		t.Fatalf("Sensors: %v", err)
	}
	if len(sensors) != 1 || sensors[0].ID() != "/cpu" {
		t.Fatalf("sensors %v, want the plain /cpu only", sensors)
	}
}

// Only the sources in use are polled: a profile no tile reads is listed
// without being fetched.
func TestProfileBackendPollsOnlySourcesInUse(t *testing.T) {
	_, b, hws := newBackendPlugin(t)

	sources, err := b.Sources(time.Second)
	if err != nil {
		t.Fatalf("Sources: %v", err)
	}
	if hws["pc2"].polls != 0 {
		t.Fatalf("pc2 was polled %d times without a tile on it", hws["pc2"].polls)
	}
	if sources[1].Available() || sources[1].PollTime() != 0 {
		t.Fatalf("an unpolled profile is listed as available")
	}
	if hws["default"].polls != 1 {
		t.Fatalf("the default profile was polled %d times, want 1", hws["default"].polls)
	}
}

// After the default changes, the primary source is the new default.
func TestProfileBackendPrimaryFollowsTheDefault(t *testing.T) {
	d, b, hws := newBackendPlugin(t)
	changeSourceProfiles(d.Plugin(), func(s *lhmGlobalSettings) { s.DefaultSourceProfileID = "pc2" })

	sources, _ := b.Sources(time.Second)
	if sources[0].PollTime() != 200 {
		t.Fatalf("primary poll time %d, want that of pc2", sources[0].PollTime())
	}
	if _, err := b.Readings("/cpu", time.Second); err != nil {
		t.Fatalf("Readings: %v", err)
	}
	if len(hws["pc2"].asked) != 1 || len(hws["default"].asked) != 0 {
		t.Fatalf("a plain UID read default %v and pc2 %v, want pc2", hws["default"].asked, hws["pc2"].asked)
	}
}

// A qualified UID reads its own profile with the plain sensor id.
func TestProfileBackendReadingsRouteBySource(t *testing.T) {
	_, b, hws := newBackendPlugin(t)

	if _, err := b.Readings("pc2::/cpu", time.Second); err != nil {
		t.Fatalf("Readings: %v", err)
	}
	if _, err := b.Readings("default::/gpu", time.Second); err != nil {
		t.Fatalf("Readings: %v", err)
	}
	if strings.Join(hws["pc2"].asked, ",") != "/cpu" || strings.Join(hws["default"].asked, ",") != "/gpu" {
		t.Fatalf("asked default %v and pc2 %v", hws["default"].asked, hws["pc2"].asked)
	}
}

// The primary source lists plain UIDs, every profile qualified ones.
func TestProfileBackendSensors(t *testing.T) {
	_, b, _ := newBackendPlugin(t)

	sensors, err := b.Sensors(time.Second)
	if err != nil {
		t.Fatalf("Sensors: %v", err)
	}
	var got []string
	for _, s := range sensors {
		got = append(got, s.SourceID()+"|"+s.ID()+"|"+s.Name())
	}
	sort.Strings(got)
	want := "pc2|pc2::/cpu|PC 2 CPU, |/cpu|This PC CPU"
	if strings.Join(got, ", ") != want {
		t.Fatalf("sensors %q, want %q", strings.Join(got, ", "), want)
	}
}

// One profile that does not answer leaves out its own sensors and does not
// hold up the others beyond the timeout.
func TestProfileBackendDeadProfileDoesNotDelayTheOthers(t *testing.T) {
	d, b, hws := newBackendPlugin(t)
	hws["pc2"].delay = 3 * time.Second

	start := time.Now()
	sensors, err := b.Sensors(200 * time.Millisecond)
	if took := time.Since(start); took > time.Second {
		t.Fatalf("Sensors took %v with one dead profile", took)
	}
	if err != nil {
		t.Fatalf("Sensors: %v", err)
	}
	for _, s := range sensors {
		if s.SourceID() == "pc2" {
			t.Fatalf("the dead profile's sensors are listed")
		}
	}
	if len(sensors) != 1 {
		t.Fatalf("got %d sensors, want those of the default profile", len(sensors))
	}

	// pc2 in use: a later Sources waits for it no longer than
	// sourcePollWait, however long pc2 takes to answer.
	useSource(t, d, "pc2::/cpu")
	b.Sources(5 * time.Second)
	start = time.Now()
	sources, err := b.Sources(5 * time.Second)
	if took := time.Since(start); took > sourcePollWait+150*time.Millisecond {
		t.Fatalf("a later Sources took %v with one dead profile in use, want at most %v", took, sourcePollWait)
	}
	if err != nil {
		t.Fatalf("Sources: %v", err)
	}
	if sources[0].Available() != true || sources[1].Available() {
		t.Fatalf("availability primary %v pc2 %v, want true and false", sources[0].Available(), sources[1].Available())
	}
}

// Without any bridge up there is no source at all.
func TestProfileBackendWithoutBridges(t *testing.T) {
	_, b, _ := newBackendPlugin(t)
	for _, rt := range b.runtimes {
		rt.hw = nil
	}
	if _, err := b.Sources(time.Second); err == nil {
		t.Fatalf("Sources without bridges gave no error")
	}
}

// A tile that names a removed profile makes the backend list that source,
// served from 127.0.0.1:8085.
func TestProfileBackendListsRemovedProfilesOfTiles(t *testing.T) {
	d, b, _ := newBackendPlugin(t)
	showTile(t, d, core.CompositeTile, "c", `{"slotCount":2,"slots":[{"sensorUid":"gone::/cpu"},{"sensorUid":"/gpu"}]}`)

	sources, _ := b.Sources(time.Second)
	if got := sourceSummary(sources); got != "=Default, pc2=PC 2, gone="+removedProfileName {
		t.Fatalf("sources %q", got)
	}
	if got := profileEndpoint(b.runtimes["gone"].profile); got != "http://127.0.0.1:8085/data.json" {
		t.Fatalf("removed profile endpoint %q", got)
	}
}

// A runtime whose profile endpoint changed drops its bridge, so the
// watchdog starts a new one on the new endpoint.
func TestProfileBackendReconcilesTheEndpoint(t *testing.T) {
	d, b, _ := newBackendPlugin(t)
	changeSourceProfiles(d.Plugin(), func(s *lhmGlobalSettings) { s.SourceProfiles[1].Host = "172.18.175.238" })

	rt := b.runtime("pc2")
	rt.mu.RLock()
	defer rt.mu.RUnlock()
	if rt.profile.Host != "172.18.175.238" {
		t.Fatalf("runtime profile %+v, want the new host", rt.profile)
	}
	if rt.hw != nil {
		t.Fatalf("the bridge of the old endpoint was kept")
	}
}

// Restart of the primary source restarts the default profile's runtime;
// forget drops a deleted profile's runtime.
func TestProfileBackendForget(t *testing.T) {
	_, b, _ := newBackendPlugin(t)
	b.forget("pc2")
	if _, ok := b.runtimes["pc2"]; ok {
		t.Fatalf("forget kept the runtime")
	}
}
