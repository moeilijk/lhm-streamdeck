//go:build !coreonly

package streamdeckplugin

import "encoding/json"

// What the core asks the product. hwinfo-streamdeck defines the same names
// in its own product files, and the core calls nothing else of a product.

// newSourceBackend makes the backend that serves the sensor sources.
func newSourceBackend(p *Plugin) sourceBackend {
	return newProfileBackend(p)
}

// convertStoredGlobalSettings converts global settings stored in an older
// format. It returns the input unchanged, and false, when there is nothing to
// convert.
func convertStoredGlobalSettings(raw json.RawMessage) (json.RawMessage, bool) {
	return convertStoredFavorites(raw)
}

// productGlobalSettingsLoaded runs right after the core took over the global
// settings Stream Deck handed it, and gets the product's part of them to
// edit. It reports whether it changed anything, so the core stores them.
func productGlobalSettingsLoaded(s *productGlobalSettings, legacy *productLegacyGlobalSettings) bool {
	return migrateSourceProfiles(s, legacy)
}

// productSettingsChanged runs whenever tile settings or global settings can
// have changed. A tile that names the default profile by id reads the primary
// source (default_profile_lhm.go).
func (p *Plugin) productSettingsChanged() {
	p.followDefaultProfile()
}

// productSettingsStatus adds the product's fields to the status the Settings
// inspector of a settings tile gets, and reports whether the source that tile
// monitors has data. With full it adds the source profiles; a periodic
// refresh leaves them out.
func (p *Plugin) productSettingsStatus(context string, payload map[string]interface{}, full bool) bool {
	profiles, defaultProfileID := p.sourceProfiles()
	selectedProfileID := p.selectedProfile(context)
	if selectedProfileID == "" {
		selectedProfileID = defaultProfileID
	}
	if full {
		payload["sourceProfiles"] = profiles
		payload["defaultSourceProfileId"] = defaultProfileID
		payload["selectedSourceProfileId"] = selectedProfileID
	}
	return p.profileConnected(selectedProfileID, defaultProfileID)
}
