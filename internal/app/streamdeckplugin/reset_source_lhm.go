//go:build !coreonly

package streamdeckplugin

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

// resetSourceMinMax resets the MIN/MAX of one reading at the sensor source.
func (p *Plugin) resetSourceMinMax(sensorUID string, readingID int32) error {
	sourceID, sensorID := hwsensorsservice.SplitSensorUID(sensorUID)
	profile, ok := p.sourceProfile(sourceID)
	if !ok {
		return fmt.Errorf("source profile %q not found", sourceID)
	}
	return lhmplugin.ResetReadingMinMax(profileEndpoint(profile), sensorID, readingID)
}

// sourceProfile returns the profile that serves a source: the default
// profile for the primary source.
func (p *Plugin) sourceProfile(sourceID string) (lhmSourceProfile, bool) {
	profiles, defaultID := p.sourceProfiles()
	id := sourceID
	if id == hwsensorsservice.LocalSourceID {
		id = defaultID
	}
	for _, sp := range profiles {
		if sp.ID == id {
			return sp, true
		}
	}
	return lhmSourceProfile{}, false
}
