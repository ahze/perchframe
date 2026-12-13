# Android Photo Frames & Tablets

Repurposed Android photo frames (such as the **Onn 10.1" Frameo** frame) and inexpensive Android tablets (Amazon Fire, Lenovo Tab, Samsung Galaxy Tab) make ideal countertop PerchFrame displays.

## Choosing a Kiosk Browser

PerchFrame natively supports remote backlight dimming, wake, screen-off, volume, and reload for both major Android kiosk apps:

| App | Cost | Default REST Port | Auto-Detected URL Format |
| :--- | :--- | :---: | :--- |
| **WallPanel** (`xyz.wallpanel.app`) | Free & open-source | `2971` | `http://<frame-ip>:2971` |
| **Fully Kiosk Browser** | Free (PLUS for REST API) | `2323` | `http://<frame-ip>:2323/?password=<pw>` |

## Setup with WallPanel

1. Install **WallPanel** (`xyz.wallpanel.app`) via Play Store, F-Droid, or `adb install`.
2. Open WallPanel **Settings**:
   - **Dashboard URL:** `http://<perchframe-host>:8082/?frame=<frame-id>`
   - **HTTP Server:** Enable (port `2971`)
   - **Display → Keep Screen On:** Enable
   - **Display → Use Screen Brightness:** Enable (required for remote dimming)
3. In PerchFrame, open **Yard → Frames → select your frame → Advanced**, paste `http://<frame-ip>:2971` into **Auto-Dim Android Screen**, and click **Save**.

## Setup with Fully Kiosk Browser

1. Install **Fully Kiosk Browser** and set **Start URL** to `http://<perchframe-host>:8082/?frame=<frame-id>`.
2. Enable **Remote Administration** (port `2323`) and set a **Remote Admin Password**.
3. In PerchFrame, paste `http://<frame-ip>:2323/?password=<your-password>` into **Yard → Frames → Advanced → Auto-Dim Android Screen**.

## Repurposed Onn 10.1" / Frameo Hardware Tips

Many budget Frameo-based Android frames ship with stripped-down Android builds that lack a normal Settings app or lock the timezone to `America/Los_Angeles`. Connect the frame over USB to a computer with `adb` and run:

```sh
# 1. Grant WallPanel permission to dim the physical backlight
adb shell appops set xyz.wallpanel.app WRITE_SETTINGS allow

# 2. Prevent the frame from sleeping on AC power
adb shell settings put global stay_on_while_plugged_in 7
adb shell settings put system screen_off_timeout 2147483647
adb shell settings put system screen_brightness_mode 0

# 3. Set your local timezone (replace with your IANA timezone)
adb shell service call alarm 3 s16 America/New_York
```

> **Important for Onn / Frameo frames:** Avoid connecting to Wi-Fi ADB (`:5555`) from a second computer whose `~/.android/adbkey` has not been authorized on the frame. Some Frameo firmware builds reboot in a loop when an unauthorized ADB host repeatedly prompts for trust. If you need ADB from a server, copy `~/.android/adbkey` and `~/.android/adbkey.pub` from the machine that was authorized over USB.

## Lock the Frame for Guests

Once your frame is paired and running smoothly, turn on **Display Lock (Guest Safe)** under **Yard → Frames**. That hides the **Yard** tab on the physical screen while keeping Gallery, Shadowbox, Journal, Species, and audio playback fully interactive.
