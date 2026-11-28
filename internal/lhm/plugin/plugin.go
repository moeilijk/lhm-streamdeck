package plugin

import (
	"time"

	hwsensorsservice "github.com/moeilijk/lhm-streamdeck/pkg/service"
)

// Plugin adapts the Libre Hardware Monitor service to the gRPC interface.
type Plugin struct {
	Service *Service
}

// PollTime returns the last poll time from LHM.
func (p *Plugin) PollTime() (uint64, error) {
	return p.Service.PollTime()
}

// Sources lists the one source this bridge serves: its LHM endpoint, as the
// primary source. The plugin builds the list of all source profiles itself.
func (p *Plugin) Sources() ([]hwsensorsservice.Source, error) {
	pollTime, err := p.Service.PollTime()
	return []hwsensorsservice.Source{bridgeSource{pollTime: pollTime, available: err == nil}}, nil
}

type bridgeSource struct {
	pollTime  uint64
	available bool
}

func (s bridgeSource) ID() string                { return hwsensorsservice.LocalSourceID }
func (s bridgeSource) Name() string              { return "Libre Hardware Monitor" }
func (s bridgeSource) PollTime() uint64          { return s.pollTime }
func (s bridgeSource) Available() bool           { return s.available }
func (s bridgeSource) PollPeriod() time.Duration { return 0 }

// Sensors returns the list of sensors known to LHM.
func (p *Plugin) Sensors() ([]hwsensorsservice.Sensor, error) {
	ss, err := p.Service.SensorsSnapshot()
	if err != nil {
		return nil, err
	}
	out := make([]hwsensorsservice.Sensor, 0, len(ss))
	for _, s := range ss {
		out = append(out, &sensor{id: s.id, name: s.name})
	}
	return out, nil
}

// ReadingsForSensorID returns readings from a specific sensor.
func (p *Plugin) ReadingsForSensorID(id string) ([]hwsensorsservice.Reading, error) {
	rs, err := p.Service.ReadingsBySensorID(id)
	if err != nil {
		return nil, err
	}
	out := make([]hwsensorsservice.Reading, 0, len(rs))
	for _, r := range rs {
		out = append(out, r)
	}
	return out, nil
}
