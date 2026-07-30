package ui

import (
	"image/color"
	"testing"
)

func TestPackTimelineLanesKeepsSameAppTogether(t *testing.T) {
	segs := []uiTimelineSeg{
		{appID: 1, displayName: "Cursor", startMin: 0, endMin: 180, color: color.NRGBA{}},
		{appID: 2, displayName: "Chrome", startMin: 200, endMin: 400, color: color.NRGBA{}},
		{appID: 1, displayName: "Cursor", startMin: 720, endMin: 900, color: color.NRGBA{}},
		{appID: 3, displayName: "Discord", startMin: 100, endMin: 150, color: color.NRGBA{}},
	}
	lanes := packTimelineLanes(segs)
	// Cursor's two segments must share one lane.
	cursorLane := -1
	for i, lane := range lanes {
		count := 0
		for _, s := range lane {
			if s.appID == 1 {
				count++
			}
		}
		if count > 0 {
			if cursorLane >= 0 && cursorLane != i {
				t.Fatalf("Cursor split across lanes %d and %d", cursorLane, i)
			}
			cursorLane = i
			if count != 2 {
				t.Fatalf("want both Cursor segments on one lane, got %d", count)
			}
		}
	}
	if cursorLane < 0 {
		t.Fatal("Cursor missing")
	}
	// Discord (100-150) overlaps Cursor (0-180), so not on Cursor lane.
	for _, s := range lanes[cursorLane] {
		if s.appID == 3 {
			t.Fatal("Discord overlaps Cursor and must not share that lane")
		}
	}
	// Chrome (200-400) does not overlap Cursor segments → may share Cursor lane.
	foundChromeWithCursor := false
	for _, s := range lanes[cursorLane] {
		if s.appID == 2 {
			foundChromeWithCursor = true
		}
	}
	if !foundChromeWithCursor {
		// Still OK if packed elsewhere, but preferred share — assert at least valid packing.
		ok := false
		for _, lane := range lanes {
			for _, s := range lane {
				if s.appID == 2 {
					ok = true
				}
			}
		}
		if !ok {
			t.Fatal("Chrome missing")
		}
	}
}
