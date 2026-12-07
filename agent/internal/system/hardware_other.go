//go:build !windows && !linux

package system

import "context"

// Autres systèmes (macOS…) : seule la partie commune de ReadHardware est remplie.
func readPlatformHardware(context.Context, *Hardware) {}
