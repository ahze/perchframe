# Integrations

Configure all integrations under **Yard → Integrations** (or via `PERCHFRAME_*` environment variables).

## Frigate NVR (Feeder Camera Snapshots)

PerchFrame polls Frigate's `label=bird` events and automatically proxies real feeder camera snapshots through `/api/ingest/snapshot/<id>` so isolated display frames do not need direct network access to Frigate.

1. Open **Yard → Integrations → Frigate NVR**.
2. Enter your Frigate base URL (e.g., `http://frigate.lan:5000`).
3. Optionally restrict to specific cameras (e.g., `feeder_cam,deck_cam`).
4. Click **Save Integrations**.

If you run a bird classifier (such as Frigate+ or WhosAtMyFeeder) that sets Frigate `sub_label`, PerchFrame displays the classified species name automatically.

## Generic Webhook Ingest (`POST /api/ingest`)

Push bird sightings from Home Assistant, Bird Buddy bridges, Birdfy, Node-RED, or custom scripts:

```sh
curl -X POST http://perchframe.lan:8082/api/ingest \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_OPTIONAL_TOKEN" \
  -d '{
    "common_name": "Northern Cardinal",
    "scientific_name": "Cardinalis cardinalis",
    "confidence": 94,
    "source": "Feeder Cam",
    "image_url": "http://frigate.lan:5000/api/events/123/snapshot.jpg"
  }'
```

Ingested sightings are persisted to `<data_dir>/ingested.json`, merged into Gallery, Journal, and Species, and broadcast live to all connected frames.

## Life-Bird & Rare-Bird Alerts

Under **Yard → Integrations → Life-Bird & Rare-Bird Alerts**, enter any supported target URL and click **Test Alert**:

- **ntfy:** `https://ntfy.sh/my-backyard-birds` or `http://ntfy.lan/ntfy/birds`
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

## eBird Export

Download your yard list in eBird Record Format CSV anytime from **Species → Export eBird CSV** or directly at:

```text
GET http://perchframe.lan:8082/api/export/ebird.csv?range=7d
```
