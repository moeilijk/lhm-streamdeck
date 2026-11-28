package lhmstreamdeckplugin

import (
	"encoding/json"
	"fmt"
	"image/color"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/moeilijk/lhm-streamdeck/pkg/graph"
	hwsensorsservice "github.com/moeilijk/lhm-streamdeck/pkg/service"
	"github.com/moeilijk/lhm-streamdeck/pkg/streamdeck"
)

// These tests pin down, for every kind of stored lhm setting, which reading a
// tile reads from which endpoint today. Phase 3 of the core sync moves the
// source into the sensor UID and converts stored settings. After that
// conversion every case here must still read the same sensor and reading
// from the same endpoint (docs: core-sync-fase3-bronmodel.md, table 4.2).
// Only the way the tile is driven may change, not the expected reads.

const (
	endpointDefault = "http://192.168.1.10:8085/data.json"
	endpointP       = "http://192.168.1.20:8085/data.json"
	endpointQ       = "http://192.168.1.30:8086/data.json"
	endpointUnknown = "http://127.0.0.1:8085/data.json"
)

// convHW is a live source that logs every sensor read with its endpoint.
type convHW struct {
	endpoint string
	f        *convFixture
}

func (h *convHW) PollTime() (uint64, error) { return uint64(time.Now().UnixNano()), nil }

func (h *convHW) Sensors() ([]hwsensorsservice.Sensor, error) { return nil, nil }

func (h *convHW) ReadingsForSensorID(id string) ([]hwsensorsservice.Reading, error) {
	h.f.mu.Lock()
	h.f.reads = append(h.f.reads, h.endpoint+" "+id)
	h.f.mu.Unlock()
	return []hwsensorsservice.Reading{
		stubReading{id: 1, typ: "Load", label: "One", unit: "%"},
		stubReading{id: 2, typ: "Load", label: "Two", unit: "%"},
	}, nil
}

type convFixture struct {
	t     *testing.T
	p     *Plugin
	mu    sync.Mutex
	reads []string
}

// newConvFixture has three source profiles, "default" (the default), "p"
// and "q", each with its own endpoint, and favorites on "p" and "q".
func newConvFixture(t *testing.T) *convFixture {
	t.Helper()
	f := &convFixture{t: t}
	profiles := []lhmSourceProfile{
		{ID: "default", Name: "This PC", Host: "192.168.1.10", Port: 8085},
		{ID: "p", Name: "PC P", Host: "192.168.1.20", Port: 8085},
		{ID: "q", Name: "PC Q", Host: "192.168.1.30", Port: 8086},
	}
	sources := map[string]*sourceRuntime{}
	for _, prof := range profiles {
		sources[prof.ID] = &sourceRuntime{profile: prof, hw: &convHW{endpoint: profileEndpoint(prof), f: f}}
	}
	rec := newSDRecorder(t)
	f.p = &Plugin{
		sources: sources,
		globalSettings: globalSettings{
			SourceProfiles:         profiles,
			DefaultSourceProfileID: "default",
			FavoriteReadings: []favoriteReading{
				{ID: favoriteID("/p-sensor", 1), SourceProfileID: "p", SensorUID: "/p-sensor", ReadingID: 1},
				{ID: favoriteID("/q-sensor", 2), SourceProfileID: "q", SensorUID: "/q-sensor", ReadingID: 2},
			},
		},
		sd:                rec.sd,
		graphs:            map[string]*graph.Graph{},
		lastPollTime:      map[string]uint64{},
		lastRenderTime:    map[string]time.Time{},
		smoothedValues:    map[string]float64{},
		divisorCache:      map[string]divisorCacheEntry{},
		thresholdDirty:    map[string]bool{},
		thresholdStates:   map[string]map[string]*thresholdRuntimeState{},
		thresholdSnoozes:  map[string]*thresholdSnoozeState{},
		compositeSettings: map[string]*compositeActionSettings{},
		compositeStates:   map[string]*compositeState{},
		derivedSettings:   map[string]*derivedActionSettings{},
		derivedStates:     map[string]*derivedState{},
		dialSettings:      map[string]*dialActionSettings{},
		dialStates:        map[string]*dialState{},
		placeholderImage:  []byte("png"),
	}
	return f
}

// take returns the reads since the previous call, sorted and without
// duplicates.
func (f *convFixture) take() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	seen := map[string]bool{}
	var out []string
	for _, r := range f.reads {
		if !seen[r] {
			seen[r] = true
			out = append(out, r)
		}
	}
	f.reads = nil
	sort.Strings(out)
	return strings.Join(out, ", ")
}

