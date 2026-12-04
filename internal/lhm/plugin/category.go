package plugin

import (
	"strings"

	hwsensorsservice "github.com/moeilijk/streamdeck-core/service"
)

// hardwareCategories maps the first part of a sensor id to its category.
// Libre Hardware Monitor names the kind of hardware there ("/motherboard",
// "/lpc/it8696e/0", "/nvme/2", "/nic/{guid}"), and lhm-companion follows it
// ("/cpu", "/memory", "/storage/sda", "/network/eth0").
var hardwareCategories = map[string]string{
	"amdcpu":      hwsensorsservice.CategoryCPU,
	"intelcpu":    hwsensorsservice.CategoryCPU,
	"cpu":         hwsensorsservice.CategoryCPU,
	"gpu":         hwsensorsservice.CategoryGPU,
	"gpu-nvidia":  hwsensorsservice.CategoryGPU,
	"gpu-amd":     hwsensorsservice.CategoryGPU,
	"gpu-intel":   hwsensorsservice.CategoryGPU,
	"ram":         hwsensorsservice.CategoryMemory,
	"vram":        hwsensorsservice.CategoryMemory,
	"memory":      hwsensorsservice.CategoryMemory,
	"nvme":        hwsensorsservice.CategoryDisk,
	"hdd":         hwsensorsservice.CategoryDisk,
	"ssd":         hwsensorsservice.CategoryDisk,
	"storage":     hwsensorsservice.CategoryDisk,
	"nic":         hwsensorsservice.CategoryNetwork,
	"network":     hwsensorsservice.CategoryNetwork,
	"motherboard": hwsensorsservice.CategoryMotherboard,
	"mainboard":   hwsensorsservice.CategoryMotherboard,
	"lpc":         hwsensorsservice.CategoryMotherboard,
	"ec":          hwsensorsservice.CategoryMotherboard,
}

// categoryOfHardwareID is the category of a sensor by the kind of hardware in
// its id. The name of the hardware says less: a motherboard is called
// "Gigabyte X870E AORUS ELITE WIFI7" and a disk "TOSHIBA HDWD130". An id of
// a kind that is not listed has no category here, and the plugin then goes
// by the name.
func categoryOfHardwareID(id string) string {
	kind, _, _ := strings.Cut(strings.TrimPrefix(id, "/"), "/")
	return hardwareCategories[strings.ToLower(kind)]
}
