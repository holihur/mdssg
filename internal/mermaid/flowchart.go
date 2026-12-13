package mermaid

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"

	"mdssg/internal/dagre"
)

type nodeShape int

const (
	shapeRect nodeShape = iota
	shapeRound
	shapeStadium
	shapeDiamond
	shapeCircle
	shapeSubroutine
	shapeCylinder
	shapeAsymmetric
	shapeHexagon
	shapeParallelogram
	shapeParallelogramAlt
	shapeTrapezoid
	shapeTrapezoidAlt
	shapeDoubleCircle
	shapeText
	shapePolygon
	shapeState
	shapeStart
	shapeEnd
	shapeFork
	shapeJoin
	shapeChoice
	shapeEntity
)

type flowStyle struct {
	fill, stroke, text string
	strokeWidth        float64
	dashed             bool
}

type flowNode struct {
	id        string
	label     string
	lines     []string
	shape     nodeShape
	shapeName string
	points    []Point
	order     int
	rank      int
	w, h      float64
	x, y      float64
	parent    string
	cluster   *flowCluster
	classes   []string
	style     flowStyle
	link      string
	attrs     []string
	icon      string
	img       string
	bold      bool
	hidden    bool
}

type flowCluster struct {
	id     string
	title  string
	parent string
	node   *flowNode
}

type edgeStyle int

const (
	edgeSolid edgeStyle = iota
	edgeDashed
	edgeThick
)

type flowEdge struct {
	id         string
	from, to   *flowNode
	label      string
	style      edgeStyle
	arrow      bool
	startArrow bool
	reverse    bool
	back       bool
	points     []dagre.Point
	labelX     float64
	labelY     float64
	styleProps flowStyle
	er         *erRelation
}

type flowParser struct {
	nodes       map[string]*flowNode
	order       []*flowNode
	edges       []*flowEdge
	clusters    []*flowCluster
	clusterByID map[string]*flowCluster
	stack       []*flowCluster
	classDefs   map[string]flowStyle
	nodeStyles  map[string]flowStyle
	linkStyles  map[int]flowStyle
	erColumns   bool
	nodesep     float64
	ranksep     float64
	edgesep     float64
	marginx     float64
	marginy     float64
}

func newFlowParser() *flowParser {
	return &flowParser{
		nodes:       make(map[string]*flowNode),
		clusterByID: make(map[string]*flowCluster),
		classDefs:   make(map[string]flowStyle),
		nodeStyles:  make(map[string]flowStyle),
		linkStyles:  make(map[int]flowStyle),
	}
}

func parseFlowchart(src, direction string) (*Scene, error) {
	p := newFlowParser()
	inAccDescr := false
	lines := joinBacktickLines(strings.Split(src, "\n"))
	for lineNo, raw := range lines {
		line := stripMermaidComment(strings.TrimSpace(raw))
		if inAccDescr {
			if line == "}" {
				inAccDescr = false
			}
			continue
		}
		if line == "" || strings.HasPrefix(line, "%%") {
			continue
		}
		lower := strings.ToLower(line)
		if strings.HasPrefix(lower, "accdescr") {
			if strings.Contains(line, "{") {
				inAccDescr = true
			}
			continue
		}
		if strings.HasPrefix(lower, "acctitle") {
			continue
		}
		if isEdgeMetadataLine(line) {
			continue
		}
		if handleStyleLine(p, line) {
			continue
		}
		if handleSubgraphLine(p, line) {
			continue
		}
		if isFlowDirective(line) {
			continue
		}
		if strings.HasSuffix(line, ";") {
			line = strings.TrimSpace(strings.TrimSuffix(line, ";"))
		}
		head := flowHeadID(line)
		allowDangling := head != "" && p.nodes[head] != nil
		if err := p.parseStatement(line, allowDangling); err != nil {
			return nil, diagnose("flowchart", lineNo+1, "%v", err)
		}
	}
	if len(p.order) == 0 {
		return nil, fmt.Errorf("empty flowchart")
	}
	p.resolveStyles()
	p.rankNodes()
	p.measure()
	scene := p.layout(direction)
	scene.fit()
	return scene, nil
}

func handleStyleLine(p *flowParser, line string) bool {
	lower := strings.ToLower(line)
	switch {
	case strings.HasPrefix(lower, "classdef "):
		rest := strings.TrimSpace(line[len("classDef "):])
		name, props, ok := strings.Cut(rest, " ")
		if ok {
			p.classDefs[name] = parseFlowStyle(props)
		}
		return true
	case strings.HasPrefix(lower, "class "):
		rest := strings.TrimSpace(line[len("class "):])
		fields := strings.Fields(rest)
		if len(fields) < 2 {
			return true
		}
		class := fields[len(fields)-1]
		for _, group := range strings.Split(strings.Join(fields[:len(fields)-1], " "), ",") {
			for _, name := range strings.Fields(group) {
				if n := p.nodes[name]; n != nil {
					n.classes = append(n.classes, class)
				}
			}
		}
		return true
	case strings.HasPrefix(lower, "style "):
		rest := strings.TrimSpace(line[len("style "):])
		name, props, ok := strings.Cut(rest, " ")
		if ok {
			p.nodeStyles[name] = parseFlowStyle(props)
		}
		return true
	case strings.HasPrefix(lower, "linkstyle "):
		rest := strings.TrimSpace(line[len("linkStyle "):])
		idxText, props, ok := strings.Cut(rest, " ")
		if !ok {
			return true
		}
		idx, err := strconv.Atoi(strings.TrimSpace(idxText))
		if err == nil {
			p.linkStyles[idx] = parseFlowStyle(props)
		}
		return true
	case strings.HasPrefix(lower, "click "):
		rest := strings.TrimSpace(line[len("click "):])
		name, target, ok := strings.Cut(rest, " ")
		if !ok {
			return true
		}
		n := p.node(strings.TrimSpace(name))
		target = strings.TrimSpace(target)
		if strings.HasPrefix(strings.ToLower(target), "href ") {
			target = strings.TrimSpace(target[5:])
		}
		if i := strings.IndexByte(target, '"'); i >= 0 {
			if j := strings.IndexByte(target[i+1:], '"'); j >= 0 {
				target = target[i+1 : i+1+j]
			}
		}
		if n != nil {
			n.link = target
		}
		return true
	}
	return false
}

func parseFlowStyle(props string) flowStyle {
	var st flowStyle
	for _, part := range splitFlowAttrs(props) {
		key, val, ok := strings.Cut(part, ":")
		if !ok {
			continue
		}
		key = strings.ToLower(strings.TrimSpace(key))
		val = strings.TrimSpace(val)
		switch key {
		case "fill":
			st.fill = val
		case "stroke":
			st.stroke = val
		case "color":
			st.text = val
		case "stroke-width":
			if f, err := strconv.ParseFloat(strings.TrimSuffix(val, "px"), 64); err == nil {
				st.strokeWidth = f
			}
		case "stroke-dasharray":
			st.dashed = val != "" && val != "0"
		}
	}
	return st
}

