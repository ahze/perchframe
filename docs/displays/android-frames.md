# Android Photo Frames & Tablets

Repurposed Android photo frames (such as the **$30 Walmart Onn 10.1" Frameo** frame) and inexpensive Android tablets (Amazon Fire, Lenovo Tab, Samsung Galaxy Tab) make ideal countertop PerchFrame displays.

## Tested & Compatible Hardware

| Device | Status | Notes |
| :--- | :--- | :--- |
| **Walmart Onn 10.1" Frameo** (`1280×800`) | ✅ Tested | Allwinner A133, USB-C ADB, built-in speaker, works out of the box with PerchFrame Kiosk APK |
| **Other Android 9+ Photo Frames** (Frameo OEMs, Uhale, Aluratek, Aeezo, Dragon Touch) | 🟡 Compatible | Requires USB ADB (or APK sideload) and a modern Chromium System WebView (`minSdkVersion 24` / Android 7.0+, Android 9+ recommended) |
| **Android Tablets** (Fire, Lenovo, Galaxy Tab) | ✅ Compatible | Works with PerchFrame Kiosk APK or any browser |
| **Aura / Nixplay / Skylight** | ❌ Not supported | Locked cloud-only firmware with no ADB or sideloading |

## Recommended: PerchFrame Kiosk APK (`94 KB`, MIT)

PerchFrame ships with its own tiny, MIT-licensed Android Kiosk app (`org.perchframe.kiosk`) built specifically for $30 photo frames:

- **Zero-touch Wi-Fi discovery:** Finds PerchFrame automatically via mDNS (`_perchframe._tcp.`) when PerchFrame runs on the LAN or in a container with `--network host`.
- **1-click browser flashing:** Flash directly from Chrome, Edge, or Brave over WebUSB at [**perchframe.org/flash/**](/flash/) — no terminal or `adb` install required.
- **Real hardware controls:** Native Screen Brightness, Speaker Volume, Screen Off/On, and overnight backlight sleep (`PARTIAL_WAKE_LOCK` + 30s native heartbeat keep SSE polling alive while the screen is off so the frame wakes reliably at sunrise).
- **Dark offline auto-recovery:** Replaces Android's bright white WebView error screen with a calm dark reconnecting overlay if your server reboots.
- **Buttonless-frame safe:** Prompts to open Wi-Fi Settings on first boot if Wi-Fi isn't connected yet, and floats a **← Back to PerchFrame** return pill whenever you visit Android Settings.
- **Wi-Fi OTA updates:** After the first USB flash, future APK updates can be installed over Wi-Fi right from Frame Settings (**Check for App Update**).

### Option A: 1-Click Browser Flasher (WebUSB — Recommended)

You can flash and configure an Android photo frame right from **Google Chrome**, **Microsoft Edge**, or **Brave** on macOS, Windows, or Linux — just like flashing Meshtastic or ESPHome:

1. **Enable USB Debugging on the frame:** Open **Settings → About tablet** and tap **Build number** 7 times until *"You are now a developer!"* appears, then open **Settings → System → Developer options** and enable **USB debugging**.
2. **Plug into USB:** Connect the frame to your computer with a **data-capable USB-C cable** (many included frame cables are charge-only).
3. **Flash in your browser:** Open [**perchframe.org/flash/**](/flash/), click **⚡ Connect & Flash Frame**, select your USB frame in the browser popup, and tap **Allow USB debugging** on the frame's touchscreen.

In ~10 seconds the browser pushes and installs the signed `perchframe-kiosk.apk`, grants backlight (`WRITE_SETTINGS`), return-pill overlay (`SYSTEM_ALERT_WINDOW`), and Wi-Fi OTA (`REQUEST_INSTALL_PACKAGES`) permissions, disables stock `net.frameo.frame` and Doze, sets PerchFrame as the default Home launcher, and launches PerchFrame.

### Option B: Command-Line Setup (`./setup-frame.sh`)

If you prefer the command line (or use Firefox/Safari, which do not implement WebUSB), download `perchframe-kiosk.apk` from [GitHub Releases](https://github.com/ahze/perchframe/releases) (or `/flash/perchframe-kiosk.apk`):

```sh
mkdir -p android/build
curl -fsSL -o android/build/perchframe-kiosk.apk \
  https://github.com/ahze/perchframe/releases/latest/download/perchframe-kiosk.apk
```

Or build the `94 KB` APK from source using Podman/Docker (zero local Android SDK install required):

```sh
cd android
podman run --rm -v "$PWD:/work:Z" -w /work ghcr.io/cirruslabs/android-sdk:34 bash build-apk.sh
```

Then connect your frame over USB and run:

```sh
cd android
./setup-frame.sh
# Optional: pass an explicit server URL (useful if PerchFrame runs in a bridged container without mDNS) and timezone:
# ./setup-frame.sh http://192.168.1.10:8082 America/New_York
```

> **Caretaker Passcode Friendly:** Native PerchFrame Kiosk devices (`frame-<id>`) auto-register on your LAN out of the box even when a Caretaker Passcode (`PERCHFRAME_ADMIN_PIN`) is enabled — you only enter your passcode in your phone or desktop browser when customizing settings in **Yard**.

Tap the **top-left corner gear icon** (or tap the top-left corner **5 times** if you hid the gear) anytime to open **Frame Settings**.

## Onn 10.1" / Frameo Hardware Tips

- **Rear Ambient Light (Power Button):** On Onn 10.1" Ambient Light frames, short-pressing the physical power button on the back cycles the rear ambient LED strip (**up / down / off**). Turn it off there if you see glow behind the frame at night.
- **Use the 5V/2A Wall Adapter:** A 10.1" backlight + Wi-Fi draws ~1.2–1.6A. Desktop PC USB ports (500–900 mA) can cause brownout reboots during testing — switch back to the included 5V/2A wall adapter for daily use.
- **Wi-Fi ADB Trust Key:** Avoid connecting to Wi-Fi ADB (`:5555`) from a second computer whose `~/.android/adbkey` has not been authorized on the frame. Some Frameo firmware builds reboot in a loop when an unauthorized host repeatedly prompts for trust. Copy `~/.android/adbkey*` from the machine that was authorized over USB.

## Lock the Frame for Guests

Once your frame is paired and running smoothly, turn on **Display Lock (Guest Safe)** under **Yard → Frames**. That hides the **Yard** tab on the physical screen while keeping Gallery, Shadowbox, Journal, Species, and audio playback fully interactive.

## Alternative Kiosk Browsers (Fully Kiosk / WallPanel)

If you already run **Fully Kiosk Browser** or **WallPanel** on a tablet, PerchFrame also supports their REST APIs under **Yard → Frames → `<frame>` → Kiosk Hardware Control**:

| App | Default REST Port | URL Format in Yard → Frames |
| :--- | :---: | :--- |
| **Fully Kiosk Browser** | `2323` | `http://<frame-ip>:2323/?password=<pw>` |
| **WallPanel** (`xyz.wallpanel.app`, archived) | `2971` | `http://<frame-ip>:2971` |
