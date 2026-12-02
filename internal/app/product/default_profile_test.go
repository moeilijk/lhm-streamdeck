package product

import (
	"sort"
	"strings"
	"testing"

	core "github.com/moeilijk/lhm-streamdeck/internal/app/streamdeckplugin"
)

// A tile, slot, dial page or favorite that names the default profile by id
// becomes plain and is stored that way; one on another profile, and one that
// was plain already, is left alone and not stored again.
func TestFollowDefaultProfile(t *testing.T) {
	d, _, _, rec := newBackendDeck(t)
	p := d.Plugin()

	showTile(t, d, core.ReadingTile, "reading-default", `{"sensorUid":"default::/cpu"}`)
	showTile(t, d, core.ReadingTile, "reading-pc2", `{"sensorUid":"pc2::/cpu"}`)
	showTile(t, d, core.ReadingTile, "reading-plain", `{"sensorUid":"/cpu"}`)
	showTile(t, d, core.ReadingTile, "reading-empty", `{}`)

	showTile(t, d, core.CompositeTile, "composite", `{"slotCount":3,"slots":[{"sensorUid":"default::/a"},{"sensorUid":"pc2::/b"},{"sensorUid":"/c"}]}`)
	showTile(t, d, core.DerivedTile, "derived", `{"slotCount":2,"slots":[{"sensorUid":"default::/a"},{"sensorUid":"default::/b"}]}`)
	showTile(t, d, core.DerivedTile, "derived-pc2", `{"slotCount":2,"slots":[{"sensorUid":"pc2::/a"},{"sensorUid":"pc2::/b"}]}`)
	showTile(t, d, core.DialTile, "dial", `{"pages":[{"sensorUid":"default::/a"},{"sensorUid":"pc2::/b"}]}`)

	d.SetFavorites([]core.TestFavorite{
		{ID: "default::/cpu|1", SensorUID: "default::/cpu", ReadingID: 1},
		{ID: "/cpu|1", SensorUID: "/cpu", ReadingID: 1}, // the same reading, already plain
		{ID: "default::/gpu|2", SensorUID: "default::/gpu", ReadingID: 2},
		{ID: "pc2::/cpu|1", SensorUID: "pc2::/cpu", ReadingID: 1},
	})
	rec.Take()

	followDefaultProfile(p)

	var got []string
	for _, context := range []string{
		"reading-default", "reading-pc2", "reading-plain", "reading-empty",
		"composite", "derived", "derived-pc2", "dial",
	} {
		got = append(got, d.SensorUIDs(context)...)
	}
	want := "/cpu pc2::/cpu /cpu  /a pc2::/b /c /a /b pc2::/a pc2::/b /a pc2::/b"
	if strings.Join(got, " ") != want {
		t.Fatalf("sensor UIDs %q, want %q", strings.Join(got, " "), want)
	}

	var favs []string
	for _, fav := range d.Favorites() {
		favs = append(favs, fav.ID+"="+fav.SensorUID)
	}
	sort.Strings(favs)
	if got := strings.Join(favs, ", "); got != "/cpu|1=/cpu, /gpu|2=/gpu, pc2::/cpu|1=pc2::/cpu" {
		t.Fatalf("favorites %q", got)
	}

	var stored []string
	for _, ev := range rec.Take() {
		if ev.Event == "setSettings" {
			stored = append(stored, ev.Context)
		}
		if ev.Event == "setGlobalSettings" {
			stored = append(stored, "global")
		}
	}
	sort.Strings(stored)
	if got := strings.Join(stored, ", "); got != "composite, derived, dial, global, reading-default" {
		t.Fatalf("stored %q, want the changed tiles and the global settings only", got)
	}

	// A second run finds nothing to change and stores nothing.
	followDefaultProfile(p)
	for _, ev := range rec.Take() {
		if ev.Event == "setSettings" || ev.Event == "setGlobalSettings" {
			t.Fatalf("second run stored %s %s", ev.Event, ev.Context)
		}
	}
}

// Making another profile the default turns the tiles on that profile into
// tiles on "Default".
func TestFollowDefaultProfileAfterTheDefaultChanges(t *testing.T) {
	d, _, _ := newBackendPlugin(t)
	p := d.Plugin()
	showTile(t, d, core.ReadingTile, "on-pc2", `{"sensorUid":"pc2::/cpu"}`)

	followDefaultProfile(p)
	if got := d.SensorUIDs("on-pc2")[0]; got != "pc2::/cpu" {
		t.Fatalf("tile on pc2 is %q while default is the default", got)
	}

	changeSourceProfiles(p, func(s *lhmGlobalSettings) { s.DefaultSourceProfileID = "pc2" })
	followDefaultProfile(p)
	if got := d.SensorUIDs("on-pc2")[0]; got != "/cpu" {
		t.Fatalf("tile on pc2 is %q after pc2 became the default, want /cpu", got)
	}
}

// The Settings tile shows the state of its profile: the default profile is
// the primary source, another profile is the source with its id.
func TestProfileConnected(t *testing.T) {
	d, b, hws := newBackendPlugin(t)
	p := d.Plugin()
	useSource(t, d, "pc2::/cpu")

	if !profileConnected(p, "default", "default") {
		t.Fatalf("the default profile is not connected")
	}
	if !profileConnected(p, "pc2", "default") {
		t.Fatalf("pc2 is not connected")
	}
	if profileConnected(p, "nowhere", "default") {
		t.Fatalf("a profile that does not exist is connected")
	}

	hws["default"].pollTime = 0
	b.runtimes["default"].resetPoll()
	d.InvalidateSources()
	if profileConnected(p, "default", "default") {
		t.Fatalf("the default profile is connected without a poll time")
	}
}

// The slots of a derived dial page follow the default profile like the page
// of a reading does, and count as sources the deck reads.
func TestDerivedDialPageFollowsTheDefaultProfile(t *testing.T) {
	d, _, _, rec := newBackendDeck(t)
	p := d.Plugin()
	showTile(t, d, core.DialTile, "dial", `{"pages":[{"isValid":true,"derived":{"formula":"sum","slotCount":2,"slots":[{"sensorUid":"default::/a","isValid":true},{"sensorUid":"pc2::/b","isValid":true}]}}]}`)

	if ids := referencedSourceIDs(p); !ids["default"] || !ids["pc2"] {
		t.Fatalf("sources the deck reads: %v, want default and pc2", ids)
	}

	followDefaultProfile(p)
	if got := strings.Join(d.SensorUIDs("dial"), " "); got != "/a pc2::/b" {
		t.Fatalf("slots %q, want /a and pc2::/b", got)
	}
	stored := false
	for _, ev := range rec.Take() {
		if ev.Event == "setSettings" && ev.Context == "dial" {
			stored = true
		}
	}
	if !stored {
		t.Fatal("the dial with the changed slot was not stored")
	}
}