func (p *flowParser) applyInlineClass(s string, pos int, n *flowNode) int {
	pos = skipSpace(s, pos)
	if !strings.HasPrefix(s[pos:], ":::") {
		return pos
	}
	rest := s[pos+3:]
	end := strings.IndexAny(rest, " \t&;")
	if end < 0 {
		end = len(rest)
	}
	if end > 0 && n != nil {
		n.classes = append(n.classes, rest[:end])
	}
	return pos + 3 + end
}

func (p *flowParser) resolveStyles() {
	for i, e := range p.edges {
		if st, ok := p.linkStyles[i]; ok {
			e.styleProps = mergeFlowStyle(e.styleProps, st)
		}
	}
	for _, n := range p.order {
		if n.cluster != nil {
			continue
		}
		if st, ok := p.classDefs["default"]; ok {
			n.style = mergeFlowStyle(n.style, st)
		}
		for _, class := range n.classes {
			if st, ok := p.classDefs[class]; ok {
				n.style = mergeFlowStyle(n.style, st)
			}
		}
		if st, ok := p.nodeStyles[n.id]; ok {
			n.style = mergeFlowStyle(n.style, st)
		}
	}
}

func mergeFlowStyle(base, over flowStyle) flowStyle {
	if over.fill != "" {
		base.fill = over.fill
	}
	if over.stroke != "" {
		base.stroke = over.stroke
	}
	if over.text != "" {
		base.text = over.text
	}
	if over.strokeWidth != 0 {
		base.strokeWidth = over.strokeWidth
	}
	if over.dashed {
		base.dashed = true
	}
	return base
}

func isFlowDirective(line string) bool {
	lower := strings.ToLower(line)
	if lower == "graph" || lower == "flowchart" {
		return true
	}
	for _, prefix := range []string{
		"graph ", "flowchart ", "subgraph", "end", "classdef", "class ",
		"style ", "linkstyle", "click ", "direction ", "swimlane-beta", "%%",
	} {
		if strings.HasPrefix(lower, prefix) {
			return true
		}
	}
	return false
}

func (p *flowParser) node(id string) *flowNode {
	if n, ok := p.nodes[id]; ok {
		return n
	}
	if c, ok := p.clusterByID[id]; ok {
		return c.node
	}
	n := &flowNode{id: id, label: id, shape: shapeRect, order: len(p.order)}
	if len(p.stack) > 0 {
		n.parent = p.stack[len(p.stack)-1].id
	}
	p.nodes[id] = n
	p.order = append(p.order, n)
	return n
}

// parseNodeRef reads "ID" plus an optional shape/label suffix.
func (p *flowParser) parseNodeRef(s string, pos int) (*flowNode, int, bool) {
	pos = skipSpace(s, pos)
	start := pos
	for pos < len(s) && !isRefStop(s[pos]) {
		pos++
	}
	if pos == start {
		return nil, pos, false
	}
	id := s[start:pos]
	if !validFlowID(id) {
		return nil, pos, false
	}
	n := p.node(id)

	pos = skipSpace(s, pos)
	if pos >= len(s) {
		return n, pos, true
	}
	rest := s[pos:]
	var label string
	var shape nodeShape
	var shapeName string
	var icon, img string
	var end int
	if strings.HasPrefix(rest, "@{") {
		if idx := strings.Index(rest, "}"); idx >= 0 {
			body := rest[2:idx]
			for _, part := range splitFlowAttrs(body) {
				key, val, ok := strings.Cut(part, ":")
				if !ok {
					continue
				}
				switch strings.ToLower(strings.TrimSpace(key)) {
				case "shape":
					shapeName = strings.ToLower(unquote(strings.TrimSpace(val)))
				case "label":
					label = unquote(strings.TrimSpace(val))
				case "icon":
					icon = unquote(strings.TrimSpace(val))
				case "img":
					img = unquote(strings.TrimSpace(val))
				}
			}
			shape = shapeFromName(shapeName)
			end = pos + idx + 1
		}
	}
	if end == 0 {
		switch {
		case strings.HasPrefix(rest, "(["):
			if idx := strings.Index(rest, "])"); idx >= 0 {
				label, shape, end = rest[2:idx], shapeStadium, pos+idx+2
			}
		case strings.HasPrefix(rest, "[["):
			if idx := strings.Index(rest, "]]"); idx >= 0 {
				label, shape, end = rest[2:idx], shapeSubroutine, pos+idx+2
			}
		case strings.HasPrefix(rest, "[("):
			if idx := strings.Index(rest, ")]"); idx >= 0 {
				label, shape, end = rest[2:idx], shapeCylinder, pos+idx+2
			}
		case strings.HasPrefix(rest, "((("):
			if idx := strings.Index(rest, ")))"); idx >= 0 {
				label, shape, end = rest[3:idx], shapeCircle, pos+idx+3
			}
		case strings.HasPrefix(rest, "(("):
			if idx := strings.Index(rest, "))"); idx >= 0 {
				label, shape, end = rest[2:idx], shapeCircle, pos+idx+2
			}
		case strings.HasPrefix(rest, "{{"):
			if idx := strings.Index(rest, "}}"); idx >= 0 {
				label, shape, end = rest[2:idx], shapeHexagon, pos+idx+2
			}
		case strings.HasPrefix(rest, "[/"):
			if idx := strings.Index(rest, "\\]"); idx >= 0 {
				label, shape, end = rest[2:idx], shapeTrapezoid, pos+idx+2
			} else if idx := strings.Index(rest, "/]"); idx >= 0 {
				label, shape, end = rest[2:idx], shapeParallelogram, pos+idx+2
			}
		case strings.HasPrefix(rest, "[\\"):
			if idx := strings.Index(rest, "/]"); idx >= 0 {
				label, shape, end = rest[2:idx], shapeTrapezoidAlt, pos+idx+2
			} else if idx := strings.Index(rest, "\\]"); idx >= 0 {
				label, shape, end = rest[2:idx], shapeParallelogramAlt, pos+idx+2
			}
		case strings.HasPrefix(rest, ">"):
			if idx := strings.Index(rest, "]"); idx >= 0 {
				label, shape, end = rest[1:idx], shapeAsymmetric, pos+idx+1
			}
		case strings.HasPrefix(rest, "["):
			if idx := strings.Index(rest, "]"); idx >= 0 {
				label, shape, end = rest[1:idx], shapeRect, pos+idx+1
			}
		case strings.HasPrefix(rest, "(\""):
			if idx := strings.Index(rest[2:], "\")"); idx >= 0 {
				label, shape, end = rest[2:2+idx], shapeRound, pos+2+idx+2
			}
		case strings.HasPrefix(rest, "("):
			if idx := strings.Index(rest, ")"); idx >= 0 {
				label, shape, end = rest[1:idx], shapeRound, pos+idx+1
			}
		case strings.HasPrefix(rest, "{"):
			if idx := strings.Index(rest, "}"); idx >= 0 {
				label, shape, end = rest[1:idx], shapeDiamond, pos+idx+1
			}
		}
	}

	if end == 0 && pos < len(s) && strings.ContainsRune("[({", rune(s[pos])) {
		return nil, pos, false
	}
	if end > pos {
		if strings.TrimSpace(label) != "" {
			n.label = unquote(label)
		} else {
			n.label = id
		}
		n.shape = shape
		if shapeName != "" {
			n.shapeName = shapeName
		}
		n.icon, n.img = icon, img
		if label != "" {
			n.label, n.bold = cleanLabel(unquote(label))
		}
		return n, end, true
	}
	return n, pos, true
}

