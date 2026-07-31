//go:build !windows

package collector

func pathsWithVisibleWindows() map[string]struct{} {
	return nil
}
