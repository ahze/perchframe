# TVs & Wall Monitors

PerchFrame runs on living-room TVs, Raspberry Pi monitors, and mini-PC wall displays.

## Recommended Frame Settings

Create a dedicated frame profile under **Yard → Frames → + Add Frame → Live Display** (e.g., *Living Room TV*) and configure:

- **UI Scale:** `115%` or `130%`. Enlarges captions, weather pills, and field notes for across-the-room reading.
- **TV Art Mode (Museum Mat):** `Framed Mat`. Adds a mat border and subtle shadow around the display.
- **Non-Touch Kiosk (Hide Dock):** `Hide`. Hides the bottom navigation bar for a frameless layout (a corner reveal button stays available if you plug in a mouse or remote).
- **Display Lock (Guest Safe):** `Locked`. Hides Yard settings on the TV.
- **Night Schedule:** `Scheduled` (`Sunset–Sunrise` with optional `not before` / `not after` bounds). Dims to the Starry Night Clock automatically after dusk.

## Chromium Kiosk Command (Linux / Raspberry Pi)

```sh
chromium --kiosk --noerrdialogs --disable-infobars --autoplay-policy=no-user-gesture-required \
  "http://perchframe.lan:8082/?frame=living-room-tv"
```

Pair the TV once, then control its active view, Wake/Night state, Reel slides, and artwork rotation remotely from your phone under **Yard → Today** and **Yard → Frames**.
