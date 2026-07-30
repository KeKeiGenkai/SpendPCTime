package store

import (
	"testing"
	"time"
)

func TestBuildUsageSegmentsSkipsOfflineGaps(t *testing.T) {
	dayStart := time.Date(2026, 7, 30, 0, 0, 0, 0, time.Local)
	hours := make([]HourBucket, 24)
	for i := range hours {
		hours[i].Hour = i
	}
	// Active morning 9-10 and evening 18-19, nothing while "PC off" midday.
	hours[9].ActiveSeconds = 1800
	hours[9].IdleSeconds = 600
	hours[18].ActiveSeconds = 1200
	hours[18].IdleSeconds = 0

	apps := []AppDayStat{{
		AppID: 1, ExePath: `C:\a.exe`, DisplayName: "a", Hours: hours,
	}}
	segs := buildUsageSegments(apps, dayStart)
	if len(segs) != 2 {
		t.Fatalf("want 2 segments (gap in between), got %d", len(segs))
	}
	if segs[0].EndUnix-segs[0].StartUnix > 3600+1 {
		t.Fatalf("first segment too long: %d sec", segs[0].EndUnix-segs[0].StartUnix)
	}
	if segs[0].ActiveSecs != 1800 || segs[0].IdleSecs != 600 {
		t.Fatalf("unexpected first totals: %+v", segs[0])
	}
}
