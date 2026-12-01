//go:build !coreonly

package streamdeckplugin

import "testing"

// What Libre Hardware Monitor stores in the global settings, for the tests in
// globalsettings_test.go.
const productGlobalSettingsJSON = `
 "sourceProfiles": [
  {"id":"default","name":"This PC","host":"127.0.0.1","port":8085},
  {"id":"source_1","name":"PC 2","host":"192.168.1.20","port":8085}
 ],
 "defaultSourceProfileId": "default",`

func assertProductSettingsComplete(t *testing.T, gs globalSettings) {
	t.Helper()
	lhm := lhmGlobal(gs.Product)
	if len(lhm.SourceProfiles) != 2 || lhm.SourceProfiles[1].Host != "192.168.1.20" {
		t.Errorf("source profiles = %+v, want both profiles", lhm.SourceProfiles)
	}
	if lhm.DefaultSourceProfileID != "default" {
		t.Errorf("default profile = %q, want default", lhm.DefaultSourceProfileID)
	}
}
