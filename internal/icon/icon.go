package icon

import (
	"sync"

	"fyne.io/fyne/v2"
)

const maxCache = 256

var (
	mu    sync.Mutex
	cache = map[string]fyne.Resource{}
	order []string
)

// ResourceForExe returns a cached icon resource for the executable path.
func ResourceForExe(exePath string) fyne.Resource {
	if exePath == "" {
		return nil
	}
	mu.Lock()
	if r, ok := cache[exePath]; ok {
		mu.Unlock()
		return r
	}
	mu.Unlock()

	r := extract(exePath)
	mu.Lock()
	if _, ok := cache[exePath]; !ok {
		cache[exePath] = r
		order = append(order, exePath)
		for len(order) > maxCache {
			old := order[0]
			order = order[1:]
			delete(cache, old)
		}
	}
	mu.Unlock()
	return r
}
