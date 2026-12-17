#!/usr/bin/env bash
set -euo pipefail

# Builds the standalone https://demo.perchframe.org static SPA bundle into _demo_site/.
# Safe to run standalone on Cloudflare Pages (Build command: bash scripts/build-demo.sh,
# Build output directory: _demo_site) or called from scripts/build-site.sh.

ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
cd "${ROOT_DIR}"

if [ ! -d web/node_modules ]; then
  npm --prefix web ci
fi

if [ "${SKIP_VITE_DEMO_BUILD:-0}" != "1" ]; then
  npm --prefix web run build:demo
fi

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

mkdir -p _demo_site
find _demo_site -mindepth 1 -delete
cp -R web/dist-demo/. _demo_site/
rm -rf _demo_site/flash
if [ -d docs/demo-audio ]; then
  cp -R docs/demo-audio _demo_site/demo-audio
fi
printf 'demo.perchframe.org\n' > _demo_site/CNAME

# Root-relative asset paths in index.html so deep SPA routes (e.g. /yard/frames/default/studio) resolve /assets/... cleanly
sed -E 's#(src|href)="\./#\1="/#g' _demo_site/index.html > _demo_site/index.html.tmp
mv _demo_site/index.html.tmp _demo_site/index.html
inject_ga _demo_site/index.html

# On Cloudflare Pages (CF_PAGES=1), omitting 404.html enables native HTTP 200 SPA routing for all deep links.
# Elsewhere (local preview / GitHub Pages), 404.html serves the SPA fallback.
if [ "${CF_PAGES:-0}" != "1" ]; then
  cp _demo_site/index.html _demo_site/404.html
fi
