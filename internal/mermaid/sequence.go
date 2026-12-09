package mermaid

import (
	"fmt"
	"strconv"
	"strings"
)

type seqParticipant struct {
	id    string
	label string
	shape string
	order int
	w     float64
	x     float64
}

type seqFrame struct {
	kind     string
	label    string
	startY   float64
	endY     float64
	depth    int
	dividers []frameDivider
}

type frameDivider struct {
	y     float64
	kind  string
	label string
}

type seqActivation struct {
	pt     *seqParticipant
	y1, y2 float64
}

type seqEvent struct {
	kind       string // "", "frameStart", "frameDivider", "frameEnd", "activate", "deactivate"
	from, to   *seqParticipant
	text       string
	dashed     bool
	arrow      bool
	note       bool
	notePos    string // left, right, over
	self       bool
	frame      *seqFrame
	frameKind  string
	frameLabel string
	pt         *seqParticipant
	activate   bool
}

type seqBox struct {
	label        string
	participants []*seqParticipant
}

type seqParser struct {
	participants []*seqParticipant
	byName       map[string]*seqParticipant
	events       []seqEvent
	frames       []*seqFrame
	stack        []*seqFrame
	autoNumber   bool
	number       int
	boxes        []*seqBox
	boxStack     []*seqBox
}

func parseSequence(src string) (*Scene, error) {
	p := &seqParser{byName: make(map[string]*seqParticipant)}
	for _, raw := range strings.Split(src, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "%%") {
			continue
		}
		lower := strings.ToLower(line)
		switch {
		case strings.HasPrefix(lower, "sequencediagram"):
			continue
		case strings.HasPrefix(lower, "participant "), strings.HasPrefix(lower, "actor "):
			p.addDeclaration(line)
		case strings.HasPrefix(lower, "note "):
			p.addNote(line)
		case strings.HasPrefix(lower, "autonumber"):
			p.autoNumber = true
		case strings.HasPrefix(lower, "box"):
			p.startBox(line)
		case strings.HasPrefix(lower, "create "):
			p.addDeclaration(strings.TrimSpace(line[len("create "):]))
		case strings.HasPrefix(lower, "destroy "):
			pt := p.participant(strings.TrimSpace(line[len("destroy "):]))
			p.events = append(p.events, seqEvent{kind: "destroy", pt: pt})
		case strings.HasPrefix(lower, "activate "):
			p.addActivation(line, true)
		case strings.HasPrefix(lower, "deactivate "):
			p.addActivation(line, false)
		case strings.HasPrefix(lower, "loop ") || strings.HasPrefix(lower, "alt ") ||
			strings.HasPrefix(lower, "opt ") || strings.HasPrefix(lower, "par ") ||
			strings.HasPrefix(lower, "critical ") || strings.HasPrefix(lower, "break ") ||
			strings.HasPrefix(lower, "rect "):
			p.startFrame(line)
		case strings.HasPrefix(lower, "else"), strings.HasPrefix(lower, "and"),
			strings.HasPrefix(lower, "option "):
			p.divider(line)
		case strings.HasPrefix(lower, "end"):
			if len(p.boxStack) > 0 && strings.TrimSpace(lower) == "end" {
				p.boxStack = p.boxStack[:len(p.boxStack)-1]
			} else {
				p.endFrame()
			}
		case strings.HasPrefix(lower, "title "):
			continue
		default:
			p.addMessage(line)
		}
	}
	if len(p.participants) == 0 {
		return nil, fmt.Errorf("sequence diagram has no participants")
	}
	p.measure()
	scene := p.layout()
	scene.fit()
	return scene, nil
}

func (p *seqParser) participant(name string) *seqParticipant {
	name = strings.TrimSpace(unquote(name))
	if name == "" {
		name = "?"
	}
	if existing, ok := p.byName[name]; ok {
		return existing
	}
	pt := &seqParticipant{id: name, label: cleanVisibleText(name), order: len(p.participants)}
	p.participants = append(p.participants, pt)
	if len(p.boxStack) > 0 {
		b := p.boxStack[len(p.boxStack)-1]
		b.participants = append(b.participants, pt)
	}
	p.byName[name] = pt
	return pt
}

