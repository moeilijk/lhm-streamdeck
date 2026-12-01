package streamdeckplugin

import (
	"log"

	hwsensorsservice "github.com/moeilijk/lhm-streamdeck/pkg/service"
)

// The default profile is the primary source and nothing else: it is listed
// once, as "Default", and has no source id of its own. A sensor UID that
// names the default profile by id (a tile stored on that profile before
// sources moved into the UID, or a tile on a profile that became the
// default later) is therefore the same as the plain UID, and is stored that
// way. Such a tile follows the default from then on.

// onDefaultProfile returns the plain UID when uid names profile by id.
func onDefaultProfile(uid, profile string) (string, bool) {
	if uid == "" || profile == "" {
		return uid, false
	}
	sourceID, sensorID := hwsensorsservice.SplitSensorUID(uid)
	if sourceID != profile {
		return uid, false
	}
	return sensorID, true
}

// followDefaultProfile gives every tile on the deck that names the default
// profile by id the plain UID, and stores the tiles it changed. It runs
// whenever tile settings or the default profile can have changed.
func (p *Plugin) followDefaultProfile() {
	p.mu.RLock()
	profile := p.globalSettings.DefaultSourceProfileID
	p.mu.RUnlock()
	if profile == "" {
		return
	}

	type stored struct {
		ctx      string
		settings any
	}
	var changed []stored

	if p.am != nil {
		for _, a := range p.am.AllActions() {
			if a.settings == nil {
				continue
			}
			uid, ok := onDefaultProfile(a.settings.SensorUID, profile)
			if !ok {
				continue
			}
			settings := *a.settings
			settings.SensorUID = uid
			p.am.SetAction(a.action, a.context, &settings)
			changed = append(changed, stored{a.context, &settings})
		}
	}

	p.mu.Lock()
	for ctx, cs := range p.compositeSettings {
		tileChanged := false
		for i := range cs.Slots {
			if uid, ok := onDefaultProfile(cs.Slots[i].SensorUID, profile); ok {
				cs.Slots[i].SensorUID = uid
				tileChanged = true
			}
		}
		if tileChanged {
			changed = append(changed, stored{ctx, cs})
		}
	}
	for ctx, ds := range p.derivedSettings {
		tileChanged := false
		for i := range ds.Slots {
			if uid, ok := onDefaultProfile(ds.Slots[i].SensorUID, profile); ok {
				ds.Slots[i].SensorUID = uid
				tileChanged = true
			}
		}
		if tileChanged {
			changed = append(changed, stored{ctx, ds})
		}
	}
	for ctx, dl := range p.dialSettings {
		tileChanged := false
		for i := range dl.Pages {
			if uid, ok := onDefaultProfile(dl.Pages[i].SensorUID, profile); ok {
				dl.Pages[i].SensorUID = uid
				tileChanged = true
			}
			// A derived page reads through its slots.
			if derived := dl.Pages[i].Derived; derived != nil {
				for j := range derived.Slots {
					if uid, ok := onDefaultProfile(derived.Slots[j].SensorUID, profile); ok {
						derived.Slots[j].SensorUID = uid
						tileChanged = true
					}
				}
			}
		}
		if tileChanged {
			changed = append(changed, stored{ctx, dl})
		}
	}
	favoritesChanged := p.favoritesFollowDefaultProfile(profile)
	persist := p.globalSettings
	p.mu.Unlock()

	if p.sd == nil {
		return
	}
	for _, c := range changed {
		if err := p.sd.SetSettings(c.ctx, c.settings); err != nil {
			log.Printf("followDefaultProfile SetSettings: %v\n", err)
		}
	}
	if favoritesChanged {
		if err := p.sd.SetGlobalSettings(persist); err != nil {
			log.Printf("followDefaultProfile SetGlobalSettings: %v\n", err)
		}
	}
}

// favoritesFollowDefaultProfile does the same for the favorites, whose id is
// built from the sensor UID. A favorite that already exists with the plain
// UID is kept once. Caller holds p.mu.
func (p *Plugin) favoritesFollowDefaultProfile(profile string) bool {
	changed := false
	favs := p.globalSettings.FavoriteReadings
	out := make([]favoriteReading, 0, len(favs))
	seen := map[string]bool{}
	for _, fav := range favs {
		if uid, ok := onDefaultProfile(fav.SensorUID, profile); ok {
			fav.SensorUID = uid
			fav.ID = favoriteID(uid, fav.ReadingID)
			changed = true
		}
		if seen[fav.ID] {
			changed = true
			continue
		}
		seen[fav.ID] = true
		out = append(out, fav)
	}
	if changed {
		sortFavorites(out)
		p.globalSettings.FavoriteReadings = out
	}
	return changed
}

// profileConnected reports whether a profile's source has data. The default
// profile is the primary source.
func (p *Plugin) profileConnected(profileID, defaultProfileID string) bool {
	sourceID := profileID
	if profileID == defaultProfileID {
		sourceID = hwsensorsservice.LocalSourceID
	}
	pt, err := p.pollTimeForUID(hwsensorsservice.ComposeSensorUID(sourceID, ""))
	return err == nil && pt != 0
}
