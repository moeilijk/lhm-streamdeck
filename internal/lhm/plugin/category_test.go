package plugin

import (
	"testing"

	hwsensorsservice "github.com/moeilijk/streamdeck-core/service"
)

// The ids and names are those of Libre Hardware Monitor on a real machine
// (04-12-2026) and of lhm-companion.
func TestSensorCategoryByHardwareID(t *testing.T) {
	tests := []struct {
		id   string
		name string
		want string
	}{
		{"/motherboard", "Gigabyte X870E AORUS ELITE WIFI7", hwsensorsservice.CategoryMotherboard},
		{"/lpc/it8696e/0", "ITE IT8696E", hwsensorsservice.CategoryMotherboard},
		{"/amdcpu/0", "AMD Ryzen 7 9800X3D", hwsensorsservice.CategoryCPU},
		{"/vram", "Virtual Memory", hwsensorsservice.CategoryMemory},
		{"/ram", "Total Memory", hwsensorsservice.CategoryMemory},
		{"/memory/dimm/1", "Patriot Memory (PDP Systems) - 7000Series (#1)", hwsensorsservice.CategoryMemory},
		{"/gpu-nvidia/0", "NVIDIA GeForce RTX 4070 Ti SUPER", hwsensorsservice.CategoryGPU},
		{"/gpu-amd/0", "AMD Radeon(TM) Graphics", hwsensorsservice.CategoryGPU},
		{"/nvme/2", "Samsung SSD 9100 PRO 1TB", hwsensorsservice.CategoryDisk},
		{"/hdd/0", "TOSHIBA HDWD130", hwsensorsservice.CategoryDisk},
		{"/hdd/1", "WDC WD30EFRX-68EUZN0", hwsensorsservice.CategoryDisk},
		{"/nic/%7BDC6E3EF0-9CCE-408F-A4C8-388432580002%7D", "Bluetooth Network Connection", hwsensorsservice.CategoryNetwork},
		{"/nic/%7B5C52A048-D7C8-438F-AA10-4A8588EB6536%7D", "WiFi", hwsensorsservice.CategoryNetwork},
		// lhm-companion
		{"/cpu", "CPU", hwsensorsservice.CategoryCPU},
		{"/memory", "Memory", hwsensorsservice.CategoryMemory},
		{"/storage/sda", "sda", hwsensorsservice.CategoryDisk},
		{"/network/eth0", "eth0", hwsensorsservice.CategoryNetwork},
		// A kind that is not listed is left to the plugin.
		{"/battery/0", "Battery", ""},
		{"", "", ""},
	}
	for _, tc := range tests {
		s := &sensor{id: tc.id, name: tc.name}
		var asSensor hwsensorsservice.Sensor = s
		if got := asSensor.Category(); got != tc.want {
			t.Errorf("%s (%s): expected %q, got %q", tc.id, tc.name, tc.want, got)
		}
	}
}
