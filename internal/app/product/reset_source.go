package product

import (
	"fmt"

	core "github.com/moeilijk/lhm-streamdeck/internal/app/streamdeckplugin"
	lhmplugin "github.com/moeilijk/lhm-streamdeck/internal/lhm/plugin"
	hwsensorsservice "github.com/moeilijk/lhm-streamdeck/pkg/service"
)

// The product-specific side of "Reset on press" (see reset.go).
//
// Libre Hardware Monitor resets a sensor's MIN/MAX on a POST to its /Sensor
// endpoint, and lhm-companion answers the same request. The plugin sends it
// to the endpoint of the source profile in the tile's sensor UID.

// resetSourceMinMax resets the MIN/MAX of one reading at the sensor source.
func resetSourceMinMax(p *core.Plugin, sensorUID string, readingID int32) error {
	sourceID, sensorID := hwsensorsservice.SplitSensorUID(sensorUID)
	profile, ok := sourceProfile(p, sourceID)
	if !ok {
		return fmt.Errorf("source profile %q not found", sourceID)
	}
	return lhmplugin.ResetReadingMinMax(profileEndpoint(profile), sensorID, readingID)
}

// sourceProfile returns the profile that serves a source: the default
// profile for the primary source.
func sourceProfile(p *core.Plugin, sourceID string) (lhmSourceProfile, bool) {
	profiles, defaultID := sourceProfiles(p)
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
