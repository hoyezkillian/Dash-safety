//go:build !windows

package gaming

import "context"

func ensurePresentMon(context.Context, string) (string, error) { return "", errFPSUnsupported }

func isElevated() bool { return true } // l'erreur « Windows seulement » vient ensuite
