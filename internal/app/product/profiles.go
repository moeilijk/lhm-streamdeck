package product

import (
	"encoding/json"
	"log"

	core "github.com/moeilijk/lhm-streamdeck/internal/app/streamdeckplugin"
)

// The source profiles as they are stored: in the global settings, and the
// profile a Settings tile shows in the settings of that tile. The core keeps
// both as keys it does not read (core.ProductData); this file is where the product
// reads and writes them.

// decodeProductData reads what the core kept into a struct of the product.
func decodeProductData(data core.ProductData, into interface{}) {
	if len(data) == 0 {
		return
	}
	raw, err := json.Marshal(data)
	if err == nil {
		err = json.Unmarshal(raw, into)
	}
	if err != nil {
		log.Printf("product settings: %v\n", err)
	}
}

// encodeProductData puts a struct of the product back into what the core
// keeps: the keys the struct writes are set, the other keys are removed.
func encodeProductData(data core.ProductData, keys []string, from interface{}) {
	raw, err := json.Marshal(from)
	var fields map[string]json.RawMessage
	if err == nil {
		err = json.Unmarshal(raw, &fields)
	}
	if err != nil {
		log.Printf("product settings: %v\n", err)
		return
	}
	for _, k := range keys {
		if v, ok := fields[k]; ok {
			data[k] = v
		} else {
			delete(data, k)
		}
	}
}

// lhmGlobal reads the product's part of global settings.
func lhmGlobal(data core.ProductData) lhmGlobalSettings {
	var s lhmGlobalSettings
	decodeProductData(data, &s)
	return s
}

// lhmGlobalData is the product's part of global settings as the core keeps it.
func lhmGlobalData(s lhmGlobalSettings) core.ProductData {
	data := core.ProductData{}
	encodeProductData(data, productGlobalKeys, s)
	return data
}

// lhmTile reads the product's part of the settings of a Settings tile.
func lhmTile(data core.ProductData) lhmTileSettings {
	var s lhmTileSettings
	decodeProductData(data, &s)
	return s
}

// sourceProfiles returns the profiles and the id of the default.
func sourceProfiles(p *core.Plugin) ([]lhmSourceProfile, string) {
	s := lhmGlobal(p.ProductGlobal())
	return s.SourceProfiles, s.DefaultSourceProfileID
}

// defaultProfileID is the id of the default profile.
func defaultProfileID(p *core.Plugin) string {
	return lhmGlobal(p.ProductGlobal()).DefaultSourceProfileID
}

// changeSourceProfiles lets change edit the stored profiles and returns the
// complete global settings as they are afterwards, for the caller to store.
func changeSourceProfiles(p *core.Plugin, change func(s *lhmGlobalSettings)) core.GlobalSettings {
	return p.ChangeProductGlobal(func(data core.ProductData) {
		s := lhmGlobal(data)
		change(&s)
		encodeProductData(data, productGlobalKeys, s)
	})
}

// selectedProfile is the profile the Settings tile of a context shows, "" for
// the default.
func selectedProfile(p *core.Plugin, context string) string {
	return lhmTile(p.SettingsTilesProduct()[context]).SelectedSourceProfileID
}

// selectedProfiles lists the profiles the Settings tiles on the deck show.
func selectedProfiles(p *core.Plugin) []string {
	var ids []string
	for _, data := range p.SettingsTilesProduct() {
		if id := lhmTile(data).SelectedSourceProfileID; id != "" {
			ids = append(ids, id)
		}
	}
	return ids
}

// selectProfile stores the profile the Settings tile of a context shows.
func selectProfile(p *core.Plugin, context, profileID string) {
	p.ChangeSettingsTileProduct(context, func(data core.ProductData) {
		encodeProductData(data, productTileKeys, lhmTileSettings{SelectedSourceProfileID: profileID})
	}, "setSelectedSourceProfile")
}

// deselectProfile puts every Settings tile that shows profileID back on the
// default, when the profile is no longer among profiles.
func deselectProfile(p *core.Plugin, profileID string, profiles []lhmSourceProfile) {
	for _, sp := range profiles {
		if sp.ID == profileID {
			return
		}
	}
	for context, data := range p.SettingsTilesProduct() {
		if lhmTile(data).SelectedSourceProfileID == profileID {
			selectProfile(p, context, "")
		}
	}
}
