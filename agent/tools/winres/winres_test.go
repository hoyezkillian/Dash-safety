package main

import (
	"debug/pe"
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// Construit un vrai .exe Windows avec le .syso, puis relit ses ressources comme Windows le ferait.
func TestSysoInWindowsExe(t *testing.T) {
	if testing.Short() {
		t.Skip("compile un binaire Windows")
	}
	res, err := Build("../../cmd/dash-agent/winres", "v0.8.5")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module x\n\ngo 1.22\n"), 0o644))
	must(os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n\nfunc main() {}\n"), 0o644))
	must(os.WriteFile(filepath.Join(dir, "rsrc_windows_amd64.syso"), COFF(res), 0o644))
	cmd := exec.Command("go", "build", "-o", "x.exe", ".")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOOS=windows", "GOARCH=amd64", "CGO_ENABLED=0")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build : %v\n%s", err, out)
	}
	f, err := pe.Open(filepath.Join(dir, "x.exe"))
	must(err)
	defer f.Close()
	s := f.Section(".rsrc")
	if s == nil {
		t.Fatal("pas de section .rsrc dans le .exe")
	}
	data, err := s.Data()
	must(err)
	u16 := func(o uint32) uint16 { return binary.LittleEndian.Uint16(data[o:]) }
	u32 := func(o uint32) uint32 { return binary.LittleEndian.Uint32(data[o:]) }
	// type → id → langue → fiche de données ; renvoie le contenu de la ressource (type, id)
	find := func(typ, id uint32) []byte {
		walk := func(dirOff, want uint32) (uint32, bool) {
			n := uint32(u16(dirOff+12)) + uint32(u16(dirOff+14))
			for i := range n {
				e := dirOff + 16 + 8*i
				if want == 0 || u32(e) == want {
					return u32(e+4) &^ 0x80000000, true
				}
			}
			return 0, false
		}
		d1, ok := walk(0, typ)
		if !ok {
			return nil
		}
		d2, ok := walk(d1, id)
		if !ok {
			return nil
		}
		entry, _ := walk(d2, 0)
		rva, size := u32(entry), u32(entry+4)
		off := rva - s.VirtualAddress // la relocation a ajouté l'adresse de la section
		return data[off : off+size]
	}
	grp := find(rtGroupIcon, 1)
	if len(grp) < 6 || u16Of(grp, 2) != 1 || int(u16Of(grp, 4)) != 6 {
		t.Fatalf("groupe d'icônes invalide : %v", grp)
	}
	if ic := find(rtIcon, 1); len(ic) < 8 || string(ic[1:4]) != "PNG" {
		t.Fatal("icône 1 : PNG attendu")
	}
	v := find(rtVersion, 1)
	if v == nil || binary.LittleEndian.Uint32(v[40:]) != 0xFEEF04BD {
		t.Fatal("infos de version : signature VS_FIXEDFILEINFO absente")
	}
	if ms := binary.LittleEndian.Uint32(v[48:]); ms != 0<<16|8 {
		t.Fatalf("version de fichier : %x", ms)
	}
}

func u16Of(b []byte, o int) uint16 { return binary.LittleEndian.Uint16(b[o:]) }