func (f *convFixture) expect(step, want string) {
	f.t.Helper()
	if got := f.take(); got != want {
		f.t.Fatalf("%s: read %q, want %q", step, got, want)
	}
}

// nextPoll drops the poll time cache of every source, as a new ticker cycle
// finds it, so a tile renders again instead of skipping an unchanged poll.
func (f *convFixture) nextPoll() {
	f.p.sourceMu.RLock()
	defer f.p.sourceMu.RUnlock()
	f.p.mu.Lock()
	defer f.p.mu.Unlock()
	for _, rt := range f.p.sources {
		invalidatePollCacheForRuntime(rt)
	}
}

func (f *convFixture) setDefault(id string) {
	f.p.mu.Lock()
	f.p.globalSettings.DefaultSourceProfileID = id
	f.p.mu.Unlock()
}

// The stored settings below are written as Stream Deck stores them, so the
// conversion can later be fed the same json.

func (f *convFixture) readingTile(ctx, stored string) {
	f.t.Helper()
	var s actionSettings
	if err := json.Unmarshal([]byte(stored), &s); err != nil {
		f.t.Fatalf("reading tile json: %v", err)
	}
	black := &color.RGBA{0, 0, 0, 255}
	f.p.graphs[ctx] = graph.NewGraph(tileWidth, tileHeight, 0, 100, black, black, black)
	f.nextPoll()
	f.p.updateTiles(&actionData{action: "com.moeilijk.lhm.reading", context: ctx, settings: &s})
}

func (f *convFixture) compositeTile(ctx, stored string) {
	f.t.Helper()
	var s compositeActionSettings
	if err := json.Unmarshal([]byte(stored), &s); err != nil {
		f.t.Fatalf("composite json: %v", err)
	}
	f.p.compositeSettings[ctx] = &s
	f.p.compositeStates[ctx] = &compositeState{graphs: initCompositeGraphs(&s)}
	f.nextPoll()
	f.p.updateCompositeTile(ctx)
}

func (f *convFixture) derivedTile(ctx, stored string) *derivedActionSettings {
	f.t.Helper()
	var s derivedActionSettings
	if err := json.Unmarshal([]byte(stored), &s); err != nil {
		f.t.Fatalf("derived json: %v", err)
	}
	f.p.derivedSettings[ctx] = &s
	f.p.derivedStates[ctx] = &derivedState{graph: initDerivedGraph(&s)}
	f.nextPoll()
	f.p.updateDerivedTile(ctx)
	return &s
}

func (f *convFixture) dialPages(ctx, stored string) {
	f.t.Helper()
	var s dialActionSettings
	if err := json.Unmarshal([]byte(stored), &s); err != nil {
		f.t.Fatalf("dial json: %v", err)
	}
	state := initDialState(&s)
	f.nextPoll()
	for i := range s.Pages {
		f.p.updateDialPage(ctx, &s, state, i, true, time.Now())
	}
}

func readingJSON(profile, uid string) string {
	if profile == "" {
		return fmt.Sprintf(`{"sensorUid":%q,"readingId":"1","isValid":true,"min":0,"max":100}`, uid)
	}
	return fmt.Sprintf(`{"sourceProfileId":%q,"sensorUid":%q,"readingId":"1","isValid":true,"min":0,"max":100}`, profile, uid)
}

// Table 4.2, rows 1-3: a Reading tile without a profile follows the default
// profile, also after the default changes. A tile with a profile keeps
// reading that profile, also when it is or was the default.
func TestConversionBaselineReadingTile(t *testing.T) {
	f := newConvFixture(t)

	f.readingTile("bare", readingJSON("", "/x"))
	f.expect("no profile", endpointDefault+" /x")

	f.readingTile("on-p", readingJSON("p", "/x"))
	f.expect("profile p", endpointP+" /x")

	f.readingTile("on-default", readingJSON("default", "/x"))
	f.expect("profile default, by id", endpointDefault+" /x")

	f.setDefault("q")
	f.readingTile("bare", readingJSON("", "/x"))
	f.expect("no profile, default is now q", endpointQ+" /x")
	f.readingTile("on-default", readingJSON("default", "/x"))
	f.expect("profile default by id, default is now q", endpointDefault+" /x")
}

