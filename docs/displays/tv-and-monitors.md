# TVs & Wall Monitors

PerchFrame works cleanly on living-room TVs, Raspberry Pi monitors, and mini-PC wall displays.

## Recommended Frame Settings

Create a dedicated frame profile under **Yard → Frames → + Add Frame → Live Display** (e.g., *Living Room TV*) and configure:

- **UI Scale:** `115%` or `130%` — enlarges captions, weather pills, and field notes for across-the-room reading.
- **TV Art Mode (Museum Mat):** `Framed Mat` — adds a gallery mat border and subtle shadow around the display so it looks like framed wall art.
- **Non-Touch Kiosk (Hide Dock):** `Hide` — hides the bottom navigation bar for a clean frameless canvas (a subtle corner reveal button stays available if you plug in a mouse or remote).
- **Display Lock (Guest Safe):** `Locked` — hides Yard settings on the TV.
- **Night Schedule:** `Scheduled` (`Sunset–Sunrise` with optional `not before` / `not after` bounds) — dims to the Starry Night Clock automatically after dusk.

## Chromium Kiosk Command (Linux / Raspberry Pi)

```sh
chromium --kiosk --noerrdialogs --disable-infobars --autoplay-policy=no-user-gesture-required \
  "http://perchframe.lan:8082/?frame=living-room-tv"
```

Pair the TV once, then control its active view, Wake/Night state, Reel slides, and artwork rotation remotely from your phone under **Yard → Today** and **Yard → Frames**.
