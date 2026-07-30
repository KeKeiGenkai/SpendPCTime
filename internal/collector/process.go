package collector

type ProcessInfo struct {
	PID     uint32
	ExePath string
	Name    string
}

// ListRunning returns running processes with full image paths when available.
func ListRunning() ([]ProcessInfo, error) {
	return listRunning()
}
