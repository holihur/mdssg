package mermaid

import (
	"fmt"
	"strings"
)

type erRelation struct {
	leftCard  string
	rightCard string
}

func parseER(src string) (*Scene, error) {
	p := &flowParser{
		nodesep:     60,
		ranksep:     100,
		edgesep:     20,
		marginx:     22,
		marginy:     8,
		nodes:       make(map[string]*flowNode),
		clusterByID: make(map[string]*flowCluster),
		classDefs:   make(map[string]flowStyle),
		nodeStyles:  make(map[string]flowStyle),
		linkStyles:  make(map[int]flowStyle),
		erColumns:   true,
	}
	lines := strings.Split(src, "\n")
	var stack []*flowCluster
	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "" || strings.HasPrefix(line, "%%") {
			continue
		}
		lower := strings.ToLower(line)
		if strings.HasPrefix(lower, "erdiagram") || strings.HasPrefix(lower, "direction ") {
			continue
		}
		if strings.HasPrefix(lower, "subgraph ") {
			rest := strings.TrimSpace(line[len("subgraph "):])
			id, title := rest, rest
			if open := strings.IndexByte(rest, '['); open > 0 {
				if close := strings.LastIndexByte(rest, ']'); close > open {
					id = strings.TrimSpace(rest[:open])
					title = unquote(strings.TrimSpace(rest[open+1 : close]))
				}
			} else {
				title = unquote(title)
			}
			if id == "" || title == "" {
				continue
			}
			c := &flowCluster{id: "__sg_" + sanitizeID(id), title: title}
			if len(stack) > 0 {
				c.parent = stack[len(stack)-1].id
			}
			c.node = &flowNode{id: c.id, label: title, shape: shapeRect, cluster: c, parent: c.parent, order: len(p.order)}
			p.clusters = append(p.clusters, c)
			p.clusterByID[id] = c
			p.clusterByID[c.id] = c
			p.nodes[c.id] = c.node
			p.order = append(p.order, c.node)
			stack = append(stack, c)
			p.stack = stack
			continue
		}
		if line == "end" {
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
				p.stack = stack
			}
			continue
		}
		if strings.HasPrefix(lower, "classdef ") || strings.HasPrefix(lower, "class ") || strings.HasPrefix(lower, "style ") {
			handleStyleLine(p, line)
			continue
		}
		if strings.HasSuffix(line, "{") && !strings.Contains(line, "--") && !strings.Contains(line, "..") {
			raw := strings.TrimSpace(strings.TrimSuffix(line, "{"))
			raw, class := splitStyleClass(raw)
			name, label := parseEntityName(raw)
			if name == "" {
				return nil, diagnose("erDiagram", i+1, "entity has no name")
			}
			n := p.node(name)
			n.shape = shapeEntity
			n.label = label
			if class != "" {
				n.classes = append(n.classes, class)
			}
			for i+1 < len(lines) {
				i++
				attr := strings.TrimSpace(lines[i])
				if attr == "}" {
					break
				}
				if attr != "" && !strings.HasPrefix(attr, "%%") {
					n.attrs = append(n.attrs, formatERAttr(attr))
				}
			}
			continue
		}
		if alias, ok := parseERAlias(line); ok {
			from, to := p.node(alias.from), p.node(alias.to)
			from.shape, to.shape = shapeEntity, shapeEntity
			if alias.fromClass != "" {
				from.classes = append(from.classes, alias.fromClass)
			}
			if alias.toClass != "" {
				to.classes = append(to.classes, alias.toClass)
			}
			p.edges = append(p.edges, &flowEdge{
				from: from, to: to, label: alias.label,
				er: &erRelation{leftCard: alias.leftCard, rightCard: alias.rightCard},
			})
			continue
		}
		op, idx := "", -1
		for _, candidate := range []string{"--", ".."} {
			if j := strings.Index(line, candidate); j >= 0 && (idx < 0 || j < idx) {
				op, idx = candidate, j
			}
		}
		if idx < 0 {
			if !strings.ContainsAny(line, "{}") {
				name, class := splitStyleClass(unquote(line))
				n := p.node(name)
				n.shape = shapeEntity
				n.label = name
				if class != "" {
					n.classes = append(n.classes, class)
				}
			}
			continue
		}
		left := strings.TrimSpace(line[:idx])
		right := strings.TrimSpace(line[idx+len(op):])
		label := ""
		if colon := findRelationColon(right); colon >= 0 {
			label = unquote(stripStyleClass(strings.TrimSpace(right[colon+1:])))
			right = stripStyleClass(strings.TrimSpace(right[:colon]))
		}
		leftCard, leftName := splitERCard(left, true)
		rightCard, rightName := splitERCard(right, false)
		leftName, leftClass := splitStyleClass(leftName)
		rightName, rightClass := splitStyleClass(rightName)
		if leftName == "" || rightName == "" {
			return nil, diagnose("erDiagram", i+1, "relation is missing an entity")
		}
		from, to := p.node(leftName), p.node(rightName)
		from.shape, to.shape = shapeEntity, shapeEntity
		if leftClass != "" {
			from.classes = append(from.classes, leftClass)
		}
		if rightClass != "" {
			to.classes = append(to.classes, rightClass)
		}
		p.edges = append(p.edges, &flowEdge{
			from: from, to: to, label: label,
			er: &erRelation{leftCard: leftCard, rightCard: rightCard},
		})
	}
	if len(p.order) == 0 {
		return nil, fmt.Errorf("empty ER diagram")
	}
	p.resolveStyles()
	p.measure()
	scene := p.layout("TB")
	scene.fit()
	return scene, nil
}

