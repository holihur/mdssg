#!/bin/sh
# Run mermaidparity over a directory containing paired NAME.mmd / NAME.svg
# reference files. Intended for dev-only official-reference runs.
set -eu
DIR=${1:?usage: mermaid-parity.sh DIR [-tol 0.05] [-fail]}
shift
total=0
pass=0
for src in "$DIR"/*.mmd; do
  [ -f "$src" ] || continue
  ref="${src%.mmd}.svg"
  [ -f "$ref" ] || continue
  total=$((total + 1))
  if go run ./cmd/mermaidparity -src "$src" -ref "$ref" "$@" >/dev/null 2>&1; then
    pass=$((pass + 1))
  else
    echo "FAIL $src"
  fi
done
echo "mermaidparity: $pass/$total passed"
