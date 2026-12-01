//go:build !coreonly

package streamdeckplugin

import (
	"encoding/json"
	"sort"
	"strings"
	"testing"
)

// A tile, slot, dial page or favorite that names the default profile by id
// becomes plain and is stored that way; one on another profile, and one that
// was plain already, is left alone and not stored again.
func TestFollowDefaultProfile(t *testing.T) {
	p, _, _ := newBackendPlugin(t)
	rec := newSDRecorder(t)
	p.sd = rec.sd

	p.am.SetAction(readingAction, "reading-default", &actionSettings{SensorUID: "default::/cpu"})
	p.am.SetAction(readingAction, "reading-pc2", &actionSettings{SensorUID: "pc2::/cpu"})
	p.am.SetAction(readingAction, "reading-plain", &actionSettings{SensorUID: "/cpu"})
	p.am.SetAction(readingAction, "reading-empty", &actionSettings{})

	comp := json.RawMessage(`{"slotCount":3,"slots":[{"sensorUid":"default::/a"},{"sensorUid":"pc2::/b"},{"sensorUid":"/c"}]}`)
	cs, _ := decodeCompositeSettings(&comp)
	p.compositeSettings["composite"] = &cs
	der := json.RawMessage(`{"slotCount":2,"slots":[{"sensorUid":"default::/a"},{"sensorUid":"default::/b"}]}`)
	ds, _ := decodeDerivedSettings(&der)
	p.derivedSettings["derived"] = &ds
	derOther := json.RawMessage(`{"slotCount":1,"slots":[{"sensorUid":"pc2::/a"}]}`)
	dsOther, _ := decodeDerivedSettings(&derOther)
	p.derivedSettings["derived-pc2"] = &dsOther
	dial := json.RawMessage(`{"pages":[{"sensorUid":"default::/a"},{"sensorUid":"pc2::/b"}]}`)
	dl, _ := decodeDialSettings(&dial)
	p.dialSettings["dial"] = &dl

	p.globalSettings.FavoriteReadings = []favoriteReading{
		{ID: "default::/cpu|1", SensorUID: "default::/cpu", ReadingID: 1},
		{ID: "/cpu|1", SensorUID: "/cpu", ReadingID: 1}, // the same reading, already plain
		{ID: "default::/gpu|2", SensorUID: "default::/gpu", ReadingID: 2},
		{ID: "pc2::/cpu|1", SensorUID: "pc2::/cpu", ReadingID: 1},
	}

	p.followDefaultProfile()

	uid := func(ctx string) string {
		s, _ := p.am.getSettings(ctx)
		return s.SensorUID
	}
	got := []string{
		uid("reading-default"), uid("reading-pc2"), uid("reading-plain"), uid("reading-empty"),
		cs.Slots[0].SensorUID, cs.Slots[1].SensorUID, cs.Slots[2].SensorUID,
		ds.Slots[0].SensorUID, ds.Slots[1].SensorUID, dsOther.Slots[0].SensorUID,
		dl.Pages[0].SensorUID, dl.Pages[1].SensorUID,
	}
	want := "/cpu pc2::/cpu /cpu  /a pc2::/b /c /a /b pc2::/a /a pc2::/b"
	if strings.Join(got, " ") != want {
		t.Fatalf("sensor UIDs %q, want %q", strings.Join(got, " "), want)
	}

	var favs []string
	for _, fav := range p.globalSettings.FavoriteReadings {
		favs = append(favs, fav.ID+"="+fav.SensorUID)
	}
	sort.Strings(favs)
	if got := strings.Join(favs, ", "); got != "/cpu|1=/cpu, /gpu|2=/gpu, pc2::/cpu|1=pc2::/cpu" {
		t.Fatalf("favorites %q", got)
	}

	var stored []string
	for _, ev := range rec.take() {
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
	p.followDefaultProfile()
	for _, ev := range rec.take() {
		if ev.Event == "setSettings" || ev.Event == "setGlobalSettings" {
			t.Fatalf("second run stored %s %s", ev.Event, ev.Context)
		}
	}
}

// Making another profile the default turns the tiles on that profile into
// tiles on "Default".
func TestFollowDefaultProfileAfterTheDefaultChanges(t *testing.T) {
	p, _, _ := newBackendPlugin(t)
	rec := newSDRecorder(t)
	p.sd = rec.sd
	p.am.SetAction(readingAction, "on-pc2", &actionSettings{SensorUID: "pc2::/cpu"})

	p.followDefaultProfile()
	if s, _ := p.am.getSettings("on-pc2"); s.SensorUID != "pc2::/cpu" {
		t.Fatalf("tile on pc2 is %q while default is the default", s.SensorUID)
	}

	p.changeSourceProfiles(func(s *lhmGlobalSettings) { s.DefaultSourceProfileID = "pc2" })
	p.followDefaultProfile()
	if s, _ := p.am.getSettings("on-pc2"); s.SensorUID != "/cpu" {
		t.Fatalf("tile on pc2 is %q after pc2 became the default, want /cpu", s.SensorUID)
	}
}

// The Settings tile shows the state of its profile: the default profile is
// the primary source, another profile is the source with its id.
func TestProfileConnected(t *testing.T) {
	p, _, hws := newBackendPlugin(t)
	useSource(p, "pc2::/cpu")

	if !p.profileConnected("default", "default") {
		t.Fatalf("the default profile is not connected")
	}
	if !p.profileConnected("pc2", "default") {
		t.Fatalf("pc2 is not connected")
	}
	if p.profileConnected("nowhere", "default") {
		t.Fatalf("a profile that does not exist is connected")
	}

	hws["default"].pollTime = 0
	p.backend.(*profileBackend).runtimes["default"].resetPoll()
	p.invalidateSourceCache()
	if p.profileConnected("default", "default") {
		t.Fatalf("the default profile is connected without a poll time")
	}
}

// The slots of a derived dial page follow the default profile like the page
// of a reading does, and count as sources the deck reads.
func TestDerivedDialPageFollowsTheDefaultProfile(t *testing.T) {
	p, _, _ := newBackendPlugin(t)
	rec := newSDRecorder(t)
	p.sd = rec.sd
	dial := json.RawMessage(`{"pages":[{"isValid":true,"derived":{"formula":"sum","slotCount":2,"slots":[{"sensorUid":"default::/a","isValid":true},{"sensorUid":"pc2::/b","isValid":true}]}}]}`)
	dl, err := decodeDialSettings(&dial)
	if err != nil {
		t.Fatal(err)
	}
	p.dialSettings["dial"] = &dl

	if ids := p.referencedSourceIDs(); !ids["default"] || !ids["pc2"] {
		t.Fatalf("sources the deck reads: %v, want default and pc2", ids)
	}

	p.followDefaultProfile()
	slots := dl.Pages[0].Derived.Slots
	if slots[0].SensorUID != "/a" || slots[1].SensorUID != "pc2::/b" {
		t.Fatalf("slots %q and %q, want /a and pc2::/b", slots[0].SensorUID, slots[1].SensorUID)
	}
	stored := false
	for _, ev := range rec.take() {
		if ev.Event == "setSettings" && ev.Context == "dial" {
			stored = true
		}
	}
	if !stored {
		t.Fatal("the dial with the changed slot was not stored")
	}
}
