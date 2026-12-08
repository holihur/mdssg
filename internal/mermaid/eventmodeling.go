package mermaid

import "strings"

func parseEventModeling(src string) (*Scene, error) {
	type row struct{ kind, id, label string }
	var rows []row
	for _, raw := range strings.Split(src, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "%%") || strings.HasPrefix(strings.ToLower(line), "eventmodeling") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}
		kind := fields[0]
		id := fields[1]
		label := strings.Join(fields[2:], " ")
		rows = append(rows, row{kind: kind, id: id, label: label})
	}
	if len(rows) == 0 {
		return nil, errEmpty("eventmodeling")
	}
	const (
		margin = 24.0
		w      = 240.0
		h      = 52.0
		gapX   = 24.0
		gapY   = 30.0
	)
	scene := &Scene{}
	cols := 3
	maxY := 0.0
	for i, r := range rows {
		col, row := i%cols, i/cols
		x := margin + float64(col)*(w+gapX)
		y := margin + float64(row)*(h+gapY)
		scene.addRect(Rect{X: x, Y: y, W: w, H: h, RX: 4, Fill: ColorSurface, Stroke: ColorBorder, StrokeSize: 1.2})
		scene.addText(Text{X: x + 10, Y: y + 18, Content: strings.ToUpper(r.kind) + " " + r.id, Size: 10, Color: ColorMuted})
		scene.addText(Text{X: x + 10, Y: y + 38, Content: r.label, Size: 12, Bold: true, Color: ColorText})
		maxY = maxFloat(maxY, y+h)
	}
	scene.Width = margin*2 + float64(cols)*w + float64(cols-1)*gapX
	scene.Height = maxY + margin
	scene.fit()
	return scene, nil
}