type erAlias struct {
	from, to, fromClass, toClass, label string
	leftCard, rightCard                 string
}

func parseERAlias(line string) (erAlias, bool) {
	idx := strings.Index(strings.ToLower(line), " to ")
	if idx < 0 {
		return erAlias{}, false
	}
	left := strings.TrimSpace(line[:idx])
	rest := strings.TrimSpace(line[idx+4:])
	label := ""
	if colon := findRelationColon(rest); colon >= 0 {
		label = unquote(strings.TrimSpace(rest[colon+1:]))
		rest = strings.TrimSpace(rest[:colon])
	}
	lf := strings.Fields(left)
	rf := strings.Fields(rest)
	if len(lf) < 1 || len(rf) < 1 {
		return erAlias{}, false
	}
	leftName, leftClass := splitStyleClass(lf[0])
	rightName, rightClass := splitStyleClass(rf[len(rf)-1])
	if leftName == "" || rightName == "" {
		return erAlias{}, false
	}
	leftCard := strings.Join(lf[1:], " ")
	rightCard := strings.Join(rf[:len(rf)-1], " ")
	return erAlias{
		from: leftName, to: rightName, fromClass: leftClass, toClass: rightClass,
		label: label, leftCard: erCardSymbol(leftCard), rightCard: erCardSymbol(rightCard),
	}, true
}

func erCardSymbol(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	switch s {
	case "1", "one", "only one":
		return "||"
	case "0..1", "zero or one", "optionally one":
		return "o|"
	case "0..*", "zero or more", "many", "zero or many":
		return "o{"
	case "1..*", "one or more", "one or many":
		return "|{"
	}
	return s
}

func formatERAttr(s string) string {
	fields := splitERFields(s)
	for i := range fields {
		fields[i] = strings.Trim(fields[i], `"'`)
	}
	return strings.Join(fields, "  ")
}

func splitERFields(s string) []string {
	var out []string
	var b strings.Builder
	quote := byte(0)
	for i := 0; i < len(s); i++ {
		c := s[i]
		if quote != 0 {
			b.WriteByte(c)
			if c == quote {
				quote = 0
			}
			continue
		}
		if c == '"' || c == '\'' {
			quote = c
			b.WriteByte(c)
			continue
		}
		if c == ' ' || c == '\t' {
			if strings.TrimSpace(b.String()) != "" {
				out = append(out, b.String())
				b.Reset()
			}
			continue
		}
		b.WriteByte(c)
	}
	if strings.TrimSpace(b.String()) != "" {
		out = append(out, b.String())
	}
	return out
}

func parseEntityName(raw string) (string, string) {
	raw = stripStyleClass(strings.TrimSpace(raw))
	if open := strings.IndexByte(raw, '['); open >= 0 {
		id := strings.TrimSpace(raw[:open])
		label := strings.TrimSpace(strings.TrimSuffix(raw[open+1:], "]"))
		return unquote(id), unquote(label)
	}
	return unquote(raw), unquote(raw)
}

