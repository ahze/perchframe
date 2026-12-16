#!/usr/bin/env bash
set -euo pipefail

# One-command setup script for any USB-connected Android photo frame or tablet
# (Onn 10.1" Frameo, Amazon Fire, Lenovo Tab, etc.).
#
# Usage:
#   ./setup-frame.sh                              # Auto-discover PerchFrame via mDNS
#   ./setup-frame.sh http://192.168.1.50:8082     # Pre-configure a specific PerchFrame URL
#   ./setup-frame.sh http://192.168.1.50:8082/?frame=kitchen America/New_York

URL="${1:-}"
TZ_NAME="${2:-$(timedatectl show -p Timezone --value 2>/dev/null || echo America/New_York)}"
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
APK="${APK:-${SCRIPT_DIR}/build/perchframe-kiosk.apk}"

if ! command -v adb >/dev/null 2>&1; then
  echo "Error: adb is not installed. Install android-tools first." >&2
  exit 1
fi

if [ ! -f "${APK}" ]; then
  echo "Error: ${APK} not found. Build it first with build-apk.sh or download a release APK." >&2
  exit 1
fi

echo "Checking USB ADB connection..."
adb wait-for-device
adb devices

echo "Installing PerchFrame Kiosk (${APK})..."
if ! INSTALL_OUT=$(adb install -r "${APK}" 2>&1); then
  if printf '%s' "${INSTALL_OUT}" | grep -q "INSTALL_FAILED_UPDATE_INCOMPATIBLE"; then
    echo "Replacing previous dev-signed APK with release-signed PerchFrame Kiosk..."
    adb uninstall org.perchframe.kiosk >/dev/null 2>&1 || true
    adb install -r "${APK}"
  else
    printf '%s\n' "${INSTALL_OUT}" >&2
    exit 1
  fi
else
  printf '%s\n' "${INSTALL_OUT}"
fi

echo "Granting backlight control & configuring kiosk display settings..."
adb shell "
appops set org.perchframe.kiosk WRITE_SETTINGS allow
appops set --uid org.perchframe.kiosk WRITE_SETTINGS allow
appops set org.perchframe.kiosk SYSTEM_ALERT_WINDOW allow
appops set org.perchframe.kiosk REQUEST_INSTALL_PACKAGES allow
appops set org.perchframe.kiosk RUN_IN_BACKGROUND allow 2>/dev/null || true
appops set org.perchframe.kiosk RUN_ANY_IN_BACKGROUND allow 2>/dev/null || true
dumpsys deviceidle whitelist +org.perchframe.kiosk 2>/dev/null || true
settings put global stay_on_while_plugged_in 7
settings put system screen_off_timeout 2147483647
settings put system screen_brightness_mode 0
service call alarm 3 s16 ${TZ_NAME}
cmd package set-home-activity org.perchframe.kiosk/.MainActivity 2>/dev/null || true
pm disable-user --user 0 net.frameo.frame 2>/dev/null || true
dumpsys deviceidle disable 2>/dev/null || true
am force-stop xyz.wallpanel.app 2>/dev/null || true
"

if [ -n "${URL}" ]; then
  echo "Launching PerchFrame pointed at ${URL}..."
  adb shell am start -n org.perchframe.kiosk/.MainActivity --es url "${URL}"
else
  echo "Launching PerchFrame (auto-discovering _perchframe._tcp on Wi-Fi)..."
  adb shell am start -n org.perchframe.kiosk/.MainActivity
fi

echo "Done! Tap the top-left corner 5 times anytime to open Frame Settings."