func cleanLabel(s string) (string, bool) {
	bold := false
	if strings.Contains(s, "**") || strings.Contains(strings.ToLower(s), "<b>") {
		bold = true
	}
	s = strings.ReplaceAll(s, "**", "")
	s = strings.ReplaceAll(s, "__", "")
	s = strings.ReplaceAll(s, "<b>", "")
	s = strings.ReplaceAll(s, "</b>", "")
	s = strings.ReplaceAll(s, "<i>", "")
	s = strings.ReplaceAll(s, "</i>", "")
	s = strings.ReplaceAll(s, "<br/>", "\n")
	s = strings.ReplaceAll(s, "<br>", "\n")
	s = strings.ReplaceAll(s, "`", "")
	return s, bold
}

func splitFlowAttrs(s string) []string {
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
		switch c {
		case '\'', '"':
			quote = c
			b.WriteByte(c)
		case ',':
			out = append(out, strings.TrimSpace(b.String()))
			b.Reset()
		default:
			b.WriteByte(c)
		}
	}
	if strings.TrimSpace(b.String()) != "" {
		out = append(out, strings.TrimSpace(b.String()))
	}
	return out
}

func shapeFromName(name string) nodeShape {
	switch strings.ToLower(name) {
	case "rect", "process", "lin-rect", "div-rect", "sl-rect", "notch-rect":
		return shapeRect
	case "rounded", "event":
		return shapeRound
	case "stadium", "pill", "terminal":
		return shapeStadium
	case "diamond", "decision", "question":
		return shapeDiamond
	case "circle", "sm-circ", "start", "f-circ":
		return shapeCircle
	case "dbl-circ", "double-circle", "stop":
		return shapeDoubleCircle
	case "subproc", "subroutine", "framed-rect":
		return shapeSubroutine
	case "cyl", "cylinder", "database", "lin-cyl", "das", "datastore":
		return shapeCylinder
	case "odd", "asymmetric":
		return shapeAsymmetric
	case "hex", "hexagon", "prepare":
		return shapeHexagon
	case "lean-r", "lean-right":
		return shapeParallelogram
	case "lean-l", "lean-left":
		return shapeParallelogramAlt
	case "trap-b", "trapezoid":
		return shapeTrapezoid
	case "trap-t", "trapezoid-alt":
		return shapeTrapezoidAlt
	case "text":
		return shapeText
	case "frame", "comment", "brace-r", "braces", "fork", "win-pane", "docs", "doc", "lin-doc", "delay":
		return shapeRect
	case "tri", "flip-tri", "hourglass", "bolt", "notch-pent", "curv-trap":
		return shapePolygon
	case "framed-circle":
		return shapeDoubleCircle
	}
	return shapePolygon
}

func isRefStop(c byte) bool {
	switch c {
	case '[', ']', '(', ')', '{', '}', '<', '>', '|', '-', '.', '=', '&', ' ', '\t', ':', '@':
		return true
	}
	return false
}

// parseEdge reads an arrow, including the two label syntaxes:
// -->|label| and -- label -->.
func (p *flowParser) parseEdge(s string, pos int) (flowEdge, int, bool) {
	pos = skipSpace(s, pos)
	if pos >= len(s) {
		return flowEdge{}, pos, false
	}
	rest := s[pos:]
	edge := flowEdge{style: edgeSolid, arrow: true}
	switch {
	case strings.HasPrefix(rest, "<-->"):
		edge.arrow, edge.startArrow = true, true
		pos += 4
	case strings.HasPrefix(rest, "<-.->"):
		edge.style, edge.startArrow = edgeDashed, true
		pos += 5
	case strings.HasPrefix(rest, "<--"):
		edge.arrow, edge.reverse = true, true
		pos += 3
	case strings.HasPrefix(rest, "o--o"), strings.HasPrefix(rest, "x--x"), strings.HasPrefix(rest, "o--x"), strings.HasPrefix(rest, "x--o"):
		edge.arrow, edge.startArrow = true, true
		pos += 4
	case strings.HasPrefix(rest, "o--"), strings.HasPrefix(rest, "x--"):
		edge.arrow, edge.startArrow = true, true
		pos += 3
	case strings.HasPrefix(rest, "--o"), strings.HasPrefix(rest, "--x"):
		edge.arrow = true
		pos += 3
	case strings.HasPrefix(rest, "---->"):
		pos += 5
	case strings.HasPrefix(rest, "----->"):
		pos += 6
	case strings.HasPrefix(rest, "--->"):
		pos += 4
	case strings.HasPrefix(rest, "-->"), strings.HasPrefix(rest, "==>"), strings.HasPrefix(rest, "-.->"):
		if strings.HasPrefix(rest, "==>") {
			edge.style = edgeThick
			pos += 3
		} else if strings.HasPrefix(rest, "-.->") {
			edge.style = edgeDashed
			pos += 4
		} else {
			pos += 3
		}
	case strings.HasPrefix(rest, "---"), strings.HasPrefix(rest, "==="):
		edge.arrow = false
		if strings.HasPrefix(rest, "===") {
			edge.style = edgeThick
		}
		pos += 3
	case strings.HasPrefix(rest, "-."):
		tail := rest[2:]
		if idx := strings.Index(tail, ".->"); idx >= 0 {
			edge.label = unquote(strings.TrimSpace(tail[:idx]))
			edge.style = edgeDashed
			pos += 2 + idx + 3
		} else {
			return edge, pos, false
		}
	case strings.HasPrefix(rest, "=="):
		tail := rest[2:]
		if idx := strings.Index(tail, "==>"); idx >= 0 {
			edge.label = unquote(strings.TrimSpace(tail[:idx]))
			edge.style = edgeThick
			pos += 2 + idx + 3
		} else {
			return edge, pos, false
		}
	case strings.HasPrefix(rest, "~~~"):
		edge.arrow = false
		pos += 3
	case strings.HasPrefix(rest, "--"):
		tail := rest[2:]
		best, bestLen := -1, 0
		for _, arrow := range []string{"---->", "--->", "-->"} {
			if idx := strings.Index(tail, arrow); idx >= 0 && (best < 0 || idx < best) {
				best, bestLen = idx, len(arrow)
			}
		}
		if best < 0 {
			if idx := strings.Index(tail, "---"); idx >= 0 {
				edge.label = unquote(strings.TrimSpace(tail[:idx]))
				edge.arrow = false
				pos += 2 + idx + 3
			} else {
				return edge, pos, false
			}
		} else {
			edge.label = unquote(strings.TrimSpace(tail[:best]))
			pos += 2 + best + bestLen
		}
	default:
		return edge, pos, false
	}

	pos = skipSpace(s, pos)
	if pos < len(s) && s[pos] == '|' {
		if idx := strings.IndexByte(s[pos+1:], '|'); idx >= 0 {
			edge.label = unquote(strings.TrimSpace(s[pos+1 : pos+1+idx]))
			pos += idx + 2
		}
	}
	return edge, pos, true
}

