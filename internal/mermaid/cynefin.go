package mermaid

import "strings"

func parseCynefin(src string) (*Scene, error) {
	domains := map[string][]string{}
	title := ""
	cur := ""
	for _, raw := range strings.Split(src, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "%%") || strings.HasPrefix(strings.ToLower(line), "cynefin") {
			continue
		}
		lower := strings.ToLower(line)
		if strings.HasPrefix(lower, "title ") {
			title = strings.TrimSpace(line[6:])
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
	for i, n := range names {
		col, row := i%2, i/2
		x := margin + float64(col)*size
		y := 44 + float64(row)*size
		scene.addRect(Rect{X: x, Y: y, W: size - 4, H: size - 4, RX: 4, Fill: ColorSurface, Stroke: ColorBorder, StrokeSize: 1})
		scene.addText(Text{X: x + 10, Y: y + 20, Content: strings.ToUpper(n), Size: 11, Bold: true, Color: ColorAccent})
		for j, item := range domains[n] {
			scene.addText(Text{X: x + 10, Y: y + 40 + float64(j)*16, Content: item, Size: 10, Color: ColorText})
		}
	}
	scene.Width = margin*2 + size*2
	scene.Height = 44 + size*3 + margin
	scene.fit()
	return scene, nil
}
