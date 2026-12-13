package product

import (
	"encoding/json"

	lhmplugin "github.com/moeilijk/lhm-streamdeck/internal/lhm/plugin"
	core "github.com/moeilijk/streamdeck-core/plugin"
)

// lhmProduct is Libre Hardware Monitor as the core knows it: the Product of
// this plugin. hwinfo-streamdeck has its own.
type lhmProduct struct{}

// New returns the product, for the plugin to hand to the core.
func New() core.Product { return lhmProduct{} }

func (lhmProduct) Info() core.ProductInfo {
	readingTypes := make([]core.ReadingType, 0, len(lhmplugin.ReadingTypes))
	for _, t := range lhmplugin.ReadingTypes {
		readingTypes = append(readingTypes, core.ReadingType{Name: t.Name, Label: t.Label})
	}
	return core.ProductInfo{
		ID:           productID,
		Name:         productName,
		Short:        productShort,
		Bin:          productBin,
		GlobalKeys:   productGlobalKeys,
		TileKeys:     productTileKeys,
		SettingsKeys: productSettingsKeys,
		ReadingTypes: readingTypes,
	}
}

func (lhmProduct) NewSourceBackend(p *core.Plugin) core.SourceBackend { return newProfileBackend(p) }

func (lhmProduct) ConvertStoredSources(raw *json.RawMessage) (*json.RawMessage, bool) {
	return convertStoredSources(raw)
}

func (lhmProduct) ConvertStoredGlobalSettings(raw json.RawMessage) (json.RawMessage, bool) {
	return convertStoredFavorites(raw)
}

func (lhmProduct) GlobalSettingsLoaded(data core.ProductData) (core.ProductData, bool) {
	s := lhmGlobal(data)
	if !migrateSourceProfiles(&s) {
		return data, false
	}
	return lhmGlobalData(s), true
}

// SettingsChanged: a tile that names the default profile by id reads the
// primary source (default_profile.go).
func (lhmProduct) SettingsChanged(p *core.Plugin) { followDefaultProfile(p) }

func (lhmProduct) HandleSettingsMessage(p *core.Plugin, context string, payload map[string]*json.RawMessage) bool {
	return handleProductSettingsMessage(p, context, payload)
}

// SettingsStatus: with full it adds the source profiles; a periodic refresh
// leaves them out.
func (lhmProduct) SettingsStatus(p *core.Plugin, context string, payload map[string]interface{}, full bool) bool {
	profiles, defaultProfileID := sourceProfiles(p)
	selectedProfileID := selectedProfile(p, context)
	if selectedProfileID == "" {
		selectedProfileID = defaultProfileID
	}
	if full {
		payload["sourceProfiles"] = profiles
		payload["defaultSourceProfileId"] = defaultProfileID
		payload["selectedSourceProfileId"] = selectedProfileID
	}
	return profileConnected(p, selectedProfileID, defaultProfileID)
}

func (lhmProduct) ResetSupported() bool { return true }

func (lhmProduct) ResetMinMax(p *core.Plugin, sensorUID string, readingID int32) error {
	return resetSourceMinMax(p, sensorUID, readingID)
}
