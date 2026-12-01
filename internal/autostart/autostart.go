package autostart

const AppName = "SpendPCTime"

// Status describes whether Windows will actually launch the app.
type Status struct {
	Wanted          bool   // settings.Autostart
	RunPresent      bool   // HKCU Run value exists
	RunPath         string // path quoted/unquoted from Run
	PathOK          bool   // file at RunPath exists
	ApprovedEnabled bool   // StartupApproved not disabled (true if key missing = treat as ok)
	TaskPresent     bool   // scheduled task exists
	Effective       bool   // Wanted && RunPresent && PathOK && ApprovedEnabled
	Message         string // human-readable fact for UI
}

func IsEnabled() bool {
	return isEnabled()
}

func SetEnabled(enabled bool, exePath string) error {
	return setEnabled(enabled, exePath)
}

// Heal ensures Run + StartupApproved + scheduled task match wanted/canonical path.
func Heal(wanted bool, canonicalExe string) (Status, error) {
	return heal(wanted, canonicalExe)
}

// Probe returns current status without mutating (except reading).
func Probe(wanted bool, canonicalExe string) Status {
	return probe(wanted, canonicalExe)
}