func joinBacktickLines(lines []string) []string {
	var out []string
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		if strings.Count(line, "`")%2 == 1 {
			for i+1 < len(lines) {
				i++
				line += "\n" + lines[i]
				if strings.Contains(lines[i], "`") {
					break
				}
			}
		}
		out = append(out, line)
	}
	return out
}

func validFlowID(id string) bool {
	return !strings.ContainsAny(id, "!@#$%^&*()[]{}|,;")
}

func parseEdgeID(s string, pos int) (string, int, bool) {
	pos = skipSpace(s, pos)
	start := pos
	for pos < len(s) && s[pos] != '@' && !strings.HasPrefix(s[pos:], "-->") &&
		!strings.HasPrefix(s[pos:], "==>") && !strings.HasPrefix(s[pos:], "-.->") {
		pos++
	}
	if pos >= len(s) || s[pos] != '@' {
		return "", start, false
	}
	id := strings.TrimSpace(s[start:pos])
	if id == "" {
		return "", start, false
	}
	pos++
	if pos < len(s) && (strings.HasPrefix(s[pos:], "-->") || strings.HasPrefix(s[pos:], "==>") || strings.HasPrefix(s[pos:], "-.->") || strings.HasPrefix(s[pos:], "--")) {
		return id, pos, true
	}
	return "", start, false
}

func isEdgeMetadataLine(line string) bool {
	i := strings.Index(line, "@{")
	if i <= 0 {
		return false
	}
	body := strings.ToLower(line[i+2:])
	return strings.Contains(body, "animation:") || strings.Contains(body, "curve:")
}

func flowHeadID(line string) string {
	line = strings.TrimSpace(line)
	start := 0
	for start < len(line) && (line[start] == ' ' || line[start] == '\t') {
		start++
	}
	end := start
	for end < len(line) && !isRefStop(line[end]) {
		end++
	}
	if end == start {
		return ""
	}
	return line[start:end]
}

func pos2(s string, pos int) int {
	pos = skipSpace(s, pos)
	if pos < len(s) && s[pos] == '&' {
		return skipSpace(s, pos+1)
	}
	return -1
}

func skipSpace(s string, pos int) int {
	for pos < len(s) && (s[pos] == ' ' || s[pos] == '\t') {
		pos++
	}
	return pos
}

func (p *flowParser) parseStatement(line string, allowDangling bool) error {
	first, pos, ok := p.parseNodeRef(line, 0)
	if !ok {
		return fmt.Errorf("invalid statement %q", line)
	}
	pos = p.applyInlineClass(line, pos, first)
	sources := []*flowNode{first}
	for {
		save := pos2(line, pos)
		if save < 0 {
			break
		}
		extra, next, ok := p.parseNodeRef(line, save)
		if !ok {
			return fmt.Errorf("dangling '&' source in %q", line)
		}
		next = p.applyInlineClass(line, next, extra)
		sources = append(sources, extra)
		pos = next
	}
	for {
		edgeID, afterID, hasID := parseEdgeID(line, pos)
		if hasID {
			pos = afterID
		}
		edge, next, ok := p.parseEdge(line, pos)
		if !ok {
			if strings.TrimSpace(line[pos:]) != "" {
				return fmt.Errorf("unsupported statement %q", line)
			}
			return nil
		}
		target, end, ok := p.parseNodeRef(line, next)
		if !ok {
			if allowDangling {
				return nil
			}
			return fmt.Errorf("edge %q has no target", line)
		}
		end = p.applyInlineClass(line, end, target)
		targets := []*flowNode{target}
		for {
			save := pos2(line, end)
			if save < 0 {
				break
			}
			extra, next, ok := p.parseNodeRef(line, save)
			if !ok {
				return fmt.Errorf("edge %q has a dangling '&' target", line)
			}
			next = p.applyInlineClass(line, next, extra)
			targets = append(targets, extra)
			end = next
		}
		for si, src := range sources {
			for ti, tgt := range targets {
				copyEdge := edge
				if copyEdge.reverse {
					copyEdge.from, copyEdge.to = tgt, src
				} else {
					copyEdge.from, copyEdge.to = src, tgt
				}
				if si == 0 && ti == 0 {
					if st, ok := p.linkStyles[len(p.edges)]; ok {
						copyEdge.styleProps = st
					}
					copyEdge.id = edgeID
				}
				p.edges = append(p.edges, &copyEdge)
			}
		}
		first = target
		pos = end
		sources = []*flowNode{first}
	}
}

// rankNodes computes longest-path ranks after ignoring DFS back edges, which
// keeps cycles from producing unbounded ranks.
func (p *flowParser) rankNodes() {
	out := make(map[*flowNode][]*flowEdge)
	for _, e := range p.edges {
		out[e.from] = append(out[e.from], e)
	}
	state := make(map[*flowNode]int)
	var dfs func(*flowNode)
	dfs = func(n *flowNode) {
		state[n] = 1
		for _, e := range out[n] {
			switch state[e.to] {
			case 0:
				dfs(e.to)
			case 1:
				e.back = true
			}
		}
		state[n] = 2
	}
	for _, n := range p.order {
		if state[n] == 0 {
			dfs(n)
		}
	}
	for i := 0; i < len(p.order); i++ {
		changed := false
		for _, e := range p.edges {
			if e.back || e.from == e.to {
				continue
			}
			if e.to.rank < e.from.rank+1 {
				e.to.rank = e.from.rank + 1
				changed = true
			}
		}
		if !changed {
			break
		}
	}
}