func (p *seqParser) startBox(line string) {
	rest := strings.TrimSpace(line[len("box"):])
	parts := strings.Fields(rest)
	label := rest
	if len(parts) > 1 {
		label = strings.Join(parts[1:], " ")
	}
	b := &seqBox{label: label}
	p.boxes = append(p.boxes, b)
	p.boxStack = append(p.boxStack, b)
}

func (p *seqParser) addDeclaration(line string) {
	rest := strings.TrimSpace(line[strings.IndexByte(line, ' ')+1:])
	id, label, shape := rest, rest, ""
	if i := strings.Index(rest, "@{"); i >= 0 {
		id = strings.TrimSpace(rest[:i])
		label = id
		meta := ""
		if j := strings.Index(rest[i:], "}"); j >= 0 {
			meta = rest[i+2 : i+j]
			rest = strings.TrimSpace(rest[i+j+1:])
		}
		shape = seqMetaValue(meta, "type")
		if alias := seqMetaValue(meta, "alias"); alias != "" {
			label = alias
		}
		if idx := strings.Index(strings.ToLower(rest), "as "); idx >= 0 {
			label = strings.TrimSpace(rest[idx+3:])
		}
	} else if idx := strings.Index(strings.ToLower(rest), " as "); idx >= 0 {
		id = strings.TrimSpace(rest[:idx])
		label = strings.TrimSpace(rest[idx+4:])
	}
	id = unquote(strings.TrimSpace(id))
	if id == "" {
		id = label
	}
	pt := p.participant(id)
	pt.label = cleanVisibleText(unquote(label))
	pt.shape = strings.ToLower(shape)
	p.byName[pt.label] = pt
	p.byName[id] = pt
}

func seqMetaValue(meta, key string) string {
	needle := `"` + key + `"`
	idx := strings.Index(meta, needle)
	if idx < 0 {
		return ""
	}
	rest := meta[idx+len(needle):]
	colon := strings.IndexByte(rest, ':')
	if colon < 0 {
		return ""
	}
	rest = strings.TrimSpace(rest[colon+1:])
	if len(rest) >= 2 && (rest[0] == '"' || rest[0] == '\'') {
		q := rest[0]
		if end := strings.IndexByte(rest[1:], q); end >= 0 {
			return rest[1 : 1+end]
		}
	}
	if end := strings.IndexAny(rest, ",}"); end >= 0 {
		rest = rest[:end]
	}
	return strings.TrimSpace(rest)
}

func (p *seqParser) addNote(line string) {
	body := strings.TrimSpace(line[4:])
	text := ""
	if idx := strings.IndexByte(body, ':'); idx >= 0 {
		text = strings.TrimSpace(body[idx+1:])
		body = strings.TrimSpace(body[:idx])
	}
	pos := "over"
	rest := body
	switch {
	case strings.HasPrefix(strings.ToLower(body), "over "):
		rest = body[5:]
	case strings.HasPrefix(strings.ToLower(body), "left of "):
		pos, rest = "left", body[8:]
	case strings.HasPrefix(strings.ToLower(body), "right of "):
		pos, rest = "right", body[9:]
	}
	names := strings.Split(rest, ",")
	var from, to *seqParticipant
	for i, name := range names {
		pt := p.participant(strings.TrimSpace(name))
		if i == 0 {
			from = pt
		}
		to = pt
	}
	if from == nil || to == nil {
		return
	}
	p.events = append(p.events, seqEvent{from: from, to: to, text: text, note: true, notePos: pos})
}

func (p *seqParser) addActivation(line string, activate bool) {
	word := "activate "
	if !activate {
		word = "deactivate "
	}
	name := strings.TrimSpace(line[len(word):])
	pt := p.participant(name)
	p.events = append(p.events, seqEvent{kind: "activate", pt: pt, activate: activate})
}

func (p *seqParser) startFrame(line string) {
	kind, label := "", ""
	if i := strings.IndexByte(line, ' '); i >= 0 {
		kind = strings.ToLower(strings.TrimSpace(line[:i]))
		label = strings.TrimSpace(line[i+1:])
	} else {
		kind = strings.ToLower(line)
	}
	f := &seqFrame{kind: kind, label: label, depth: len(p.stack)}
	p.frames = append(p.frames, f)
	p.stack = append(p.stack, f)
	p.events = append(p.events, seqEvent{kind: "frameStart", frame: f, frameKind: kind, frameLabel: label})
}

