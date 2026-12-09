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

Result: **25/42 within 5%**. Known deviations are listed in
[`MERMAID_COMPAT.md`](MERMAID_COMPAT.md#geometry-policy-revised). Examples:

- flowchart long LR edge label: 6.6%
- class multiple inheritance/notes: up to 69.7%
- ER dense multi-entity: 5.6–12.5%
- state single node: 5.7%

The fixtures are reference outputs only; the product build/runtime is pure Go
and does not execute Node, Chromium or client-side Mermaid.
