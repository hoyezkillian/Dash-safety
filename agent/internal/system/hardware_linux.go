package system

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// Sous Linux, le noyau expose les infos matérielles comme de simples fichiers texte
// dans /sys (carte mère dans /sys/class/dmi/id, disques dans /sys/block).
// Le détail des barrettes de RAM demande les droits root (dmidecode) : on ne le lit pas.

func readFile(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func readPlatformHardware(ctx context.Context, hw *Hardware) {
	dmi := "/sys/class/dmi/id/"
	hw.System = Board{Manufacturer: clean(readFile(dmi + "sys_vendor")), Product: clean(readFile(dmi + "product_name"))}
	hw.Board = Board{Manufacturer: clean(readFile(dmi + "board_vendor")), Product: clean(readFile(dmi + "board_name"))}
	hw.BIOS = strings.TrimSpace(clean(readFile(dmi+"bios_vendor")) + " " + clean(readFile(dmi+"bios_version")))

	blocks, _ := filepath.Glob("/sys/block/*")
	for _, b := range blocks {
		name := filepath.Base(b)
		if strings.HasPrefix(name, "loop") || strings.HasPrefix(name, "ram") || strings.HasPrefix(name, "zram") || strings.HasPrefix(name, "dm-") || strings.HasPrefix(name, "sr") {
			continue
		}
		sectors, _ := strconv.ParseFloat(readFile(b+"/size"), 64) // en secteurs de 512 octets
		if sectors*512 < gb {                                     // lecteur vide ou minuscule
			continue
		}
		d := DriveInfo{Model: clean(readFile(b + "/device/model")), SizeGB: round(sectors*512/gb, 0)}
		if d.Model == "" {
			d.Model = name
		}
		switch readFile(b + "/queue/rotational") {
		case "0":
			d.Media = "SSD"
		case "1":
			d.Media = "HDD"
		}
		switch {
		case strings.HasPrefix(name, "nvme"):
			d.Bus = "NVMe"
		case strings.HasPrefix(name, "mmcblk"):
			d.Bus = "MMC"
		case strings.Contains(readLink(b), "/usb"):
			d.Bus = "USB"
		case strings.HasPrefix(name, "sd"):
			d.Bus = "SATA/SCSI"
		}
		hw.Storage = append(hw.Storage, d)
	}

	hw.GPUs = append(hw.GPUs, linuxGPUs(ctx)...)
}

func readLink(p string) string {
	r, err := filepath.EvalSymlinks(p)
	if err != nil {
		return ""
	}
	return r
}

// linuxGPUs utilise lspci s'il est installé (paquet pciutils), sinon renvoie une liste vide.
func linuxGPUs(ctx context.Context) []GPU {
	out, err := exec.CommandContext(ctx, "lspci", "-mm").Output()
	if err != nil {
		return nil
	}
	var gpus []GPU
	for _, line := range strings.Split(string(out), "\n") {
		// format : slot "classe" "fabricant" "modèle" …
		f := strings.Split(line, `"`)
		if len(f) < 6 {
			continue
		}
		class := f[1]
		if !strings.Contains(class, "VGA") && !strings.Contains(class, "3D") && !strings.Contains(class, "Display") {
			continue
		}
		gpus = append(gpus, GPU{Name: strings.TrimSpace(f[3] + " " + f[5])})
	}
	return gpus
}
