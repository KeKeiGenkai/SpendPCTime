package appcanon

import "testing"

func TestKeyMerges64Variant(t *testing.T) {
	a := Key(`C:\Games\Foo\game.exe`)
	b := Key(`C:\Games\Foo\game64.exe`)
	if a != b {
		t.Fatalf("expected same key, got %q vs %q", a, b)
	}
	c := Key(`C:\Games\Bar\game.exe`)
	if a == c {
		t.Fatal("different folders must not merge")
	}
}

func TestKeyDifferentGames(t *testing.T) {
	a := Key(`C:\Games\Foo\shooter.exe`)
	b := Key(`C:\Games\Foo\rpg.exe`)
	if a == b {
		t.Fatal("different basenames must not merge")
	}
}
