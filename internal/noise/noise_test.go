package noise

import "testing"

func TestShouldAutoHide(t *testing.T) {
	cases := []struct {
		name string
		want bool
	}{
		{"GamingServices.exe", true},
		{"RtkAudUService64.exe", true},
		{"winws.exe", true},
		{"sppsvc.exe", true},
		{"Discord.exe", false},
		{"chrome.exe", false},
		{"MyGame.exe", false},
		{"SomeTelemetryHelper.exe", true},
		{"MyCoolApp.exe", false},
		{"cmd.exe", true},
		{"powershell.exe", true},
		{"go.exe", true},
		{"Cursor.exe", false},
		{"goland64.exe", false},
	}
	for _, tc := range cases {
		if got := ShouldAutoHide(tc.name); got != tc.want {
			t.Fatalf("%s: got %v want %v", tc.name, got, tc.want)
		}
	}
}

func TestHardIgnore(t *testing.T) {
	if !HardIgnore("go.exe") {
		t.Fatal("go.exe should be hard-ignored")
	}
	if HardIgnore("Discord.exe") {
		t.Fatal("Discord should not be hard-ignored")
	}
	if !HardIgnore(`C:\Windows\System32\cmd.exe`) {
		t.Fatal("system32 cmd should be hard-ignored")
	}
}
