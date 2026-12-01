//go:build !coreonly

package streamdeckplugin

// The settings Libre Hardware Monitor adds to those of the core. The core
// stores the keys named here on the same level of the JSON object as its
// own, and hands them to the product as it got them (profiles_lhm.go).

// productGlobalKeys are the keys of the product in the global settings, in
// the order they are written.
var productGlobalKeys = []string{"sourceProfiles", "defaultSourceProfileId", "lhmHost", "lhmPort"}

// productTileKeys are the keys of the product in the settings of a Settings
// tile.
var productTileKeys = []string{"selectedSourceProfileId"}

// lhmSourceProfile represents a named Libre Hardware Monitor endpoint.
type lhmSourceProfile struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Host string `json:"host"`
	Port int    `json:"port"`
}

// lhmGlobalSettings is the product's part of the global settings. LhmHost
// and LhmPort are from before the source profiles: kept for migration only,
// and dropped after it.
type lhmGlobalSettings struct {
	SourceProfiles         []lhmSourceProfile `json:"sourceProfiles,omitempty"`         // named LHM source profiles
	DefaultSourceProfileID string             `json:"defaultSourceProfileId,omitempty"` // ID of the default source profile
	LhmHost                string             `json:"lhmHost,omitempty"`
	LhmPort                int                `json:"lhmPort,omitempty"`
}

// lhmTileSettings is the product's part of a settings tile.
type lhmTileSettings struct {
	SelectedSourceProfileID string `json:"selectedSourceProfileId,omitempty"` // which source profile this tile monitors
}
