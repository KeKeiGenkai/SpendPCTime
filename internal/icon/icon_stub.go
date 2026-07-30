//go:build !windows

package icon

import "fyne.io/fyne/v2"

func extract(exePath string) fyne.Resource { return nil }
