package ui

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"SpendPCTime/internal/collector"
	"SpendPCTime/internal/i18n"
	"SpendPCTime/internal/idle"
	"SpendPCTime/internal/store"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

func newTestUI(t *testing.T) (*AppUI, store.Store, func()) {
	t.Helper()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")
	st, err := store.OpenSQLite(dbPath)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	a := test.NewApp()
	ui := &AppUI{
		fyneApp:  a,
		store:    st,
		ctx:      ctx,
		cancel:   cancel,
		exePath:  "SpendPCTime.exe",
		page:     "today",
		day:      store.DayString(time.Now()),
		settings: store.DefaultSettings(),
		overlays: map[int64]fyne.Window{},
	}
	ui.settings.OnboardingDone = true
	i18n.Set("ru")

	ui.win = a.NewWindow("SpendPCTime")
	ui.win.Resize(fyne.NewSize(1100, 720))
	ui.collector = collector.New(st, idle.New(), ui.exePath)
	ui.buildShell()
	ui.showPage("today")

	cleanup := func() {
		cancel()
		_ = st.Close()
		a.Quit()
	}
	return ui, st, cleanup
}

func contentIsLoading(ui *AppUI) bool {
	if ui.content == nil || len(ui.content.Objects) == 0 {
		return true
	}
	center, ok := ui.content.Objects[0].(*fyne.Container)
	if !ok {
		return false
	}
	// Center layout wraps the loading label
	for _, obj := range center.Objects {
		if label, ok := obj.(*widget.Label); ok && label.Text == "…" {
			return true
		}
	}
	if label, ok := ui.content.Objects[0].(*widget.Label); ok && label.Text == "…" {
		return true
	}
	return false
}

func pageHasMeaningfulContent(ui *AppUI) bool {
	if contentIsLoading(ui) {
		return false
	}
	if len(ui.content.Objects) == 0 || ui.content.Objects[0] == nil {
		return false
	}
	return true
}

func TestNavigationDoesNotStickOnLoading(t *testing.T) {
	ui, _, cleanup := newTestUI(t)
	defer cleanup()

	pages := []string{"today", "settings", "apps", "today", "settings", "today"}
	for _, page := range pages {
		ui.showPage(page)
		if contentIsLoading(ui) {
			t.Fatalf("page %q stuck on loading placeholder", page)
		}
		if !pageHasMeaningfulContent(ui) {
			t.Fatalf("page %q has empty content", page)
		}
		if ui.page != page {
			t.Fatalf("expected page %q, got %q", page, ui.page)
		}
	}
}

func TestSettingsToggleThenToday(t *testing.T) {
	ui, _, cleanup := newTestUI(t)
	defer cleanup()

	ui.showPage("settings")
	if contentIsLoading(ui) {
		t.Fatal("settings stuck on loading")
	}

	// Mimic: user toggles something without saving, then goes to Today.
	ui.showPage("today")
	if contentIsLoading(ui) {
		t.Fatal("today stuck on loading after settings")
	}
	if !pageHasMeaningfulContent(ui) {
		t.Fatal("today empty after settings")
	}
}

func TestNavButtonsSwitchPages(t *testing.T) {
	ui, _, cleanup := newTestUI(t)
	defer cleanup()

	test.Tap(ui.navSettings)
	if ui.page != "settings" || contentIsLoading(ui) {
		t.Fatalf("settings via nav failed: page=%s loading=%v", ui.page, contentIsLoading(ui))
	}

	test.Tap(ui.navToday)
	if ui.page != "today" || contentIsLoading(ui) {
		t.Fatalf("today via nav failed: page=%s loading=%v", ui.page, contentIsLoading(ui))
	}

	test.Tap(ui.navApps)
	if ui.page != "apps" || contentIsLoading(ui) {
		t.Fatalf("apps via nav failed: page=%s loading=%v", ui.page, contentIsLoading(ui))
	}

	test.Tap(ui.navToday)
	if ui.page != "today" || contentIsLoading(ui) {
		t.Fatalf("today again via nav failed: page=%s loading=%v", ui.page, contentIsLoading(ui))
	}
}

func TestConcurrentStatsUnderWriteLoad(t *testing.T) {
	ui, st, cleanup := newTestUI(t)
	defer cleanup()

	app, err := st.UpsertApp(ui.ctx, `C:\Games\test.exe`, "test.exe")
	if err != nil {
		t.Fatal(err)
	}
	day := store.DayString(time.Now())

	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < 200; i++ {
			_ = st.AddUsageBatch(ui.ctx, []store.UsageDelta{{
				AppID: app.ID, Day: day, Hour: 12, ActiveSeconds: 1, IdleSeconds: 0,
			}})
		}
	}()

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := st.GetDayStats(ui.ctx, day); err != nil {
			t.Fatalf("GetDayStats failed under load: %v", err)
		}
		ui.showPage("today")
		if contentIsLoading(ui) {
			t.Fatal("UI stuck on loading under write load")
		}
		ui.showPage("settings")
		if contentIsLoading(ui) {
			t.Fatal("settings stuck on loading under write load")
		}
	}
	<-done
}
