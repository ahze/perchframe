# Android Photo Frames & Tablets

Repurposed Android photo frames (such as the **$30 Walmart Onn 10.1" Frameo** frame) and inexpensive Android tablets (Amazon Fire, Lenovo Tab, Samsung Galaxy Tab) make ideal countertop PerchFrame displays.

## Tested & Compatible Hardware

| Device | Status | Notes |
| :--- | :--- | :--- |
| **Walmart Onn 10.1" Frameo** (`1280×800`) | ✅ Tested | Allwinner A133, USB-C ADB, built-in speaker, works out of the box with PerchFrame Kiosk APK |
| **Other Android 9+ Photo Frames** (Frameo OEMs, Uhale, Aluratek, Aeezo, Dragon Touch) | 🟡 Compatible | Requires USB ADB (or APK sideload) and Android 9+ WebView (older Android 8.1 frames may need a newer System WebView APK) |
| **Android Tablets** (Fire, Lenovo, Galaxy Tab) | ✅ Compatible | Works with PerchFrame Kiosk APK or any browser |
| **Aura / Nixplay / Skylight** | ❌ Not supported | Locked cloud-only firmware with no ADB or sideloading |

## Recommended: PerchFrame Kiosk APK (`21 KB`, MIT)

PerchFrame ships with its own tiny, MIT-licensed Android Kiosk app (`org.perchframe.kiosk`) built specifically for $30 photo frames:

- **Zero-touch Wi-Fi discovery:** Finds PerchFrame automatically via mDNS (`_perchframe._tcp.`).
- **Real hardware controls:** Native Screen Brightness, Speaker Volume, Screen Off/On, and Sunset–Sunrise dimming directly over PerchFrame's existing connection (no third-party REST server needed).
- **Buttonless-frame safe:** Shows a floating **← Back to PerchFrame** return pill whenever you open Android Settings or Wi-Fi Settings.
- **Wi-Fi OTA updates:** After the first USB install, future APK updates can be installed over Wi-Fi right from Frame Settings (**Check for App Update**).

### One-Command USB Setup

Connect your frame to a computer with `adb` (`android-tools`) using a data-capable USB cable and run:

```sh
cd perchframe/android
./setup-frame.sh
```

`setup-frame.sh` automatically:
1. Installs `perchframe-kiosk.apk` (`adb install -r`).
2. Grants `WRITE_SETTINGS` (backlight), `SYSTEM_ALERT_WINDOW` (return pill), and `REQUEST_INSTALL_PACKAGES` (Wi-Fi updates).
3. Prevents sleep on AC power, sets your local timezone, disables stock `net.frameo.frame` and Doze, and sets PerchFrame as the default Home launcher.
4. Launches PerchFrame and discovers your server over Wi-Fi.

Tap the **top-left corner gear icon** (or tap the top-left corner **5 times** if you hid the gear) anytime to open **Frame Settings**.

## Onn 10.1" / Frameo Hardware Tips

- **Rear Ambient Light (Power Button):** On Onn 10.1" Ambient Light frames, short-pressing the physical power button on the back cycles the rear ambient LED strip (**up / down / off**). Turn it off there if you see glow behind the frame at night!
- **Use the 5V/2A Wall Adapter:** A 10.1" backlight + Wi-Fi draws ~1.2–1.6A. Desktop PC USB ports (500–900 mA) can cause brownout reboots during testing — switch back to the included 5V/2A wall adapter for daily use.
- **Wi-Fi ADB Trust Key:** Avoid connecting to Wi-Fi ADB (`:5555`) from a second computer whose `~/.android/adbkey` has not been authorized on the frame. Some Frameo firmware builds reboot in a loop when an unauthorized host repeatedly prompts for trust. Copy `~/.android/adbkey*` from the machine that was authorized over USB.

## Lock the Frame for Guests

Once your frame is paired and running smoothly, turn on **Display Lock (Guest Safe)** under **Yard → Frames**. That hides the **Yard** tab on the physical screen while keeping Gallery, Shadowbox, Journal, Species, and audio playback fully interactive.

## Alternative Kiosk Browsers (Fully Kiosk / WallPanel)

If you already run **Fully Kiosk Browser** or **WallPanel** on a tablet, PerchFrame also supports their REST APIs:

| App | Default REST Port | URL Format in Yard → Frames |
| :--- | :---: | :--- |
| **Fully Kiosk Browser** | `2323` | `http://<frame-ip>:2323/?password=<pw>` |
| **WallPanel** (`xyz.wallpanel.app`, archived) | `2971` | `http://<frame-ip>:2971` |
