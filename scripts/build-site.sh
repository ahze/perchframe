#!/usr/bin/env bash
set -euo pipefail

# Builds both static web targets:
#   1. _site/       -> https://perchframe.org (Zensical docs + /flash/ WebUSB + /demo/ Svelte 5 sandbox)
#   2. _demo_site/  -> https://demo.perchframe.org (standalone root Svelte 5 sandbox with SPA 404 fallback)

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
cd "${ROOT_DIR}"

npm --prefix web run build:demo
zensical build

# 1. Populate /demo/ inside perchframe.org (_site/demo/) with the real Svelte 5 static sandbox
rm -rf _site/demo _site/demo-audio
mkdir -p _site/demo
cp -R web/dist-demo/. _site/demo/
rm -rf _site/demo/flash
if [ -d docs/demo-audio ]; then
  cp -R docs/demo-audio _site/demo/demo-audio
fi

# Ensure /flash (without trailing slash) redirects cleanly to /flash/ on any static host
cat > _site/flash.html << 'EOF'
<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <meta http-equiv="refresh" content="0; url=/flash/" />
  <script>window.location.replace("/flash/" + window.location.search + window.location.hash);</script>
  <title>Redirecting to PerchFrame Web Flasher…</title>
</head>
<body>Redirecting to <a href="/flash/">/flash/</a>…</body>
</html>
EOF

if [ -f android/build/perchframe-kiosk.apk ]; then
  mkdir -p _site/flash
  cp android/build/perchframe-kiosk.apk _site/flash/perchframe-kiosk.apk
fi
if [ -f android/build/apk-meta.json ]; then
  mkdir -p _site/flash
  cp android/build/apk-meta.json _site/flash/apk-meta.json
fi

# 2. Populate standalone https://demo.perchframe.org bundle (_demo_site/)
mkdir -p _demo_site
find _demo_site -mindepth 1 -delete
cp -R web/dist-demo/. _demo_site/
rm -rf _demo_site/flash
if [ -d docs/demo-audio ]; then
  cp -R docs/demo-audio _demo_site/demo-audio
fi
printf 'demo.perchframe.org\n' > _demo_site/CNAME

# Root-relative asset paths in 404.html so deep links (e.g. demo.perchframe.org/yard/frames/default/studio) boot the SPA cleanly
sed -E 's|(src\|href)="\./|\1="/|g' _demo_site/index.html > _demo_site/404.html