// Table 4.2, row 4: the profile of a Composite or Derived tile applies to
// every slot.
func TestConversionBaselineCompositeAndDerived(t *testing.T) {
	f := newConvFixture(t)

	f.compositeTile("comp", `{"sourceProfileId":"p","slotCount":2,"mode":"graph","slots":[
		{"sensorUid":"/x","readingId":"1","isValid":true,"min":0,"max":100},
		{"sensorUid":"/y","readingId":"2","isValid":true,"min":0,"max":100}]}`)
	f.expect("composite on p", endpointP+" /x, "+endpointP+" /y")

	f.compositeTile("comp-bare", `{"slotCount":2,"mode":"graph","slots":[
		{"sensorUid":"/x","readingId":"1","isValid":true,"min":0,"max":100},
		{"sensorUid":"/y","readingId":"2","isValid":true,"min":0,"max":100}]}`)
	f.expect("composite without profile", endpointDefault+" /x, "+endpointDefault+" /y")

	f.derivedTile("der", `{"sourceProfileId":"q","slotCount":2,"formula":"sum","min":0,"max":100,"slots":[
		{"sensorUid":"/x","readingId":"1","isValid":true},
		{"sensorUid":"/y","readingId":"2","isValid":true}]}`)
	f.expect("derived on q", endpointQ+" /x, "+endpointQ+" /y")
}

// Table 4.2, rows 5-6: a dial page without a profile of its own falls back to
// the dial's profile, then to the default. A page with its own profile reads
// that profile.
func TestConversionBaselineDialPages(t *testing.T) {
	f := newConvFixture(t)

	f.dialPages("dial-p", `{"sourceProfileId":"p","pages":[
		{"sensorUid":"/x","readingId":"1","isValid":true,"min":0,"max":100},
		{"sourceProfileId":"q","sensorUid":"/y","readingId":"1","isValid":true,"min":0,"max":100}]}`)
	f.expect("dial on p", endpointP+" /x, "+endpointQ+" /y")

	f.dialPages("dial-bare", `{"pages":[
		{"sensorUid":"/x","readingId":"1","isValid":true,"min":0,"max":100}]}`)
	f.expect("dial without profile", endpointDefault+" /x")
}

// Table 4.2, row 7: favorites carry a profile. A Reading tile is offered only
// the favorites of its own profile, so applying one keeps the tile on the
// favorite's profile. A Derived slot is offered every favorite and reads it
// from the tile's profile, also when the favorite belongs to another profile.
func TestConversionBaselineFavorites(t *testing.T) {
	f := newConvFixture(t)

	var offered []string
	for _, fav := range f.p.favoriteReadingsSnapshotForSource(f.p.resolvedSourceProfileID("p")) {
		offered = append(offered, fav.SourceProfileID+" "+fav.SensorUID)
	}
	if got := strings.Join(offered, ", "); got != "p /p-sensor" {
		t.Fatalf("reading tile on p is offered %q, want only the favorite of p", got)
	}

	f.derivedTile("der", `{"sourceProfileId":"p","slotCount":2,"formula":"sum","min":0,"max":100,"slots":[
		{"sensorUid":"/x","readingId":"1","isValid":true},
		{"sensorUid":"/y","readingId":"1","isValid":true}]}`)
	f.expect("derived on p before the favorite", endpointP+" /x, "+endpointP+" /y")
	f.p.handleDerivedSlotApplyFavorite(
		&streamdeck.EvSendToPlugin{Action: "com.moeilijk.lhm.derived", Context: "der"},
		&evSdpiCollection{Value: favoriteID("/q-sensor", 2)}, 0)
	f.take()
	f.nextPoll()
	f.p.updateDerivedTile("der")
	f.expect("derived on p with the favorite of q", endpointP+" /q-sensor, "+endpointP+" /y")
}

// Table 4.2, row 8: a tile on a profile that no longer exists gets a runtime
// with an empty profile, and that runtime's endpoint is the LHM default
// 127.0.0.1:8085, also when the default profile is somewhere else.
func TestConversionBaselineDeletedProfile(t *testing.T) {
	f := newConvFixture(t)

	f.readingTile("gone", readingJSON("removed", "/x"))
	f.expect("deleted profile, nothing is running for it yet", "")

	f.p.sourceMu.RLock()
	rt := f.p.sources["removed"]
	f.p.sourceMu.RUnlock()
	if rt == nil {
		t.Fatalf("no runtime was created for the deleted profile")
	}
	if got := profileEndpoint(rt.profile); got != endpointUnknown {
		t.Fatalf("deleted profile endpoint %q, want %q", got, endpointUnknown)
	}
}
