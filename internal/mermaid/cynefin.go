package mermaid

import "strings"

type cynefinTransition struct {
	from, to, label string
}

func parseCynefin(src string) (*Scene, error) {
	domains := map[string][]string{}
	title := ""
	cur := ""
	var transitions []cynefinTransition
	for _, raw := range strings.Split(src, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "%%") || strings.HasPrefix(strings.ToLower(line), "cynefin") {
			continue
		}
		lower := strings.ToLower(line)
		if strings.HasPrefix(lower, "title ") {
			title = unquote(strings.TrimSpace(line[6:]))
			continue
		}
		if idx := strings.Index(line, "-->"); idx > 0 {
			left := strings.ToLower(strings.TrimSpace(line[:idx]))
			rest := strings.TrimSpace(line[idx+3:])
			right, label := rest, ""
			if colon := strings.IndexByte(rest, ':'); colon >= 0 {
				right = strings.TrimSpace(rest[:colon])
				label = unquote(strings.TrimSpace(rest[colon+1:]))
			}
			if isCynefinDomain(left) && isCynefinDomain(strings.ToLower(right)) {
				transitions = append(transitions, cynefinTransition{from: left, to: strings.ToLower(right), label: label})
			}
			continue
		}
		switch lower {
		case "complex", "complicated", "clear", "chaotic", "confusion":
			cur = lower
			domains[cur] = nil
		default:
			if cur != "" {
				domains[cur] = append(domains[cur], unquote(line))
			}
		}
	}
	if len(domains) == 0 {
		return nil, errEmpty("cynefin")
	}
	const (
		margin = 24.0
		size   = 180.0
	)
	names := []string{"complex", "complicated", "chaotic", "clear", "confusion"}
	scene := &Scene{}
	if title != "" {
		scene.addText(Text{X: margin + size, Y: 24, Content: title, Size: 14, Bold: true, Anchor: AnchorMiddle, Color: ColorText})
	}
	pos := map[string]Point{}
	for i, n := range names {
		col, row := i%2, i/2
		x := margin + float64(col)*size
		y := 44 + float64(row)*size
		scene.addRect(Rect{X: x, Y: y, W: size - 4, H: size - 4, RX: 4, Fill: ColorSurface, Stroke: ColorBorder, StrokeSize: 1})
		scene.addText(Text{X: x + 10, Y: y + 20, Content: strings.ToUpper(n), Size: 11, Bold: true, Color: ColorAccent})
		for j, item := range domains[n] {
			scene.addText(Text{X: x + 10, Y: y + 40 + float64(j)*16, Content: item, Size: 10, Color: ColorText})
		}
		id := "cynefin-" + n
		pos[n] = Point{X: x + (size-4)/2, Y: y + (size-4)/2}
		scene.Nodes = append(scene.Nodes, SceneNode{ID: id, Label: strings.ToUpper(n), X: pos[n].X, Y: pos[n].Y, W: size - 4, H: size - 4})
	}
	for _, tr := range transitions {
		a, ok1 := pos[tr.from]
		b, ok2 := pos[tr.to]
		if !ok1 || !ok2 {
			continue
		}
		scene.addLine(Line{X1: a.X, Y1: a.Y, X2: b.X, Y2: b.Y, Stroke: ColorAccent, Width: 1.4})
		scene.addPolygon(arrowPolygon(b, a, 8))
		if tr.label != "" {
			scene.addText(Text{X: (a.X + b.X) / 2, Y: (a.Y+b.Y)/2 - 4, Content: tr.label, Size: 9, Anchor: AnchorMiddle, Color: ColorText})
		}
		scene.Edges = append(scene.Edges, SceneEdge{From: "cynefin-" + tr.from, To: "cynefin-" + tr.to, Label: tr.label})
	}
	scene.Width = margin*2 + size*2
	scene.Height = 44 + size*3 + margin
	scene.fit()
	return scene, nil
}

func isCynefinDomain(s string) bool {
	switch s {
	case "complex", "complicated", "clear", "chaotic", "confusion":
		return true
	}
	return false
}
