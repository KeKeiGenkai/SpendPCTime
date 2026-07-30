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
	}
	for _, tc := range cases {
		if got := ShouldAutoHide(tc.name); got != tc.want {
			t.Fatalf("%s: got %v want %v", tc.name, got, tc.want)
		}
	}
}
