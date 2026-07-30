package idle

import "time"

// Monitor reports whether the user session is interactive and how long since last input.
type Monitor interface {
	IdleDuration() time.Duration
	SessionActive() bool // false when locked / no interactive desktop
}

func IsUserActive(m Monitor, threshold time.Duration) bool {
	if !m.SessionActive() {
		return false
	}
	return m.IdleDuration() < threshold
}
