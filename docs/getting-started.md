# Getting Started with PerchFrame

PerchFrame turns live backyard bird sightings into a calm, gallery-grade display on repurposed Android picture frames, tablets, TVs, and e-ink panels.

## 1. Run PerchFrame

### Container (Podman / Docker)

```sh
podman run -d --name perchframe \
  -p 8082:8082 \
  -v perchframe-data:/data \
  -e PERCHFRAME_BIRDNET_URL=http://birdnet-go:8080 \
  ghcr.io/daemonless/perchframe:latest
```

### Single Static Binary (FreeBSD / Linux)

```sh
make build
./perchframed -birdnet-url http://127.0.0.1:8080
```

## 2. Choose Your Bird Source

Open `http://<your-host>:8082` in any browser to run the 4-step Setup Wizard:

| Source | Example URL | Notes |
| :--- | :--- | :--- |
| **BirdNET-Go** | `http://192.168.1.50:8080` | Full two-way support: live SSE arrivals, audio clip playback, Verify/Dismiss, and automatic weather/sunrise location. |
| **BirdNET-Pi** | `birdnetpi://birdnetpi.local` | Polls BirdNET-Pi JSON detection endpoints automatically. |
| **BirdWeather** | `birdweather://12345` | Connects to any public BirdWeather station ID (including PUC / Haikubox). |
| **Demo Yard** | `birdweather://demo` | Zero-hardware preview mode so you can explore PerchFrame immediately. |

## 3. Pair Your First Display

1. Go to **Yard → Frames** and click **+ Add Frame** (e.g., *Kitchen Counter*).
2. Tap **QR** and scan the code from your tablet or phone — or paste the Frame URL (`http://<host>:8082/?frame=kitchen-counter`) into your kiosk browser.
3. Choose your preferred theme (**Dark Gallery** or **Museum Paper**) and drag-and-drop your 4 art packs (**PaperBIRB**, **Classic Cuts**, **Inky Plates**, **HD Photos**).
4. Set **Night Schedule** to **Sunset–Sunrise** so the display dims automatically at local dusk and wakes at dawn.

## Next Steps

- [Android Photo Frames & Tablets (Onn, Fire, Lenovo)](displays/android-frames.md)
- [E-Ink Displays (TRMNL, Inky, Kindle, ESP32)](displays/eink-and-trmnl.md)
- [TVs & Wall Monitors](displays/tv-and-monitors.md)
- [Integrations (Frigate, Home Assistant, Alerts, Webhooks)](integrations.md)
- [Access Control & Guest-Safe Display Lock](security.md)