func flowTextWidth(s string, size float64) float64 {
	var w float64
	for _, r := range s {
		switch {
		case unicode.Is(unicode.Han, r), unicode.Is(unicode.Hiragana, r),
			unicode.Is(unicode.Katakana, r), unicode.Is(unicode.Hangul, r):
			w += size
		case r == ' ':
			w += size * 0.28
		case r == '\t':
			w += size * 1.1
		case strings.ContainsRune("iljtfIr", r):
			w += size * 0.30
		case strings.ContainsRune("mwMW", r):
			w += size * 0.85
		case r == 's':
			w += size * 0.45
		case r == 'c':
			w += size * 0.50
		case unicode.IsUpper(r):
			if r == 'N' || r == 'C' || r == 'D' || r == 'O' || r == 'G' || r == 'Q' {
				w += size * 0.65
			} else {
				w += size * 0.60
			}
		case unicode.IsDigit(r):
			w += size * 0.55
		case unicode.IsPunct(r):
			w += size * 0.35
		default:
			w += size * 0.55
		}
	}
	return w
}

func (p *flowParser) measure() {
	const (
		fontSize = 16.0
		padX     = 30.0
		padY     = 15.0
		lineH    = 24.0
	)
	for _, n := range p.order {
		if n.cluster != nil {
			n.w, n.h = 0, 0
			continue
		}
		if n.hidden {
			n.w, n.h = 1, 1
			continue
		}
		n.lines = labelLines(n.label)
		if len(n.lines) == 0 {
			n.lines = []string{""}
		}
		var w float64
		for _, line := range n.lines {
			w = maxFloat(w, flowTextWidth(line, fontSize))
		}
		n.w = maxFloat(70, w+padX*2)
		n.h = maxFloat(54, float64(len(n.lines))*lineH+padY*2)
		if n.shape == shapeEntity {
			n.h = 84 + float64(len(n.attrs))*22
			w := flowTextWidth(n.label, 16)
			for _, a := range n.attrs {
				w = maxFloat(w, flowTextWidth(a, 16))
			}
			n.w = maxFloat(120, w+40)
		}
		switch n.shape {
		case shapeStart:
			n.w, n.h = 14, 14
		case shapeEnd:
			n.w, n.h = 14, 14
		case shapeFork, shapeJoin:
			n.w, n.h = 60, 8
		case shapeDiamond, shapeChoice:
			d := maxFloat(maxFloat(n.w-7, n.h+20), 60)
			n.w, n.h = d, d
		case shapeCircle, shapeDoubleCircle:
			d := maxFloat(n.w, n.h)
			d = maxFloat(d, 44)
			n.w, n.h = d, d
		case shapeStadium:
			n.w += 12
		}
	}
}

func (p *flowParser) layout(direction string) *Scene {
	g := dagre.NewGraph(true, true)
	label := g.Graph()
	label.RankDir = strings.ToUpper(direction)
	label.Nodesep = 50
	label.Ranksep = 50
	label.Edgesep = 20
	label.MarginX = 8
	label.MarginY = 8
	if p.nodesep > 0 {
		label.Nodesep = p.nodesep
	}
	if p.ranksep > 0 {
		label.Ranksep = p.ranksep
	}
	if p.edgesep > 0 {
		label.Edgesep = p.edgesep
	}
	if p.marginx > 0 {
		label.MarginX = p.marginx
	}
	if p.marginy > 0 {
		label.MarginY = p.marginy
	}
	label.Ranker = "network-simplex"
	for _, c := range p.clusters {
		g.SetNode(c.id, &dagre.Label{Width: 0, Height: 0, Rank: -1})
		if c.parent != "" {
			g.SetParent(c.id, c.parent)
		}
	}
	for _, n := range p.order {
		g.SetNode(n.id, &dagre.Label{Width: n.w, Height: n.h})
		if n.parent != "" {
			g.SetParent(n.id, n.parent)
		}
	}
	for i, e := range p.edges {
		el := &dagre.Label{Weight: 1, MinLen: 1, LabelPos: "c"}
		if e.label != "" {
			el.Width = textWidth(e.label, 11) + 8
			el.Height = 24
		}
		g.SetEdgeNamed(e.from.id, e.to.id, strconv.Itoa(i), el)
	}
	dagre.ResetUniqueID()
	dagre.Layout(g)

	for _, c := range p.clusters {
		if dn := g.Node(c.id); dn != nil {
			c.node.x, c.node.y = dn.X, dn.Y
			c.node.w, c.node.h = dn.Width, dn.Height
		}
	}
	for _, n := range p.order {
		if dn := g.Node(n.id); dn != nil {
			n.x, n.y = dn.X, dn.Y
		}
	}
	if p.erColumns {
		p.alignERColumns()
	}
	for i, e := range p.edges {
		if dl := g.EdgeNamed(e.from.id, e.to.id, strconv.Itoa(i)); dl != nil {
			e.points = append([]dagre.Point(nil), dl.Points...)
			e.labelX, e.labelY = dl.X, dl.Y
		}
	}
	s := &Scene{Width: g.Graph().Width, Height: g.Graph().Height}
	for _, n := range p.order {
		if n.cluster != nil || n.hidden {
			continue
		}
		s.Nodes = append(s.Nodes, SceneNode{ID: n.id, Label: n.label, X: n.x, Y: n.y, W: n.w, H: n.h})
	}
	for _, e := range p.edges {
		pts := make([]Point, 0, len(e.points))
		for _, pt := range e.points {
			pts = append(pts, Point{X: pt.X, Y: pt.Y})
		}
		s.Edges = append(s.Edges, SceneEdge{From: e.from.id, To: e.to.id, Label: e.label, Points: pts})
	}
	for _, c := range p.clusters {
		s.drawCluster(c)
	}
	for _, n := range p.order {
		if n.cluster != nil || n.hidden {
			continue
		}
		s.drawNode(n)
	}
	for _, e := range p.edges {
		s.drawEdge(e)
	}
	return s
}

