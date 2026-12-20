# Access Control & Security

PerchFrame is **LAN-open by default** so first-run setup takes under two minutes. When you place frames in shared rooms (kitchen counter, living room TV) or want to protect hardware controls and webhook tokens, enable two optional layers:

## 1. Per-Frame Display Lock (Guest Safe)

Under **Yard → Frames → select frame → Display Lock**, switch to **Locked**.

- Hides the **Yard** tab from that physical frame's bottom navigation bar.
- Keeps **Gallery**, **Shadowbox**, **Field Journal**, **Species**, audio playback, and tap-to-wake 100% usable.
- You still manage that frame remotely from your own phone or laptop.

## 2. Optional Caretaker Passcode (PIN)

Under **Yard → Settings → Access Control & Security**, set a 4+ character passcode (or set `PERCHFRAME_ADMIN_PIN` in your container environment).

When a Caretaker Passcode is active:
- **Read-only yard views stay open:** **Today** (dawn chorus stats, weather, bird list) and **Badges** remain accessible without a passcode so family members and guests can browse visitors and unlocked badges, while **Frames**, **Frame Builder Studio**, and **Settings** are protected behind the Caretaker lock.
- **Salted hash storage:** Stored as a stretched salted SHA-256 hash in `<data_dir>/auth.json` (`0600`). `settings.json` and `frames/*.json` are also written with `0600` permissions. Plaintext passcodes are never saved or returned over the API.
- **30-day session cookie:** Unlock once on your phone or laptop (`HttpOnly; SameSite=Lax` HMAC-signed cookie). Brute-force attempts lock out for 2 minutes after 5 failures.
- **Guarded endpoints:** Settings (`POST /api/settings`), connection probes (`POST /api/probe`), frame creation/deletion/commands (`POST/DELETE /api/frames*`, native frame auto-registration), widget plugin installation/deletion (`POST/DELETE /api/widgets*`), Android screen brightness/sleep/volume controls (`POST /api/wallpanel/*`), alert tests (`POST /api/notify/test`), BirdNET-Go Verify/Dismiss actions, and tokenless `POST /api/ingest` all require an unlocked session.
- **Snapshot proxy hardening:** `/api/ingest/snapshot/{id}` only proxies URLs from the configured Frigate host, verifies a raster image (`image/jpeg`, `image/png`, `image/webp`, `image/gif`), and sets `X-Content-Type-Options: nosniff` + `Content-Security-Policy: sandbox`.
- **Automatic secret redaction:** Unauthenticated frames, SSE `/api/events` listeners, and guests never receive `ingest_token`, `alert_webhook_url`, Fully Kiosk URL passwords, or custom `widget.json` secret config keys / `Source.Headers` in `/api/state`, `/api/frames`, `/api/widgets`, or SSE broadcasts (and saving settings or Studio layouts preserves masked credentials without overwriting them).
- **Displays stay open:** Read-only views, live SSE updates for existing frames, `/api/render.png`, `/api/render.bmp`, `/api/setup`, `/api/display`, and `/api/summary` remain accessible so paired frames, E-Ink/TRMNL displays, and Home Assistant sensors continue working without interruption.
