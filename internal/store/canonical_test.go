package store_test

import (
	"context"
	"path/filepath"
	"testing"

	"SpendPCTime/internal/store"
)

func TestCanonicalMerges64Variant(t *testing.T) {
	st, err := store.OpenSQLite(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ctx := context.Background()

	a, err := st.UpsertApp(ctx, `C:\Games\Foo\game.exe`, "game.exe")
	if err != nil {
		t.Fatal(err)
	}
	b, err := st.UpsertApp(ctx, `C:\Games\Foo\game64.exe`, "game64.exe")
	if err != nil {
		t.Fatal(err)
	}
	if a.ID != b.ID {
		t.Fatalf("expected same app id, got %d and %d", a.ID, b.ID)
	}
}
