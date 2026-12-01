//go:build !coreonly

package streamdeckplugin

// The settings Libre Hardware Monitor adds to those of the core. Both structs
// are embedded, so their fields are stored on the same level of the JSON
// object as the core's.

// lhmSourceProfile represents a named Libre Hardware Monitor endpoint.
type lhmSourceProfile struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Host string `json:"host"`
	Port int    `json:"port"`
}

// productGlobalSettings is the product's part of the global settings.
type productGlobalSettings struct {
	SourceProfiles         []lhmSourceProfile `json:"sourceProfiles,omitempty"`         // named LHM source profiles
	DefaultSourceProfileID string             `json:"defaultSourceProfileId,omitempty"` // ID of the default source profile
}

// productLegacyGlobalSettings are the fields from before the source profiles:
// kept for migration only, omitempty so they are dropped after migration.
type productLegacyGlobalSettings struct {
	LhmHost string `json:"lhmHost,omitempty"`
	LhmPort int    `json:"lhmPort,omitempty"`
}

// productSettingsTileSettings is the product's part of a settings tile.
type productSettingsTileSettings struct {
	SelectedSourceProfileID string `json:"selectedSourceProfileId,omitempty"` // which source profile this tile monitors
}
