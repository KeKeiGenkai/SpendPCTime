//go:build !windows

package collector

func listRunning() ([]ProcessInfo, error) {
	return nil, nil
}
