//go:build !windows

package launcher

// defaultChromium : seulement sous Windows pour l'instant.
func defaultChromium() string { return "" }
