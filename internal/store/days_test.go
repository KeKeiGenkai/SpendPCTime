package store

import (
	"context"
	"path/filepath"
	"testing"
)

func TestListDaysWithUsage(t *testing.T) {
	dir := t.TempDir()
	st, err := OpenSQLite(filepath.Join(dir, "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ctx := context.Background()

	app, err := st.UpsertApp(ctx, `C:\Games\a.exe`, "a")
	if err != nil {
		t.Fatal(err)
	}
	_ = st.AddUsage(ctx, app.ID, "2026-07-28", 10, 60, 0)
	_ = st.AddUsage(ctx, app.ID, "2026-07-30", 12, 30, 0)

	days, err := st.ListDaysWithUsage(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(days) != 2 || days[0] != "2026-07-28" || days[1] != "2026-07-30" {
		t.Fatalf("unexpected days: %#v", days)
	}
}
