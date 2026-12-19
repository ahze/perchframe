#!/usr/bin/env bash
set -euo pipefail

# One-command USB setup script for Android photo frames & tablets
# (Walmart Onn 10.1" Frameo, Amazon Fire, Lenovo Tab, etc.) on macOS, Linux, and FreeBSD.
#
# Usage:
#   ./setup-frame.sh                                              # Auto-discover PerchFrame via Wi-Fi mDNS
#   ./setup-frame.sh http://192.168.1.50:8082 America/New_York    # Explicit server URL & timezone
#   curl -fsSL http://<server>:8082/flash/setup-frame.sh | bash -s -- http://<server>:8082 America/New_York

detect_local_tz() {
  if command -v timedatectl >/dev/null 2>&1; then
    local tz
    tz="$(timedatectl show -p Timezone --value 2>/dev/null || true)"
    if [ -n "${tz}" ]; then
      printf '%s\n' "${tz}"
      return
    fi
  fi
  if [ -L /etc/localtime ]; then
    local link
    link="$(readlink /etc/localtime 2>/dev/null || true)"
    if [[ "${link}" == *"/zoneinfo/"* ]]; then
      printf '%s\n' "${link##*/zoneinfo/}"
      return
    fi
  fi
  if [ -f /var/db/zoneinfo ]; then
    head -n1 /var/db/zoneinfo
    return
  fi
  printf 'America/New_York\n'
}

URL="${1:-${PERCHFRAME_URL:-}}"
TZ_NAME="${2:-${PERCHFRAME_TZ:-$(detect_local_tz)}}"
WIFI_ADB="${3:-${WIFI_ADB:-disable}}"
APK_URL="${APK_URL:-}"

OS_NAME="$(uname -s)"
ARCH_NAME="$(uname -m)"
if [ "${OS_NAME}" = "FreeBSD" ]; then
  export ADB_LIBUSB="${ADB_LIBUSB:-0}"
fi

# Resolve or auto-download Android platform-tools (adb) on macOS / Linux x86_64
ADB_BIN=""
if command -v adb >/dev/null 2>&1; then
  ADB_BIN="$(command -v adb)"
else
  CACHE_BASE="${XDG_CACHE_HOME:-${HOME}/.cache}/perchframe"
  CACHED_ADB="${CACHE_BASE}/platform-tools/adb"
  if [ -x "${CACHED_ADB}" ]; then
    ADB_BIN="${CACHED_ADB}"
  elif [ "${OS_NAME}" = "Darwin" ] || { [ "${OS_NAME}" = "Linux" ] && [ "${ARCH_NAME}" = "x86_64" ]; }; then
    PT_OS="linux"
    if [ "${OS_NAME}" = "Darwin" ]; then
      PT_OS="darwin"
    fi
    PT_ZIP="${CACHE_BASE}/platform-tools-${PT_OS}.zip"
    mkdir -p "${CACHE_BASE}"
    echo "adb not found in PATH — downloading official Android platform-tools (${PT_OS})..."
    curl -fL -# -o "${PT_ZIP}" "https://dl.google.com/android/repository/platform-tools-latest-${PT_OS}.zip"
    unzip -q -o "${PT_ZIP}" -d "${CACHE_BASE}"
    rm -f "${PT_ZIP}"
    chmod +x "${CACHED_ADB}"
    ADB_BIN="${CACHED_ADB}"
  else
    echo "Error: 'adb' is not installed. Install android-tools first (e.g. 'pkg install android-tools' or 'sudo apt install adb')." >&2
    exit 1
  fi
fi

# Resolve local APK or download automatically
SCRIPT_DIR=""
if [ -n "${BASH_SOURCE[0]:-}" ] && [ -f "${BASH_SOURCE[0]}" ]; then
  SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
fi

TMP_APK=""
cleanup() {
  if [ -n "${TMP_APK}" ] && [ -f "${TMP_APK}" ]; then
    rm -f "${TMP_APK}"
  fi
}
trap cleanup EXIT

APK="${APK:-}"
if [ -z "${APK}" ]; then
  for candidate in \
    "./perchframe-kiosk.apk" \
    "${SCRIPT_DIR:+${SCRIPT_DIR}/perchframe-kiosk.apk}" \
    "${SCRIPT_DIR:+${SCRIPT_DIR}/build/perchframe-kiosk.apk}"; do
    if [ -n "${candidate}" ] && [ -f "${candidate}" ]; then
      APK="${candidate}"
      break
    fi
  done
fi

if [ -z "${APK}" ] || [ ! -f "${APK}" ]; then
  TMP_APK="$(mktemp "${TMPDIR:-/tmp}/perchframe-kiosk.XXXXXX.apk")"
  DOWNLOADED=0
  CANDIDATE_URLS=()
  if [ -n "${APK_URL}" ]; then
    CANDIDATE_URLS+=("${APK_URL}")
  fi
  if [ -n "${URL}" ]; then
    BASE_ORIGIN="$(printf '%s' "${URL}" | sed -E 's|^(https?://[^/?#]+).*|\1|')"
    CANDIDATE_URLS+=("${BASE_ORIGIN}/flash/perchframe-kiosk.apk")
  fi
  CANDIDATE_URLS+=(
    "https://perchframe.org/flash/perchframe-kiosk.apk"
    "https://github.com/ahze/perchframe/releases/latest/download/perchframe-kiosk.apk"
  )
  for dl in "${CANDIDATE_URLS[@]}"; do
    echo "Downloading signed perchframe-kiosk.apk from ${dl}..."
    if curl -fsSL -o "${TMP_APK}" "${dl}" 2>/dev/null && [ "$(wc -c < "${TMP_APK}")" -gt 4096 ]; then
      APK="${TMP_APK}"
      DOWNLOADED=1
      break
    fi
  done
  if [ "${DOWNLOADED}" -ne 1 ]; then
    echo "Error: Could not download perchframe-kiosk.apk. Download it from /flash/perchframe-kiosk.apk and set APK=/path/to/perchframe-kiosk.apk." >&2
    exit 1
  fi
