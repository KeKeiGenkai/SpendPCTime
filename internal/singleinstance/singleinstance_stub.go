//go:build !windows

package singleinstance

func acquire(name string) (func(), bool) {
	return func() {}, true
}

func ActivateExistingWindow(title string) bool { return false }

func NotifyAlreadyRunning() {}
