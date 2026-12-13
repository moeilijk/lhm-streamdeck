package plugin

import "strings"

// ReadingType is a reading type of this product: the name a Global Threshold
// stores and a reading carries, and the label the Settings inspector shows.
type ReadingType struct {
	Name  string
	Label string
}

// ReadingTypes are the reading types of Libre Hardware Monitor as this
// product groups them, in the order the Settings inspector lists them. The
// names are the ones Global Thresholds have stored since they exist.
var ReadingTypes = []ReadingType{
	{Name: "Temp", Label: "Temperature"},
	{Name: "Volt", Label: "Voltage"},
	{Name: "Fan", Label: "Fan"},
	{Name: "Current", Label: "Current"},
	{Name: "Power", Label: "Power"},
	{Name: "Clock", Label: "Clock"},
	{Name: "Usage", Label: "Usage"},
	{Name: "Other", Label: "Other"},
}

// readingTypeName is the name in ReadingTypes of a sensor type of Libre
// Hardware Monitor.
func readingTypeName(lhmType string) string {
	switch strings.ToLower(lhmType) {
	case "temperature":
		return "Temp"
	case "voltage":
		return "Volt"
	case "fan":
		return "Fan"
	case "power":
		return "Power"
	case "clock":
		return "Clock"
	case "current":
		return "Current"
	case "load", "control", "level":
		return "Usage"
	default:
		return "Other"
	}
}
