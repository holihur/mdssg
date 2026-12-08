#!/usr/bin/env bash
# CI compatibility gate for the frozen Mermaid corpus.
#   MERMAID_CORPUS=/tmp/mermaid-corpus ./tools/mermaid-compat.sh
set -euo pipefail
corpus=${1:-${MERMAID_CORPUS:-}}
if [[ -z "$corpus" ]]; then
  echo "usage: $0 <corpus-dir>   (or set MERMAID_CORPUS)" >&2
  exit 2
fi
exec go run ./cmd/mermaidcompat -fail "$corpus"
