package product

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	core "github.com/moeilijk/lhm-streamdeck/internal/app/streamdeckplugin"
	hwsensorsservice "github.com/moeilijk/lhm-streamdeck/pkg/service"
)

// These tests pin down, for every kind of stored lhm setting, which reading a
// tile reads from which endpoint. They were written against the source
// profiles of 2.x (c139055), before the source moved into the sensor UID,
// and the expected reads are unchanged since: settings in the old format are
// converted when the plugin reads them, and every case still reads the same
// sensor and reading from the same endpoint. The stored json goes through the
// plugin's own decode functions, as Stream Deck hands it over.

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

// PollTime is the wall clock, as a source reports it, and never the same
// twice: on Windows two polls a few hundred microseconds apart read the same
// tick, and a tile skips a poll time it has drawn before.
func (h *convHW) PollTime() (uint64, error) {
	now := uint64(time.Now().UnixNano())
	for {
		last := convPollClock.Load()
		if now <= last {
			now = last + 1
		}
		if convPollClock.CompareAndSwap(last, now) {
			return now, nil
		}
	}
}

var convPollClock atomic.Uint64

func (h *convHW) Sensors() ([]hwsensorsservice.Sensor, error) { return nil, nil }

func (h *convHW) Sources() ([]hwsensorsservice.Source, error) { return nil, nil }

func (h *convHW) ReadingsForSensorID(id string) ([]hwsensorsservice.Reading, error) {
	h.f.mu.Lock()
	h.f.reads = append(h.f.reads, h.endpoint+" "+id)
	h.f.mu.Unlock()
	return []hwsensorsservice.Reading{
		lhmReading{id: 1, typ: "Load", label: "One", unit: "%"},
		lhmReading{id: 2, typ: "Load", label: "Two", unit: "%"},
	}, nil
}

type convFixture struct {
	t     *testing.T
	d     *core.TestDeck
	p     *core.Plugin
	b     *profileBackend
	mu    sync.Mutex
	reads []string
}

