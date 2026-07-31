package collector

import (
	"context"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"SpendPCTime/internal/idle"
	"SpendPCTime/internal/noise"
	"SpendPCTime/internal/store"
)

type OverlayHandler func(info store.OverlayInfo)
type OverlayDismissHandler func(appID int64)
type NotePromptHandler func(prompt store.NotePrompt)

type usageKey struct {
	appID int64
	day   string
	hour  int
}

type usageDelta struct {
	active int64
	idle   int64
}

const minSessionForNote = 60 * time.Second

type Collector struct {
	store    store.Store
	idle     idle.Monitor
	selfName string

	mu            sync.Mutex
	knownPaths    map[string]int64              // path -> appID
	appPaths      map[int64]map[string]struct{} // appID -> paths currently running
	sessions      map[int64]int64               // appID -> sessionID
	sessionStart  map[int64]time.Time
	overlayShown  map[int64]bool
	blacklist     map[int64]bool
	pendingUsage  map[usageKey]usageDelta
	defaultIgnore map[string]struct{}

	OnOverlay        OverlayHandler
	OnOverlayDismiss OverlayDismissHandler
	OnNotePrompt     NotePromptHandler

	pollEvery  time.Duration
	tickEvery  time.Duration
	flushEvery time.Duration
	warmed     bool
	idleMins   int
}

func New(st store.Store, mon idle.Monitor, selfExe string) *Collector {
	base := strings.ToLower(filepath.Base(selfExe))
	ignore := map[string]struct{}{
		"system": {}, "registry": {}, "smss.exe": {}, "csrss.exe": {},
		"wininit.exe": {}, "services.exe": {}, "lsass.exe": {}, "svchost.exe": {},
		"fontdrvhost.exe": {}, "dwm.exe": {}, "conhost.exe": {}, "sihost.exe": {},
		"taskhostw.exe": {}, "runtimebroker.exe": {}, "searchhost.exe": {},
		"startmenuexperiencehost.exe": {}, "shellexperiencehost.exe": {},
		"applicationframehost.exe": {}, "systemsettings.exe": {},
		"securityhealthservice.exe": {}, "securityhealthsystray.exe": {},
		"memory compression": {}, "idle": {},
	}
	if base != "" {
		ignore[base] = struct{}{}
	}
	return &Collector{
		store:         st,
		idle:          mon,
		selfName:      base,
		knownPaths:    map[string]int64{},
		appPaths:      map[int64]map[string]struct{}{},
		sessions:      map[int64]int64{},
		sessionStart:  map[int64]time.Time{},
		overlayShown:  map[int64]bool{},
		blacklist:     map[int64]bool{},
		pendingUsage:  map[usageKey]usageDelta{},
		defaultIgnore: ignore,
		pollEvery:     3 * time.Second,
		tickEvery:     time.Second,
		flushEvery:    10 * time.Second,
		idleMins:      5,
	}
}

func (c *Collector) Run(ctx context.Context) {
	poll := time.NewTicker(c.pollEvery)
	tick := time.NewTicker(c.tickEvery)
	flush := time.NewTicker(c.flushEvery)
	defer poll.Stop()
	defer tick.Stop()
	defer flush.Stop()

	// Close sessions left open after a crash/reboot so offline time is not counted.
	_ = c.store.CloseOrphanedSessions(ctx)
	c.refreshProcesses(ctx)
	for {
		select {
		case <-ctx.Done():
			c.flushUsage(ctx)
			c.closeAllSessions(ctx)
			return
		case <-poll.C:
			c.refreshProcesses(ctx)
		case <-tick.C:
			c.accumulate(ctx)
		case <-flush.C:
			c.flushUsage(ctx)
		}
	}
}

func (c *Collector) shouldIgnore(name, path string) bool {
	if noise.HardIgnore(path) || noise.HardIgnore(name) {
		return true
	}
	n := strings.ToLower(filepath.Base(name))
	if n == "" {
		n = strings.ToLower(filepath.Base(path))
	}
	_, ok := c.defaultIgnore[n]
	return ok
}

