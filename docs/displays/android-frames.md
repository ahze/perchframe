# Android Photo Frames & Tablets

Repurposed Frameo-based Android photo frames (such as the **Walmart Onn 10.1"**, **Pexar**, **Akimart**, **Aeezo**, and **NexFoto**) and budget Android tablets (**Amazon Fire**, **Lenovo Tab**, **Samsung Galaxy Tab**) work well as countertop and wall PerchFrame displays.

## Tested & Compatible Hardware

> **Buying Rule: Android 10+ (`WebView v101+`).** Photo frames do not include Google Play Store, so their factory WebView never auto-updates. Choose frames running **Android 10, 11, or 13+** (`Allwinner A133`, `Rockchip RK3566`, or `RK3326` Android 11) and **avoid older Android 6.0 / 8.1 (`Rockchip RK3126`)** frames whose 2016-era WebView (`v44–v61`) cannot render modern web apps. See the full [Hardware Guide](../hardware-guide.md) for prices and chipset tips.

| Device | Typical Price | Status | Notes |
| :--- | :---: | :--- | :--- |
| **Walmart Onn 10.1" Wi-Fi Frameo** (`1280×800`, Standard & Ambient Light, USB-C) | ~$59–$69 *(~$35–$45 sale/open-box)* | **Tested** | Allwinner A133, Android 11/13, USB-C ADB, built-in speaker, works out of the box with PerchFrame Kiosk APK |
| **Walmart Onn 10" Wi-Fi Frameo White** (`SKU 100147212`, `107K`, `1280×800`, Micro-USB) | ~$39–$59 | **Tested** | Rockchip RK3326, Android 11, WebView `v106`, 1GB RAM / 16GB, Micro-USB ADB (no USB cable included in box; bring a Micro-USB data cable), slightly nicer screen than the newer USB-C revision |
| **Pexar by Lexar (`10.1"` / `11"` 2K Frameo)** | ~$89–$139 | **Compatible** | Matte anti-glare IPS, modern Android, unlock ADB via Frameo `Settings → About → Beta Program → ADB Access` |
| **Akimart / Aeezo / NexFoto / Dragon Touch / ARZOPA / Denver PFF** | ~$45–$99 | **Compatible (Android 10+)** | Unlock ADB via Frameo `Settings → About → Beta Program → ADB Access` (or `Build number 7×`). Verify **Android 10+** (`A133`/`RK3566`); skip legacy Android 6.0 (`RK3126`) models |
| **Android Tablets** (Fire HD 8/10 `2020+`, Lenovo Tab M8/M10, Galaxy Tab A7/A9) | ~$35–$119 | **Compatible** | Auto-updating WebView; works with PerchFrame Kiosk APK or any browser (enable Samsung 80% Battery Protect for 24/7 AC use) |
| **Uhale ("Whale") / VPhoto / BiuFrame** | ~$39–$59 | **Partial** | Many models ship older Android 6.0/8.1 or disable USB device data lines (requiring FAT32 MicroSD APK install) |
| **Aura / Nixplay / Skylight / Pix-Star / Cozyla Cloud** | $99–$299 | **Not supported** | Locked cloud-only firmware with no supported ADB or APK sideloading |

## Recommended: PerchFrame Kiosk APK (`97 KB`, MIT)

PerchFrame ships with its own tiny, MIT-licensed Android Kiosk app (`org.perchframe.kiosk`) built specifically for Frameo photo frames and Android tablets:

- **Zero-touch Wi-Fi discovery & auto-link:** Finds PerchFrame automatically via mDNS (`_perchframe._tcp.`) when PerchFrame runs on the LAN or in a container with `--network host`, and auto-registers itself in **Yard → Frames** (click the edit icon next to its name to rename it to *Kitchen* or *Living Room*).
- **1-click browser flashing (online or offline):** Flash directly from Chrome, Edge, or Brave over WebUSB at [**perchframe.org/flash/**](../flash/), or completely offline from your own PerchFrame server at **`https://<your-server>:8082/flash/`** (featuring a 1-click **`+ Use This Server`** URL button and factory Wi-Fi ADB port `5555` lockdown).
- **Real hardware controls:** Native Screen Brightness, Speaker Volume, Screen Off/On, and overnight backlight sleep (`PARTIAL_WAKE_LOCK` + 30s native heartbeat keep SSE polling alive while the screen is off so the frame wakes reliably at sunrise).
- **Zero-scroll `115%` / `130%` UI scaling:** Automatically adapts layouts across Gallery, Field Guide, Shadowbox, Journal, and Species for across-the-room reading even on Android 13's older stock WebView.
- **Buttonless-frame safe:** Prompts to open Wi-Fi Settings on first boot if Wi-Fi isn't connected yet, and floats a **← Back to PerchFrame** return pill whenever you visit Android Settings.
- **Manual opt-in Wi-Fi updates:** Never auto-updates its APK silently in the background. Whenever you choose **Check App Update** in `Yard → Frames` (or **Settings → Check for App Update** on the frame), it checks your local `perchframed` server first (even on internet-blocked IoT VLANs) and GitHub Releases second.

### Option A: 1-Click Browser Flasher (WebUSB, Recommended)

You can flash and configure an Android photo frame right from **Google Chrome**, **Microsoft Edge**, or **Brave** on macOS, Windows, or Linux, similar to flashing Meshtastic or ESPHome:

1. **Enable ADB Access once before USB flashing:**
   - **Frameo photo frames (Walmart Onn, Elime, Akimart, Aeezo, NexFoto, Pexar, Dragon Touch):** Connect to your main Wi-Fi network in Frameo, then open **Frameo Settings → About** → toggle **Beta Program** ON → toggle **ADB Access** ON *(if the frame just rebooted into stock Frameo before you flash, toggle **ADB Access OFF and back ON** once with your data USB cable plugged in so USB ADB binds)*.
   - **Standard Android tablets (Lenovo, Samsung, Amazon Fire, Pixel Tablet):** Open **Android Settings → About tablet** → tap **Build number** 7 times → **System → Developer options → USB debugging ON**.
2. **Plug into USB:** Connect the frame to your computer with a **data-capable USB-C (or Micro-USB) cable** (most cables bundled inside photo frame boxes are charge-only).
3. **Flash in your browser:** Open [**perchframe.org/flash/**](../flash/) (or **`https://<your-server>:8082/flash/`** on your LAN, where **`+ Use This Server`** pre-fills your server URL in one click if mDNS is blocked across VLANs), click **Connect & Flash Frame**, select your USB frame, and check **Always allow → Allow** on the frame's touchscreen.

In ~10 seconds the browser pushes and installs the signed `perchframe-kiosk.apk`, grants backlight (`WRITE_SETTINGS`), return-pill overlay (`SYSTEM_ALERT_WINDOW`), and manual Wi-Fi update (`REQUEST_INSTALL_PACKAGES`) permissions, disables stock `net.frameo.frame` and Doze, sets PerchFrame as the default Home launcher, closes factory Wi-Fi ADB (`port 5555`) by default, and launches PerchFrame.

### Option B: Standalone Script for Safari / Firefox (`setup-frame.sh` & `setup-frame.ps1`)

If you use **Safari** or **Firefox** (which do not implement WebUSB) or prefer the terminal, both standalone setup scripts automatically download `perchframe-kiosk.apk` and Google's official `adb` `platform-tools` if not already installed:

=== "macOS, Linux & FreeBSD (`setup-frame.sh`)"

    ```sh
    curl -fsSL https://perchframe.org/flash/setup-frame.sh | bash
    # Optional: pass an explicit server URL and timezone:
    # curl -fsSL https://perchframe.org/flash/setup-frame.sh | bash -s -- "http://192.168.1.10:8082" "America/New_York"
    ```

=== "Windows PowerShell (`setup-frame.ps1`)"

    ```powershell
    irm https://perchframe.org/flash/setup-frame.ps1 -OutFile setup-frame.ps1
    powershell -ExecutionPolicy Bypass -File .\setup-frame.ps1
    # Optional: pass an explicit server URL and timezone:
    # powershell -ExecutionPolicy Bypass -File .\setup-frame.ps1 -ServerUrl "http://192.168.1.10:8082" -Timezone "America/New_York"
    ```

=== "Build APK From Source (Podman / Docker)"

    ```sh
    cd android
    podman run --rm -v "$PWD:/work:Z" -w /work ghcr.io/cirruslabs/android-sdk:34 bash build-apk.sh
    ./setup-frame.sh
    ```

> **Caretaker Passcode Friendly:** Native PerchFrame Kiosk devices (`frame-<id>`) auto-register on your LAN out of the box even when a Caretaker Passcode (`PERCHFRAME_ADMIN_PIN`) is enabled; you only enter your passcode in your phone or desktop browser when customizing settings in **Yard**.

Tap the **top-left corner gear icon** (or tap the top-left corner **5 times** if you hid the gear) anytime to open **Frame Settings**.

## Restore Stock Frameo or Factory Reset Anytime

Nothing in PerchFrame Kiosk permanently modifies your frame's firmware. You can return to stock Frameo at any time in two ways:

1. **Keep Wi-Fi & photos (WebUSB, ~5 seconds):** Plug the frame into your computer, open [**perchframe.org/flash/**](../flash/), and click **Restore Stock Frame**. That re-enables `net.frameo.frame` as the Android Home launcher and uninstalls `org.perchframe.kiosk`.
2. **Full out-of-the-box factory reset right on the frame (no computer needed):** Tap the **top-left corner gear icon** in PerchFrame (or tap the top-left corner 5 times if hidden) → **Restore Stock Frame / Factory Reset** (or **Android System Settings → System → Reset options → Erase all data (factory reset)**).

## Onn 10.1" / Frameo Hardware Tips

- **Rear Ambient Light (Power Button):** On Onn 10.1" Ambient Light frames, short-pressing the physical power button on the back cycles the rear ambient LED strip (**up / down / off**). Turn it off there if you see glow behind the frame at night.
- **Use the 5V/2A Wall Adapter:** A 10.1" backlight + Wi-Fi draws ~1.2–1.6A. Desktop PC USB ports (500–900 mA) can cause brownout reboots during testing, so switch back to the included 5V/2A wall adapter for daily use.
- **Factory Wi-Fi ADB (`:5555`):** Cheap Frameo boards ship from the factory with wireless ADB listening on port `5555`. Both `/flash/` and `./setup-frame.sh` close Wi-Fi ADB by default after USB flashing (you can select **Enable on port 5555** in `/flash/` or `WIFI_ADB=enable ./setup-frame.sh` if you want wireless `adb connect` for debugging). Avoid connecting to `:5555` from an unauthorized machine, as some Frameo firmware builds reboot if repeatedly prompted for an untrusted key.

## Lock the Frame for Guests

Once your frame is paired and running smoothly, turn on **Display Lock (Guest Safe)** under **Yard → Frames**. That hides the **Yard** tab on the physical screen while keeping Gallery, Shadowbox, Journal, Species, and audio playback fully interactive.

## Alternative Kiosk Browsers (Fully Kiosk / WallPanel)

If you already run **Fully Kiosk Browser** or **WallPanel** on a tablet, PerchFrame also supports their REST APIs under **Yard → Frames → `<frame>` → Kiosk Hardware Control**:

| App | Default REST Port | URL Format in Yard → Frames |
| :--- | :---: | :--- |
| **Fully Kiosk Browser** | `2323` | `http://<frame-ip>:2323/?password=<pw>` |
| **WallPanel** (`xyz.wallpanel.app`, archived) | `2971` | `http://<frame-ip>:2971` |
