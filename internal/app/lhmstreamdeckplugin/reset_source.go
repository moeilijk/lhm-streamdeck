package lhmstreamdeckplugin

import (
	"fmt"

	lhmplugin "github.com/moeilijk/lhm-streamdeck/internal/lhm/plugin"
	hwsensorsservice "github.com/moeilijk/lhm-streamdeck/pkg/service"
)

// The product-specific side of "Reset on press" (see reset.go).
//
// Libre Hardware Monitor resets a sensor's MIN/MAX on a POST to its /Sensor
// endpoint, and lhm-companion answers the same request. The plugin sends it
// to the endpoint of the source profile in the tile's sensor UID.

// sourceResetSupported reports whether the sensor source can reset MIN/MAX.
func (p *Plugin) sourceResetSupported() bool {
	return true
}

// resetSourceMinMax resets the MIN/MAX of the reading behind settings at the
// sensor source.
func (p *Plugin) resetSourceMinMax(settings actionSettings) error {
	sourceID, sensorID := hwsensorsservice.SplitSensorUID(settings.SensorUID)
	profile, ok := p.sourceProfile(sourceID)
	if !ok {
		return fmt.Errorf("source profile %q not found", sourceID)
	}
	return lhmplugin.ResetReadingMinMax(profileEndpoint(profile), sensorID, settings.ReadingID)
}

// sourceProfile returns the profile that serves a source: the default
// profile for the primary source.
func (p *Plugin) sourceProfile(sourceID string) (lhmSourceProfile, bool) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	id := sourceID
	if id == hwsensorsservice.LocalSourceID {
		id = p.globalSettings.DefaultSourceProfileID
	}
	for _, sp := range p.globalSettings.SourceProfiles {
		if sp.ID == id {
			return sp, true
		}
	}
	return lhmSourceProfile{}, false
}

// sameResetTarget reports whether two settings point at the same reading of
// the same source. The source is part of the sensor UID.
func sameResetTarget(a, b *actionSettings) bool {
	return a.SensorUID == b.SensorUID && a.ReadingID == b.ReadingID
}
