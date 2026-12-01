//go:build !windows

package autostart

func isEnabled() bool { return false }

func setEnabled(enabled bool, exePath string) error { return nil }

func heal(wanted bool, canonicalExe string) (Status, error) {
	return probe(wanted, canonicalExe), nil
}

func probe(wanted bool, canonicalExe string) Status {
	return Status{Wanted: wanted, Effective: wanted, Message: "unsupported"}
}
