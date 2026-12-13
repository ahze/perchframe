# TVs & Wall Monitors

PerchFrame works cleanly on living-room TVs, Raspberry Pi monitors, and mini-PC wall displays.

## Recommended Frame Settings

Create a dedicated frame profile under **Yard → Frames → + Add Frame** (e.g., *Living Room TV*) and enable:

- **TV Art Mode (Museum Mat):** `Framed Mat` — adds a subtle gallery mat border and shadow around Gallery view so it looks like framed wall art.
- **Non-Touch Kiosk (Hide Dock):** `Hide` — hides the bottom navigation bar for a clean frameless canvas (a subtle `•••` button stays available if you ever plug in a mouse).
- **Display Lock (Guest Safe):** `Locked` — hides Yard settings on the TV.
- **Night Schedule:** `Sunset–Sunrise` — switches to the ultra-dim night clock automatically after dusk.

## Chromium Kiosk Command (Linux / Raspberry Pi)

```sh
chromium --kiosk --noerrdialogs --disable-infobars --autoplay-policy=no-user-gesture-required \
  "http://perchframe.lan:8082/?frame=living-room-tv"
```

Pair the TV once, then control its active view, art pack rotation, and night mode remotely from your phone under **Yard → Overview**.
