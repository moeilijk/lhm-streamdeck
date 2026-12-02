package product

import (
	"encoding/json"
	"testing"

	core "github.com/moeilijk/lhm-streamdeck/internal/app/streamdeckplugin"
)

// convertJSON runs the conversion on a stored settings object and returns
// the result in a canonical form.
func convertJSON(t *testing.T, stored string) (string, bool) {
	t.Helper()
	raw := json.RawMessage(stored)
	out, changed := convertStoredSources(&raw)
	var v any
	if err := json.Unmarshal(*out, &v); err != nil {
		t.Fatalf("converted json: %v", err)
	}
	b, _ := json.Marshal(v)
	return string(b), changed
}

func canonical(t *testing.T, s string) string {
	t.Helper()
	var v any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		t.Fatalf("want json: %v", err)
	}
	b, _ := json.Marshal(v)
	return string(b)
}

// Every row of the conversion table, json before and after, and a second
// conversion changes nothing.
func TestConvertStoredSources(t *testing.T) {
	cases := []struct {
		name, stored, want string
		changed            bool
	}{
		{"reading tile without profile",
			`{"sensorUid":"/x","readingId":"1"}`,
			`{"sensorUid":"/x","readingId":"1"}`, false},
		{"reading tile with an empty profile",
			`{"sourceProfileId":"","sensorUid":"/x","readingId":"1"}`,
			`{"sensorUid":"/x","readingId":"1"}`, true},
		{"reading tile with profile p",
			`{"sourceProfileId":"p","sensorUid":"/x","readingId":"1"}`,
			`{"sensorUid":"p::/x","readingId":"1"}`, true},
		{"reading tile with the default profile by id",
			`{"sourceProfileId":"default","sensorUid":"/x","readingId":"1"}`,
			`{"sensorUid":"default::/x","readingId":"1"}`, true},
		{"reading tile with profile but no sensor yet",
			`{"sourceProfileId":"p","sensorUid":""}`,
			`{"sensorUid":""}`, true},
		{"composite with profile p",
			`{"sourceProfileId":"p","slotCount":2,"slots":[{"sensorUid":"/x","readingId":"1"},{"sensorUid":"/y","readingId":"2"},{"sensorUid":""}]}`,
			`{"slotCount":2,"slots":[{"sensorUid":"p::/x","readingId":"1"},{"sensorUid":"p::/y","readingId":"2"},{"sensorUid":""}]}`, true},
		{"derived without profile",
			`{"slotCount":2,"slots":[{"sensorUid":"/x"},{"sensorUid":"/y"}]}`,
			`{"slotCount":2,"slots":[{"sensorUid":"/x"},{"sensorUid":"/y"}]}`, false},
		{"dial with profile p, one page without and one with its own",
			`{"sourceProfileId":"p","pages":[{"sensorUid":"/x"},{"sourceProfileId":"q","sensorUid":"/y"}]}`,
			`{"pages":[{"sensorUid":"p::/x"},{"sensorUid":"q::/y"}]}`, true},
		{"dial without profile, page with its own",
			`{"pages":[{"sensorUid":"/x"},{"sourceProfileId":"q","sensorUid":"/y"}]}`,
			`{"pages":[{"sensorUid":"/x"},{"sensorUid":"q::/y"}]}`, true},
		{"already converted",
			`{"sensorUid":"p::/x","readingId":"1"}`,
			`{"sensorUid":"p::/x","readingId":"1"}`, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, changed := convertJSON(t, c.stored)
			if got != canonical(t, c.want) || changed != c.changed {
				t.Fatalf("got %s (changed %v), want %s (changed %v)", got, changed, canonical(t, c.want), c.changed)
			}
			again, changedAgain := convertJSON(t, got)
			if again != got || changedAgain {
				t.Fatalf("second conversion changed %s into %s", got, again)
			}
		})
	}
}

// Favorites: the profile moves into the UID and the id, a favorite without
// profile stays as it is, and a second conversion changes nothing.
func TestConvertStoredFavorites(t *testing.T) {
	stored := `{"pollInterval":1000,"favoriteReadings":[
		{"id":"/x|1","sourceProfileId":"p","sensorUid":"/x","readingId":"1"},
		{"id":"/y|2","sensorUid":"/y","readingId":"2"}]}`
	out, changed := convertStoredFavorites(json.RawMessage(stored))
	if !changed {
		t.Fatalf("favorites with a profile were not converted")
	}
	want := `{"pollInterval":1000,"favoriteReadings":[
		{"id":"p::/x|1","sensorUid":"p::/x","readingId":"1"},
		{"id":"/y|2","sensorUid":"/y","readingId":"2"}]}`
	var got any
	_ = json.Unmarshal(out, &got)
	b, _ := json.Marshal(got)
	if string(b) != canonical(t, want) {
		t.Fatalf("got %s, want %s", b, canonical(t, want))
	}
	if _, again := convertStoredFavorites(out); again {
		t.Fatalf("second conversion changed the favorites")
	}
}

// A converted reading tile reports itself as migrated, so OnWillAppear
// writes it back and the inspector sees the new format.
func TestDecodeActionSettingsReportsTheConversion(t *testing.T) {
	d, _, _ := newBackendPlugin(t)
	converted, err := d.ShowTile(core.ReadingTile, "tile", `{"sourceProfileId":"p","sensorUid":"/x","readingId":"1"}`)
	if got := d.SensorUIDs("tile"); err != nil || !converted || len(got) != 1 || got[0] != "p::/x" {
		t.Fatalf("decode: %v converted %v err %v", got, converted, err)
	}
}
