//go:build !coreonly

package streamdeckplugin

import "encoding/json"

// lhmProduct is Libre Hardware Monitor as the core knows it: the Product of
// this plugin. hwinfo-streamdeck has its own.
type lhmProduct struct{}

func builtProduct() Product { return lhmProduct{} }

func (lhmProduct) Info() ProductInfo {
	return ProductInfo{
		ID:           productID,
		Name:         productName,
		Short:        productShort,
		Bin:          productBin,
		GlobalKeys:   productGlobalKeys,
		TileKeys:     productTileKeys,
		SettingsKeys: productSettingsKeys,
	}
}

func (lhmProduct) NewSourceBackend(p *Plugin) sourceBackend { return newProfileBackend(p) }

func (lhmProduct) ConvertStoredSources(raw *json.RawMessage) (*json.RawMessage, bool) {
	return convertStoredSources(raw)
}

func (lhmProduct) ConvertStoredGlobalSettings(raw json.RawMessage) (json.RawMessage, bool) {
	return convertStoredFavorites(raw)
}

func (lhmProduct) GlobalSettingsLoaded(data productData) (productData, bool) {
	s := lhmGlobal(data)
	if !migrateSourceProfiles(&s) {
		return data, false
	}
	return lhmGlobalData(s), true
}

// SettingsChanged: a tile that names the default profile by id reads the
// primary source (default_profile_lhm.go).
func (lhmProduct) SettingsChanged(p *Plugin) { p.followDefaultProfile() }

func (lhmProduct) HandleSettingsMessage(p *Plugin, context string, payload map[string]*json.RawMessage) bool {
	return p.handleProductSettingsMessage(context, payload)
}

// SettingsStatus: with full it adds the source profiles; a periodic refresh
// leaves them out.
func (lhmProduct) SettingsStatus(p *Plugin, context string, payload map[string]interface{}, full bool) bool {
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

func (lhmProduct) ResetSupported() bool { return true }

func (lhmProduct) ResetMinMax(p *Plugin, sensorUID string, readingID int32) error {
	return p.resetSourceMinMax(sensorUID, readingID)
}
