package system

import (
	"context"
	"encoding/binary"
	"errors"
	"log"
	"strings"

	"github.com/yusufpapurcu/wmi"
	"golang.org/x/sys/windows/registry"
)

// Sous Windows, les composants se lisent avec WMI : une base d'informations système
// interrogeable avec un petit langage proche du SQL ("SELECT … FROM Win32_…").
// Chaque struct ci-dessous reprend les noms exacts des propriétés de la classe WMI.

type win32ComputerSystem struct{ Manufacturer, Model string }
type win32BaseBoard struct{ Manufacturer, Product string }
type win32BIOS struct{ Manufacturer, SMBIOSBIOSVersion string }
type win32VideoController struct {
	Name, DriverVersion string
	AdapterRAM          uint32 // plafonné à 4 Go par WMI : on préfère le registre (voir gpuMemory)
}
type win32PhysicalMemory struct {
	DeviceLocator, BankLocator, Manufacturer, PartNumber string
	Capacity                                             uint64
	Speed, ConfiguredClockSpeed                          uint32
	SMBIOSMemoryType                                     uint32
}
type win32PhysicalMemoryArray struct{ MemoryDevices uint32 }
type msftPhysicalDisk struct {
	FriendlyName       string
	Size               uint64
	MediaType, BusType uint16
}
type win32DiskDrive struct {
	Model, InterfaceType string
	Size                 uint64
}

// query lance une requête WMI. Une propriété absente sur ce PC n'est pas une erreur grave.
func query[T any](class string, namespace string) []T {
	var dst []T
	q := wmi.CreateQuery(&dst, "", class)
	var err error
	if namespace == "" {
		err = wmi.Query(q, &dst)
	} else {
		err = wmi.QueryNamespace(q, &dst, namespace)
	}
	var mismatch *wmi.ErrFieldMismatch
	if err != nil && !errors.As(err, &mismatch) {
		log.Printf("wmi %s: %v", class, err)
	}
	return dst
}

func readPlatformHardware(_ context.Context, hw *Hardware) {
	if cs := query[win32ComputerSystem]("Win32_ComputerSystem", ""); len(cs) > 0 {
		hw.System = Board{Manufacturer: clean(cs[0].Manufacturer), Product: clean(cs[0].Model)}
	}
	if bb := query[win32BaseBoard]("Win32_BaseBoard", ""); len(bb) > 0 {
		hw.Board = Board{Manufacturer: clean(bb[0].Manufacturer), Product: clean(bb[0].Product)}
	}
	if b := query[win32BIOS]("Win32_BIOS", ""); len(b) > 0 {
		hw.BIOS = strings.TrimSpace(clean(b[0].Manufacturer) + " " + clean(b[0].SMBIOSBIOSVersion))
	}

	vram := gpuMemory()
	for _, v := range query[win32VideoController]("Win32_VideoController", "") {
		name := clean(v.Name)
		if name == "" || strings.Contains(strings.ToLower(name), "remote display") {
			continue
		}
		bytes := vram[name]
		if bytes == 0 {
			bytes = uint64(v.AdapterRAM)
		}
		hw.GPUs = append(hw.GPUs, GPU{Name: name, VRAMGB: round(float64(bytes)/gb, 1), DriverVersion: v.DriverVersion})
	}

	mems := query[win32PhysicalMemory]("Win32_PhysicalMemory", "")
	for _, m := range mems {
		speed := m.ConfiguredClockSpeed // vitesse réellement utilisée (XMP/EXPO compris)
		if speed == 0 {
			speed = m.Speed
		}
		hw.Memory.Modules = append(hw.Memory.Modules, MemoryModule{
			Slot:         slotLabel(m, mems),
			Manufacturer: clean(m.Manufacturer),
			PartNumber:   clean(m.PartNumber),
			CapacityGB:   round(float64(m.Capacity)/gb, 0),
			SpeedMHz:     int(speed),
			Type:         memoryTypeLabel(m.SMBIOSMemoryType),
		})
	}
	for _, a := range query[win32PhysicalMemoryArray]("Win32_PhysicalMemoryArray", "") {
		hw.Memory.SlotsTotal += int(a.MemoryDevices)
	}

	// MSFT_PhysicalDisk sait dire SSD/HDD et NVMe/SATA ; Win32_DiskDrive sert de secours.
	for _, d := range query[msftPhysicalDisk]("MSFT_PhysicalDisk", `root\Microsoft\Windows\Storage`) {
		hw.Storage = append(hw.Storage, DriveInfo{
			Model: clean(d.FriendlyName), SizeGB: round(float64(d.Size)/gb, 0),
			Media: mediaLabel(d.MediaType), Bus: busLabel(d.BusType),
		})
	}
	if len(hw.Storage) == 0 {
		for _, d := range query[win32DiskDrive]("Win32_DiskDrive", "") {
			hw.Storage = append(hw.Storage, DriveInfo{Model: clean(d.Model), SizeGB: round(float64(d.Size)/gb, 0), Bus: d.InterfaceType})
		}
	}
}

