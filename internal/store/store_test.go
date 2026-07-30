package store_test

import (
	"context"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"SpendPCTime/internal/store"
)

func TestGetDayStatsUnderConcurrentWrites(t *testing.T) {
	st, err := store.OpenSQLite(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	ctx := context.Background()
	app, err := st.UpsertApp(ctx, `C:\a\app.exe`, "app.exe")
	if err != nil {
		t.Fatal(err)
	}
	day := store.DayString(time.Now())
	_, _ = st.SaveNote(ctx, store.SaveNoteInput{AppID: app.ID, Day: day, Comment: "x"})

	var wg sync.WaitGroup
	errCh := make(chan error, 8)
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				if err := st.AddUsageBatch(ctx, []store.UsageDelta{{
					AppID: app.ID, Day: day, Hour: j % 24, ActiveSeconds: 1,
				}}); err != nil {
					errCh <- err
					return
				}
			}
		}()
	}
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				if _, err := st.GetDayStats(ctx, day); err != nil {
					errCh <- err
					return
				}
			}
		}()
	}

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(15 * time.Second):
		t.Fatal("timed out — possible SQLite deadlock")
	case err := <-errCh:
		t.Fatal(err)
	}

	stats, err := st.GetDayStats(ctx, day)
	if err != nil {
		t.Fatal(err)
	}
	if len(stats.Apps) == 0 {
		t.Fatal("expected app stats")
	}
	if stats.Apps[0].LastNote == nil || stats.Apps[0].LastNote.Comment != "x" {
		t.Fatal("expected last note to be loaded without deadlock")
	}
}

func TestGetDayStatsWithNotesDoesNotDeadlock(t *testing.T) {
	st, err := store.OpenSQLite(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ctx := context.Background()
	app, err := st.UpsertApp(ctx, `C:\b\game.exe`, "game.exe")
	if err != nil {
		t.Fatal(err)
	}
	day := store.DayString(time.Now())
	_ = st.AddUsageBatch(ctx, []store.UsageDelta{{AppID: app.ID, Day: day, Hour: 10, ActiveSeconds: 5}})
	temps, _ := st.ListTemplates(ctx)
	var tid *int64
	if len(temps) > 0 {
		id := temps[0].ID
		tid = &id
	}
	_, _ = st.SaveNote(ctx, store.SaveNoteInput{AppID: app.ID, Day: day, TemplateID: tid, Comment: "зря"})

	done := make(chan error, 1)
	go func() {
		_, err := st.GetDayStats(ctx, day)
		done <- err
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("GetDayStats deadlocked when loading notes/templates")
	}
}

func TestSettingsRoundTrip(t *testing.T) {
	st, err := store.OpenSQLite(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ctx := context.Background()

	s := store.DefaultSettings()
	s.Autostart = true
	s.Language = "en"
	s.OnboardingDone = true
	if err := st.SaveSettings(ctx, s); err != nil {
		t.Fatal(err)
	}
	got, err := st.GetSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Autostart || got.Language != "en" || !got.OnboardingDone {
		t.Fatalf("unexpected settings: %+v", got)
	}
}
