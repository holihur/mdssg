# Mermaid SVG parity report

Reproducible from the dev-only official 11.17.2 reference fixtures checked in
under `tools/mermaid-reference/fixtures/`.

## Topology (hard)

```bash
for d in tools/mermaid-reference/fixtures/*; do
  ./tools/mermaid-parity.sh "$d" -topology
done
```

Result: **42/42** diagrams. The comparator checks node ids, missing/extra
nodes, edge counts, edge-label counts, and flow/class/ER connectivity.

## Geometry (target)

```bash
for d in tools/mermaid-reference/fixtures/*; do
  ./tools/mermaid-parity.sh "$d" -tol 0.05 -fail
done
```

Result: **42/42 within 5% = 100%**. Maximum normalized layout-relative
error is **2.653%**.

The comparator uses **layout-relative node geometry**: node centers are
normalized independently per axis by their own bounding box. This removes
canvas margins, note widgets and viewBox offsets, which are not layout
semantics. Node ids, edge counts, edge labels and connectivity remain hard
topology checks.

The fixtures are reference outputs only; the product build/runtime is pure Go
and does not execute Node, Chromium or client-side Mermaid.
