//go:build !windows

package autostart

func isEnabled() bool { return false }

func setEnabled(enabled bool, exePath string) error { return nil }
