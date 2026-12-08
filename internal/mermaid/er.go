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
	}
	lines := strings.Split(src, "\n")
	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "" || strings.HasPrefix(line, "%%") {
			continue
		}
		lower := strings.ToLower(line)
		if strings.HasPrefix(lower, "erdiagram") || strings.HasPrefix(lower, "direction ") {
			continue
		}
		if strings.HasPrefix(lower, "classdef ") || strings.HasPrefix(lower, "class ") || strings.HasPrefix(lower, "style ") {
			handleStyleLine(p, line)
			continue
		}
		if strings.HasSuffix(line, "{") && !strings.Contains(line, "--") && !strings.Contains(line, "..") {
			raw := strings.TrimSpace(strings.TrimSuffix(line, "{"))
			rawName, rawLabel := parseEntityName(raw)
			name, class := splitStyleClass(rawName)
			label := stripStyleClass(rawLabel)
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
					n.attrs = append(n.attrs, unquote(attr))
				}
			}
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
				name := stripStyleClass(unquote(line))
				n := p.node(name)
				n.shape = shapeEntity
				n.label = name
			}
			continue
		}
		left := strings.TrimSpace(line[:idx])
		right := strings.TrimSpace(line[idx+len(op):])
		label := ""
		if colon := findRelationColon(right); colon >= 0 {
			label = stripStyleClass(strings.TrimSpace(right[colon+1:]))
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
