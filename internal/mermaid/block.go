package mermaid

import (
	"strconv"
	"strings"
)

// parseBlock handles Mermaid's block-beta grid syntax. The layout is still
// Dagre-based, but nested block:ID groups and wide labels are preserved as
// real containers/nodes instead of being split on whitespace.
func parseBlock(src string) (*Scene, error) {
	p := newFlowParser()
	columns := 0
	seenHeader := false
	var stack []*flowCluster
	lines := strings.Split(src, "\n")
	for i, raw := range lines {
		line := stripMermaidComment(strings.TrimSpace(raw))
		if line == "" || strings.HasPrefix(line, "%%") {
			continue
		}
		if strings.HasPrefix(line, "!!!") || strings.HasPrefix(line, "@@@") {
			return nil, diagnose("block", i+1, "invalid block statement %q", line)
		}
		lower := strings.ToLower(line)
		if lower == "block" || strings.HasPrefix(lower, "block-beta") {
			if !seenHeader {
				seenHeader = true
				continue
			}
			c := &flowCluster{id: "__sg_" + strconv.Itoa(len(p.clusters)+1), title: "block"}
			if len(stack) > 0 {
				c.parent = stack[len(stack)-1].id
			}
			c.node = &flowNode{id: c.id, label: c.title, shape: shapeRect, cluster: c, parent: c.parent, order: len(p.order)}
			p.clusters = append(p.clusters, c)
			p.clusterByID[c.id] = c
			p.nodes[c.id] = c.node
			p.order = append(p.order, c.node)
			stack = append(stack, c)
			continue
		}
		if seenHeader {
			// header already handled
		} else {
			seenHeader = true
		}
		if strings.HasPrefix(lower, "title ") {
			// Block titles are represented by the site-level scene title path.
			continue
		}
		if strings.HasPrefix(lower, "columns ") {
			if v, err := strconv.Atoi(strings.TrimSpace(line[8:])); err == nil && v > 0 {
				columns = v
			}
			continue
		}
		if handleStyleLine(p, line) {
			continue
		}
		if strings.HasPrefix(lower, "block:") {
			rest := strings.TrimSpace(line[6:])
			id, label := blockGroupHeader(rest)
			if id == "" {
				return nil, diagnose("block", i+1, "block group has no id")
			}
			c := &flowCluster{id: "__sg_" + id, title: label}
			if len(stack) > 0 {
				c.parent = stack[len(stack)-1].id
			}
			c.node = &flowNode{id: c.id, label: c.title, shape: shapeRect, cluster: c, parent: c.parent, order: len(p.order)}
			p.clusters = append(p.clusters, c)
			p.clusterByID[id] = c
			p.clusterByID[c.id] = c
			p.nodes[c.id] = c.node
			p.order = append(p.order, c.node)
			stack = append(stack, c)
			continue
		}
		if line == "end" {
			if len(stack) == 0 {
				return nil, diagnose("block", i+1, "unexpected end without open block")
			}
			stack = stack[:len(stack)-1]
			continue
		}
		if lower == "space" || strings.HasPrefix(lower, "space ") || strings.HasPrefix(lower, "space:") {
			continue
		}
		if idx := strings.Index(line, "-->"); idx >= 0 {
			leftPart := strings.TrimSpace(line[:idx])
			label := ""
			if dash := strings.Index(leftPart, "--"); dash > 0 {
				if open := strings.IndexByte(leftPart[dash:], '"'); open >= 0 {
					open += dash
					if close := strings.IndexByte(leftPart[open+1:], '"'); close >= 0 {
						label = leftPart[open+1 : open+1+close]
						leftPart = strings.TrimSpace(leftPart[:dash])
					}
				}
			}
			left := blockRefID(leftPart)
			right := blockRefID(strings.TrimSpace(line[idx+3:]))
			if left == "" || right == "" {
				return nil, diagnose("block", i+1, "edge is missing a source or target")
			}
			from, to := p.node(left), p.node(right)
			_, _, _ = p.parseNodeRef(leftPart, 0)
			_, _, _ = p.parseNodeRef(strings.TrimSpace(line[idx+3:]), 0)
			from.shape, to.shape = shapeRect, shapeRect
			p.edges = append(p.edges, &flowEdge{from: from, to: to, label: label, arrow: true})
			continue
		}

		refs := splitBlockRefs(line)
		if len(refs) == 0 {
			return nil, diagnose("block", i+1, "invalid block statement %q", line)
		}
		for _, ref := range refs {
			if strings.ToLower(ref) == "space" || strings.HasPrefix(strings.ToLower(ref), "space:") || strings.HasPrefix(strings.ToLower(ref), "space ") {
				continue
			}
			id := blockRefID(ref)
			if id == "" || !validFlowID(id) {
				return nil, diagnose("block", i+1, "invalid block reference %q", ref)
			}
			n := p.node(id)
			n.shape = shapeRect
			n.label = id
			if len(stack) > 0 {
				n.parent = stack[len(stack)-1].id
			}
			// blockArrowId<["label"]>(down) is a distinct block shape.
			if lt := strings.Index(ref, "<["); lt > 0 {
				if close := strings.Index(ref[lt+2:], "]"); close >= 0 {
					n.label = unquote(strings.TrimSpace(ref[lt+2 : lt+2+close]))
					n.shape = shapeAsymmetric
				}
			} else if _, _, ok := p.parseNodeRef(ref, 0); !ok {
				return nil, diagnose("block", i+1, "invalid block reference %q", ref)
			}
			if strings.HasPrefix(ref, id+"((") || strings.HasPrefix(ref, id+"[(") {
				n.shape = shapeCylinder
			}
		}
	}
	if len(p.order) == 0 {
		return nil, diagnose("block", headerLine(src), "empty block diagram")
	}
	p.measure()
	if columns > 0 && len(p.edges) == 0 && len(p.clusters) == 0 {
		return blockGrid(p, columns), nil
	}
	scene := p.layout("TB")
	scene.fit()
	return scene, nil
}

