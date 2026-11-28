package lhmstreamdeckplugin

import (
	"fmt"
	"time"

	hwsensorsservice "github.com/moeilijk/lhm-streamdeck/pkg/service"
)

// bridgeBackend is a test double for the core tests: one service that serves
// every source and takes full, source-qualified UIDs. In hwinfo-streamdeck it
// is the real backend type, so the core tests compile unchanged in both
// repositories. The lhm backend itself (profileBackend) has its own tests.
type bridgeBackend struct {
	hw hwsensorsservice.HardwareService
}

func (b *bridgeBackend) Start() error { return nil }
func (b *bridgeBackend) Stop()        {}
func (b *bridgeBackend) Restart(string) {
}

func (b *bridgeBackend) service() (hwsensorsservice.HardwareService, error) {
	if b.hw == nil {
		return nil, fmt.Errorf("LHM bridge not ready")
	}
	return b.hw, nil
}

func (b *bridgeBackend) Sources(timeout time.Duration) ([]hwsensorsservice.Source, error) {
	hw, err := b.service()
	if err != nil {
		return nil, err
	}
	return withTimeout(timeout, "sources", hw.Sources)
}

func (b *bridgeBackend) Sensors(timeout time.Duration) ([]hwsensorsservice.Sensor, error) {
	hw, err := b.service()
	if err != nil {
		return nil, err
	}
	return withTimeout(timeout, "sensors", hw.Sensors)
}

func (b *bridgeBackend) Readings(uid string, timeout time.Duration) ([]hwsensorsservice.Reading, error) {
	hw, err := b.service()
	if err != nil {
		return nil, err
	}
	return withTimeout(timeout, "readings", func() ([]hwsensorsservice.Reading, error) {
		return hw.ReadingsForSensorID(uid)
	})
}
