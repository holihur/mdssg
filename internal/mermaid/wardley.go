package mermaid

import (
	"strconv"
	"strings"
)

func parseWardley(src string) (*Scene, error) {
	type comp struct {
		name string
		x, y float64
	}
	var comps []comp
	var links [][2]string
	title := ""
	for _, raw := range strings.Split(src, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "%%") || strings.HasPrefix(strings.ToLower(line), "wardley") {
			continue
		}
		lower := strings.ToLower(line)
		switch {
		case strings.HasPrefix(lower, "title "):
			title = strings.TrimSpace(line[6:])
		case strings.HasPrefix(lower, "anchor "), strings.HasPrefix(lower, "component "):
			body := line[strings.IndexByte(line, ' ')+1:]
			open := strings.IndexByte(body, '[')
			if open < 0 {
				continue
			}
			name := strings.TrimSpace(body[:open])
			nums := strings.Trim(body[open:], "[]")
			parts := strings.Split(nums, ",")
			if len(parts) != 2 {
				continue
			}
			x, _ := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
			y, _ := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
			comps = append(comps, comp{name: name, x: x, y: y})
		case strings.Contains(line, "->"), strings.Contains(line, "→"):
			sep := "->"
			if strings.Contains(line, "→") {
				sep = "→"
			}
			parts := strings.SplitN(line, sep, 2)
			links = append(links, [2]string{strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])})
		}
	}
	if len(comps) == 0 && title == "" {
		return nil, errEmpty("wardley")
	}
	const (
		margin = 40.0
		size   = 360.0
	)
	scene := &Scene{}
	if title != "" {
		scene.addText(Text{X: margin + size/2, Y: 22, Content: title, Size: 14, Bold: true, Anchor: AnchorMiddle, Color: ColorText})
	}
	left, top := margin+40, 50.0
	scene.addRect(Rect{X: left, Y: top, W: size, H: size, RX: 2, Fill: ColorSurfaceAlt, Stroke: ColorBorder, StrokeSize: 1})
	scene.addText(Text{X: left + size/2, Y: top + size + 18, Content: "Evolution", Size: 10, Anchor: AnchorMiddle, Color: ColorMuted})
	scene.addText(Text{X: left - 14, Y: top + size/2, Content: "Visibility", Size: 10, Anchor: AnchorMiddle, Color: ColorMuted, Rotate: -90})
	pos := map[string]Point{}
	for _, c := range comps {
		p := Point{X: left + c.x*size, Y: top + (1-c.y)*size}
		pos[strings.ToLower(c.name)] = p
		scene.addEllipse(Ellipse{CX: p.X, CY: p.Y, RX: 5, RY: 5, Fill: ColorAccent, Stroke: ColorAccent, StrokeSize: 1})
		scene.addText(Text{X: p.X + 8, Y: p.Y + 4, Content: c.name, Size: 10, Color: ColorText})
	}
	for _, l := range links {
		a, ok1 := pos[strings.ToLower(l[0])]
		b, ok2 := pos[strings.ToLower(l[1])]
		if ok1 && ok2 {
			scene.addLine(Line{X1: a.X, Y1: a.Y, X2: b.X, Y2: b.Y, Stroke: ColorMuted, Width: 1})
		}
	}
	scene.Width = left + size + margin
	scene.Height = top + size + 40
	scene.fit()
	return scene, nil
}