func (p *seqParser) divider(line string) {
	kind, label := "else", ""
	if i := strings.IndexByte(line, ' '); i >= 0 {
		kind = strings.ToLower(strings.TrimSpace(line[:i]))
		label = strings.TrimSpace(line[i+1:])
	}
	p.events = append(p.events, seqEvent{kind: "frameDivider", frameKind: kind, frameLabel: label})
}

func (p *seqParser) endFrame() {
	if len(p.stack) == 0 {
		return
	}
	f := p.stack[len(p.stack)-1]
	p.stack = p.stack[:len(p.stack)-1]
	p.events = append(p.events, seqEvent{kind: "frameEnd", frame: f})
}

var sequenceArrows = []string{"-->>", "->>", "--x", "-x", "--)", "-)", "-->", "->"}

func (p *seqParser) addMessage(line string) {
	arrow, idx := "", -1
	for _, token := range sequenceArrows {
		if i := strings.Index(line, token); i >= 0 && (idx < 0 || i < idx || (i == idx && len(token) > len(arrow))) {
			idx, arrow = i, token
		}
	}
	if idx < 0 {
		return
	}
	left := strings.TrimSpace(line[:idx])
	right := strings.TrimSpace(line[idx+len(arrow):])
	text := ""
	if colon := strings.IndexByte(right, ':'); colon >= 0 {
		text = strings.TrimSpace(right[colon+1:])
		right = strings.TrimSpace(right[:colon])
	}
	activate := false
	deactivate := false
	if strings.HasPrefix(right, "+") {
		activate, right = true, strings.TrimSpace(right[1:])
	}
	if strings.HasPrefix(right, "-") {
		deactivate, right = true, strings.TrimSpace(right[1:])
	}
	left = strings.TrimRight(left, "+-")
	if left == "" || right == "" {
		return
	}
	from := p.participant(left)
	to := p.participant(right)
	if p.autoNumber {
		p.number++
		if text != "" {
			text = strconv.Itoa(p.number) + ": " + text
		} else {
			text = strconv.Itoa(p.number)
		}
	}
	ev := seqEvent{from: from, to: to, text: text, dashed: strings.HasPrefix(arrow, "--"), arrow: true, self: from == to}
	if activate {
		ev.kind = "activate"
		ev.pt = to
		ev.activate = true
		p.events = append(p.events, ev)
		ev.kind = ""
	}
	if !activate || text != "" {
		p.events = append(p.events, ev)
	}
	if deactivate {
		p.events = append(p.events, seqEvent{kind: "activate", pt: to, activate: false})
	}
}

func (p *seqParser) measure() {
	const fontSize = 13.0
	for _, pt := range p.participants {
		pt.w = maxFloat(96, textWidth(pt.label, fontSize)+30)
	}
}

