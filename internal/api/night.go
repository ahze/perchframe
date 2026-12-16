package api

import (
	"fmt"
	"strings"
	"time"

	"github.com/ahze/perchframe/internal/weather"
)

func normalizeHHMM(raw string) string {
	m, ok := parseHHMM(raw)
	if !ok {
		return ""
	}
	return fmt.Sprintf("%02d:%02d", m/60, m%60)
}

func parseHHMM(raw string) (int, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0, false
	}
	t, err := time.Parse("15:04", s)
	if err != nil {
		return 0, false
	}
	return t.Hour()*60 + t.Minute(), true
}

func effectiveNightDimKind(fp FrameProfile) string {
	if fp.NightDimKind == "sun" || fp.NightDimKind == "fixed" {
		return fp.NightDimKind
	}
	if fp.NightMode == "sun" {
		return "sun"
	}
	return "fixed"
}

func effectiveNightWakeKind(fp FrameProfile) string {
	if fp.NightWakeKind == "sun" || fp.NightWakeKind == "fixed" {
		return fp.NightWakeKind
	}
	if fp.NightMode == "sun" {
		return "sun"
	}
	return "fixed"
}

func frameUsesSun(fp FrameProfile) bool {
	if fp.NightMode == "off" {
		return false
	}
	return effectiveNightDimKind(fp) == "sun" || effectiveNightWakeKind(fp) == "sun"
}

// resolveNightWindow resolves a frame's dim and wake times in minutes since
// midnight [0, 1440). It supports mixing solar (sunset/sunrise + offset) with
// fixed times, plus optional not-before / not-after bounds on solar times.
func resolveNightWindow(fp FrameProfile, w weather.Info) (dimMin, wakeMin int, active bool) {
	if fp.NightMode == "off" {
		return 0, 0, false
	}

	dimKind := effectiveNightDimKind(fp)
	wakeKind := effectiveNightWakeKind(fp)

	if dimKind == "sun" {
		if w.Available {
			if ss, ok := parseClockMinutes(w.Sunset); ok {
				if ss < 360 {
					ss += 1440
				}
				raw := ss + fp.SunsetOffsetMin
				minM, hasMin := parseHHMM(fp.NightDimNotBefore)
				if hasMin && minM < 360 {
					minM += 1440
				}
				maxM, hasMax := parseHHMM(fp.NightDimNotAfter)
				if hasMax && maxM < 360 {
					maxM += 1440
				}
				if hasMin && hasMax && minM > maxM {
					minM, maxM = maxM, minM
				}
				if hasMin && raw < minM {
					raw = minM
				}
				if hasMax && raw > maxM {
					raw = maxM
				}
				dimMin = ((raw % 1440) + 1440) % 1440
			} else {
				dimMin = 21 * 60
			}
		} else {
			dimMin = 21 * 60
		}
	} else {
		dimMin = ((fp.NightStart*60)%1440 + 1440) % 1440
	}

	if wakeKind == "sun" {
		if w.Available {
			if sr, ok := parseClockMinutes(w.Sunrise); ok {
				raw := sr + fp.SunriseOffsetMin
				minM, hasMin := parseHHMM(fp.NightWakeNotBefore)
				maxM, hasMax := parseHHMM(fp.NightWakeNotAfter)
				if hasMin && hasMax && minM > maxM {
					minM, maxM = maxM, minM
				}
				if hasMin && raw < minM {
					raw = minM
				}
				if hasMax && raw > maxM {
					raw = maxM
				}
				wakeMin = ((raw % 1440) + 1440) % 1440
			} else {
				wakeMin = 6 * 60
			}
		} else {
			wakeMin = 6 * 60
		}
	} else {
		wakeMin = ((fp.NightEnd*60)%1440 + 1440) % 1440
	}

	if dimMin == wakeMin {
		return dimMin, wakeMin, false
	}
	return dimMin, wakeMin, true
}

func isFrameNightNow(now time.Time, fp FrameProfile, w weather.Info) bool {
	dimMin, wakeMin, active := resolveNightWindow(fp, w)
	if !active {
		return false
	}
	cur := now.Hour()*60 + now.Minute()
	if dimMin > wakeMin {
		return cur >= dimMin || cur < wakeMin
	}
	return cur >= dimMin && cur < wakeMin
}