// splitBlockRefs splits a block row on top-level whitespace. Bracketed labels
// and quoted strings may contain spaces; columns/spans like b:2 remain one ref.
func splitBlockRefs(line string) []string {
	var out []string
	var b strings.Builder
	quote := byte(0)
	depth := 0
	flush := func() {
		s := strings.TrimSpace(b.String())
		if s != "" {
			out = append(out, s)
		}
		b.Reset()
	}
	for i := 0; i < len(line); i++ {
		c := line[i]
		if quote != 0 {
			b.WriteByte(c)
			if c == quote {
				quote = 0
			}
			continue
		}
		switch c {
		case '"', '\'':
			quote = c
			b.WriteByte(c)
		case '[', '(', '{', '<':
			depth++
			b.WriteByte(c)
		case ']', ')', '}', '>':
			if depth > 0 {
				depth--
			}
			b.WriteByte(c)
		case ' ', '\t':
			if depth == 0 {
				flush()
			} else {
				b.WriteByte(c)
			}
		default:
			b.WriteByte(c)
		}
	}
	flush()
	return out
}

// blockGrid honours `columns N` for simple, edge-free block diagrams. More
// complex nested/edge diagrams use Dagre as a structural approximation.
func blockGrid(p *flowParser, columns int) *Scene {
	const margin = 24.0
	cellW, cellH := 90.0, 40.0
	for _, n := range p.order {
		cellW = maxFloat(cellW, n.w+40)
		cellH = maxFloat(cellH, n.h+30)
	}
	rows := (len(p.order) + columns - 1) / columns
	scene := &Scene{}
	for i, n := range p.order {
		col, row := i%columns, i/columns
		n.x = margin + float64(col)*cellW + n.w/2
		n.y = margin + float64(row)*cellH + n.h/2
		scene.drawNode(n)
		scene.Nodes = append(scene.Nodes, SceneNode{ID: n.id, Label: n.label, X: n.x, Y: n.y, W: n.w, H: n.h})
	}
	scene.Width = margin*2 + float64(columns)*cellW
	scene.Height = margin*2 + float64(rows)*cellH
	scene.fit()
	return scene
}

func blockGroupHeader(rest string) (string, string) {
	rest = strings.TrimSpace(rest)
	if rest == "" {
		return "", ""
	}
	id := blockRefID(rest)
	label := id
	if open := strings.IndexAny(rest, "[("); open >= 0 {
		if close := strings.LastIndexAny(rest, "])"); close > open {
			label = unquote(strings.TrimSpace(rest[open+1 : close]))
		}
	}
	return id, label
}

func blockRefID(tok string) string {
	tok = strings.TrimSpace(tok)
	tok = strings.TrimSuffix(tok, ";")
	if tok == "" {
		return ""
	}
	if strings.HasPrefix(tok, "blockArrowId") {
		if lt := strings.Index(tok, "<["); lt > 0 {
			return tok[:lt]
		}
	}
	for i, r := range tok {
		if strings.ContainsRune("[(<{:;", r) {
			if i == 0 {
				return ""
			}
			return tok[:i]
		}
	}
	if strings.ContainsAny(tok, " \t") {
		return strings.Fields(tok)[0]
	}
	return tok
}