// alignERColumns gives dense ER diagrams the same column-oriented layout as
// Mermaid: chain-first children inherit their parent column, additional
// branches get a new column, and entities with several parents sit at the
// average column. This is used only for larger ER graphs.
func (p *flowParser) alignERColumns() {
	if len(p.order) < 6 {
		return
	}
	children := make(map[*flowNode][]*flowNode)
	parents := make(map[*flowNode][]*flowNode)
	for _, e := range p.edges {
		children[e.from] = append(children[e.from], e.to)
		parents[e.to] = append(parents[e.to], e.from)
	}
	col := make(map[*flowNode]int)
	next := 0
	var dfs func(*flowNode, int)
	dfs = func(v *flowNode, c int) {
		if _, ok := col[v]; ok {
			return
		}
		col[v] = c
		for i, child := range children[v] {
			if _, ok := col[child]; ok {
				continue
			}
			cc := c
			if i > 0 {
				next++
				cc = next
			}
			dfs(child, cc)
		}
	}
	for _, n := range p.order {
		if len(parents[n]) == 0 {
			dfs(n, next)
			next++
		}
	}
	for _, n := range p.order {
		if _, ok := col[n]; !ok {
			dfs(n, next)
			next++
		}
	}
	// Shared entities are positioned between their parents.
	for _, n := range p.order {
		if len(parents[n]) > 1 {
			sum := 0
			for _, parent := range parents[n] {
				sum += col[parent]
			}
			col[n] = int(math.Round(float64(sum) / float64(len(parents[n]))))
		}
	}
	maxCol := 0
	minX, maxX := math.Inf(1), math.Inf(-1)
	for _, n := range p.order {
		if c := col[n]; c > maxCol {
			maxCol = c
		}
		if n.x < minX {
			minX = n.x
		}
		if n.x > maxX {
			maxX = n.x
		}
	}
	if maxCol == 0 || maxX-minX < 1 {
		return
	}
	delta := make(map[*flowNode]float64)
	for _, n := range p.order {
		old := n.x
		n.x = minX + float64(col[n])*(maxX-minX)/float64(maxCol)
		delta[n] = n.x - old
	}
	for _, e := range p.edges {
		if len(e.points) > 0 {
			e.points[0].X += delta[e.from]
			e.points[len(e.points)-1].X += delta[e.to]
		}
	}
}

func handleSubgraphLine(p *flowParser, line string) bool {
	lower := strings.ToLower(line)
	if strings.HasPrefix(lower, "end") && (line == "end" || strings.HasPrefix(line, "end ")) {
		if len(p.stack) > 0 {
			p.stack = p.stack[:len(p.stack)-1]
		}
		return true
	}
	if !strings.HasPrefix(lower, "subgraph") {
		return false
	}
	rest := strings.TrimSpace(line[len("subgraph"):])
	id, title := rest, rest
	if open := strings.Index(rest, "["); open >= 0 && strings.HasSuffix(rest, "]") {
		id = strings.TrimSpace(rest[:open])
		title = strings.TrimSpace(rest[open+1 : len(rest)-1])
	}
	if id == "" {
		id = "subgraph-" + strconv.Itoa(len(p.clusters)+1)
	}
	c := &flowCluster{id: "__sg_" + id, title: unquote(title)}
	if len(p.stack) > 0 {
		c.parent = p.stack[len(p.stack)-1].id
	}
	c.node = &flowNode{id: c.id, label: c.title, shape: shapeRect, cluster: c, parent: c.parent, order: len(p.order)}
	p.clusters = append(p.clusters, c)
	p.clusterByID[id] = c
	p.clusterByID[c.id] = c
	p.nodes[c.id] = c.node
	p.order = append(p.order, c.node)
	p.stack = append(p.stack, c)
	return true
}

func (s *Scene) drawCluster(c *flowCluster) {
	if c.node == nil || c.node.w <= 0 || c.node.h <= 0 {
		return
	}
	left, top := c.node.x-c.node.w/2, c.node.y-c.node.h/2-18
	h := c.node.h + 18
	s.addRect(Rect{X: left, Y: top, W: c.node.w, H: h, RX: 8, Fill: ColorSurfaceAlt, Stroke: ColorBorder, StrokeSize: 1.2})
	s.addText(Text{X: left + 12, Y: top + 16, Content: c.title, Size: 12, Color: ColorMuted, Bold: true})
}

