package plugin

import "testing"

// The first two names are what Libre Hardware Monitor 0.9.6 sends on a real
// machine (04-12-2026).
func TestCleanName(t *testing.T) {
	tests := []struct{ in, want string }{
		{"Patriot Memory (PDP Systems) - 7000Series\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00A\x00A\x00A\x00} (#3)", "Patriot Memory (PDP Systems) - 7000Series (#3)"},
		{"TOSHIBA HDWD130 ", "TOSHIBA HDWD130"},
		{"Patriot Memory (PDP Systems) - 7000Series (#1)", "Patriot Memory (PDP Systems) - 7000Series (#1)"},
		{"Core\tTemp\r\n", "Core Temp"},
		{"Name\x00", "Name"},
		{"GPU  Memory", "GPU Memory"},
		{"", ""},
	}
	for _, tc := range tests {
		if got := cleanName(tc.in); got != tc.want {
			t.Errorf("%q: expected %q, got %q", tc.in, tc.want, got)
		}
	}
}

// The name of a sensor and the label of a reading are shown clean. The id of
// a reading does not change with it: tiles store that id.
func TestServiceShowsCleanNamesAndKeepsReadingIDs(t *testing.T) {
	dirty := "Patriot Memory (PDP Systems) - 7000Series\x00\x00A\x00} (#3)"
	root := &node{Children: []node{{
		Text: dirty, ImageURL: "images_icon/ram.png",
		Children: []node{{
			Text:     "Temperatures",
			Children: []node{{Text: "DIMM\x00x #3", SensorID: "/memory/dimm/3/temperature/0", Type: "Temperature", Value: "40,0 °C"}},
		}},
	}}}
	sensors, _, readings := buildSnapshot(root)
	s := sensors["/memory/dimm/3"]
	if s == nil {
		t.Fatalf("sensor /memory/dimm/3 not found, got %v", sensors)
	}
	if want := "Patriot Memory (PDP Systems) - 7000Series (#3)"; s.name != want {
		t.Errorf("sensor name: expected %q, got %q", want, s.name)
	}
	rs := readings["/memory/dimm/3"]
	if len(rs) != 1 {
		t.Fatalf("expected 1 reading, got %d", len(rs))
	}
	if rs[0].label != "DIMM #3" {
		t.Errorf("reading label: expected %q, got %q", "DIMM #3", rs[0].label)
	}
	if want := makeReadingID("/memory/dimm/3", "/memory/dimm/3/temperature/0"); rs[0].id != want {
		t.Errorf("reading id changed: expected %d, got %d", want, rs[0].id)
	}
}
