package product

import (
	core "github.com/moeilijk/lhm-streamdeck/internal/app/streamdeckplugin"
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
// profile by id the plain UID, and the favorites likewise. It runs whenever
// tile settings or the default profile can have changed.
func followDefaultProfile(p *core.Plugin) {
	profile := defaultProfileID(p)
	if profile == "" {
		return
	}
	p.RewriteSensorUIDs(func(uid string) (string, bool) {
		return onDefaultProfile(uid, profile)
	})
}

// profileConnected reports whether a profile's source has data. The default
// profile is the primary source.
func profileConnected(p *core.Plugin, profileID, defaultProfileID string) bool {
	sourceID := profileID
	if profileID == defaultProfileID {
		sourceID = hwsensorsservice.LocalSourceID
	}
	return p.SourceHasData(sourceID)
}
