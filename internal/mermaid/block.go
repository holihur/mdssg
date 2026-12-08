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
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "%%") {
			continue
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
		if lower == "space" || strings.HasPrefix(lower, "space ") {
			continue
		}
		if idx := strings.Index(line, "-->"); idx >= 0 {
			left := blockRefID(strings.TrimSpace(line[:idx]))
			right := blockRefID(strings.TrimSpace(line[idx+3:]))
			if left == "" || right == "" {
				return nil, diagnose("block", i+1, "edge is missing a source or target")
			}
			from, to := p.node(left), p.node(right)
			from.shape, to.shape = shapeRect, shapeRect
			p.edges = append(p.edges, &flowEdge{from: from, to: to, arrow: true})
			continue
		}

		ref := strings.TrimSpace(line)
		id := blockRefID(ref)
		if id == "" {
			return nil, diagnose("block", i+1, "invalid block statement %q", line)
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
		} else if parsed, _, ok := p.parseNodeRef(ref, 0); ok && parsed == n {
			// parseNodeRef already applied the label and shape.
		}
		if strings.HasPrefix(ref, id+"((") {
			n.shape = shapeCylinder
		}
	}
	if len(p.order) == 0 {
		return nil, diagnose("block", headerLine(src), "empty block diagram")
	}
	_ = columns // columns is parsed and retained as syntax; Dagre lays out the grid.
	p.measure()
	scene := p.layout("TB")
	scene.fit()
	return scene, nil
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
		if strings.ContainsRune("[(<:;", r) {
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
