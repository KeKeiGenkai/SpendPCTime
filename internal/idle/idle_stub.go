//go:build !windows

package idle

import "time"

type StubMonitor struct{}

func New() *StubMonitor { return &StubMonitor{} }

func (m *StubMonitor) IdleDuration() time.Duration { return 0 }
func (m *StubMonitor) SessionActive() bool         { return true }