fi

echo "Waiting for USB Android frame (make sure USB debugging is ON and tap 'Allow' on the frame screen)..."
"${ADB_BIN}" wait-for-device
"${ADB_BIN}" devices

echo "Installing PerchFrame Kiosk (${APK})..."
if ! INSTALL_OUT=$("${ADB_BIN}" install -r "${APK}" 2>&1); then
  if printf '%s' "${INSTALL_OUT}" | grep -q "INSTALL_FAILED_UPDATE_INCOMPATIBLE"; then
    echo "Replacing previous dev-signed APK with release-signed PerchFrame Kiosk..."
    "${ADB_BIN}" uninstall org.perchframe.kiosk >/dev/null 2>&1 || true
    "${ADB_BIN}" install -r "${APK}"
  else
    printf '%s\n' "${INSTALL_OUT}" >&2
    exit 1
  fi
else
  printf '%s\n' "${INSTALL_OUT}"
fi

if ! printf '%s' "${TZ_NAME}" | grep -Eq '^[A-Za-z0-9_+-]+(/[A-Za-z0-9_+-]+)*$'; then
  TZ_NAME="America/New_York"
fi

if [ -n "${URL}" ]; then
  "${ADB_BIN}" shell "pm clear org.perchframe.kiosk >/dev/null 2>&1 || true"
fi

echo "Granting backlight, return-pill & Wi-Fi update permissions and setting PerchFrame as Home launcher..."
"${ADB_BIN}" shell "
appops set org.perchframe.kiosk WRITE_SETTINGS allow
appops set --uid org.perchframe.kiosk WRITE_SETTINGS allow 2>/dev/null || true
appops set org.perchframe.kiosk SYSTEM_ALERT_WINDOW allow
appops set org.perchframe.kiosk REQUEST_INSTALL_PACKAGES allow
appops set org.perchframe.kiosk RUN_IN_BACKGROUND allow 2>/dev/null || true
appops set org.perchframe.kiosk RUN_ANY_IN_BACKGROUND allow 2>/dev/null || true
cmd deviceidle whitelist +org.perchframe.kiosk >/dev/null 2>&1 || true
settings put global stay_on_while_plugged_in 0
settings put system screen_off_timeout 2147483647
settings put system screen_brightness_mode 0
service call alarm 3 s16 ${TZ_NAME} >/dev/null 2>&1 || true
cmd deviceidle disable >/dev/null 2>&1 || true
am force-stop xyz.wallpanel.app 2>/dev/null || true
"

if [ -n "${URL}" ]; then
  ESCAPED_URL="$(printf '%s' "${URL}" | sed "s/'/'\\\\''/g")"
  SAFE_URL="'${ESCAPED_URL}'"
  echo "Launching PerchFrame pointed at ${URL}..."
  "${ADB_BIN}" shell "am force-stop org.perchframe.kiosk && am start -W -n org.perchframe.kiosk/.MainActivity --es url ${SAFE_URL}"
else
  echo "Launching PerchFrame (auto-discovering _perchframe._tcp on Wi-Fi)..."
  "${ADB_BIN}" shell am start -W -n org.perchframe.kiosk/.MainActivity
fi

"${ADB_BIN}" shell "
cmd package set-home-activity --user 0 org.perchframe.kiosk/.MainActivity 2>/dev/null || cmd package set-home-activity org.perchframe.kiosk/.MainActivity 2>/dev/null || true
appops set net.frameo.frame RUN_IN_BACKGROUND ignore 2>/dev/null || true
appops set net.frameo.frame RUN_ANY_IN_BACKGROUND ignore 2>/dev/null || true
am force-stop net.frameo.frame 2>/dev/null || true
"

if [ "${WIFI_ADB}" = "disable" ]; then
  echo "Closing Wi-Fi ADB (port 5555) and locking ADB to USB-only (pass WIFI_ADB=keep or WIFI_ADB=enable to override)..."
  "${ADB_BIN}" shell "settings put global adb_wifi_enabled 0 2>/dev/null || true; setprop persist.adb.tcp.port -1 2>/dev/null || true; setprop service.adb.tcp.port -1 2>/dev/null || true"
  "${ADB_BIN}" usb >/dev/null 2>&1 || true
elif [ "${WIFI_ADB}" = "enable" ]; then
  echo "Enabling Wi-Fi ADB on port 5555..."
  "${ADB_BIN}" shell "setprop persist.adb.tcp.port 5555 2>/dev/null || true"
  "${ADB_BIN}" tcpip 5555 >/dev/null 2>&1 || true
fi

echo "Done! Unplug USB anytime — tap the top-left corner 5 times to open Frame Settings."
