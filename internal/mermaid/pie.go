package mermaid

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

var piePalette = []string{
	"#4e79a7", "#f28e2b", "#e15759", "#76b7b2", "#59a14f",
	"#edc948", "#b07aa1", "#ff9da7", "#9c755f", "#bab0ac",
}

type pieSlice struct {
	label string
	value float64
}

func parsePie(src string) (*Scene, error) {
	title := ""
	var slices []pieSlice
	for lineNo, raw := range strings.Split(src, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "%%") {
			continue
		}
		lower := strings.ToLower(line)
		if strings.HasPrefix(lower, "pie") {
			rest := strings.TrimSpace(line[3:])
			if strings.HasPrefix(strings.ToLower(rest), "title ") {
				title = strings.TrimSpace(rest[6:])
			}
			continue
		}
		if strings.HasPrefix(lower, "title ") {
			title = strings.TrimSpace(line[6:])
			continue
		}
		if strings.HasPrefix(lower, "showdata") || strings.HasPrefix(lower, "acc") {
			continue
		}
		idx := strings.IndexByte(line, ':')
		if idx < 0 {
			return nil, diagnose("pie", lineNo+1, "slice %q is missing a value", line)
		}
		label := unquote(strings.TrimSpace(line[:idx]))
		value, err := strconv.ParseFloat(strings.TrimSpace(line[idx+1:]), 64)
		if err != nil || value < 0 {
			return nil, diagnose("pie", lineNo+1, "slice %q has an invalid value", line)
		}
		slices = append(slices, pieSlice{label: label, value: value})
	}
	if len(slices) == 0 {
		return nil, fmt.Errorf("pie chart has no slices")
	}
	total := 0.0
	for _, s := range slices {
		total += s.value
	}
	if total == 0 {
		return nil, fmt.Errorf("pie chart total is zero")
	}

	const (
		radius = 100.0
		margin = 24.0
		titleH = 30.0
	)
	cx := margin + radius
	cy := margin + titleH + radius
	scene := &Scene{Title: title}
	if title != "" {
		scene.addText(Text{X: cx, Y: margin + 16, Content: title, Size: 15, Bold: true, Anchor: AnchorMiddle, Color: ColorText})
	}
	start := -math.Pi / 2
	for i, sl := range slices {
		sweep := 2 * math.Pi * sl.value / total
		end := start + sweep
		steps := int(math.Max(8, math.Ceil(sweep/(math.Pi/24))))
		pts := []Point{{X: cx, Y: cy}}
		for j := 0; j <= steps; j++ {
			a := start + sweep*float64(j)/float64(steps)
			pts = append(pts, Point{X: cx + radius*math.Cos(a), Y: cy + radius*math.Sin(a)})
		}
		scene.addPolygon(Polygon{Points: pts, Fill: ColorSurface, FillHex: piePalette[i%len(piePalette)], Stroke: ColorSurfaceAlt, StrokeSize: 1})
		mid := start + sweep/2
		if sweep > 0.35 {
			lx := cx + radius*0.62*math.Cos(mid)
			ly := cy + radius*0.62*math.Sin(mid)
			scene.addText(Text{X: lx, Y: ly, Content: fmt.Sprintf("%.0f%%", 100*sl.value/total), Size: 11, Anchor: AnchorMiddle, Color: ColorSurfaceAlt})
		}
		start = end
	}

	lx := cx + radius + 34
	ly := cy - radius
	for i, sl := range slices {
		scene.addRect(Rect{X: lx, Y: ly - 10, W: 12, H: 12, RX: 2, Fill: ColorSurface, FillHex: piePalette[i%len(piePalette)], Stroke: ColorBorder, StrokeSize: 0.8})
		scene.addText(Text{X: lx + 20, Y: ly, Content: sl.label, Size: 12, Color: ColorText})
		scene.addText(Text{X: lx + 20, Y: ly + 15, Content: fmt.Sprintf("%.0f", sl.value), Size: 10, Color: ColorMuted})
		ly += 34
	}
	scene.Width = lx + 160
	scene.Height = cy + radius + margin
	scene.fit()
	return scene, nil
}
