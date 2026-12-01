//go:build !coreonly

package streamdeckplugin

import (
	"testing"
	"time"
)

// The catalog lists the sensors of every source but the readings of one
// source only, so an inspector opens as fast with many sources as with one.
func TestCatalogCarriesTheReadingsOfOneProfile(t *testing.T) {
	p, _, _ := newBackendPlugin(t)
	sensors, err := p.backend.Sensors(time.Second)
	if err != nil {
		t.Fatalf("Sensors: %v", err)
	}

	for _, source := range []string{"", "pc2"} {
		catalog := p.buildCatalog(sensors, source)
		if catalog.Source != source {
			t.Fatalf("catalog source %q, want %q", catalog.Source, source)
		}
		if len(catalog.Sensors) != len(sensors) {
			t.Fatalf("catalog for %q lists %d sensors, want all %d", source, len(catalog.Sensors), len(sensors))
		}
		if len(catalog.Readings) == 0 {
			t.Fatalf("catalog for %q has no readings", source)
		}
		for _, r := range catalog.Readings {
			want := "/cpu"
			if source != "" {
				want = source + "::/cpu"
			}
			if r.SensorUID != want {
				t.Fatalf("catalog for %q carries a reading of %q", source, r.SensorUID)
			}
		}
	}
}
