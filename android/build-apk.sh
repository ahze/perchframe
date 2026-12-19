#!/usr/bin/env bash
set -euo pipefail

# Builds a tiny signed perchframe-kiosk.apk directly with Android SDK build-tools
# (no Gradle wrapper or Play Services bloat).

SDK_ROOT="${ANDROID_HOME:-${ANDROID_SDK_ROOT:-/opt/android-sdk-linux}}"
TARGET_API=35
if [ ! -f "${SDK_ROOT}/platforms/android-${TARGET_API}/android.jar" ]; then
  SDKMANAGER=""
  for cand in \
    "$(command -v sdkmanager 2>/dev/null || true)" \
    "${SDK_ROOT}/cmdline-tools/latest/bin/sdkmanager" \
    "${SDK_ROOT}/cmdline-tools/bin/sdkmanager" \
    "${SDK_ROOT}/tools/bin/sdkmanager"; do
    if [ -n "${cand}" ] && [ -x "${cand}" ]; then
      SDKMANAGER="${cand}"
      break
    fi
  done
  if [ -n "${SDKMANAGER}" ] && [ -w "${SDK_ROOT}" ]; then
    echo "Installing Android SDK Platform ${TARGET_API} & Build-Tools 35.0.1..."
    yes | "${SDKMANAGER}" "platforms;android-${TARGET_API}" "build-tools;35.0.1" >/dev/null || true
  fi
fi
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

MANIFEST_PATH="AndroidManifest.xml"
APK_VER_NAME="0.1.0"
APK_VER_CODE=10099
EFFECTIVE_VER="${VERSION:-$(git describe --tags --always 2>/dev/null || true)}"
if [ -n "${EFFECTIVE_VER}" ]; then
  CLEAN_VER="${EFFECTIVE_VER#v}"
  CLEAN_VER="${CLEAN_VER#V}"
  BASE_SEMVER="${CLEAN_VER%%-*}"
  if [[ "${BASE_SEMVER}" =~ ^([0-9]+)\.([0-9]+)\.([0-9]+)$ ]]; then
    BASE_NUM=$(( BASH_REMATCH[1] * 10000 + BASH_REMATCH[2] * 100 + BASH_REMATCH[3] ))
    RC_OFFSET=99
    if [[ "${CLEAN_VER}" =~ -rc\.?([0-9]+) ]]; then
      RC_NUM=$(( 10#${BASH_REMATCH[1]} ))
      if [ "${RC_NUM}" -ge 1 ] && [ "${RC_NUM}" -le 98 ]; then
        RC_OFFSET="${RC_NUM}"
      else
        RC_OFFSET=98
      fi
    elif [[ "${CLEAN_VER}" == *"-"* ]]; then
      # git describe post-tag snapshot (e.g. 0.1.0-rc3-2-gabcdef) -> bump +1 over base/rc
      RC_OFFSET=98
    fi
    VER_CODE=$(( BASE_NUM * 100 + RC_OFFSET ))
    if [ "${VER_CODE}" -lt 101 ]; then
      VER_CODE=101
    fi
    APK_VER_NAME="${CLEAN_VER}"
    APK_VER_CODE="${VER_CODE}"
    sed -E \
      -e "s/android:versionCode=\"[^\"]*\"/android:versionCode=\"${VER_CODE}\"/" \
      -e "s/android:versionName=\"[^\"]*\"/android:versionName=\"${CLEAN_VER}\"/" \
      AndroidManifest.xml > "${OUT_DIR}/AndroidManifest.xml"
    MANIFEST_PATH="${OUT_DIR}/AndroidManifest.xml"
    echo "Stamping APK versionName=${CLEAN_VER} versionCode=${VER_CODE}"
  fi
fi

"${BUILD_TOOLS}/aapt2" link \
  -o "${OUT_DIR}/unaligned.apk" \
  -I "${PLATFORM_JAR}" \
  --manifest "${MANIFEST_PATH}" \
  --java "${OUT_DIR}/gen" \
  "${RES_ARGS[@]}"

# 2. Compile Java sources
javac -source 11 -target 11 -cp "${PLATFORM_JAR}" -d "${OUT_DIR}/classes" \
  src/org/perchframe/kiosk/MainActivity.java \
  src/org/perchframe/kiosk/BootReceiver.java

# 3. Convert bytecode to DEX
CLASS_FILES=()
while IFS= read -r cls; do
  CLASS_FILES+=("${cls}")
done < <(find "${OUT_DIR}/classes" -name '*.class')
"${BUILD_TOOLS}/d8" --min-api 24 --lib "${PLATFORM_JAR}" --output "${OUT_DIR}/dex" \
  "${CLASS_FILES[@]}"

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

cat <<EOF > "${OUT_DIR}/apk-meta.json"
{
  "apk_version": "${APK_VER_NAME}",
  "apk_version_code": ${APK_VER_CODE},
  "min_server": "0.1.0"
}
EOF

ls -lh "${OUT_DIR}/perchframe-kiosk.apk" "${OUT_DIR}/apk-meta.json"
