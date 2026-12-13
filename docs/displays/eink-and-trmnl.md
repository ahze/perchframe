# E-Ink Displays (TRMNL, Inky, Kindle, ESP32)

PerchFrame includes a built-in pure-Go PNG snapshot compositor designed specifically for low-power e-ink panels that cannot run a live browser.

## Snapshot Endpoint

```text
GET http://<perchframe-host>:8082/api/render.png?w=800&h=480&theme=paper
```

| Parameter | Default | Description |
| :--- | :--- | :--- |
| `w` | `800` | Output width in pixels (`320`–`2560`) |
| `h` | `480` | Output height in pixels (`240`–`1600`) |
| `theme` | `paper` | `paper` (high-contrast cream/ink for e-ink) or `dark` |

The rendered PNG includes the latest visitor's artwork, species name, scientific name, confidence, today's call & species counts, and timestamp.

## TRMNL (800×480)

1. Create a **Private Plugin** (or Image Webhook) in TRMNL pointing to:
   ```text
   http://<perchframe-host>:8082/api/render.png?w=800&h=480&theme=paper
   ```
2. Set the refresh cadence to **15 minutes** (or trigger an instant refresh from Home Assistant when PerchFrame fires a Life-Bird webhook).

## Pimoroni Inky Impression (Raspberry Pi)

Run a simple cron job every 10 minutes on the Pi:

```python
import io, requests
from PIL import Image
from inky.auto import auto

display = auto()
w, h = display.resolution
resp = requests.get(
    f"http://perchframe.lan:8082/api/render.png?w={w}&h={h}&theme=paper",
    timeout=15,
)
img = Image.open(io.BytesIO(resp.content)).convert("RGB")
display.set_image(img)
display.show()
```

## Jailbroken Kindle / Kobo / ESP32

Fetch the PNG matching your panel's native resolution (for example `w=1072&h=1448&theme=paper` on a Kindle Paperwhite) and pass it straight to `eips -g` or your ESP32 HTTP image loader.
