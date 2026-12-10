package mermaid

import "strings"

// parseZenUML renders ZenUML's call-oriented syntax as participants,
// lifelines, synchronous/asynchronous messages and opt/loop/alt frames.
func parseZenUML(src string) (*Scene, error) {
	type message struct {
		from, to string
		label    string
		dashed   bool
		call     bool
		row      int
	}
	type frame struct {
		label      string
		start, end int
	}
	var participants []string
	seen := map[string]bool{}
	display := map[string]string{}
	var messages []message
	var frames []frame
	var open []frame
	title := ""
	ensure := func(name string) {
		name = strings.TrimSpace(name)
		if name == "" {
			return
		}
		if !seen[name] {
			seen[name] = true
			participants = append(participants, name)
		}
		if display[name] == "" {
			display[name] = name
		}
	}
	closeFrame := func() {
		if len(open) == 0 {
			return
		}
		f := open[len(open)-1]
		open = open[:len(open)-1]
		f.end = len(messages)
		frames = append(frames, f)
	}
	for _, raw := range strings.Split(src, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "%%") || strings.HasPrefix(line, "//") {
			continue
		}
		lower := strings.ToLower(line)
		if strings.HasPrefix(lower, "zenuml") {
			continue
		}
		if strings.HasPrefix(lower, "title ") {
			title = unquote(strings.TrimSpace(line[6:]))
			continue
		}
		if strings.HasPrefix(line, "@") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				ensure(fields[len(fields)-1])
			}
			continue
		}
		if strings.HasPrefix(lower, "new ") {
			rest := strings.TrimSpace(line[4:])
			if open := strings.IndexByte(rest, '('); open >= 0 {
				rest = rest[:open]
			}
			ensure(unquote(rest))
			continue
		}
		if idx := strings.Index(strings.ToLower(line), " as "); idx > 0 {
			id := strings.TrimSpace(line[:idx])
			label := unquote(strings.TrimSpace(line[idx+4:]))
			ensure(id)
			if label != "" {
				display[id] = label
			}
			continue
		}
		if line == "}" {
			closeFrame()
			continue
		}
		if strings.HasPrefix(lower, "opt ") || strings.HasPrefix(lower, "loop ") ||
			strings.HasPrefix(lower, "alt ") || strings.HasPrefix(lower, "par ") ||
			strings.HasPrefix(lower, "critical ") {
			label := strings.TrimSpace(strings.TrimSuffix(line, "{"))
			open = append(open, frame{label: label, start: len(messages)})
			continue
		}
		// Message that targets a method: A->B.method() {.
		if idx := strings.Index(line, "->"); idx > 0 {
			from := strings.TrimSpace(line[:idx])
			rest := strings.TrimSpace(line[idx+2:])
			to, label := rest, ""
			if colon := strings.IndexByte(rest, ':'); colon >= 0 {
				to = strings.TrimSpace(rest[:colon])
				label = strings.TrimSpace(rest[colon+1:])
			} else if dot := strings.IndexByte(rest, '.'); dot > 0 {
				to = strings.TrimSpace(rest[:dot])
				label = strings.TrimPrefix(strings.TrimSpace(rest[dot:]), ".")
				label = strings.TrimSpace(strings.TrimSuffix(label, "{"))
			}
			ensure(from)
			ensure(to)
			messages = append(messages, message{from: from, to: to, label: label, dashed: strings.Contains(line, "-->>"), row: len(messages)})
			if strings.HasSuffix(line, "{") {
				open = append(open, frame{label: label, start: len(messages) - 1})
			}
			continue
		}
		if strings.HasPrefix(lower, "if(") || strings.HasPrefix(lower, "if (") ||
			lower == "try {" || strings.HasPrefix(lower, "catch") || strings.HasPrefix(lower, "finally") {
			open = append(open, frame{label: strings.TrimSpace(strings.TrimSuffix(line, "{")), start: len(messages)})
			continue
		}
		if strings.HasPrefix(lower, "return ") || strings.HasPrefix(lower, "@return") {
			continue
		}
		if eq := strings.IndexByte(line, '='); eq > 0 && !strings.Contains(line, "->") {
			rhs := strings.TrimSpace(line[eq+1:])
			if dot := strings.IndexByte(rhs, '.'); dot > 0 {
				recv := strings.TrimSpace(rhs[:dot])
				label := strings.TrimPrefix(strings.TrimSpace(rhs[dot:]), ".")
				ensure(recv)
				messages = append(messages, message{from: recv, to: recv, label: label, call: true, row: len(messages)})
				continue
			}
		}
		// Bare synchronous method call: A.SyncMessage.
		if dot := strings.IndexByte(line, '.'); dot > 0 && !strings.ContainsAny(line, " (){}:") {
			recv := strings.TrimSpace(line[:dot])
			call := strings.TrimSpace(line[dot+1:])
			ensure(recv)
			messages = append(messages, message{from: recv, to: recv, label: call, call: true, row: len(messages)})
			continue
		}
		// method call form: A.method() { or B.nested()
		if dot := strings.IndexByte(line, '.'); dot > 0 && (strings.HasSuffix(line, "{") || strings.HasSuffix(line, ")")) {
			recv := strings.TrimSpace(line[:dot])
			call := strings.TrimPrefix(strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(line[dot:]), "{")), ".")
			ensure(recv)
			messages = append(messages, message{from: recv, to: recv, label: call, call: true, row: len(messages)})
			if strings.HasSuffix(line, "{") {
				open = append(open, frame{label: call, start: len(messages) - 1})
			}
			continue
		}
		// Bare participant declaration.
		if !strings.ContainsAny(line, "(){}:") {
			ensure(unquote(line))
		}
	}
	if len(participants) == 0 {
		return nil, diagnose("zenuml", headerLine(src), "empty ZenUML diagram")
	}
	const (
		margin = 24.0
		colW   = 170.0
		topY   = 26.0
		rowH   = 42.0
	)
	scene := &Scene{}
	y := topY
	if title != "" {
		scene.addText(Text{X: margin, Y: 18, Content: title, Size: 14, Bold: true, Color: ColorText})
		y += 32
	}
	index := map[string]int{}
	for i, p := range participants {
		index[p] = i
		x := margin + float64(i)*colW + colW/2
		scene.addRect(Rect{X: x - 65, Y: y, W: 130, H: 30, RX: 4, Fill: ColorSurface, Stroke: ColorBorder, StrokeSize: 1.2})
		label := display[p]
		if label == "" {
			label = p
		}
		scene.addText(Text{X: x, Y: y + 19, Content: label, Size: 12, Bold: true, Anchor: AnchorMiddle, Color: ColorText})
		scene.Nodes = append(scene.Nodes, SceneNode{ID: p, Label: label, X: x, Y: y + 15, W: 130, H: 30})
	}
	bottom := y + 30 + float64(len(messages)+2)*rowH + 20
	for _, p := range participants {
		x := margin + float64(index[p])*colW + colW/2
		scene.addLine(Line{X1: x, Y1: y + 30, X2: x, Y2: bottom, Stroke: ColorBorder, Width: 1, Dash: []float64{5, 4}})
	}
	startY := y + 62
	for i, m := range messages {
		my := startY + float64(i)*rowH
		x1 := margin + float64(index[m.from])*colW + colW/2
		x2 := margin + float64(index[m.to])*colW + colW/2
		if m.call {
			scene.addRect(Rect{X: x1 - 58, Y: my - 11, W: 116, H: 22, RX: 4, Fill: ColorSurfaceAlt, Stroke: ColorBorder, StrokeSize: 1})
			scene.addText(Text{X: x1, Y: my + 4, Content: m.label, Size: 10, Anchor: AnchorMiddle, Color: ColorText})
			scene.Nodes = append(scene.Nodes, SceneNode{ID: "call-" + sanitizeID(m.label), Label: m.label, X: x1, Y: my})
			scene.Edges = append(scene.Edges, SceneEdge{From: m.from, To: m.to, Label: m.label, Points: []Point{{X: x1, Y: my}, {X: x1, Y: my}}})
			continue
		}
		line := Line{X1: x1, Y1: my, X2: x2, Y2: my, Stroke: ColorMuted, Width: 1.3}
		if m.dashed {
			line.Dash = []float64{5, 4}
		}
		scene.addLine(line)
		scene.addPolygon(arrowPolygon(Point{X: x2, Y: my}, Point{X: x1, Y: my}, 8))
		if m.label != "" {
			scene.addText(Text{X: (x1 + x2) / 2, Y: my - 5, Content: m.label, Size: 10, Anchor: AnchorMiddle, Color: ColorText})
		}
		scene.Edges = append(scene.Edges, SceneEdge{From: m.from, To: m.to, Label: m.label, Points: []Point{{X: x1, Y: my}, {X: x2, Y: my}}})
	}
	for _, f := range frames {
		if f.start >= f.end {
			continue
		}
		y1 := startY + float64(f.start)*rowH - 22
		y2 := startY + float64(f.end-1)*rowH + 22
		scene.addRect(Rect{X: margin - 8, Y: y1, W: float64(len(participants))*colW + 16, H: y2 - y1, RX: 4, Fill: ColorNone, Stroke: ColorAccent, StrokeSize: 1.1})
		scene.addText(Text{X: margin + 2, Y: y1 + 14, Content: f.label, Size: 10, Bold: true, Color: ColorAccent})
	}
	scene.Width = margin*2 + float64(len(participants))*colW
	scene.Height = bottom + margin
	scene.fit()
	return scene, nil
}
