# Official Mermaid reference renderer

This directory is a **development-only oracle** for the frozen Mermaid
11.17.2 compatibility target. It is not imported by `mdssg`, not required for
`go build`/`go test`, and never ships to generated sites.

The Go renderer remains pure Go and produces SVG/PDF without Node, Chromium or
client-side JavaScript. This tool exists only to generate reference SVGs for
the geometry comparator in `cmd/mermaidcompat`.

## Setup

```bash
cd tools/mermaid-reference
npm install
npx puppeteer browsers install chrome
```

`mmdc` uses Chromium. `render.sh` writes a temporary Puppeteer config that
disables the sandbox for root/CI hosts.

## Render a corpus

```bash
# Build the frozen corpus first (from the official source tree)
go run ./cmd/mermaidcorpus -src /tmp/mermaid-src -out /tmp/mermaid-corpus

# Render reference SVGs
JOBS=4 ./tools/mermaid-reference/render.sh /tmp/mermaid-corpus /tmp/mermaid-reference
```

The script rejects any `mermaid` package version other than **11.17.2**.

Reference SVGs are intentionally not committed: they are generated artifacts
and the corpus itself is large. CI can cache `/tmp/mermaid-reference` when it
runs the geometry comparator.
