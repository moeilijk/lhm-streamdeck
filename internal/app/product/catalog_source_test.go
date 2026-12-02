package product

import (
	"testing"
	"time"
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
