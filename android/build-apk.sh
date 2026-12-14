#!/usr/bin/env bash
set -euo pipefail

# Builds a tiny signed perchframe-kiosk.apk directly with Android SDK build-tools
# (no Gradle wrapper or Play Services bloat).

SDK_ROOT="${ANDROID_HOME:-${ANDROID_SDK_ROOT:-/opt/android-sdk-linux}}"
PLATFORM_JAR=$(ls -1 "${SDK_ROOT}"/platforms/android-*/android.jar | sort -V | tail -n1)
BUILD_TOOLS=$(ls -1d "${SDK_ROOT}"/build-tools/* | sort -V | tail -n1)

OUT_DIR="${1:-./build}"
rm -rf "${OUT_DIR}"
mkdir -p "${OUT_DIR}/classes" "${OUT_DIR}/dex"

echo "Using platform: ${PLATFORM_JAR}"
echo "Using build-tools: ${BUILD_TOOLS}"

# 1. Compile & link resources + manifest into base APK
RES_ARGS=()
if [ -d res ]; then
  "${BUILD_TOOLS}/aapt2" compile --dir res -o "${OUT_DIR}/res.zip"
  RES_ARGS=("${OUT_DIR}/res.zip")
fi

"${BUILD_TOOLS}/aapt2" link \
  -o "${OUT_DIR}/unaligned.apk" \
  -I "${PLATFORM_JAR}" \
  --manifest AndroidManifest.xml \
  --java "${OUT_DIR}/gen" \
  "${RES_ARGS[@]}"

# 2. Compile Java sources
javac -source 11 -target 11 -cp "${PLATFORM_JAR}" -d "${OUT_DIR}/classes" \
  src/org/perchframe/kiosk/MainActivity.java \
  src/org/perchframe/kiosk/BootReceiver.java

# 3. Convert bytecode to DEX
"${BUILD_TOOLS}/d8" --min-api 24 --lib "${PLATFORM_JAR}" --output "${OUT_DIR}/dex" \
  $(find "${OUT_DIR}/classes" -name '*.class')

# 4. Add classes.dex to APK
(cd "${OUT_DIR}/dex" && zip -q -u ../unaligned.apk classes.dex)

# 5. Zipalign
"${BUILD_TOOLS}/zipalign" -f 4 "${OUT_DIR}/unaligned.apk" "${OUT_DIR}/aligned.apk"

# 6. Sign with persistent local keystore (outside build/ so upgrades keep the same signature)
mkdir -p .keystore
KEYSTORE=".keystore/perchframe.keystore"
if [ ! -f "${KEYSTORE}" ]; then
  keytool -genkeypair -v \
    -keystore "${KEYSTORE}" \
    -storepass perchframe -keypass perchframe \
    -alias perchframe -keyalg RSA -keysize 2048 -validity 10000 \
    -dname "CN=PerchFrame, O=PerchFrame, L=Home, C=US" >/dev/null 2>&1
fi

"${BUILD_TOOLS}/apksigner" sign \
  --ks "${KEYSTORE}" \
  --ks-pass pass:perchframe \
  --key-pass pass:perchframe \
  --out "${OUT_DIR}/perchframe-kiosk.apk" \
  "${OUT_DIR}/aligned.apk"

ls -lh "${OUT_DIR}/perchframe-kiosk.apk"
