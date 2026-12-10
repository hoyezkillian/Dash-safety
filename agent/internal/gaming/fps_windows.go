//go:build windows

package gaming

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"golang.org/x/sys/windows"
)

func isElevated() bool { return windows.GetCurrentProcessToken().IsElevated() }

// Version console de PresentMon sur la page Releases officielle (GameTechDev/PresentMon).
var presentMonAsset = regexp.MustCompile(`^PresentMon-[0-9.]+-x64\.exe$`)

const presentMonRelease = "https://api.github.com/repos/GameTechDev/PresentMon/releases/latest"

// ensurePresentMon renvoie le chemin de PresentMon, et le télécharge s'il manque.
// Le fichier est vérifié avec l'empreinte SHA-256 publiée par GitHub pour cette version.
func ensurePresentMon(ctx context.Context, dir string) (string, error) {
	dest := filepath.Join(dir, "PresentMon.exe")
	if st, err := os.Stat(dest); err == nil && st.Size() > 0 {
		return dest, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	client := &http.Client{Timeout: 2 * time.Minute}

	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, presentMonRelease, nil)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "dash-safety")
	res, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GitHub répond %s", res.Status)
	}
	var rel struct {
		Assets []struct {
			Name   string `json:"name"`
			URL    string `json:"browser_download_url"`
			Size   int64  `json:"size"`
			Digest string `json:"digest"` // "sha256:…"
		} `json:"assets"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&rel); err != nil {
		return "", err
	}
	for _, a := range rel.Assets {
		if !presentMonAsset.MatchString(a.Name) {
			continue
		}
		want, ok := strings.CutPrefix(a.Digest, "sha256:")
		if !ok || !strings.HasPrefix(a.URL, "https://github.com/GameTechDev/PresentMon/releases/download/") || a.Size > 50<<20 {
			return "", errors.New("version publiée sans empreinte vérifiable")
		}
		return dest, download(ctx, client, a.URL, dest, want)
	}
	return "", errors.New("aucun PresentMon pour Windows 64 bits dans la dernière version")
}

func download(ctx context.Context, client *http.Client, url, dest, sha string) error {
	if err := os.MkdirAll(filepath.Dir(dest), 0o700); err != nil {
		return err
	}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	req.Header.Set("User-Agent", "dash-safety")
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("téléchargement : %s", res.Status)
	}
	tmp := dest + ".part"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	h := sha256.New()
	_, err = io.Copy(io.MultiWriter(f, h), io.LimitReader(res.Body, 50<<20))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(tmp)
		return err
	}
	if got := hex.EncodeToString(h.Sum(nil)); !strings.EqualFold(got, sha) {
		os.Remove(tmp)
		return errors.New("empreinte SHA-256 différente de celle publiée : fichier refusé")
	}
	return os.Rename(tmp, dest)
}
