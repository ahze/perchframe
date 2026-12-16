package api

import (
	"testing"
	"time"

	"github.com/ahze/perchframe/internal/media"
	"github.com/ahze/perchframe/internal/weather"
	"github.com/ahze/perchframe/internal/widgets"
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

func TestPreserveRememberedFrameSettings(t *testing.T) {
	customReel := &widgets.FrameLayout{
		Cols: 12,
		Rows: 8,
		Slides: []widgets.Slide{
			{ID: "alysia-1", Name: "Alysia Custom", DurationSec: 45, Tiles: []widgets.Tile{{ID: "t1", Type: "bird_hero", X: 0, Y: 0, W: 12, H: 8}}},
		},
	}
	defaultReel := widgets.DefaultLiveLayout()

	// 1. Start with Alysia's own custom Reel, Inky Plates art, 115% UI Scale, and Slate theme
	saved := FrameProfile{
		ID:            "frame-fdb358",
		Name:          "Alysia",
		Theme:         "slate",
		UIScale:       115,
		MediaStyle:    media.StyleIllustrated,
		MediaMode:     "priority",
		MediaPriority: []media.Style{media.StyleIllustrated},
		PropsMode:     "off",
		Layout:        customReel,
	}

	// 2. Toggle Follow Default ON (client sends SyncFrom="default" along with current payload)
	followPayload := saved
	followPayload.SyncFrom = "default"
	saved = preserveRememberedFrameSettings(saved, followPayload)

	// 3. While following Default, client edits Theme to "dusk" (payload carries Default's effective reel/art)
	editWhileLinked := saved
	editWhileLinked.Theme = "dusk"
	editWhileLinked.Layout = defaultReel
	editWhileLinked.MediaStyle = media.StylePaperBIRB
	editWhileLinked.MediaMode = "random"
	editWhileLinked.MediaPriority = []media.Style{media.StylePaperBIRB, media.StylePhoto}
	saved = preserveRememberedFrameSettings(saved, editWhileLinked)

	// 4. Toggle back to Custom (client sends SyncFrom="" while payload still carries Default's effective reel/art)
	unlinkPayload := editWhileLinked
	unlinkPayload.SyncFrom = ""
	saved = preserveRememberedFrameSettings(saved, unlinkPayload)

	if saved.UIScale != 115 || saved.Theme != "dusk" {
		t.Fatalf("lost room preferences across toggle: ui_scale=%d theme=%q", saved.UIScale, saved.Theme)
	}
	if saved.Layout == nil || len(saved.Layout.Slides) != 1 || saved.Layout.Slides[0].ID != "alysia-1" {
		t.Fatalf("lost remembered custom reel across Follow Default -> Custom toggle: %+v", saved.Layout)
	}
	if len(saved.MediaPriority) != 1 || saved.MediaPriority[0] != media.StyleIllustrated || saved.MediaMode != "priority" {
		t.Fatalf("lost remembered custom artwork across toggle: priority=%v mode=%q", saved.MediaPriority, saved.MediaMode)
	}

	// 5. Toggle Follow Yard (InheritArtwork) ON then OFF — custom Inky Plates artwork must come back
	followYard := saved
	followYard.InheritArtwork = true
	followYard.MediaPriority = []media.Style{media.StylePaperBIRB, media.StylePhoto}
	followYard.MediaMode = "rotate"
	saved = preserveRememberedFrameSettings(saved, followYard)

	unfollowYard := followYard
	unfollowYard.InheritArtwork = false
	saved = preserveRememberedFrameSettings(saved, unfollowYard)
	if len(saved.MediaPriority) != 1 || saved.MediaPriority[0] != media.StyleIllustrated || saved.MediaMode != "priority" {
		t.Fatalf("lost remembered custom artwork across Follow Yard -> Custom toggle: priority=%v mode=%q", saved.MediaPriority, saved.MediaMode)
	}
}
