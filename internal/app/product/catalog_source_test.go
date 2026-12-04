package product

import (
	"testing"
	"time"

	hwsensorsservice "github.com/moeilijk/streamdeck-core/service"
)

// The catalog lists the sensors of every source but the readings of one
// source only, so an inspector opens as fast with many sources as with one.
func TestCatalogCarriesTheReadingsOfOneProfile(t *testing.T) {
	d, b, _ := newBackendPlugin(t)
	sensors, err := b.Sensors(time.Second)
	if err != nil {
		t.Fatalf("Sensors: %v", err)
	}

	for _, source := range []string{"", "pc2"} {
		catalog := d.Catalog(sensors, source)
		if catalog.Source != source {
			t.Fatalf("catalog source %q, want %q", catalog.Source, source)
		}
		if catalog.Sensors != len(sensors) {
			t.Fatalf("catalog for %q lists %d sensors, want all %d", source, catalog.Sensors, len(sensors))
		}
		if len(catalog.ReadingSensorUIDs) == 0 {
			t.Fatalf("catalog for %q has no readings", source)
		}
		for _, uid := range catalog.ReadingSensorUIDs {
			want := "/cpu"
			if source != "" {
				want = source + "::/cpu"
			}
			if uid != want {
				t.Fatalf("catalog for %q carries a reading of %q", source, uid)
			}
		}
	}
}

// The category a bridge gives a sensor stays with it under every source
// profile: the plugin puts the profile in front of the UID and nothing else.
func TestSensorsOfEveryProfileKeepTheirCategory(t *testing.T) {
	_, b, _ := newBackendPlugin(t)
	sensors, err := b.Sensors(time.Second)
	if err != nil {
		t.Fatalf("Sensors: %v", err)
	}
	if len(sensors) < 2 {
		t.Fatalf("expected the sensors of two profiles, got %d", len(sensors))
	}
	for _, sensor := range sensors {
		if sensor.Category() != hwsensorsservice.CategoryCPU {
			t.Errorf("%s: category %q, want %q", sensor.ID(), sensor.Category(), hwsensorsservice.CategoryCPU)
		}
	}
}
