package plugin

import "testing"

// Every sensor type of Libre Hardware Monitor gets a type of the list the
// Settings inspector offers, so a Global Threshold can be limited to it. The
// names are the ones stored Global Thresholds carry.
func TestReadingGetsATypeOfTheList(t *testing.T) {
	listed := map[string]bool{}
	for _, rt := range ReadingTypes {
		if rt.Name == "" || rt.Label == "" {
			t.Errorf("reading type %+v has no name or no label", rt)
		}
		if listed[rt.Name] {
			t.Errorf("reading type %q is listed twice", rt.Name)
		}
		listed[rt.Name] = true
	}
	for _, name := range []string{"Temp", "Volt", "Fan", "Current", "Power", "Clock", "Usage", "Other"} {
		if !listed[name] {
			t.Errorf("the list lacks %q, a name stored Global Thresholds carry", name)
		}
	}

	// The sensor types of LibreHardwareMonitorLib (SensorType).
	want := map[string]string{
		"Voltage": "Volt", "Current": "Current", "Power": "Power", "Clock": "Clock",
		"Temperature": "Temp", "Load": "Usage", "Frequency": "Other", "Fan": "Fan",
		"Flow": "Other", "Control": "Usage", "Level": "Usage", "Factor": "Other",
		"Data": "Other", "SmallData": "Other", "Throughput": "Other", "TimeSpan": "Other",
		"Energy": "Other", "Noise": "Other", "Conductivity": "Other", "Humidity": "Other",
	}
	for lhmType, name := range want {
		r := newReading("/cpu/0", &node{Text: "x", Type: lhmType, SensorID: "/cpu/0/x/0", Value: "1"})
		if r.TypeName() != name {
			t.Errorf("a %s reading has type %q, want %q", lhmType, r.TypeName(), name)
		}
		if !listed[r.TypeName()] {
			t.Errorf("a %s reading has type %q, which the list lacks", lhmType, r.TypeName())
		}
		if r.Type() != lhmType {
			t.Errorf("a %s reading tells its source type as %q", lhmType, r.Type())
		}
	}
}