// newConvFixture has three source profiles, "default" (the default), "p"
// and "q", each with its own endpoint and its bridge already running.
func newConvFixture(t *testing.T) *convFixture {
	t.Helper()
	f := &convFixture{t: t}
	profiles := []lhmSourceProfile{
		{ID: "default", Name: "This PC", Host: "192.168.1.10", Port: 8085},
		{ID: "p", Name: "PC P", Host: "192.168.1.20", Port: 8085},
		{ID: "q", Name: "PC Q", Host: "192.168.1.30", Port: 8086},
	}
	f.d, _ = newProfilesDeck(t, time.Second, profiles, "default")
	f.p = f.d.Plugin()
	f.b = newProfileBackend(f.p)
	for _, prof := range profiles {
		f.b.runtimes[prof.ID] = &sourceRuntime{profile: prof, hw: &convHW{endpoint: profileEndpoint(prof), f: f}}
	}
	f.d.SetBackend(f.b)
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

// nextPoll lets every source poll once more and drops the cached source
// list, as a new ticker cycle finds them, so a tile renders again instead of
// skipping an unchanged poll.
func (f *convFixture) nextPoll() {
	for _, rt := range f.b.allRuntimes() {
		rt.resetPoll()
	}
	f.d.InvalidateSources()
}

func (f *convFixture) setDefault(id string) {
	changeSourceProfiles(f.p, func(s *lhmGlobalSettings) { s.DefaultSourceProfileID = id })
	f.d.InvalidateSources()
}

// The stored settings below are written as Stream Deck stores them, so the
// conversion can later be fed the same json.

// show puts a tile on the deck and draws it once, after the default profile
// was followed as willAppear does.
func (f *convFixture) show(kind core.TileKind, ctx, stored string) {
	f.t.Helper()
	showTile(f.t, f.d, kind, ctx, stored)
	followDefaultProfile(f.p)
	f.render(ctx)
}

// render draws a tile on a new poll of every source.
func (f *convFixture) render(ctx string) {
	f.nextPoll()
	f.d.Render(ctx)
}

func (f *convFixture) readingTile(ctx, stored string) {
	f.t.Helper()
	f.show(core.ReadingTile, ctx, stored)
}

func (f *convFixture) compositeTile(ctx, stored string) {
	f.t.Helper()
	f.show(core.CompositeTile, ctx, stored)
}

func (f *convFixture) derivedTile(ctx, stored string) {
	f.t.Helper()
	f.show(core.DerivedTile, ctx, stored)
}

func (f *convFixture) dialPages(ctx, stored string) {
	f.t.Helper()
	f.show(core.DialTile, ctx, stored)
}

func readingJSON(profile, uid string) string {
	if profile == "" {
		return fmt.Sprintf(`{"sensorUid":%q,"readingId":"1","isValid":true,"min":0,"max":100}`, uid)
	}
	return fmt.Sprintf(`{"sourceProfileId":%q,"sensorUid":%q,"readingId":"1","isValid":true,"min":0,"max":100}`, profile, uid)
}

// Table 4.2, rows 1-3: a Reading tile without a profile follows the default
// profile, also after the default changes. A tile with another profile keeps
// reading that profile. A tile stored on the default profile by id is a tile
// on "Default": it is stored plain and follows the default as well.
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
	if got := f.d.SensorUIDs("on-default")[0]; got != "/x" {
		t.Fatalf("tile on the default profile is stored as %q, want /x", got)
	}
	f.render("on-default")
	f.expect("profile default by id, default is now q", endpointQ+" /x")

	// A tile that was on q before q became the default is on "Default" now.
	f.readingTile("on-q", `{"sensorUid":"q::/x","readingId":"1","isValid":true,"min":0,"max":100}`)
	f.expect("on q, the default", endpointQ+" /x")
	if got := f.d.SensorUIDs("on-q")[0]; got != "/x" {
		t.Fatalf("tile on q, now the default, is stored as %q, want /x", got)
	}
	// The former default is a profile like any other.
	f.readingTile("on-old-default", `{"sensorUid":"default::/x","readingId":"1","isValid":true,"min":0,"max":100}`)
	f.expect("on the former default", endpointDefault+" /x")
	if got := f.d.SensorUIDs("on-old-default")[0]; got != "default::/x" {
		t.Fatalf("tile on the former default is stored as %q, want default::/x", got)
	}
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

// Table 4.2, row 7: a stored favorite carries its profile, which moves into
// its sensor UID and its id. Applying it reads from the favorite's own
// machine: on a Reading tile, as before, and now also on a Derived slot of a
// tile on another profile (before, that slot read the favorite's sensor id
// from the tile's profile). A slot stored that way before the conversion
// keeps reading from the tile's profile.
func TestConversionBaselineFavorites(t *testing.T) {
	f := newConvFixture(t)

	raw, converted := convertStoredFavorites(json.RawMessage(`{"favoriteReadings":[
		{"id":"/p-sensor|1","sourceProfileId":"p","sensorUid":"/p-sensor","sensorName":"P","readingId":"1"},
		{"id":"/q-sensor|2","sourceProfileId":"q","sensorUid":"/q-sensor","sensorName":"Q","readingId":"2"}]}`))
	if !converted {
		t.Fatalf("stored favorites were not converted")
	}
	if err := f.d.LoadFavorites(raw); err != nil {
		t.Fatalf("converted favorites: %v", err)
	}
	var favs []string
	for _, fav := range f.d.Favorites() {
		favs = append(favs, fav.ID+" "+fav.SensorUID)
	}
	if got := strings.Join(favs, ", "); got != "p::/p-sensor|1 p::/p-sensor, q::/q-sensor|2 q::/q-sensor" {
		t.Fatalf("converted favorites %q", got)
	}

	f.readingTile("r", readingJSON("p", "/x"))
	f.take()
	if err := f.d.ApplyFavorite("r", "p::/p-sensor|1"); err != nil {
		t.Fatalf("apply favorite of p: %v", err)
	}
	f.take()
	f.render("r")
	f.expect("reading tile on p with the favorite of p", endpointP+" /p-sensor")

	f.derivedTile("der", `{"sourceProfileId":"p","slotCount":2,"formula":"sum","min":0,"max":100,"slots":[
		{"sensorUid":"/q-sensor","readingId":"2","isValid":true},
		{"sensorUid":"/y","readingId":"1","isValid":true}]}`)
	f.expect("derived slot stored with the favorite of q before the conversion", endpointP+" /q-sensor, "+endpointP+" /y")

	f.d.ApplyFavoriteToSlot("der", "q::/q-sensor|2", 0)
	f.take()
	f.render("der")
	f.expect("derived on p with the favorite of q chosen now", endpointP+" /y, "+endpointQ+" /q-sensor")
}

// Table 4.2, row 8: a tile on a profile that no longer exists gets a runtime
// with an empty profile, and that runtime's endpoint is the LHM default
// 127.0.0.1:8085, also when the default profile is somewhere else.
func TestConversionBaselineDeletedProfile(t *testing.T) {
	f := newConvFixture(t)

	f.readingTile("gone", readingJSON("removed", "/x"))
	f.expect("deleted profile, its bridge is not up yet", "")

	b := f.b
	b.mu.RLock()
	rt := b.runtimes["removed"]
	b.mu.RUnlock()
	if rt == nil {
		t.Fatalf("no runtime was created for the deleted profile")
	}
	if got := profileEndpoint(rt.profile); got != endpointUnknown {
		t.Fatalf("deleted profile endpoint %q, want %q", got, endpointUnknown)
	}

	// The watchdog starts that bridge; from then on the tile reads it.
	rt.mu.Lock()
	rt.hw = &convHW{endpoint: profileEndpoint(rt.profile), f: f}
	rt.mu.Unlock()
	f.readingTile("gone", readingJSON("removed", "/x"))
	f.expect("deleted profile, bridge up", endpointUnknown+" /x")
}
