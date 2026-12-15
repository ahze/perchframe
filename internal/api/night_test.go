package api

import (
	"testing"
	"time"

	"github.com/ahze/perchframe/internal/weather"
)

func TestResolveNightWindow(t *testing.T) {
	winter := weather.Info{Available: true, Sunrise: "7:21 AM", Sunset: "4:48 PM"}
	summer := weather.Info{Available: true, Sunrise: "5:30 AM", Sunset: "8:45 PM"}

	t.Run("winter sunset +1h clamped not before 9pm, sunrise +1h clamped not before 9am", func(t *testing.T) {
		fp := FrameProfile{
			NightMode:          "sun",
			SunsetOffsetMin:    60,
			SunriseOffsetMin:   60,
			NightDimNotBefore:  "21:00",
			NightWakeNotBefore: "09:00",
		}
		dim, wake, active := resolveNightWindow(fp, winter)
		if !active || dim != 21*60 || wake != 9*60 {
			t.Fatalf("got dim=%d wake=%d active=%v; want 1260/540/true", dim, wake, active)
		}
		// At 7:00 PM winter: still awake because of not_before 9pm
		if isFrameNightNow(time.Date(2026, 12, 15, 19, 0, 0, 0, time.Local), fp, winter) {
			t.Fatalf("expected awake at 19:00 when dim_not_before=21:00")
		}
		// At 8:30 AM: still asleep because wake_not_before=09:00
		if !isFrameNightNow(time.Date(2026, 12, 15, 8, 30, 0, 0, time.Local), fp, winter) {
			t.Fatalf("expected asleep at 08:30 when wake_not_before=09:00")
		}
		// At 9:05 AM: awake
		if isFrameNightNow(time.Date(2026, 12, 15, 9, 5, 0, 0, time.Local), fp, winter) {
			t.Fatalf("expected awake at 09:05")
		}
	})

	t.Run("summer sunset +1h passes 9pm floor, clamped by 9:30pm ceiling", func(t *testing.T) {
		fp := FrameProfile{
			NightMode:          "sun",
			SunsetOffsetMin:    60, // 8:45 PM + 1h = 9:45 PM
			SunriseOffsetMin:   60, // 5:30 AM + 1h = 6:30 AM
			NightDimNotBefore:  "21:00",
			NightDimNotAfter:   "21:30",
			NightWakeNotBefore: "09:00",
		}
		dim, wake, active := resolveNightWindow(fp, summer)
		if !active || dim != 21*60+30 || wake != 9*60 {
			t.Fatalf("got dim=%d wake=%d active=%v; want 1290/540/true", dim, wake, active)
		}
	})

	t.Run("mixed fixed dim and solar wake with floor", func(t *testing.T) {
		fp := FrameProfile{
			NightMode:          "sun",
			NightDimKind:       "fixed",
			NightStart:         22,
			NightWakeKind:      "sun",
			SunriseOffsetMin:   120, // 7:21 AM + 2h = 9:21 AM
			NightWakeNotBefore: "09:00",
		}
		dim, wake, active := resolveNightWindow(fp, winter)
		if !active || dim != 22*60 || wake != 9*60+21 {
			t.Fatalf("got dim=%d wake=%d active=%v; want 1320/561/true", dim, wake, active)
		}
	})

	t.Run("off mode disables schedule", func(t *testing.T) {
		fp := FrameProfile{NightMode: "off", NightStart: 21, NightEnd: 7}
		if _, _, active := resolveNightWindow(fp, winter); active {
			t.Fatalf("expected inactive for off mode")
		}
	})
}
