package system

import (
	"context"
	"runtime"
	"strings"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/mem"
)

// ReadHardware rassemble la fiche des composants.
// La partie commune (processeur, RAM totale, système) vient de gopsutil, qui marche partout.
// Le reste (carte mère, carte graphique, barrettes, disques) dépend du système :
// voir hardware_windows.go et hardware_linux.go. Go choisit le bon fichier
// à la compilation grâce au suffixe _windows / _linux du nom de fichier.
func ReadHardware(ctx context.Context) Hardware {
	hw := Hardware{GPUs: []GPU{}, Storage: []DriveInfo{}, Memory: MemoryInfo{Modules: []MemoryModule{}}}

	if infos, err := cpu.InfoWithContext(ctx); err == nil && len(infos) > 0 {
		hw.CPU.Model = strings.Join(strings.Fields(infos[0].ModelName), " ") // retire les espaces en trop
		hw.CPU.Vendor = vendorLabel(infos[0].VendorID)
		hw.CPU.BaseMHz = infos[0].Mhz
	}
	hw.CPU.Cores, _ = cpu.CountsWithContext(ctx, false)
	hw.CPU.Threads, _ = cpu.CountsWithContext(ctx, true)

	if vm, err := mem.VirtualMemoryWithContext(ctx); err == nil {
		hw.Memory.TotalGB = round(float64(vm.Total)/gb, 1)
	}
	if info, err := host.InfoWithContext(ctx); err == nil {
		hw.MachineID = info.Hostname
		hw.OS = OSInfo{Name: osLabel(info), Kernel: info.KernelVersion, Arch: info.KernelArch}
	}
	if hw.OS.Arch == "" {
		hw.OS.Arch = runtime.GOARCH
	}

	readPlatformHardware(ctx, &hw)
	return hw
}

func vendorLabel(id string) string {
	switch id {
	case "GenuineIntel":
		return "Intel"
	case "AuthenticAMD":
		return "AMD"
	}
	return id
}

// clean retire les espaces et les valeurs bidon que les fabricants laissent souvent
// dans le BIOS ("To be filled by O.E.M.", "Default string"…).
func clean(s string) string {
	s = strings.TrimSpace(s)
	switch strings.ToLower(s) {
	case "", "to be filled by o.e.m.", "default string", "system product name", "system manufacturer", "not specified", "unknown", "undefined", "0000":
		return ""
	}
	return s
}

// memoryTypeLabel traduit le code SMBIOS du type de mémoire (norme DMTF).
func memoryTypeLabel(code uint32) string {
	switch code {
	case 20:
		return "DDR"
	case 21:
		return "DDR2"
	case 24:
		return "DDR3"
	case 26:
		return "DDR4"
	case 27:
		return "LPDDR"
	case 28:
		return "LPDDR2"
	case 29:
		return "LPDDR3"
	case 30:
		return "LPDDR4"
	case 34:
		return "DDR5"
	case 35:
		return "LPDDR5"
	}
	return ""
}
