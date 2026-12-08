package mermaid

import "strings"

type kanbanColumn struct {
	name  string
	cards []string
}

func parseKanban(src string) (*Scene, error) {
	var cols []kanbanColumn
	for _, raw := range strings.Split(src, "\n") {
		line := strings.TrimRight(raw, " \t")
		trim := strings.TrimSpace(line)
		if trim == "" || strings.HasPrefix(trim, "%%") {
			continue
		}
		if strings.HasPrefix(strings.ToLower(trim), "kanban") {
			continue
		}
		if strings.HasPrefix(trim, "[") && strings.HasSuffix(trim, "]") {
			if len(cols) > 0 {
				cols[len(cols)-1].cards = append(cols[len(cols)-1].cards, strings.TrimSpace(trim[1:len(trim)-1]))
			}
			continue
		}
		name := trim
		if idx := strings.Index(name, "["); idx > 0 && !strings.HasSuffix(name, "]") {
			name = strings.TrimSpace(name[:idx])
		}
		cols = append(cols, kanbanColumn{name: name})
	}
	if len(cols) == 0 {
		return nil, errEmpty("kanban")
	}
	const (
		margin = 24.0
		colW   = 220.0
		gap    = 20.0
	)
	scene := &Scene{}
	maxH := 0.0
	for i, col := range cols {
		x := margin + float64(i)*(colW+gap)
		y := margin
		h := 44.0
		scene.addRect(Rect{X: x, Y: y, W: colW, H: h, RX: 6, Fill: ColorSurface, Stroke: ColorBorder, StrokeSize: 1.2})
		scene.addText(Text{X: x + 12, Y: y + 26, Content: col.name, Size: 13, Bold: true, Color: ColorText})
		y += h + 10
		for _, card := range col.cards {
			ch := 44.0
			scene.addRect(Rect{X: x, Y: y, W: colW, H: ch, RX: 5, Fill: ColorSurfaceAlt, Stroke: ColorBorder, StrokeSize: 1})
			scene.addText(Text{X: x + 12, Y: y + 26, Content: card, Size: 12, Color: ColorText})
			y += ch + 8
		}
		maxH = maxFloat(maxH, y)
	}
	scene.Width = margin + float64(len(cols))*(colW+gap) - gap + margin
	scene.Height = maxH + margin
	scene.fit()
	return scene, nil
}