func (s *Scene) drawNode(n *flowNode) {
	before := [5]int{len(s.Rects), len(s.Ellipses), len(s.Polygons), len(s.Paths), len(s.Lines)}
	switch n.shape {
	case shapeStart:
		s.addEllipse(Ellipse{CX: n.x, CY: n.y, RX: n.w / 2, RY: n.h / 2, Fill: ColorText, Stroke: ColorText, StrokeSize: 1})
	case shapeEnd:
		s.addEllipse(Ellipse{CX: n.x, CY: n.y, RX: n.w / 2, RY: n.h / 2, Fill: ColorSurfaceAlt, Stroke: ColorText, StrokeSize: 1.6})
		s.addEllipse(Ellipse{CX: n.x, CY: n.y, RX: n.w/2 - 4, RY: n.h/2 - 4, Fill: ColorText, Stroke: ColorText, StrokeSize: 0.8})
	case shapeFork, shapeJoin:
		s.addRect(Rect{X: n.x - n.w/2, Y: n.y - n.h/2, W: n.w, H: n.h, RX: 2, Fill: ColorText, Stroke: ColorText, StrokeSize: 1})
	case shapeChoice:
		s.addPolygon(Polygon{Points: []Point{{X: n.x, Y: n.y - n.h/2}, {X: n.x + n.w/2, Y: n.y}, {X: n.x, Y: n.y + n.h/2}, {X: n.x - n.w/2, Y: n.y}}, Fill: ColorSurface, Stroke: ColorBorder, StrokeSize: 1.4})
	case shapeState:
		s.addRect(Rect{X: n.x - n.w/2, Y: n.y - n.h/2, W: n.w, H: n.h, RX: n.h / 2, Fill: ColorSurface, Stroke: ColorBorder, StrokeSize: 1.4})
	case shapeEntity:
		left, top := n.x-n.w/2, n.y-n.h/2
		s.addRect(Rect{X: left, Y: top, W: n.w, H: n.h, RX: 3, Fill: ColorSurface, Stroke: ColorBorder, StrokeSize: 1.2})
		s.addLine(Line{X1: left, Y1: top + 32, X2: left + n.w, Y2: top + 32, Stroke: ColorBorder, Width: 1})
	case shapeDiamond:
		s.addPolygon(Polygon{
			Points: []Point{
				{X: n.x, Y: n.y - n.h/2},
				{X: n.x + n.w/2, Y: n.y},
				{X: n.x, Y: n.y + n.h/2},
				{X: n.x - n.w/2, Y: n.y},
			},
			Fill: ColorSurface, Stroke: ColorBorder, StrokeSize: 1.4,
		})
	case shapeCircle, shapeDoubleCircle:
		s.addEllipse(Ellipse{CX: n.x, CY: n.y, RX: n.w / 2, RY: n.h / 2, Fill: ColorSurface, Stroke: ColorBorder, StrokeSize: 1.4})
		if n.shape == shapeDoubleCircle {
			s.addEllipse(Ellipse{CX: n.x, CY: n.y, RX: n.w/2 - 5, RY: n.h/2 - 5, Fill: ColorSurface, Stroke: ColorBorder, StrokeSize: 1.1})
		}
	case shapeSubroutine:
		s.addRect(Rect{X: n.x - n.w/2, Y: n.y - n.h/2, W: n.w, H: n.h, RX: 2, Fill: ColorSurface, Stroke: ColorBorder, StrokeSize: 1.4})
		inner := n.w/2 - 8
		s.addLine(Line{X1: n.x - inner, Y1: n.y - n.h/2, X2: n.x - inner, Y2: n.y + n.h/2, Stroke: ColorBorder, Width: 1})
		s.addLine(Line{X1: n.x + inner, Y1: n.y - n.h/2, X2: n.x + inner, Y2: n.y + n.h/2, Stroke: ColorBorder, Width: 1})
	case shapeCylinder:
		s.addRect(Rect{X: n.x - n.w/2, Y: n.y - n.h/2 + 6, W: n.w, H: n.h - 12, RX: 3, Fill: ColorSurface, Stroke: ColorBorder, StrokeSize: 1.4})
		s.addEllipse(Ellipse{CX: n.x, CY: n.y - n.h/2 + 6, RX: n.w / 2, RY: 6, Fill: ColorSurface, Stroke: ColorBorder, StrokeSize: 1.4})
		s.addEllipse(Ellipse{CX: n.x, CY: n.y + n.h/2 - 6, RX: n.w / 2, RY: 6, Fill: ColorSurface, Stroke: ColorBorder, StrokeSize: 1.4})
	case shapeAsymmetric:
		s.addPolygon(Polygon{Points: []Point{
			{X: n.x - n.w/2, Y: n.y - n.h/2},
			{X: n.x + n.w/2, Y: n.y - n.h/2},
			{X: n.x + n.w/2, Y: n.y + n.h/2},
			{X: n.x - n.w/2 + 12, Y: n.y + n.h/2},
		}, Fill: ColorSurface, Stroke: ColorBorder, StrokeSize: 1.4})
	case shapeHexagon:
		s.addPolygon(Polygon{Points: []Point{
			{X: n.x - n.w/2 + 12, Y: n.y - n.h/2},
			{X: n.x + n.w/2 - 12, Y: n.y - n.h/2},
			{X: n.x + n.w/2, Y: n.y},
			{X: n.x + n.w/2 - 12, Y: n.y + n.h/2},
			{X: n.x - n.w/2 + 12, Y: n.y + n.h/2},
			{X: n.x - n.w/2, Y: n.y},
		}, Fill: ColorSurface, Stroke: ColorBorder, StrokeSize: 1.4})
	case shapeParallelogram:
		s.addPolygon(Polygon{Points: []Point{
			{X: n.x - n.w/2 + 10, Y: n.y - n.h/2},
			{X: n.x + n.w/2, Y: n.y - n.h/2},
			{X: n.x + n.w/2 - 10, Y: n.y + n.h/2},
			{X: n.x - n.w/2, Y: n.y + n.h/2},
		}, Fill: ColorSurface, Stroke: ColorBorder, StrokeSize: 1.4})
	case shapeParallelogramAlt:
		s.addPolygon(Polygon{Points: []Point{
			{X: n.x - n.w/2, Y: n.y - n.h/2},
			{X: n.x + n.w/2 - 10, Y: n.y - n.h/2},
			{X: n.x + n.w/2, Y: n.y + n.h/2},
			{X: n.x - n.w/2 + 10, Y: n.y + n.h/2},
		}, Fill: ColorSurface, Stroke: ColorBorder, StrokeSize: 1.4})
	case shapeTrapezoid:
		s.addPolygon(Polygon{Points: []Point{
			{X: n.x - n.w/2 + 12, Y: n.y - n.h/2},
			{X: n.x + n.w/2 - 12, Y: n.y - n.h/2},
			{X: n.x + n.w/2, Y: n.y + n.h/2},
			{X: n.x - n.w/2, Y: n.y + n.h/2},
		}, Fill: ColorSurface, Stroke: ColorBorder, StrokeSize: 1.4})
	case shapeTrapezoidAlt:
		s.addPolygon(Polygon{Points: []Point{
			{X: n.x - n.w/2, Y: n.y - n.h/2},
			{X: n.x + n.w/2, Y: n.y - n.h/2},
			{X: n.x + n.w/2 - 12, Y: n.y + n.h/2},
			{X: n.x - n.w/2 + 12, Y: n.y + n.h/2},
		}, Fill: ColorSurface, Stroke: ColorBorder, StrokeSize: 1.4})
	case shapeText:
		// no border
	case shapePolygon:
		s.drawNamedShape(n)
	default:
		s.addRect(Rect{X: n.x - n.w/2, Y: n.y - n.h/2, W: n.w, H: n.h, RX: 4, Fill: ColorSurface, Stroke: ColorBorder, StrokeSize: 1.4})
	}
	if n.icon != "" || n.img != "" {
		s.drawNodeIcon(n)
	}
	s.drawNodeText(n)
	s.applyNodeStyle(n, before)
}

func (s *Scene) applyNodeStyle(n *flowNode, before [5]int) {
	st := n.style
	if st.fill == "" && st.stroke == "" && st.strokeWidth == 0 && st.text == "" && !st.dashed && n.link == "" {
		return
	}
	for i := before[0]; i < len(s.Rects); i++ {
		s.Rects[i].FillHex, s.Rects[i].StrokeHex = st.fill, st.stroke
		if st.strokeWidth > 0 {
			s.Rects[i].StrokeSize = st.strokeWidth
		}
	}
	for i := before[1]; i < len(s.Ellipses); i++ {
		s.Ellipses[i].FillHex, s.Ellipses[i].StrokeHex = st.fill, st.stroke
		if st.strokeWidth > 0 {
			s.Ellipses[i].StrokeSize = st.strokeWidth
		}
	}
	for i := before[2]; i < len(s.Polygons); i++ {
		s.Polygons[i].FillHex, s.Polygons[i].StrokeHex = st.fill, st.stroke
		if st.strokeWidth > 0 {
			s.Polygons[i].StrokeSize = st.strokeWidth
		}
	}
	for i := before[3]; i < len(s.Paths); i++ {
		s.Paths[i].FillHex, s.Paths[i].StrokeHex = st.fill, st.stroke
	}
	for i := before[4]; i < len(s.Lines); i++ {
		s.Lines[i].StrokeHex = st.stroke
	}
	startText := len(s.Texts) - len(n.lines)
	for i := startText; i >= 0 && i < len(s.Texts); i++ {
		if st.text != "" {
			s.Texts[i].ColorHex = st.text
		}
		if n.link != "" {
			s.Texts[i].Href = n.link
		}
	}
}

