#!/usr/bin/env bash
# Render a corpus of .mmd files to SVG with official Mermaid 11.17.2.
# Development-only oracle: never used by the mdssg build or runtime.
#
#   npm install
#   npx puppeteer browsers install chrome
#   ./render.sh /tmp/mermaid-corpus /tmp/mermaid-reference
#
# Set JOBS to control parallelism (default 4). mmdc uses Chromium; on root/CI
# hosts the generated puppeteer config disables the sandbox.
set -euo pipefail

in=${1:?usage: render.sh <corpus-dir> <output-dir>}
out=${2:?usage: render.sh <corpus-dir> <output-dir>}
here=$(cd "$(dirname "$0")" && pwd)
mmdc="$here/node_modules/.bin/mmdc"
if [[ ! -x "$mmdc" ]]; then
  echo "mmdc not found; run 'npm install' in $here" >&2
  exit 2
fi

version=$(node -p "require('$here/node_modules/mermaid/package.json').version")
if [[ "$version" != "11.17.2" ]]; then
  echo "mermaid version is $version, expected 11.17.2" >&2
  exit 2
fi

cfg=$(mktemp)
trap 'rm -f "$cfg"' EXIT
printf '{"args":["--no-sandbox","--disable-setuid-sandbox"]}\n' >"$cfg"
mkdir -p "$out"

render_one() {
  src=$1
  rel=${src#"$in"/}
  dst="$out/${rel%.mmd}.svg"
  mkdir -p "$(dirname "$dst")"
  "$mmdc" -q -p "$cfg" -i "$src" -o "$dst"
}

export -f render_one
export in out cfg mmdc
find "$in" -name '*.mmd' -print0 |
  xargs -0 -P "${JOBS:-4}" -I{} bash -c 'render_one "$@"' _ {}
echo "rendered $(find "$out" -name '*.svg' | wc -l) SVG file(s) -> $out"
