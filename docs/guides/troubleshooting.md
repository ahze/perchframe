# Troubleshooting & FAQ

Quick fixes for the most common hardware, networking, and display setup questions.

---

## Android Photo Frames & WebUSB Flasher (`/flash/`)

### My Android frame doesn't show up in the browser USB popup
1. **Check the USB cable first:** Most cables bundled in digital photo frame boxes are **charge-only** (no data wires). Swap to a known data-capable USB-C (or Micro-USB) cable such as a phone sync or laptop cable.
2. **Confirm USB debugging / ADB Access is ON:**
   - **Onn 10.1" & Android Settings frames:** Swipe down twice from the top edge → tap **⚙ Settings → About tablet** → tap **Build number** 7 times → **System → Developer options → USB debugging ON**.
   - **Akimart, Aeezo, NexFoto, Pexar & newer Frameo builds:** Open **Frameo Settings → About** → toggle **Beta Program** ON → toggle **ADB Access** ON.
3. **Linux desktop `udev` permissions:** On Linux desktops, ensure your user has USB access (`sudo apt install android-sdk-platform-tools-common` on Debian/Ubuntu or `android-udev` on Fedora/Arch, then unplug and replug the cable).

### Browser says `"USB ADB interface is busy"`
Only one process on your computer can claim Android's USB debugging interface at a time. If `adb` or Android Studio is running in the background on your computer, close Android Studio or run:

```sh
adb kill-server
```

Then click **⚡ Connect & Flash Frame** again.

### Browser says WebUSB requires HTTPS on my local `http://<server>:8082/flash/`
Chrome, Edge, and Brave disable `navigator.usb` on plain `http://` LAN origins. `perchframed` includes built-in local HTTPS on the **exact same port** — click the **🔒 Switch to Local HTTPS** button in the banner on `/flash/`, click **Advanced → Proceed** once on the self-signed local certificate prompt, and WebUSB unlocks immediately (even with zero internet access).

> **Important:** Only use `https://<server>:8082/flash/` in your desktop browser for WebUSB flashing. For the **PerchFrame Server URL** on the Android frame itself, click **`+ Use This Server`** (which inserts `http://<server>:8082`) or leave it blank for mDNS auto-discovery so Android's WebView doesn't hit a self-signed TLS prompt.

### My Onn 10.1" Frameo has a bright LED glow on the back of the frame at night
On Walmart Onn 10.1" Ambient Light models, the rear LED strip is controlled in hardware by the physical **Power** button on the back of the frame. **Short-press** the rear power button to cycle the back LED strip (**Up / Down / Off**) until it turns off.

### My frame reboots randomly while plugged into my PC's USB port
A 10.1" IPS backlight + Wi-Fi draws `1.2–1.6A` peaks, while standard PC USB-A ports only supply `0.5–0.9A`. As soon as WebUSB flashing finishes (`~10 seconds`), unplug from your computer and power the frame from its included **5V / 2A wall adapter**.

### How do I open Frame Settings after hiding the top-left `⚙` gear icon?
Tap the **top-left corner of the screen 5 times** quickly (`within 1.5 seconds`) to open the native Frame Settings menu (**Find PerchFrame on Network**, **Change Server URL**, **Reload**, **Show/Hide Corner Gear**, **Check for App Update**, **Wi-Fi Settings**, **Android System Settings**).

---

## Networking, Docker & Isolated IoT VLANs

### My Android frame is stuck on `"Searching for PerchFrame..."` (mDNS)
Automatic discovery uses multicast DNS (`_perchframe._tcp.` on UDP `5353`), which requires two things:
1. **Container networking:** On Linux Docker/Podman, run `perchframe` with `--network host` (`network_mode: host`). Bridge networking (`-p 8082:8082`) isolates multicast packets inside the container namespace.
2. **Same L2 subnet (or mDNS repeater):** If your Wi-Fi frames sit on an isolated IoT VLAN (e.g. `192.168.50.x`) while your server is on `192.168.1.x` without an Avahi/OPNsense mDNS repeater, tap **Enter URL Manually** on the frame (or click **`+ Use This Server`** in `/flash/` during setup) and enter `http://<server-ip>:8082`.

### `Default Frame` vs Room Frames: Why can't I pair hardware to `Default Frame`?
`Default Frame` is your home's shared baseline preset (and what anonymous browser tabs view by default). Physical screens (`Android Kiosk`, `E-Ink`, `Living Room TV`) always get their own named frame profile — and with **Follow Default** enabled on room frames, editing `Default Frame`'s Reel or Artwork updates every room automatically without mixing up hardware brightness or sleep controls.

### Dual-NIC FreeBSD/Linux server is slow or times out across VLANs
If your PerchFrame host has interfaces on two VLANs (for example `192.168.1.10` on LAN and `192.168.50.10` on an IoT VLAN) and DNS resolves the IoT IP to clients on your main LAN, asymmetric return routing can cause stateful firewalls (OPNsense / pfSense) to drop half-open TCP packets. Either point internal DNS at the main LAN interface IP or add a symmetric `reply-to` rule (`pf` on FreeBSD / policy routing on Linux) on the secondary VLAN interface.

---

## Bird Sources, Weather & Night Schedules

### `Test Connection` fails with `http://127.0.0.1:8080` inside Docker/Podman
Inside a bridged container (`-p 8082:8082`), `127.0.0.1` refers to the container itself, not your host machine. Either run `perchframe` with `--network host` (Linux) or enter your BirdNET-Go host's LAN IP (`http://192.168.1.10:8080`).

### Backyard Weather or `Sunset–Sunrise` schedule isn't activating
PerchFrame reads your latitude, longitude, and timezone automatically from **BirdNET-Go** (`/api/v2/settings`) or public **BirdWeather** stations:
- **Using BirdNET-Go:** Confirm latitude and longitude are saved in BirdNET-Go's settings.
- **Using BirdNET-Pi:** BirdNET-Pi does not expose GPS coordinates over its feed — choose **Fixed Time** (`e.g. Dim at 9:30 PM, Wake at 6:30 AM`) in your frame's **Night Schedule**.

### Does the Android Kiosk app auto-update its APK in the background?
No. Regular PerchFrame UI, Studio, artwork, and server updates load automatically over Wi-Fi whenever you update `perchframed` on your server. Updating the native Android Kiosk `.apk` itself is **100% manual opt-in**: tap **Check App Update** in `Yard → Frames` (or `⚙ → Check for App Update` on the frame), confirm **Install Update**, and tap **Update** on Android's system package prompt. It checks your local `perchframed` server first (so offline IoT VLANs work without internet access) and GitHub Releases second.