func (p *seqParser) layout() *Scene {
	const (
		margin   = 24.0
		headerH  = 36.0
		gap      = 36.0
		fontSize = 13.0
		lineH    = 17.0
	)

	x := margin
	for _, pt := range p.participants {
		pt.x = x + pt.w/2
		x += pt.w + gap
	}
	width := x - gap + margin
	if width < 240 {
		width = 240
	}
	top := margin + headerH
	y := top + 34

	s := &Scene{}
	maxRight := width - margin
	actStart := make(map[*seqParticipant][]float64)
	var activations []seqActivation
	var openFrames []*seqFrame

	startActivation := func(pt *seqParticipant, at float64) {
		actStart[pt] = append(actStart[pt], at)
	}
	endActivation := func(pt *seqParticipant, at float64) {
		stack := actStart[pt]
		if len(stack) == 0 {
			return
		}
		y1 := stack[len(stack)-1]
		actStart[pt] = stack[:len(stack)-1]
		if at <= y1 {
			at = y1 + 14
		}
		activations = append(activations, seqActivation{pt: pt, y1: y1, y2: at})
	}

	for _, ev := range p.events {
		switch ev.kind {
		case "frameStart":
			ev.frame.startY = y
			openFrames = append(openFrames, ev.frame)
			y += 30
			continue
		case "frameDivider":
			if len(openFrames) > 0 {
				f := openFrames[len(openFrames)-1]
				f.dividers = append(f.dividers, frameDivider{y: y, kind: ev.frameKind, label: ev.frameLabel})
			}
			y += 24
			continue
		case "frameEnd":
			if ev.frame != nil {
				ev.frame.endY = y
			}
			if len(openFrames) > 0 {
				openFrames = openFrames[:len(openFrames)-1]
			}
			y += 12
			continue
		case "activate":
			if ev.activate {
				startActivation(ev.pt, y)
			} else {
				endActivation(ev.pt, y)
			}
			continue
		}

		if ev.kind == "destroy" {
			s.addLine(Line{X1: ev.pt.x - 6, Y1: y - 6, X2: ev.pt.x + 6, Y2: y + 6, Stroke: ColorMuted, Width: 1.4})
			s.addLine(Line{X1: ev.pt.x - 6, Y1: y + 6, X2: ev.pt.x + 6, Y2: y - 6, Stroke: ColorMuted, Width: 1.4})
			y += 18
			continue
		}
		if ev.note {
			lines := labelLines(ev.text)
			if len(lines) == 0 {
				lines = []string{""}
			}
			h := float64(len(lines))*lineH + 18
			var left, right float64
			if ev.notePos == "left" || ev.notePos == "right" {
				w := textWidth(ev.text, fontSize) + 26
				if at := strings.IndexByte(ev.text, '\n'); at >= 0 {
					w = 0
					for _, l := range lines {
						w = maxFloat(w, textWidth(l, fontSize))
					}
					w += 26
				}
				if ev.notePos == "left" {
					right = ev.from.x - ev.from.w/2 - 12
					left = right - w
				} else {
					left = ev.from.x + ev.from.w/2 + 12
					right = left + w
				}
			} else {
				left = minFloat(ev.from.x, ev.to.x) - maxFloat(ev.from.w, ev.to.w)/2
				right = maxFloat(ev.from.x, ev.to.x) + maxFloat(ev.from.w, ev.to.w)/2
			}
			s.addRect(Rect{X: left, Y: y, W: right - left, H: h, RX: 6, Fill: ColorSurface, Stroke: ColorBorder, StrokeSize: 1.1})
			for i, line := range lines {
				s.addText(Text{X: left + 12, Y: y + 16 + float64(i)*lineH, Content: line, Size: fontSize, Color: ColorText})
			}
			y += h + 18
			maxRight = maxFloat(maxRight, right)
			continue
		}

		step := 38.0
		if ev.self {
			step = 46
		}
		lineY := y
		s.addText(Text{X: (ev.from.x + ev.to.x) / 2, Y: lineY - 7, Content: ev.text, Size: 12, Anchor: AnchorMiddle, Color: ColorMuted})
		if ev.self {
			right := ev.from.x + ev.from.w/2 + 34
			s.addLine(Line{X1: ev.from.x + ev.from.w/2, Y1: lineY, X2: right, Y2: lineY, Stroke: ColorMuted, Width: 1.3})
			s.addLine(Line{X1: right, Y1: lineY, X2: right, Y2: lineY + 14, Stroke: ColorMuted, Width: 1.3})
			s.addLine(Line{X1: right, Y1: lineY + 14, X2: ev.from.x + ev.from.w/2, Y2: lineY + 14, Stroke: ColorMuted, Width: 1.3})
			s.addPolygon(arrowPolygon(Point{X: ev.from.x + ev.from.w/2, Y: lineY + 14}, Point{X: right, Y: lineY + 14}, 8))
			maxRight = maxFloat(maxRight, right+textWidth(ev.text, 12))
		} else {
			line := Line{X1: ev.from.x, Y1: lineY, X2: ev.to.x, Y2: lineY, Stroke: ColorMuted, Width: 1.3}
			if ev.dashed {
				line.Dash = []float64{5, 4}
			}
			s.addLine(line)
			s.addPolygon(arrowPolygon(Point{X: ev.to.x, Y: lineY}, Point{X: ev.from.x, Y: lineY}, 8))
		}
		y += step
	}

	for pt, stack := range actStart {
		for _, start := range stack {
			activations = append(activations, seqActivation{pt: pt, y1: start, y2: y})
		}
	}
	for _, f := range openFrames {
		f.endY = y
	}

	height := y + 18
	var lifelines []Line
	var boxes []Rect
	var labels []Text
	var ellipses []Ellipse
	for _, pt := range p.participants {
		rx := 4.0
		if pt.shape == "boundary" || pt.shape == "control" || pt.shape == "queue" || pt.shape == "collections" {
			rx = headerH / 2
		}
		boxes = append(boxes, Rect{X: pt.x - pt.w/2, Y: margin, W: pt.w, H: headerH, RX: rx, Fill: ColorSurface, Stroke: ColorBorder, StrokeSize: 1.2})
		if pt.shape == "database" {
			ellipses = append(ellipses, Ellipse{CX: pt.x, CY: margin + 6, RX: pt.w / 2, RY: 6, Fill: ColorSurface, Stroke: ColorBorder, StrokeSize: 1.2})
			ellipses = append(ellipses, Ellipse{CX: pt.x, CY: margin + headerH - 4, RX: pt.w / 2, RY: 6, Fill: ColorSurface, Stroke: ColorBorder, StrokeSize: 1.2})
		}
		labels = append(labels, Text{X: pt.x, Y: margin + headerH/2 + 13*0.35, Content: cleanVisibleText(pt.label), Size: fontSize, Anchor: AnchorMiddle, Bold: true, Color: ColorText})
		lifelines = append(lifelines, Line{X1: pt.x, Y1: margin + headerH, X2: pt.x, Y2: height - 10, Stroke: ColorBorder, Width: 1, Dash: []float64{4, 4}})
	}

	prefix := &Scene{Lines: lifelines, Rects: boxes, Ellipses: ellipses}
	for _, b := range p.boxes {
		if len(b.participants) == 0 {
			continue
		}
		left := b.participants[0].x - b.participants[0].w/2 - 8
		last := b.participants[len(b.participants)-1]
		right := last.x + last.w/2 + 8
		prefix.Rects = append(prefix.Rects, Rect{X: left, Y: 6, W: right - left, H: height - 2, RX: 4, Fill: ColorSurfaceAlt, Stroke: ColorBorder, StrokeSize: 1})
		prefix.Texts = append(prefix.Texts, Text{X: left + 8, Y: 22, Content: b.label, Size: 11, Bold: true, Color: ColorMuted})
	}
	// Frames sit behind activation bars and messages.
	for _, f := range p.frames {
		if f.endY <= f.startY {
			f.endY = height
		}
		left := p.participants[0].x - p.participants[0].w/2 - 10
		right := p.participants[len(p.participants)-1].x + p.participants[len(p.participants)-1].w/2 + 10
		prefix.Rects = append(prefix.Rects, Rect{X: left, Y: f.startY, W: right - left, H: f.endY - f.startY, RX: 4, Fill: ColorNone, Stroke: ColorBorder, StrokeSize: 1.1})
		prefix.Texts = append(prefix.Texts, Text{X: left + 10, Y: f.startY + 15, Content: strings.ToUpper(f.kind) + " " + f.label, Size: 11, Bold: true, Color: ColorMuted})
		for _, d := range f.dividers {
			prefix.Lines = append(prefix.Lines, Line{X1: left, Y1: d.y, X2: right, Y2: d.y, Stroke: ColorBorder, Width: 1, Dash: []float64{4, 4}})
			if d.label != "" {
				prefix.Texts = append(prefix.Texts, Text{X: left + 10, Y: d.y + 14, Content: strings.ToUpper(d.kind) + " " + d.label, Size: 11, Color: ColorMuted})
			}
		}
	}
	for _, a := range activations {
		if a.y2 > a.y1 {
			prefix.Rects = append(prefix.Rects, Rect{X: a.pt.x - 4, Y: a.y1, W: 8, H: a.y2 - a.y1, RX: 2, Fill: ColorSurface, Stroke: ColorBorder, StrokeSize: 0.8})
		}
	}
	prefix.Rects = append(prefix.Rects, s.Rects...)
	prefix.Lines = append(prefix.Lines, s.Lines...)
	prefix.Polygons = s.Polygons
	prefix.Texts = append(prefix.Texts, s.Texts...)
	prefix.Texts = append(labels, prefix.Texts...)
	prefix.Width = maxFloat(width, maxRight+margin)
	prefix.Height = height + margin
	return prefix
}
