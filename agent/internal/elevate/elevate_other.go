//go:build !windows

package elevate

// Supported indique si Relaunch peut marcher ici.
func Supported() bool { return false }

// Relaunch n'existe que sous Windows.
func Relaunch(args []string) error { return ErrUnsupported }
