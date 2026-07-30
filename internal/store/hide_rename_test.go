package store_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"SpendPCTime/internal/store"
)

func TestAutoHideOnUpsert(t *testing.T) {
	st, err := store.OpenSQLite(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ctx := context.Background()

	noiseApp, err := st.UpsertApp(ctx, `C:\Windows\System32\GamingServices.exe`, "GamingServices.exe")
	if err != nil {
		t.Fatal(err)
	}
	if !noiseApp.Hidden {
		t.Fatal("GamingServices should be auto-hidden")
	}

	userApp, err := st.UpsertApp(ctx, `C:\Games\MyGame.exe`, "MyGame.exe")
	if err != nil {
		t.Fatal(err)
	}
	if userApp.Hidden {
		t.Fatal("MyGame should not be auto-hidden")
	}
}

func TestHiddenExcludedFromDayStats(t *testing.T) {
	st, err := store.OpenSQLite(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ctx := context.Background()
	day := store.DayString(time.Now())

	visible, _ := st.UpsertApp(ctx, `C:\a\visible.exe`, "visible.exe")
	hidden, _ := st.UpsertApp(ctx, `C:\a\hidden.exe`, "hidden.exe")
	_ = st.SetHidden(ctx, hidden.ID, true)
	_ = st.AddUsageBatch(ctx, []store.UsageDelta{
		{AppID: visible.ID, Day: day, Hour: 1, ActiveSeconds: 10},
		{AppID: hidden.ID, Day: day, Hour: 1, ActiveSeconds: 99},
	})

	stats, err := st.GetDayStats(ctx, day)
	if err != nil {
		t.Fatal(err)
	}
	if len(stats.Apps) != 1 || stats.Apps[0].AppID != visible.ID {
		t.Fatalf("expected only visible app in day stats, got %+v", stats.Apps)
	}

	listHidden, err := st.ListApps(ctx, store.ListAppsOpts{OnlyHidden: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(listHidden) != 1 || listHidden[0].ID != hidden.ID {
		t.Fatalf("expected hidden list: %+v", listHidden)
	}
}

func TestRenamePersistsAcrossUpsert(t *testing.T) {
	st, err := store.OpenSQLite(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ctx := context.Background()
	app, _ := st.UpsertApp(ctx, `C:\a\game.exe`, "game.exe")
	if err := st.RenameApp(ctx, app.ID, "Моя игра"); err != nil {
		t.Fatal(err)
	}
	again, err := st.UpsertApp(ctx, `C:\a\game.exe`, "game.exe")
	if err != nil {
		t.Fatal(err)
	}
	if again.DisplayName != "Моя игра" || !again.Renamed {
		t.Fatalf("rename lost: %+v", again)
	}
}
