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
	if len(gs.SourceProfiles) != 2 || gs.SourceProfiles[1].Host != "192.168.1.20" {
		t.Errorf("source profiles = %+v, want both profiles", gs.SourceProfiles)
	}
	if gs.DefaultSourceProfileID != "default" {
		t.Errorf("default profile = %q, want default", gs.DefaultSourceProfileID)
	}
}
