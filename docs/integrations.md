# Integrations & Sources

Configure all integrations in the web UI under **Yard → Settings** (or via `PERCHFRAME_*` environment variables / CLI flags).

## Primary Bird Sources & Live Microphones (`go2rtc`)

PerchFrame supports four primary bird sources under **Yard → Settings → Primary Bird Source → Change Source (Setup)**:

- **BirdNET-Go (`http://<host>:8080`):** Recommended. Streams live detections over SSE, plays recorded call audio clips, supports Verify/Dismiss actions, and auto-reads latitude/longitude/timezone for Backyard Weather and `Sunset–Sunrise` schedules.
  - **Live Microphone Status:** PerchFrame automatically reads active USB/RTSP audio sources from BirdNET-Go (`/api/v2/settings`). If you also run a standalone `go2rtc` instance, pass `-go2rtc-url http://<host>:1984` (`PERCHFRAME_GO2RTC_URL`) to display live RTSP stream health on **Yard → Today**.
- **BirdNET-Pi (`birdnetpi://<host>` or `birdnetpi+https://<host>`):** Polls recent detections every 25s (no audio clip playback, Verify/Dismiss, or GPS coordinates — use `Custom` fixed night hours if you want overnight dimming).
- **BirdWeather (`birdweather://<station-id>`):** Pulls the latest 60 detections from any BirdWeather PUC or community station.
- **Demo Yard (`birdweather://demo`):** Built-in simulated detections and weather (also useful as a quiet base source if you run a push-only `POST /api/ingest` setup without BirdNET-Go).

## Frigate NVR (Feeder Camera Snapshots)

PerchFrame polls Frigate's `label=bird` events and proxies feeder camera snapshots through `/api/ingest/snapshot/<id>` so isolated display tablets do not need direct network access to Frigate.

1. Open **Yard → Settings → Frigate NVR** (or set `PERCHFRAME_FRIGATE_URL` / `PERCHFRAME_FRIGATE_CAMERAS`).
2. Enter your Frigate base URL (e.g., `http://frigate.lan:5000`).
3. Optionally restrict to specific cameras (e.g., `feeder_cam,deck_cam`).
4. Click **Save**.

If you run a bird classifier (such as Frigate+ or WhosAtMyFeeder) that sets Frigate `sub_label`, PerchFrame displays the classified species name automatically.

> **Viewing Feeder Camera Snapshots:** Camera snapshots replace stock wildlife photos whenever a frame (or Studio slide) is displaying the **HD Photos** artwork pack. If a frame is pinned only to `PaperBIRB` or `Inky Plates`, it continues rendering illustrated art for that species.

## Generic Webhook Ingest (`POST /api/ingest`)

Push bird sightings from Home Assistant, Bird Buddy bridges, Birdfy, Node-RED, or custom scripts. Set an optional secret token under **Yard → Settings → Webhook Ingest Token** (`PERCHFRAME_INGEST_TOKEN`) and pass it via `Authorization: Bearer <token>` or `X-PerchFrame-Token: <token>`:

```sh
curl -X POST http://perchframe.lan:8082/api/ingest \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_OPTIONAL_TOKEN" \
  -d '{
    "common_name": "Northern Cardinal",
    "scientific_name": "Cardinalis cardinalis",
    "species_code": "norcar",
    "confidence": 94,
    "source": "Feeder Cam",
    "external_id": "evt-123",
    "timestamp": "2026-05-10T08:15:00Z",
    "image_url": "http://frigate.lan:5000/api/events/123/snapshot.jpg"
  }'
```

- Ingested sightings are persisted to `<data_dir>/ingested.json`, deduplicated by `external_id`, merged into Gallery, Shadowbox, Journal, Species, E-Ink renders, and eBird CSV exports, and broadcast live to all connected frames.
- For SSRF protection, `image_url` is proxied only when **Frigate NVR** (`FrigateURL`) is configured and `image_url` matches the exact `host:port` of your Frigate server.

## Life-Bird & Uncommon Visitor Alerts

Under **Yard → Settings → Notifications** (`PERCHFRAME_ALERT_WEBHOOK_URL`), toggle **Life Birds** and/or **Uncommon** visitors, enter a target URL, and click **Test** / **Save**:

- **ntfy:** `https://ntfy.sh/my-backyard-birds`, `ntfy://ntfy.sh/my-backyard-birds`, or `http://ntfy.lan/birds`
- **Discord:** `https://discord.com/api/webhooks/...`
- **Home Assistant / Generic JSON:** Any `http://` or `https://` webhook URL

PerchFrame enforces a 6-hour per-species cooldown so repeat visits never spam your phone.

## Home Assistant REST Sensor

Add a lightweight sensor in `configuration.yaml` pointing at `GET /api/summary`:

```yaml
rest:
  - resource: http://perchframe.lan:8082/api/summary
    scan_interval: 60
    sensor:
      - name: "PerchFrame Last Bird"
        value_template: "{{ value_json.last_bird | default('Quiet') }}"
        json_attributes:
          - last_scientific
          - last_confidence
          - last_source
          - last_time
          - species_today
          - detections_today
          - life_list_count
          - frames_online
```

## Declarative `widget.json` Plugins (Frame Studio)

Extend the 12×8 Frame Builder Studio with custom JSON-driven widgets (weather stations, Home Assistant sensors, feeder battery gauges) without recompiling:
- Open **Studio → + Widget ▾**, paste a GitHub or raw `widget.json` URL into the bottom **Install** bar, and click **Install** (or drop `<DATA_DIR>/widgets/<widget-id>/widget.json` on disk).
- Any `config_fields` with `"type": "secret"` and `source.headers` templates (`"Authorization": "Bearer {{config.token}}"`) are evaluated server-side and automatically redacted from public `/api/state` and `/api/widgets` responses.

## eBird Export

Download your yard list in eBird Record Format CSV anytime from **Species → Export eBird CSV** or directly at:

```text
GET http://perchframe.lan:8082/api/export/ebird.csv?range=7d
```
