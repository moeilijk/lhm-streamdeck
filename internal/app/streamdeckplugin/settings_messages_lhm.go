//go:build !coreonly

package streamdeckplugin

import (
	"encoding/json"
	"fmt"
	"time"
)

// The product's part of the Settings inspector: the source profiles.

// productSettingsKeys are the messages of the Settings inspector that
// handleProductSettingsMessage handles.
var productSettingsKeys = []string{
	"setLhmEndpoint", "addSourceProfile", "deleteSourceProfile", "setSourceProfile",
	"setDefaultSourceProfile", "setSelectedSourceProfile",
}

// handleProductSettingsMessage handles one message of the Settings inspector
// and reports whether it was one of the product's.
func (p *Plugin) handleProductSettingsMessage(targetContext string, payload map[string]*json.RawMessage) bool {
	// Check for setSelectedSourceProfile (which profile this settings tile monitors)
	if raw, ok := payload["setSelectedSourceProfile"]; ok {
		var profileID string
		if err := json.Unmarshal(*raw, &profileID); err == nil {
			p.selectProfile(targetContext, profileID)
			p.sendSettingsStatus(settingsAction, targetContext, true)
		}
		return true
	}

	// Check for addSourceProfile
	if _, ok := payload["addSourceProfile"]; ok {
		id := fmt.Sprintf("source_%d", time.Now().UnixNano())
		gs := p.changeSourceProfiles(func(s *lhmGlobalSettings) {
			names := make([]string, len(s.SourceProfiles))
			for i, sp := range s.SourceProfiles {
				names[i] = sp.Name
			}
			newProfile := lhmSourceProfile{ID: id, Name: uniqueName("New Source", names), Host: "127.0.0.1", Port: 8085}
			s.SourceProfiles = append(s.SourceProfiles, newProfile)
		})
		p.storeGlobalSettings(gs, "addSourceProfile")
		// The Settings tile that added the profile shows it, so the inspector
		// opens on the new profile, ready to be named and pointed somewhere.
		p.selectProfile(targetContext, id)
		p.sendSettingsStatus(settingsAction, targetContext, true)
		return true
	}

	// Check for deleteSourceProfile
	if raw, ok := payload["deleteSourceProfile"]; ok {
		var profileID string
		if err := json.Unmarshal(*raw, &profileID); err == nil {
			gs := p.changeSourceProfiles(func(s *lhmGlobalSettings) {
				profiles := s.SourceProfiles
				for i, sp := range profiles {
					if sp.ID == profileID && sp.ID != s.DefaultSourceProfileID {
						s.SourceProfiles = append(profiles[:i], profiles[i+1:]...)
						break
					}
				}
			})
			// Stop the bridge of the deleted profile. Tiles that still name
			// it read 127.0.0.1:8085 from now on, as before.
			if b, ok := p.backend.(*profileBackend); ok {
				b.forget(profileID)
			}
			p.sourcesChanged(false, "deleteSourceProfile")
			p.storeGlobalSettings(gs, "deleteSourceProfile")
			// A Settings tile that showed the deleted profile shows the
			// default again, and its inspector follows.
			p.deselectProfile(profileID, lhmGlobal(gs.Product).SourceProfiles)
			p.sendSettingsStatus(settingsAction, targetContext, true)
		}
		return true
	}

	// Check for setSourceProfile (update name/host/port of a profile)
	if raw, ok := payload["setSourceProfile"]; ok {
		var sp lhmSourceProfile
		if err := json.Unmarshal(*raw, &sp); err == nil {
			changed := false
			gs := p.changeSourceProfiles(func(s *lhmGlobalSettings) {
				for i := range s.SourceProfiles {
					if s.SourceProfiles[i].ID == sp.ID {
						old := s.SourceProfiles[i]
						s.SourceProfiles[i].Name = sp.Name
						s.SourceProfiles[i].Host = sp.Host
						s.SourceProfiles[i].Port = sp.Port
						changed = old.Host != sp.Host || old.Port != sp.Port
						break
					}
				}
			})
			p.storeGlobalSettings(gs, "setSourceProfile")
			if changed {
				p.sourcesChanged(true, "setSourceProfile")
			}
			p.sendSettingsStatus(settingsAction, targetContext, true)
		}
		return true
	}

	// Check for setDefaultSourceProfile
	if raw, ok := payload["setDefaultSourceProfile"]; ok {
		var profileID string
		if err := json.Unmarshal(*raw, &profileID); err == nil {
			gs := p.changeSourceProfiles(func(s *lhmGlobalSettings) {
				for _, sp := range s.SourceProfiles {
					if sp.ID == profileID {
						s.DefaultSourceProfileID = profileID
						break
					}
				}
			})
			p.storeGlobalSettings(gs, "setDefaultSourceProfile")
			p.sourcesChanged(false, "setDefaultSourceProfile")
			p.sendSettingsStatus(settingsAction, targetContext, true)
		}
		return true
	}

	// Check for setLhmEndpoint
	if raw, ok := payload["setLhmEndpoint"]; ok {
		var ep struct {
			Host string `json:"host"`
			Port int    `json:"port"`
		}
		if err := json.Unmarshal(*raw, &ep); err == nil {
			p.setLhmEndpoint(ep.Host, ep.Port)
		}
		return true
	}

	return false
}
