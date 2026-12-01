//go:build !coreonly

package streamdeckplugin

import "testing"

// "Tile source" moves every sensor of a tile to another source: the tile
// then reads the same sensors from that source's endpoint, and the primary
// source gives plain UIDs again.
func TestSetTileSourceMovesTheTileBetweenProfiles(t *testing.T) {
	f := newConvFixture(t)

	f.compositeTile("comp", `{"slotCount":2,"mode":"graph","slots":[
		{"sensorUid":"p::/x","readingId":"1","isValid":true,"min":0,"max":100},
		{"sensorUid":"/y","readingId":"2","isValid":true,"min":0,"max":100}]}`)
	f.expect("composite before", endpointDefault+" /y, "+endpointP+" /x")
	f.nextPoll()
	f.p.setTileSource(compositeAction, "comp", "q")
	f.expect("composite moved to q", endpointQ+" /x, "+endpointQ+" /y")
	if got := f.p.compositeSettings["comp"].Slots[0].SensorUID; got != "q::/x" {
		t.Fatalf("slot UID %q, want q::/x", got)
	}

	f.derivedTile("der", `{"slotCount":2,"formula":"sum","min":0,"max":100,"slots":[
		{"sensorUid":"q::/x","readingId":"1","isValid":true},
		{"sensorUid":"q::/y","readingId":"1","isValid":true}]}`)
	f.take()
	f.nextPoll()
	f.p.setTileSource(derivedAction, "der", "")
	f.expect("derived moved to the primary source", endpointDefault+" /x, "+endpointDefault+" /y")
	if got := f.p.derivedSettings["der"].Slots[1].SensorUID; got != "/y" {
		t.Fatalf("slot UID %q, want /y", got)
	}

	f.readingTile("r", readingJSON("", "/x"))
	f.take()
	f.p.setTileSource(readingAction, "r", "p")
	settings, _ := f.p.am.getSettings("r")
	if settings.SensorUID != "p::/x" {
		t.Fatalf("reading tile UID %q, want p::/x", settings.SensorUID)
	}
}
