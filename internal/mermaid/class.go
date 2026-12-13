package mermaid

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"mdssg/internal/dagre"
)

type classInfo struct {
	name       string
	label      string
	annotation string
	namespace  string
	members    []string
	classes    []string
	style      flowStyle
	link       string
	order      int
	w, h       float64
	headerH    float64
	x, y       float64
}

type classNote struct {
	text   string
	target string
}

type classRelation struct {
	from, to *classInfo
	op       string
	label    string
	cardFrom string
	cardTo   string
}

type classParser struct {
	classes         map[string]*classInfo
	order           []*classInfo
	rels            []classRelation
	namespace       string
	classDefs       map[string]flowStyle
	nodeStyles      map[string]flowStyle
	namespaceLabels map[string]string
	notes           []classNote
}

func parseClass(src string) (*Scene, error) {
	p := &classParser{classes: make(map[string]*classInfo), classDefs: make(map[string]flowStyle), nodeStyles: make(map[string]flowStyle), namespaceLabels: make(map[string]string)}
	lines := strings.Split(src, "\n")
	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "" || strings.HasPrefix(line, "%%") {
			continue
		}
		lower := strings.ToLower(line)
		if strings.HasPrefix(lower, "namespace ") {
			rest := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(line[len("namespace "):]), "{"))
			id, label := splitClassLabel(rest)
			p.namespace = id
			p.namespaceLabels[id] = label
			continue
		}
		if line == "}" {
			p.namespace = ""
			continue
		}
		if strings.HasPrefix(lower, "classdiagram") || strings.HasPrefix(lower, "direction ") {
			continue
		}
		if strings.HasPrefix(lower, "note ") {
			rest := strings.TrimSpace(line[5:])
			target := ""
			if strings.HasPrefix(strings.ToLower(rest), "for ") {
				rest = strings.TrimSpace(rest[4:])
				if open := strings.IndexByte(rest, ' '); open > 0 {
					target = strings.Trim(rest[:open], "`\"")
					rest = strings.TrimSpace(rest[open+1:])
				}
			}
			note := classNote{text: unquote(rest), target: target}
			p.notes = append(p.notes, note)
			// Notes are semantic annotations and participate in parity checks.
			continue
		}
		if strings.HasPrefix(line, "<<") {
			if end := strings.Index(line, ">>"); end > 2 {
				ann := strings.TrimSpace(line[2:end])
				name := strings.TrimSpace(line[end+2:])
				if name != "" {
					p.class(name).annotation = ann
				}
			}
			continue
		}
		if strings.HasPrefix(lower, "link ") || strings.HasPrefix(lower, "click ") {
			rest := strings.TrimSpace(line[strings.IndexByte(line, ' ')+1:])
			fields := strings.Fields(rest)
			if len(fields) > 0 {
				name := fields[0]
				url := ""
				if i := strings.IndexByte(rest, '"'); i >= 0 {
					if j := strings.IndexByte(rest[i+1:], '"'); j >= 0 {
						url = rest[i+1 : i+1+j]
					}
				}
				if url == "" && len(fields) > 1 {
					url = strings.Trim(fields[1], `"'`)
				}
				if c := p.classes[name]; c != nil {
					c.link = url
				}
			}
			continue
		}
		if strings.HasPrefix(lower, "cssclass ") {
			rest := strings.TrimSpace(line[len("cssClass "):])
			if i := strings.IndexByte(rest, '"'); i >= 0 {
				if j := strings.IndexByte(rest[i+1:], '"'); j >= 0 {
					name := rest[i+1 : i+1+j]
					class := strings.TrimSpace(rest[i+j+2:])
					if class != "" {
						p.class(name).classes = append(p.class(name).classes, class)
					}
				}
			}
			continue
		}
		if strings.HasPrefix(lower, "classdef ") {
			rest := strings.TrimSpace(line[len("classDef "):])
			if name, props, ok := strings.Cut(rest, " "); ok {
				p.classDefs[name] = parseFlowStyle(props)
			}
			continue
		}
		if strings.HasPrefix(lower, "style ") {
			rest := strings.TrimSpace(line[len("style "):])
			if name, props, ok := strings.Cut(rest, " "); ok {
				p.nodeStyles[name] = parseFlowStyle(props)
			}
			continue
		}
		if strings.HasPrefix(lower, "class ") && strings.HasSuffix(line, "{") {
			name, label := splitClassLabel(strings.TrimSpace(line[6 : len(line)-1]))
			name, class := splitStyleClass(name)
			ann := ""
			if idx := strings.Index(name, "<<"); idx >= 0 {
				if end := strings.Index(name[idx:], ">>"); end >= 0 {
					ann = strings.TrimSpace(name[idx+2 : idx+end])
					name = strings.TrimSpace(name[:idx] + name[idx+end+2:])
				}
			}
			if name == "" || strings.ContainsAny(name, "{}[]") {
				return nil, diagnose("classDiagram", i+1, "invalid class name %q", name)
			}
			if name == "" || strings.ContainsAny(name, "{}[]") {
				return nil, diagnose("classDiagram", i+1, "invalid class name %q", name)
			}
			c := p.class(name)
			if label != "" {
				c.label = label
			}
			if class != "" {
				c.classes = append(c.classes, class)
			}
			c.annotation = ann
			c.namespace = p.namespace
			for i+1 < len(lines) {
				i++
				member := strings.TrimSpace(lines[i])
				if member == "}" {
					break
				}
				if strings.HasPrefix(member, "<<") && strings.HasSuffix(member, ">>") {
					c.annotation = strings.TrimSpace(member[2 : len(member)-2])
					continue
				}
				if member == "" {
					c.members = append(c.members, "")
					continue
				}
				if !strings.HasPrefix(member, "%%") {
					c.members = append(c.members, unquote(member))
				}
			}
			continue
		}
		if strings.HasPrefix(lower, "class ") {
			rest := strings.TrimSpace(line[6:])
			rest, label := splitClassLabel(rest)
			if strings.HasPrefix(rest, "`") {
				p.class(strings.Trim(rest, "`"))
				continue
			}
			if idx := strings.Index(rest, "<<"); idx > 0 {
				ann := ""
				if end := strings.Index(rest[idx:], ">>"); end >= 0 {
					ann = strings.TrimSpace(rest[idx+2 : idx+end])
				}
				c := p.class(strings.TrimSpace(rest[:idx]))
				c.annotation = ann
				c.namespace = p.namespace
				continue
			}
			fields := strings.Fields(rest)
			if len(fields) >= 2 && !strings.Contains(fields[1], ":::") && !strings.Contains(fields[1], "[") {
				c := p.class(fields[0])
				c.classes = append(c.classes, fields[1:]...)
				continue
			}
			name, class := splitStyleClass(rest)
			ann := ""
			if idx := strings.Index(name, "<<"); idx >= 0 {
				if end := strings.Index(name[idx:], ">>"); end >= 0 {
					ann = strings.TrimSpace(name[idx+2 : idx+end])
					name = strings.TrimSpace(name[:idx] + name[idx+end+2:])
				}
			}
			c := p.class(name)
			if label != "" {
				c.label = label
			}
			if class != "" {
				c.classes = append(c.classes, class)
			}
			c.annotation = ann
			c.namespace = p.namespace
			continue
		}
		if idx := strings.Index(line, ":"); idx > 0 && !strings.Contains(line[:idx], "--") && !strings.Contains(line[:idx], "..") {
			name := strings.TrimSpace(line[:idx])
			member := strings.TrimSpace(line[idx+1:])
			if member != "" && !strings.ContainsAny(name, " <|*o") {
				c := p.class(name)
				c.members = append(c.members, member)
				continue
			}
		}
		if op, idx := findRelation(line); idx >= 0 {
			left := strings.TrimSpace(line[:idx])
			right := strings.TrimSpace(line[idx+len(op):])
			label := ""
			if colon := strings.IndexByte(right, ':'); colon >= 0 {
				label = strings.TrimSpace(right[colon+1:])
				right = strings.TrimSpace(right[:colon])
			}
			fromName, cardFrom := splitClassSide(left, true)
			toName, cardTo := splitClassSide(right, false)
			fromName = strings.Trim(fromName, "`")
			toName = strings.Trim(toName, "`")
			fromName, fromClass := splitStyleClass(fromName)
			toName, toClass := splitStyleClass(toName)
			if fromName == "" || toName == "" {
				return nil, diagnose("classDiagram", i+1, "relation is missing a class")
			}
			from := p.class(fromName)
			to := p.class(toName)
			if fromClass != "" {
				from.classes = append(from.classes, fromClass)
			}
			if toClass != "" {
				to.classes = append(to.classes, toClass)
			}
			p.rels = append(p.rels, classRelation{
				from: from, to: to, op: op,
				label: stripStyleClass(label), cardFrom: cardFrom, cardTo: cardTo,
			})
		}
	}
	if len(p.order) == 0 {
		return nil, fmt.Errorf("class diagram has no classes")
	}
	for _, c := range p.order {
		if st, ok := p.nodeStyles[c.name]; ok {
			c.style = mergeFlowStyle(c.style, st)
		}
		for _, cls := range c.classes {
			if st, ok := p.classDefs[cls]; ok {
				c.style = mergeFlowStyle(c.style, st)
			}
		}
	}
	p.measure()
	scene := p.layout()
	scene.fit()
	return scene, nil
}

