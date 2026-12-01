//go:build !coreonly

package streamdeckplugin

import "log"

// The source profiles as they are stored: in the global settings, and the
// profile a Settings tile shows in the settings of that tile. This is the
// one file of the product that reads and writes the state of the plugin;
// the rest of the product goes through these functions.

// sourceProfiles returns a copy of the profiles and the id of the default.
func (p *Plugin) sourceProfiles() ([]lhmSourceProfile, string) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	profiles := make([]lhmSourceProfile, len(p.globalSettings.SourceProfiles))
	copy(profiles, p.globalSettings.SourceProfiles)
	return profiles, p.globalSettings.DefaultSourceProfileID
}

// defaultProfileID is the id of the default profile.
func (p *Plugin) defaultProfileID() string {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.globalSettings.DefaultSourceProfileID
}

// changeSourceProfiles lets change edit the stored profiles and returns the
// complete global settings as they are afterwards, for the caller to store.
func (p *Plugin) changeSourceProfiles(change func(s *productGlobalSettings)) globalSettings {
	p.mu.Lock()
	defer p.mu.Unlock()
	change(&p.globalSettings.productGlobalSettings)
	return p.globalSettings
}

// selectedProfile is the profile the Settings tile of a context shows, "" for
// the default.
func (p *Plugin) selectedProfile(context string) string {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if ts := p.settingsContexts[context]; ts != nil {
		return ts.SelectedSourceProfileID
	}
	return ""
}

// selectedProfiles lists the profiles the Settings tiles on the deck show.
func (p *Plugin) selectedProfiles() []string {
	p.mu.RLock()
	defer p.mu.RUnlock()
	var ids []string
	for _, ts := range p.settingsContexts {
		if ts != nil && ts.SelectedSourceProfileID != "" {
			ids = append(ids, ts.SelectedSourceProfileID)
		}
	}
	return ids
}

// selectProfile stores the profile the Settings tile of a context shows.
func (p *Plugin) selectProfile(context, profileID string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if ts := p.settingsContexts[context]; ts != nil {
		ts.SelectedSourceProfileID = profileID
		if err := p.sd.SetSettings(context, ts); err != nil {
			log.Printf("setSelectedSourceProfile SetSettings: %v\n", err)
		}
	}
}

// deselectProfile puts every Settings tile that shows profileID back on the
// default, when the profile is no longer among profiles.
func (p *Plugin) deselectProfile(profileID string, profiles []lhmSourceProfile) {
	for _, sp := range profiles {
		if sp.ID == profileID {
			return
		}
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	for context, ts := range p.settingsContexts {
		if ts == nil || ts.SelectedSourceProfileID != profileID {
			continue
		}
		ts.SelectedSourceProfileID = ""
		if err := p.sd.SetSettings(context, ts); err != nil {
			log.Printf("deleteSourceProfile SetSettings: %v\n", err)
		}
	}
}