func (c *Collector) refreshProcesses(ctx context.Context) {
	procs, err := ListRunning()
	if err != nil {
		return
	}
	settings, _ := c.store.GetSettings(ctx)
	if settings.IdleMinutes > 0 {
		c.mu.Lock()
		c.idleMins = settings.IdleMinutes
		c.mu.Unlock()
	}

	visible := pathsWithVisibleWindows()
	current := map[string]ProcessInfo{}
	for _, p := range procs {
		if c.shouldIgnore(p.Name, p.ExePath) {
			continue
		}
		key := strings.ToLower(p.ExePath)
		// Prefer apps with a real window. Allowlist can bypass (rare tray apps).
		if visible != nil {
			if _, ok := visible[key]; !ok && !noise.NeverAutoHide(p.ExePath) {
				continue
			}
		}
		current[key] = p
	}

	c.mu.Lock()
	prev := make(map[string]int64, len(c.knownPaths))
	for k, v := range c.knownPaths {
		prev[k] = v
	}
	firstPass := !c.warmed
	c.mu.Unlock()

	for key, p := range current {
		if _, exists := prev[key]; exists {
			continue
		}
		app, err := c.store.UpsertApp(ctx, p.ExePath, p.Name)
		if err != nil {
			continue
		}
		c.mu.Lock()
		c.blacklist[app.ID] = app.Blacklisted
		c.knownPaths[key] = app.ID
		if c.appPaths[app.ID] == nil {
			c.appPaths[app.ID] = map[string]struct{}{}
		}
		alreadyRunning := len(c.appPaths[app.ID]) > 0
		c.appPaths[app.ID][key] = struct{}{}
		_, hasSession := c.sessions[app.ID]
		c.mu.Unlock()

		if app.Blacklisted {
			continue
		}

		if !alreadyRunning && !hasSession {
			prevNote, _ := c.store.GetLastNote(ctx, app.ID)
			prevSess, _ := c.store.GetLastSession(ctx, app.ID)
			startedAt := time.Now()
			sess, err := c.store.OpenSession(ctx, app.ID, startedAt.UTC().Format(time.RFC3339))
			if err == nil {
				c.mu.Lock()
				c.sessions[app.ID] = sess.ID
				c.sessionStart[app.ID] = startedAt
				c.mu.Unlock()
			}

			// Overlay only with a prior note, and never for hidden/noise apps.
			if !firstPass && app.OverlayEnabled && !app.Hidden && c.OnOverlay != nil && prevNote != nil {
				c.mu.Lock()
				already := c.overlayShown[app.ID]
				c.mu.Unlock()
				if !already {
					info := store.OverlayInfo{
						AppID: app.ID, ExePath: app.ExePath, DisplayName: app.DisplayName,
						LastNote: prevNote, LastSession: prevSess, FirstShow: false,
					}
					c.mu.Lock()
					c.overlayShown[app.ID] = true
					c.mu.Unlock()
					c.OnOverlay(info)
				}
			}
		}
	}

	for key, appID := range prev {
		if _, ok := current[key]; ok {
			continue
		}
		c.mu.Lock()
		delete(c.knownPaths, key)
		if paths := c.appPaths[appID]; paths != nil {
			delete(paths, key)
		}
		stillRunning := len(c.appPaths[appID]) > 0
		sessID, hasSess := c.sessions[appID]
		started := c.sessionStart[appID]
		if !stillRunning {
			delete(c.appPaths, appID)
			delete(c.sessions, appID)
			delete(c.sessionStart, appID)
			delete(c.overlayShown, appID)
			delete(c.blacklist, appID)
		}
		c.mu.Unlock()

		if stillRunning {
			continue
		}

		// App fully gone: dismiss overlay and maybe ask for a note.
		if c.OnOverlayDismiss != nil {
			c.OnOverlayDismiss(appID)
		}
		if hasSess {
			_ = c.store.CloseSession(ctx, sessID, time.Now().UTC().Format(time.RFC3339))
			app, _ := c.store.GetAppByID(ctx, appID)
			dur := time.Since(started)
			if !firstPass && app != nil && !app.Hidden && app.OverlayEnabled && settings.AskNoteOnClose && c.OnNotePrompt != nil && dur >= minSessionForNote {
				c.OnNotePrompt(store.NotePrompt{
					AppID: app.ID, ExePath: app.ExePath, DisplayName: app.DisplayName,
					SessionID: sessID, Day: store.DayString(time.Now()),
				})
			}
		}
	}

	if firstPass {
		c.mu.Lock()
		c.warmed = true
		c.mu.Unlock()
	}
}

func (c *Collector) accumulate(ctx context.Context) {
	c.mu.Lock()
	mins := c.idleMins
	c.mu.Unlock()
	if mins <= 0 {
		mins = 5
	}
	threshold := time.Duration(mins) * time.Minute
	activeUser := idle.IsUserActive(c.idle, threshold)
	now := time.Now()
	day := store.DayString(now)
	hour := now.Hour()

	c.mu.Lock()
	defer c.mu.Unlock()
	seen := map[int64]struct{}{}
	for _, id := range c.knownPaths {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		if c.blacklist[id] {
			continue
		}
		key := usageKey{appID: id, day: day, hour: hour}
		d := c.pendingUsage[key]
		if activeUser {
			d.active++
		} else {
			d.idle++
		}
		c.pendingUsage[key] = d
	}
}

func (c *Collector) flushUsage(ctx context.Context) {
	c.mu.Lock()
	if len(c.pendingUsage) == 0 {
		c.mu.Unlock()
		return
	}
	batch := make(map[usageKey]usageDelta, len(c.pendingUsage))
	for k, v := range c.pendingUsage {
		batch[k] = v
	}
	c.pendingUsage = map[usageKey]usageDelta{}
	c.mu.Unlock()

	items := make([]store.UsageDelta, 0, len(batch))
	for k, v := range batch {
		items = append(items, store.UsageDelta{
			AppID: k.appID, Day: k.day, Hour: k.hour,
			ActiveSeconds: v.active, IdleSeconds: v.idle,
		})
	}
	_ = c.store.AddUsageBatch(ctx, items)
}

func (c *Collector) closeAllSessions(ctx context.Context) {
	c.mu.Lock()
	defer c.mu.Unlock()
	ended := time.Now().UTC().Format(time.RFC3339)
	for appID, sessID := range c.sessions {
		_ = c.store.CloseSession(ctx, sessID, ended)
		delete(c.sessions, appID)
		if c.OnOverlayDismiss != nil {
			id := appID
			go c.OnOverlayDismiss(id)
		}
	}
	c.sessionStart = map[int64]time.Time{}
	c.appPaths = map[int64]map[string]struct{}{}
	c.knownPaths = map[string]int64{}
	c.overlayShown = map[int64]bool{}
	c.blacklist = map[int64]bool{}
}

func (c *Collector) SetIdleMinutes(mins int) {
	if mins < 1 {
		mins = 5
	}
	c.mu.Lock()
	c.idleMins = mins
	c.mu.Unlock()
}

// RunningAppIDs returns app IDs that currently have at least one live process path.
func (c *Collector) RunningAppIDs() map[int64]bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make(map[int64]bool, len(c.appPaths))
	for id, paths := range c.appPaths {
		if len(paths) > 0 {
			out[id] = true
		}
	}
	return out
}