func (p *classParser) class(name string) *classInfo {
	name = stripStyleClass(strings.Trim(unquote(strings.TrimSpace(name)), "`"))
	if c, ok := p.classes[name]; ok {
		return c
	}
	c := &classInfo{name: name, label: name, order: len(p.order)}
	p.classes[name] = c
	p.order = append(p.order, c)
	return c
}

var relationOps = []string{"<|--|>", "<|..|>", "<-->", "<..>", "..|>", "<|..", "--|>", "<|--", "*--", "--*", "o--", "o..", "..o", "..*", "..>", "-->", "--", ".."}

func findRelation(line string) (string, int) {
	best, bestIdx := "", -1
	for _, op := range relationOps {
		if idx := strings.Index(line, op); idx >= 0 && (bestIdx < 0 || idx < bestIdx || (idx == bestIdx && len(op) > len(best))) {
			best, bestIdx = op, idx
		}
	}
	return best, bestIdx
}

func splitClassLabel(s string) (string, string) {
	s = strings.TrimSpace(s)
	if open := strings.IndexByte(s, '['); open > 0 {
		if close := strings.IndexByte(s[open:], ']'); close >= 0 {
			label := unquote(strings.TrimSpace(s[open+1 : open+close]))
			return strings.TrimSpace(s[:open]), label
		}
	}
	return s, ""
}