func (s *Scene) drawNamedShape(n *flowNode) {
	left, top, right, bottom := n.x-n.w/2, n.y-n.h/2, n.x+n.w/2, n.y+n.h/2
	switch n.shapeName {
	case "tri":
		s.addPolygon(Polygon{Points: []Point{{X: n.x, Y: top}, {X: right, Y: bottom}, {X: left, Y: bottom}}, Fill: ColorSurface, Stroke: ColorBorder, StrokeSize: 1.4})
	case "flip-tri":
		s.addPolygon(Polygon{Points: []Point{{X: left, Y: top}, {X: right, Y: top}, {X: n.x, Y: bottom}}, Fill: ColorSurface, Stroke: ColorBorder, StrokeSize: 1.4})
	case "hourglass":
		s.addPolygon(Polygon{Points: []Point{{X: left, Y: top}, {X: right, Y: top}, {X: n.x, Y: n.y}, {X: right, Y: bottom}, {X: left, Y: bottom}, {X: n.x, Y: n.y}}, Fill: ColorSurface, Stroke: ColorBorder, StrokeSize: 1.4})
	case "bolt":
		s.addPolygon(Polygon{Points: []Point{{X: left, Y: top}, {X: right, Y: top}, {X: n.x + 6, Y: n.y}, {X: right, Y: n.y}, {X: left, Y: bottom}, {X: n.x - 6, Y: n.y}, {X: left, Y: n.y}}, Fill: ColorSurface, Stroke: ColorBorder, StrokeSize: 1.4})
	case "notch-pent":
		s.addPolygon(Polygon{Points: []Point{{X: left, Y: top}, {X: right, Y: top}, {X: right, Y: bottom}, {X: n.x, Y: bottom + 6}, {X: left, Y: bottom}}, Fill: ColorSurface, Stroke: ColorBorder, StrokeSize: 1.4})
	default:
		s.addRect(Rect{X: left, Y: top, W: n.w, H: n.h, RX: 6, Fill: ColorSurface, Stroke: ColorBorder, StrokeSize: 1.4})
	}
}

func (s *Scene) drawNodeIcon(n *flowNode) {
	label := n.icon
	if label == "" {
		label = n.img
	}
	if i := strings.LastIndexAny(label, ":/-"); i >= 0 && i+1 < len(label) {
		label = label[i+1:]
	}
	if label == "" {
		label = "?"
	}
	r := []rune(label)
	s.addRect(Rect{X: n.x - n.w/2 + 8, Y: n.y - n.h/2 + 8, W: 16, H: 16, RX: 4, Fill: ColorSurface, Stroke: ColorBorder, StrokeSize: 1})
	s.addText(Text{X: n.x - n.w/2 + 16, Y: n.y - n.h/2 + 20, Content: strings.ToUpper(string(r[0])), Size: 10, Anchor: AnchorMiddle, Color: ColorAccent})
}

func (s *Scene) drawNodeText(n *flowNode) {
	if n.shape == shapeEntity {
		left, top := n.x-n.w/2, n.y-n.h/2
		s.addText(Text{X: left + 12, Y: top + 22, Content: n.label, Size: 13, Bold: true, Color: ColorText})
		for i, a := range n.attrs {
			s.addText(Text{X: left + 12, Y: top + 50 + float64(i)*18, Content: a, Size: 11, Color: ColorText})
		}
		return
	}
	lineH := 17.0
	start := n.y - float64(len(n.lines)-1)*lineH/2 + 13*0.35
	for i, line := range n.lines {
		s.addText(Text{X: n.x, Y: start + float64(i)*lineH, Content: line, Size: 13, Anchor: AnchorMiddle, Color: ColorText})
	}
}

func (s *Scene) drawEdge(e *flowEdge) {
	if e.er != nil {
		s.drawEREdge(e)
		return
	}
	if e.from == e.to {
		s.drawSelfLoop(e)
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
	width := 1.3
	if e.styleProps.strokeWidth > 0 {
		width = e.styleProps.strokeWidth
	}
	var dash []float64
	if e.style == edgeDashed || e.styleProps.dashed {
		dash = []float64{5, 4}
	} else if e.style == edgeThick {
		width = 2.4
	}
	for i := 0; i < len(pts)-1; i++ {
		s.addLine(Line{
			X1: pts[i].X, Y1: pts[i].Y, X2: pts[i+1].X, Y2: pts[i+1].Y,
			Stroke: ColorMuted, StrokeHex: e.styleProps.stroke, Width: width, Dash: dash,
		})
	}
	last := pts[len(pts)-1]
	if e.arrow {
		s.addPolygon(arrowPolygon(last, pts[len(pts)-2], 9))
	}
	if e.startArrow {
		s.addPolygon(arrowPolygon(pts[0], pts[1], 9))
	}
	if e.label != "" {
		mx, my := e.labelX, e.labelY
		if mx == 0 && my == 0 {
			mid := len(pts) / 2
			mx, my = pts[mid].X, pts[mid].Y
		}
		s.lineLabel(e.label, mx, my, 11)
	}
}

func (s *Scene) drawSelfLoop(e *flowEdge) {
	n := e.from
	x, y := n.x, n.y
	vertical := true
	var pts []Point
	if vertical {
		pts = []Point{
			{X: x + n.w/2, Y: y - 8},
			{X: x + n.w/2 + 28, Y: y - 8},
			{X: x + n.w/2 + 28, Y: y + 8},
			{X: x + n.w/2, Y: y + 8},
		}
	} else {
		pts = []Point{
			{X: x + 8, Y: y + n.h/2},
			{X: x + 8, Y: y + n.h/2 + 26},
			{X: x - 8, Y: y + n.h/2 + 26},
			{X: x - 8, Y: y + n.h/2},
		}
	}
	for i := 0; i < len(pts)-1; i++ {
		s.addLine(Line{X1: pts[i].X, Y1: pts[i].Y, X2: pts[i+1].X, Y2: pts[i+1].Y, Stroke: ColorMuted, Width: 1.3})
	}
	last := pts[len(pts)-1]
	prev := pts[len(pts)-2]
	if e.arrow {
		s.addPolygon(arrowPolygon(last, prev, 8))
	}
	if e.label != "" {
		if vertical {
			s.lineLabel(e.label, x+n.w/2+30, y, 11)
		} else {
			s.lineLabel(e.label, x, y+n.h/2+36, 11)
		}
	}
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
