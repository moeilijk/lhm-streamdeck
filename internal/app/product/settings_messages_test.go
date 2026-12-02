package product

import (
	"encoding/json"
	"strings"
	"testing"

	core "github.com/moeilijk/lhm-streamdeck/internal/app/streamdeckplugin"
)

// settingsMessage sends one message of the Settings inspector of the tile
// "settings" to the plugin and returns the status the inspector gets back.
func settingsMessage(t *testing.T, p *core.Plugin, key, value string) map[string]interface{} {
	t.Helper()
	raw := json.RawMessage(value)
	if !(lhmProduct{}).HandleSettingsMessage(p, "settings", map[string]*json.RawMessage{key: &raw}) {
		t.Fatalf("%s is not handled as a message of the product", key)
	}
	status := map[string]interface{}{}
	lhmProduct{}.SettingsStatus(p, "settings", status, true)
	return status
}

func newSettingsPlugin(t *testing.T) *core.Plugin {
	t.Helper()
	d, _, _ := newBackendPlugin(t)
	d.ShowSettingsTile("settings")
	d.ShowSettingsTile("other")
	return d.Plugin()
}

// Add puts the Settings tile on the profile it just made, so the inspector
// opens on the new profile.
func TestAddedProfileIsTheOneTheSettingsTileShows(t *testing.T) {
	p := newSettingsPlugin(t)
	status := settingsMessage(t, p, "addSourceProfile", "true")

	profiles := status["sourceProfiles"].([]lhmSourceProfile)
	if len(profiles) != 3 {
		t.Fatalf("%d profiles after Add, want 3", len(profiles))
	}
	added := profiles[2]
	if added.Name != "New Source" {
		t.Fatalf("the added profile is %+v", added)
	}
	if got := status["selectedSourceProfileId"]; got != added.ID {
		t.Fatalf("the inspector is told to show %q, want the added profile %q", got, added.ID)
	}
	if got := selectedProfile(p, "settings"); got != added.ID {
		t.Fatalf("the Settings tile stores %q, want %q", got, added.ID)
	}
	if got := selectedProfile(p, "other"); got != "" {
		t.Fatalf("another Settings tile moved to %q", got)
	}
	if got := status["defaultSourceProfileId"]; got != "default" {
		t.Fatalf("Add changed the default to %q", got)
	}
}

// Every added profile gets a name of its own.
func TestAddedProfilesGetAUniqueName(t *testing.T) {
	p := newSettingsPlugin(t)
	var status map[string]interface{}
	for range 3 {
		status = settingsMessage(t, p, "addSourceProfile", "true")
	}
	var names []string
	for _, sp := range status["sourceProfiles"].([]lhmSourceProfile) {
		names = append(names, sp.Name)
	}
	if got := strings.Join(names, ","); got != "This PC,PC 2,New Source,New Source 2,New Source 3" {
		t.Fatalf("the profiles are named %s", got)
	}
}

// Delete puts every Settings tile that showed the deleted profile back on
// the default, and the inspector follows.
func TestDeletedProfileSendsItsSettingsTilesBackToTheDefault(t *testing.T) {
	p := newSettingsPlugin(t)
	settingsMessage(t, p, "setSelectedSourceProfile", `"pc2"`)
	selectProfile(p, "other", "pc2")

	status := settingsMessage(t, p, "deleteSourceProfile", `"pc2"`)
	if profiles := status["sourceProfiles"].([]lhmSourceProfile); len(profiles) != 1 || profiles[0].ID != "default" {
		t.Fatalf("profiles after Delete: %+v", profiles)
	}
	if got := status["selectedSourceProfileId"]; got != "default" {
		t.Fatalf("the inspector is told to show %q, want the default", got)
	}
	for _, context := range []string{"settings", "other"} {
		if got := selectedProfile(p, context); got != "" {
			t.Fatalf("Settings tile %q still stores %q", context, got)
		}
	}
}

// The default profile is not deleted, and a tile that shows it stays put.
func TestDeleteLeavesTheDefaultProfileAndItsTiles(t *testing.T) {
	p := newSettingsPlugin(t)
	settingsMessage(t, p, "setSelectedSourceProfile", `"default"`)
	status := settingsMessage(t, p, "deleteSourceProfile", `"default"`)
	if profiles := status["sourceProfiles"].([]lhmSourceProfile); len(profiles) != 2 {
		t.Fatalf("the default profile was deleted: %+v", profiles)
	}
	if got := selectedProfile(p, "settings"); got != "default" {
		t.Fatalf("the Settings tile was moved to %q", got)
	}
}