// splitClassSide extracts an optional cardinality and the class name.
func splitClassSide(s string, cardAtEnd bool) (string, string) {
	s = strings.TrimSpace(s)
	card := ""
	if idx := strings.IndexByte(s, '"'); idx >= 0 {
		if end := strings.IndexByte(s[idx+1:], '"'); end >= 0 {
			end += idx + 1
			card = strings.TrimSpace(s[idx+1 : end])
			if cardAtEnd {
				s = strings.TrimSpace(s[:idx])
			} else {
				s = strings.TrimSpace(s[end+1:])
			}
		}
	}
	return unquote(s), card
}

func (p *classParser) measure() {
	for _, c := range p.order {
		w := flowTextWidth(c.label, 16)
		for _, member := range c.members {
			if member != "" {
				w = maxFloat(w, flowTextWidth(member, 16))
			}
		}
		c.w = w + 26
		c.headerH = 48
		if c.annotation != "" {
			c.headerH = 64
		}
		c.h = 84 + float64(len(c.members))*24
		if len(c.members) > 0 {
			c.h += 12
		}
		if c.annotation != "" {
			c.h += 16
		}
	}
}

func (p *classParser) layout() *Scene {
	var namespaces []string
	seenNS := make(map[string]bool)
	for _, c := range p.order {
		if c.namespace != "" && !seenNS[c.namespace] {
			seenNS[c.namespace] = true
			namespaces = append(namespaces, c.namespace)
		}
	}

	g := dagre.NewGraph(true, len(namespaces) > 0)
	g.Graph().RankDir = "TB"
	g.Graph().Ranker = "forward-longest-path"
	g.Graph().Nodesep = 50
	g.Graph().Ranksep = 50
	g.Graph().Edgesep = 20
	g.Graph().MarginX = 8
	g.Graph().MarginY = 8
	nsID := func(ns string) string { return "__ns_" + ns }
	for _, ns := range namespaces {
		g.SetNode(nsID(ns), &dagre.Label{Width: 0, Height: 0, Rank: -1})
	}
	for _, c := range p.order {
		g.SetNode(c.name, &dagre.Label{Width: c.w, Height: c.h})
		if c.namespace != "" {
			g.SetParent(c.name, nsID(c.namespace))
		}
	}
	for i, rel := range p.rels {
		label := &dagre.Label{Weight: 1, MinLen: 1, LabelPos: "c"}
		if rel.label != "" {
			label.Width = textWidth(rel.label, 11) + 8
			label.Height = 17
		}
		g.SetEdgeNamed(rel.from.name, rel.to.name, strconv.Itoa(i), label)
	}
	dagre.ResetUniqueID()
	dagre.Layout(g)

	for _, c := range p.order {
		if n := g.Node(c.name); n != nil {
			c.x, c.y = n.X, n.Y
		}
	}
	p.adjustNotedChildren()
	s := &Scene{Width: g.Graph().Width, Height: g.Graph().Height}
	for _, c := range p.order {
		s.Nodes = append(s.Nodes, SceneNode{ID: c.name, Label: c.label, X: c.x, Y: c.y, W: c.w, H: c.h})
	}
	for i, rel := range p.rels {
		if l := g.EdgeNamed(rel.from.name, rel.to.name, strconv.Itoa(i)); l != nil {
			pts := make([]Point, 0, len(l.Points))
			for _, pt := range l.Points {
				pts = append(pts, Point{X: pt.X, Y: pt.Y})
			}
			s.Edges = append(s.Edges, SceneEdge{From: rel.from.name, To: rel.to.name, Label: rel.label, Points: pts})
		}
	}
	for _, ns := range namespaces {
		n := g.Node(nsID(ns))
		if n == nil || n.Width <= 0 || n.Height <= 0 {
			continue
		}
		left, top := n.X-n.Width/2, n.Y-n.Height/2-18
		s.addRect(Rect{X: left, Y: top, W: n.Width, H: n.Height + 18, RX: 8, Fill: ColorSurfaceAlt, Stroke: ColorBorder, StrokeSize: 1.2})
		nsLabel := p.namespaceLabels[ns]
		if nsLabel == "" {
			nsLabel = ns
		}
		s.addText(Text{X: left + 12, Y: top + 16, Content: nsLabel, Size: 12, Bold: true, Color: ColorMuted})
	}
	for _, c := range p.order {
		left, top := c.x-c.w/2, c.y-c.h/2
		fill, stroke, sw := c.style.fill, c.style.stroke, 1.2
		if c.style.strokeWidth > 0 {
			sw = c.style.strokeWidth
		}
		s.addRect(Rect{X: left, Y: top, W: c.w, H: c.h, RX: 4, Fill: ColorSurface, FillHex: fill, Stroke: ColorBorder, StrokeHex: stroke, StrokeSize: sw})
		s.addLine(Line{X1: left, Y1: top + c.headerH, X2: left + c.w, Y2: top + c.headerH, Stroke: ColorBorder, StrokeHex: stroke, Width: 1})
		if c.annotation != "" {
			s.addText(Text{X: left + 12, Y: top + 16, Content: "«" + c.annotation + "»", Size: 11, Color: ColorMuted})
		}
		nameY := top + 20
		if c.annotation != "" {
			nameY = top + 36
		}
		s.addText(Text{X: left + 12, Y: nameY, Content: c.label, Size: 13, Bold: true, Color: ColorText, ColorHex: c.style.text, Href: c.link})
		for i, member := range c.members {
			if member == "" {
				continue
			}
			s.addText(Text{X: left + 12, Y: top + c.headerH + 16 + float64(i)*18, Content: member, Size: 12, Color: ColorText})
		}
	}
	for i, rel := range p.rels {
		l := g.EdgeNamed(rel.from.name, rel.to.name, strconv.Itoa(i))
		if l != nil {
			s.drawClassRelationPoints(rel, l)
		}
	}
	yNote := 18.0
	for _, note := range p.notes {
		if note.text == "" {
			continue
		}
		x, y := 24.0, yNote
		if note.target != "" {
			if c := p.classes[note.target]; c != nil {
				x = c.x + c.w/2 + 14
				y = c.y - 16
			}
		}
		w := maxFloat(120, textWidth(note.text, 10)+20)
		s.addRect(Rect{X: x, Y: y, W: w, H: 28, RX: 4, Fill: ColorSurfaceAlt, Stroke: ColorBorder, StrokeSize: 1})
		s.addText(Text{X: x + 10, Y: y + 18, Content: note.text, Size: 10, Color: ColorText})
		s.Notes = append(s.Notes, note.text)
		s.Width = maxFloat(s.Width, x+w+8)
		s.Height = maxFloat(s.Height, y+36)
		yNote += 34
	}
	return s
}

