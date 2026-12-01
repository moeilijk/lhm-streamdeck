//go:build !coreonly

package streamdeckplugin

import (
	"encoding/json"
	"testing"
)

// The fields Libre Hardware Monitor stores live in structs of their own that
// the core's settings embed. What the plugin writes must stay what it wrote
// before that split, byte for byte: the expected strings below are the output
// of main at 6fa912f for the same input.
func TestStoredSettingsKeepTheirJSON(t *testing.T) {
	const global = `{"pollInterval":2000,"sourceProfiles":[{"id":"default","name":"This PC","host":"127.0.0.1","port":8085},{"id":"source_1","name":"PC 2","host":"192.168.1.20","port":8085}],"defaultSourceProfileId":"default","favoriteReadings":[{"id":"f1","sensorUid":"source_1::/gpu-nvidia/0","sensorName":"GPU","readingId":"3","readingLabel":"GPU Core","readingUnit":"°C"}],"globalThresholds":[{"id":"g1","name":"Hot","text":"","textColor":"","enabled":true,"operator":"\u003e","value":80,"backgroundColor":"","foregroundColor":"","highlightColor":"","valueTextColor":""}],"derivedPresets":[{"name":"old"}],"lhmHost":"10.0.0.9","lhmPort":8086}`
	var gs globalSettings
	if err := json.Unmarshal([]byte(global), &gs); err != nil {
		t.Fatal(err)
	}
	if got, _ := json.Marshal(gs); string(got) != global {
		t.Errorf("global settings are written as\n%s\nwant\n%s", got, global)
	}
	if len(gs.SourceProfiles) != 2 || gs.DefaultSourceProfileID != "default" || gs.LhmHost != "10.0.0.9" || gs.LhmPort != 8086 {
		t.Errorf("the product fields were read as %+v", gs)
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
