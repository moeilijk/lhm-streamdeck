package product

import (
	"encoding/json"
	"strconv"
	"strings"

	core "github.com/moeilijk/lhm-streamdeck/internal/app/streamdeckplugin"
	hwsensorsservice "github.com/moeilijk/lhm-streamdeck/pkg/service"
)

// Settings stored before sources moved into the sensor UID name their source
// profile in a field of their own: "sourceProfileId" on a tile, on a dial and
// on a dial page, and on a favorite. These functions move that profile into
// every sensor UID of the tile and drop the field, so the tile reads the same
// sensor from the same machine as before:
//
//   - no profile:            "/x"     stays "/x" (follows the default profile)
//   - profile P:             "/x"  -> "P::/x" (stays on P; when P is the default
//     profile the UID becomes plain again, see default_profile.go)
//   - dial page without one: takes the dial's profile, then as above
//
// Stream Deck only hands over the settings of tiles that appear, so the old
// format is read for as long as the plugin exists. A converted setting has
// no "sourceProfileId" left, which makes converting twice a no-op.

const legacySourceProfileKey = "sourceProfileId"

// convertStoredSources converts stored tile settings. It returns the input
// unchanged, and false, when there is nothing to convert.
func convertStoredSources(raw *json.RawMessage) (*json.RawMessage, bool) {
	if raw == nil || *raw == nil {
		return raw, false
	}
	var m map[string]json.RawMessage
	if json.Unmarshal(*raw, &m) != nil {
		return raw, false
	}
	if !convertSourceMap(m, "") {
		return raw, false
	}
	b, err := json.Marshal(m)
	if err != nil {
		return raw, false
	}
	out := json.RawMessage(b)
	return &out, true
}

// convertSourceMap converts one settings object in place: its own sensor
// UID, its slots and its pages. inherited is the profile of the dial a page
// belongs to.
func convertSourceMap(m map[string]json.RawMessage, inherited string) bool {
	changed := false
	profile := inherited
	if v, ok := m[legacySourceProfileKey]; ok {
		var own string
		_ = json.Unmarshal(v, &own)
		if own != "" {
			profile = own
		}
		delete(m, legacySourceProfileKey)
		changed = true
	}
	if qualifyUIDField(m, profile) {
		changed = true
	}
	if v, ok := m["slots"]; ok {
		var slots []map[string]json.RawMessage
		if json.Unmarshal(v, &slots) == nil {
			slotsChanged := false
			for _, slot := range slots {
				if slot != nil && qualifyUIDField(slot, profile) {
					slotsChanged = true
				}
			}
			if slotsChanged {
				m["slots"] = mustMarshal(slots)
				changed = true
			}
		}
	}
	if v, ok := m["pages"]; ok {
		var pages []map[string]json.RawMessage
		if json.Unmarshal(v, &pages) == nil {
			pagesChanged := false
			for _, page := range pages {
				if page != nil && convertSourceMap(page, profile) {
					pagesChanged = true
				}
			}
			if pagesChanged {
				m["pages"] = mustMarshal(pages)
				changed = true
			}
		}
	}
	return changed
}

// qualifyUIDField puts profile in front of the object's sensorUid when it has
// none yet.
func qualifyUIDField(m map[string]json.RawMessage, profile string) bool {
	if profile == "" {
		return false
	}
	v, ok := m["sensorUid"]
	if !ok {
		return false
	}
	var uid string
	if json.Unmarshal(v, &uid) != nil || uid == "" || strings.Contains(uid, "::") {
		return false
	}
	m["sensorUid"] = core.MustJSON(strconv.Quote(hwsensorsservice.ComposeSensorUID(profile, uid)))
	return true
}

func mustMarshal(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}

// convertStoredFavorites converts the favorites in raw global settings: a
// favorite's profile moves into its sensor UID and its id, which is built
// from the UID.
func convertStoredFavorites(raw json.RawMessage) (json.RawMessage, bool) {
	var m map[string]json.RawMessage
	if json.Unmarshal(raw, &m) != nil {
		return raw, false
	}
	v, ok := m["favoriteReadings"]
	if !ok {
		return raw, false
	}
	var favs []map[string]json.RawMessage
	if json.Unmarshal(v, &favs) != nil {
		return raw, false
	}
	changed := false
	for _, fav := range favs {
		pv, ok := fav[legacySourceProfileKey]
		if !ok {
			continue
		}
		var profile string
		_ = json.Unmarshal(pv, &profile)
		delete(fav, legacySourceProfileKey)
		changed = true
		if !qualifyUIDField(fav, profile) {
			continue
		}
		var uid, rid string
		_ = json.Unmarshal(fav["sensorUid"], &uid)
		_ = json.Unmarshal(fav["readingId"], &rid)
		if id, err := strconv.ParseInt(rid, 10, 32); err == nil {
			fav["id"] = core.MustJSON(strconv.Quote(core.FavoriteID(uid, int32(id))))
		}
	}
	if !changed {
		return raw, false
	}
	m["favoriteReadings"] = mustMarshal(favs)
	return mustMarshal(m), true
}