func (p *classParser) adjustNotedChildren() {
	for _, note := range p.notes {
		if note.target == "" {
			continue
		}
		child := p.classes[note.target]
		if child == nil {
			continue
		}
		var parent *classInfo
		for _, rel := range p.rels {
			if rel.to == child {
				parent = rel.from
				break
			}
		}
		if parent == nil {
			continue
		}
		siblings := make([]*classInfo, 0, 3)
		for _, rel := range p.rels {
			if rel.from == parent && rel.to != child {
				siblings = append(siblings, rel.to)
			}
		}
		if len(siblings) < 2 {
			continue
		}
		// A note reserves horizontal space beside its target. Shift the
		// remaining children to the right so the parent is centered over
		// them instead of over the note.
		shift := maxFloat(24, textWidth(note.text, 10)/3)
		for _, c := range siblings {
			if c.x > child.x {
				c.x += shift
			}
		}
		sum := 0.0
		for _, c := range siblings {
			sum += c.x
		}
		parent.x = sum / float64(len(siblings))
	}
}

func (s *Scene) drawClassRelationPoints(rel classRelation, l *dagre.Label) {
	var pts []Point
	for _, p := range l.Points {
		pts = append(pts, Point{X: p.X, Y: p.Y})
	}
	if len(pts) < 2 {
		from := rectEdgePoint(rel.from.x, rel.from.y, rel.from.w, rel.from.h, Point{X: rel.to.x, Y: rel.to.y})
		to := rectEdgePoint(rel.to.x, rel.to.y, rel.to.w, rel.to.h, Point{X: rel.from.x, Y: rel.from.y})
		pts = []Point{from, to}
	}
	for i := 0; i < len(pts)-1; i++ {
		line := Line{X1: pts[i].X, Y1: pts[i].Y, X2: pts[i+1].X, Y2: pts[i+1].Y, Stroke: ColorMuted, Width: 1.3}
		if strings.Contains(rel.op, "..") {
			line.Dash = []float64{5, 4}
		}
		s.addLine(line)
	}
	endA, endB := pts[len(pts)-1], pts[len(pts)-2]
	startA, startB := pts[0], pts[1]
	switch rel.op {
	case "-->", "..>":
		s.addPolygon(arrowPolygon(endA, endB, 9))
	case "<-->", "<..>":
		s.addPolygon(arrowPolygon(endA, endB, 9))
		s.addPolygon(arrowPolygon(startA, startB, 9))
	case "<|--|>", "<|..|>":
		s.addPolygon(openArrow(endA, endB, 12))
		s.addPolygon(openArrow(startA, startB, 12))
	case "<|--", "<|..":
		s.addPolygon(openArrow(startA, startB, 12))
	case "..|>", "--|>":
		s.addPolygon(openArrow(endA, endB, 12))
	case "*--", "..*":
		s.addPolygon(diamondHead(startA, startB, 12, true))
	case "o--", "o..":
		s.addPolygon(diamondHead(startA, startB, 12, false))
	case "--*", "..o":
		s.addPolygon(diamondHead(endA, endB, 12, true))
	}
	if rel.label != "" {
		mx, my := l.X, l.Y
		if mx == 0 && my == 0 {
			mx, my = (startA.X+endA.X)/2, (startA.Y+endA.Y)/2
		}
		s.lineLabel(rel.label, mx, my, 11)
	}
	if rel.cardFrom != "" {
		s.addText(Text{X: startA.X, Y: startA.Y - 6, Content: rel.cardFrom, Size: 11, Anchor: AnchorMiddle, Color: ColorMuted})
	}
	if rel.cardTo != "" {
		s.addText(Text{X: endA.X, Y: endA.Y - 6, Content: rel.cardTo, Size: 11, Anchor: AnchorMiddle, Color: ColorMuted})
	}
}

func unit(from, to Point) (float64, float64) {
	dx, dy := to.X-from.X, to.Y-from.Y
	length := math.Hypot(dx, dy)
	if length < 0.001 {
		return 0, 0
	}
	return dx / length, dy / length
}

func openArrow(tip, from Point, size float64) Polygon {
	p := arrowPolygon(tip, from, size)
	p.Fill = ColorSurfaceAlt
	p.Stroke = ColorMuted
	p.StrokeSize = 1.2
	return p
}

func diamondHead(tip, from Point, size float64, filled bool) Polygon {
	ux, uy := unit(from, tip)
	baseX, baseY := tip.X-ux*size, tip.Y-uy*size
	midX, midY := tip.X-ux*size/2, tip.Y-uy*size/2
	px, py := -uy*size*0.4, ux*size*0.4
	p := Polygon{
		Points: []Point{
			{X: tip.X, Y: tip.Y},
			{X: midX + px, Y: midY + py},
			{X: baseX, Y: baseY},
			{X: midX - px, Y: midY - py},
		},
		Fill: ColorSurfaceAlt, Stroke: ColorMuted, StrokeSize: 1.2,
	}
	if filled {
		p.Fill = ColorMuted
	}
	return p
}