// slotLabel nomme l'emplacement d'une barrette. Certains BIOS (ASRock…) donnent le même
// DeviceLocator ("DIMM 0") à chaque canal : on ajoute alors le BankLocator ("P0 CHANNEL A").
func slotLabel(m win32PhysicalMemory, all []win32PhysicalMemory) string {
	slot, bank := clean(m.DeviceLocator), clean(m.BankLocator)
	same := 0
	for _, o := range all {
		if clean(o.DeviceLocator) == slot {
			same++
		}
	}
	if (same > 1 || slot == "") && bank != "" {
		return strings.TrimSpace(bank + " " + slot)
	}
	return slot
}

func mediaLabel(code uint16) string {
	switch code {
	case 3:
		return "HDD"
	case 4:
		return "SSD"
	case 5:
		return "SCM"
	}
	return ""
}

func busLabel(code uint16) string {
	labels := map[uint16]string{1: "SCSI", 3: "ATA", 6: "Fibre Channel", 7: "USB", 8: "RAID", 10: "SAS", 11: "SATA", 12: "SD", 13: "MMC", 15: "Virtuel", 17: "NVMe"}
	return labels[code]
}

// gpuMemory lit la mémoire vidéo exacte dans le registre, rangée par nom de carte.
// Chaque carte graphique a une sous-clé 0000, 0001… dans la "classe" des adaptateurs d'affichage.
func gpuMemory() map[string]uint64 {
	const class = `SYSTEM\CurrentControlSet\Control\Class\{4d36e968-e325-11ce-bfc1-08002be10318}`
	out := map[string]uint64{}
	root, err := registry.OpenKey(registry.LOCAL_MACHINE, class, registry.ENUMERATE_SUB_KEYS)
	if err != nil {
		return out
	}
	defer root.Close()
	names, _ := root.ReadSubKeyNames(-1)
	for _, n := range names {
		k, err := registry.OpenKey(root, n, registry.QUERY_VALUE)
		if err != nil {
			continue // la sous-clé "Properties" est protégée : on l'ignore
		}
		desc, _, _ := k.GetStringValue("DriverDesc")
		size := regNumber(k, "HardwareInformation.qwMemorySize")
		if size == 0 {
			size = regNumber(k, "HardwareInformation.MemorySize")
		}
		k.Close()
		if desc != "" && size > 0 {
			out[strings.TrimSpace(desc)] = size
		}
	}
	return out
}

// regNumber lit une valeur numérique, qu'elle soit stockée en nombre ou en octets bruts.
func regNumber(k registry.Key, name string) uint64 {
	if v, _, err := k.GetIntegerValue(name); err == nil {
		return v
	}
	b, _, err := k.GetBinaryValue(name)
	if err != nil {
		return 0
	}
	switch len(b) {
	case 4:
		return uint64(binary.LittleEndian.Uint32(b))
	case 8:
		return binary.LittleEndian.Uint64(b)
	}
	return 0
}
