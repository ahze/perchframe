#!/usr/bin/env bash
set -euo pipefail

# Builds both static web targets:
#   1. _site/       -> https://perchframe.org (Zensical docs + /flash/ WebUSB + /demo/ Svelte 5 sandbox)
#   2. _demo_site/  -> https://demo.perchframe.org (standalone root Svelte 5 sandbox)

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
cd "${ROOT_DIR}"

npm --prefix web run build:demo
zensical build

GA_ID="${GA_MEASUREMENT_ID:-}"
if [ -z "${GA_ID}" ] && [ -f zensical.toml ]; then
  GA_ID="$(sed -nE 's/^[[:space:]]*property[[:space:]]*=[[:space:]]*"(G-[A-Za-z0-9]+)".*/\1/p' zensical.toml | head -n1)"
fi

inject_ga() {
  local html_file="$1"
  if [ -z "${GA_ID}" ] || [ ! -f "${html_file}" ]; then
    return 0
  fi
  GA_ID="${GA_ID}" node - "${html_file}" << 'JS'
const fs = require("fs");
const file = process.argv[2];
const id = process.env.GA_ID;
let html = fs.readFileSync(file, "utf8");
if (!html.includes("googletagmanager.com/gtag/js") && html.includes("</head>")) {
  const snippet =
    `    <script async src="https://www.googletagmanager.com/gtag/js?id=${id}"></script>\n` +
    `    <script>window.dataLayer=window.dataLayer||[];function gtag(){dataLayer.push(arguments);}` +
    `gtag("js",new Date());gtag("config","${id}");</script>\n  </head>`;
  fs.writeFileSync(file, html.replace("</head>", snippet), "utf8");
}
JS
}

# 1. Populate /demo/ inside perchframe.org (_site/demo/) with the real Svelte 5 static sandbox
rm -rf _site/demo _site/demo-audio
mkdir -p _site/demo
cp -R web/dist-demo/. _site/demo/
rm -rf _site/demo/flash
if [ -d docs/demo-audio ]; then
  cp -R docs/demo-audio _site/demo/demo-audio
fi
inject_ga _site/demo/index.html
inject_ga _site/flash/index.html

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

# Redirect /artwork?theme=... on perchframe.org directly into the interactive /demo/?view=artwork showcase
mkdir -p _site/artwork
cat > _site/artwork/index.html << 'EOF'
<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <script>
    (function () {
      var q = window.location.search ? "&" + window.location.search.slice(1) : "";
      window.location.replace("/demo/?view=artwork" + q + window.location.hash);
    })();
  </script>
  <meta http-equiv="refresh" content="0; url=/demo/?view=artwork" />
  <title>Redirecting to PerchFrame Artwork Showcase…</title>
</head>
<body>Redirecting to <a href="/demo/?view=artwork">PerchFrame Artwork Showcase</a>…</body>
</html>
EOF
cp _site/artwork/index.html _site/artwork.html

if [ -f android/build/perchframe-kiosk.apk ]; then
  mkdir -p _site/flash
  cp android/build/perchframe-kiosk.apk _site/flash/perchframe-kiosk.apk
fi
if [ -f android/build/apk-meta.json ]; then
  mkdir -p _site/flash
  cp android/build/apk-meta.json _site/flash/apk-meta.json
fi

# 2. Populate standalone https://demo.perchframe.org bundle (_demo_site/)
SKIP_VITE_DEMO_BUILD=1 bash scripts/build-demo.sh