func findRelationColon(s string) int {
	quote := byte(0)
	for i := 0; i < len(s); i++ {
		if quote != 0 {
			if s[i] == quote {
				quote = 0
			}
			continue
		}
		if s[i] == '"' || s[i] == '\'' {
			quote = s[i]
			continue
		}
		if s[i] == ':' {
			return i
		}
	}
	return -1
}

func splitERCard(s string, left bool) (card, name string) {
	s = strings.TrimSpace(s)
	if left {
		i := len(s)
		for i > 0 && strings.ContainsRune("|o{}", rune(s[i-1])) {
			i--
		}
		return s[i:], strings.TrimSpace(s[:i])
	}
	i := 0
	for i < len(s) && strings.ContainsRune("|o{}", rune(s[i])) {
		i++
	}
	return s[:i], strings.TrimSpace(s[i:])
}

func (s *Scene) drawEREdge(e *flowEdge) {
	if e.from == e.to {
		return
	}
	var pts []Point
	for _, p := range e.points {
		pts = append(pts, Point{X: p.X, Y: p.Y})
	}
	if len(pts) < 2 {
		from := rectEdgePoint(e.from.x, e.from.y, e.from.w, e.from.h, Point{X: e.to.x, Y: e.to.y})
		to := rectEdgePoint(e.to.x, e.to.y, e.to.w, e.to.h, Point{X: e.from.x, Y: e.from.y})
		pts = []Point{from, to}
	}
	for i := 0; i < len(pts)-1; i++ {
		s.addLine(Line{X1: pts[i].X, Y1: pts[i].Y, X2: pts[i+1].X, Y2: pts[i+1].Y, Stroke: ColorMuted, Width: 1.3})
	}
	if e.label != "" {
		mid := len(pts) / 2
		s.lineLabel(e.label, (pts[mid-1].X+pts[mid].X)/2, (pts[mid-1].Y+pts[mid].Y)/2, 11)
	}
	if e.er != nil {
		s.drawERMarker(pts[0], pts[1], e.er.leftCard)
		s.drawERMarker(pts[len(pts)-1], pts[len(pts)-2], e.er.rightCard)
	}
}

func (s *Scene) drawERMarker(tip, toward Point, card string) {
	if card == "" {
		return
	}
	ux, uy := unit(toward, tip)
	px, py := -uy, ux
	bar := func(dist, half float64) {
		cx, cy := tip.X+ux*dist, tip.Y+uy*dist
		s.addLine(Line{X1: cx - px*half, Y1: cy - py*half, X2: cx + px*half, Y2: cy + py*half, Stroke: ColorMuted, Width: 1.2})
	}
	switch {
	case strings.Contains(card, "{"):
		// crow's foot at the entity end
		base := 12.0
		cx, cy := tip.X+ux*base, tip.Y+uy*base
		for _, spread := range []float64{-6, 0, 6} {
			s.addLine(Line{X1: tip.X, Y1: tip.Y, X2: cx + px*spread, Y2: cy + py*spread, Stroke: ColorMuted, Width: 1.2})
		}
		if strings.Contains(card, "|") {
			bar(base+4, 7)
		}
		if strings.Contains(card, "o") {
			cx, cy := tip.X+ux*(base+10), tip.Y+uy*(base+10)
			s.addEllipse(Ellipse{CX: cx, CY: cy, RX: 4, RY: 4, Fill: ColorSurfaceAlt, Stroke: ColorMuted, StrokeSize: 1})
		}
	case strings.Contains(card, "o"):
		cx, cy := tip.X+ux*12, tip.Y+uy*12
		s.addEllipse(Ellipse{CX: cx, CY: cy, RX: 4, RY: 4, Fill: ColorSurfaceAlt, Stroke: ColorMuted, StrokeSize: 1})
		if strings.Contains(card, "|") {
			bar(20, 7)
		}
	case strings.Contains(card, "|"):
		bar(5, 7)
		if strings.Count(card, "|") >= 2 {
			bar(10, 7)
		}
	}
}
