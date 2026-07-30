package autostart

const AppName = "SpendPCTime"

func IsEnabled() bool {
	return isEnabled()
}

func SetEnabled(enabled bool, exePath string) error {
	return setEnabled(enabled, exePath)
}
