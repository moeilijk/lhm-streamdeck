//go:build !coreonly

package streamdeckplugin

import (
	"encoding/json"
	"reflect"
	"testing"
)

// The core keeps the fields Libre Hardware Monitor stores as keys it does not
// read. What the plugin writes must stay what it wrote before that split: the
// expected strings below are the output of main at 6fa912f for the same
// input. The keys and their values are the same; the keys of the product now
// come after those of the core, which a JSON object allows.
func TestStoredSettingsKeepTheirJSON(t *testing.T) {
	const global = `{"pollInterval":2000,"sourceProfiles":[{"id":"default","name":"This PC","host":"127.0.0.1","port":8085},{"id":"source_1","name":"PC 2","host":"192.168.1.20","port":8085}],"defaultSourceProfileId":"default","favoriteReadings":[{"id":"f1","sensorUid":"source_1::/gpu-nvidia/0","sensorName":"GPU","readingId":"3","readingLabel":"GPU Core","readingUnit":"°C"}],"globalThresholds":[{"id":"g1","name":"Hot","text":"","textColor":"","enabled":true,"operator":"\u003e","value":80,"backgroundColor":"","foregroundColor":"","highlightColor":"","valueTextColor":""}],"derivedPresets":[{"name":"old"}],"lhmHost":"10.0.0.9","lhmPort":8086}`
	var gs globalSettings
	if err := json.Unmarshal([]byte(global), &gs); err != nil {
		t.Fatal(err)
	}
	if got, _ := json.Marshal(gs); !sameJSONObject(t, got, []byte(global)) {
		t.Errorf("global settings are written as\n%s\nwant\n%s", got, global)
	}
	if lhm := lhmGlobal(gs.Product); len(lhm.SourceProfiles) != 2 || lhm.DefaultSourceProfileID != "default" || lhm.LhmHost != "10.0.0.9" || lhm.LhmPort != 8086 {
		t.Errorf("the product fields were read as %+v", lhm)
	}

	const tile = `{"tileBackground":"#000000","tileTextColor":"#ffffff","showLabel":true,"title":"T","titleColor":"#b7b7b7","showTitleInGraph":true,"selectedSourceProfileId":"source_1"}`
	var ts settingsTileSettings
	if err := json.Unmarshal([]byte(tile), &ts); err != nil {
		t.Fatal(err)
	}
	if got, _ := json.Marshal(ts); string(got) != tile {
		t.Errorf("a settings tile is written as\n%s\nwant\n%s", got, tile)
	}

	// A settings tile without a selected profile stores no field for it.
	const untouched = `{"tileBackground":"","tileTextColor":"","showLabel":false,"title":"","titleColor":"","showTitleInGraph":null}`
	if got, _ := json.Marshal(settingsTileSettings{}); string(got) != untouched {
		t.Errorf("an empty settings tile is written as %s, want %s", got, untouched)
	}
	// Global settings without anything of the product store nothing of it.
	if got, _ := json.Marshal(globalSettings{PollInterval: 1000}); string(got) != `{"pollInterval":1000}` {
		t.Errorf("bare global settings are written as %s", got)
	}
}

// sameJSONObject reports whether two JSON objects hold the same keys with the
// same values, whatever the order of the keys.
func sameJSONObject(t *testing.T, a, b []byte) bool {
	t.Helper()
	var x, y map[string]interface{}
	if err := json.Unmarshal(a, &x); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &y); err != nil {
		t.Fatal(err)
	}
	return reflect.DeepEqual(x, y)
}
