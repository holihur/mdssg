package mermaid

import (
	"math"
	"strconv"
	"strings"
)

func parseRadar(src string) (*Scene, error) {
	var axes []string
	type curve struct {
		name   string
		values []float64
	}
	var curves []curve
	maxVal := 0.0
	for _, raw := range strings.Split(src, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "%%") || strings.HasPrefix(strings.ToLower(line), "radar") {
			continue
		}
		lower := strings.ToLower(line)
		switch {
		case strings.HasPrefix(lower, "axis "):
			body := strings.TrimSpace(line[5:])
			for _, p := range strings.Split(body, ",") {
				id, label := splitClassLabel(strings.TrimSpace(p))
				if label == "" {
					label = unquote(id)
				}
				axes = append(axes, label)
			}
		case strings.HasPrefix(lower, "max "):
			if v, err := strconv.ParseFloat(strings.TrimSpace(line[4:]), 64); err == nil {
				maxVal = v
			}
		case strings.HasPrefix(lower, "curve "):
			raw := strings.TrimSpace(line[6:])
			name, body := raw, ""
			if idx := strings.IndexByte(raw, '{'); idx >= 0 {
				n, label := splitClassLabel(strings.TrimSpace(raw[:idx]))
				if label != "" {
					name = label
				} else {
					name = n
				}
				if end := strings.IndexByte(raw[idx:], '}'); end >= 0 {
					body = raw[idx+1 : idx+end]
				}
			}
			var vals []float64
			for _, p := range strings.Split(body, ",") {
				if v, err := strconv.ParseFloat(strings.TrimSpace(p), 64); err == nil {
					vals = append(vals, v)
					if v > maxVal {
						maxVal = v
					}
				}
			}
			curves = append(curves, curve{name: name, values: vals})
		}
	}
	if len(axes) < 3 || len(curves) == 0 {
		return nil, errEmpty("radar")
	}
	if maxVal <= 0 {
		maxVal = 1
	}
	const (
		margin = 30.0
		radius = 140.0
	)
	cx, cy := margin+radius, margin+radius+20
	scene := &Scene{}
	n := len(axes)
	pt := func(i int, v float64) Point {
		a := -math.Pi/2 + 2*math.Pi*float64(i)/float64(n)
		r := radius * v / maxVal
		return Point{X: cx + r*math.Cos(a), Y: cy + r*math.Sin(a)}
	}
	for ring := 1; ring <= 4; ring++ {
		var pts []Point
		for i := 0; i < n; i++ {
			pts = append(pts, pt(i, maxVal*float64(ring)/4))
		}
		scene.addPolygon(Polygon{Points: pts, Fill: ColorNone, Stroke: ColorBorder, StrokeSize: 0.8})
	}
	for i, a := range axes {
		end := pt(i, maxVal)
		scene.addLine(Line{X1: cx, Y1: cy, X2: end.X, Y2: end.Y, Stroke: ColorBorder, Width: 0.8})
		lp := pt(i, maxVal*1.12)
		scene.addText(Text{X: lp.X, Y: lp.Y + 3, Content: a, Size: 10, Anchor: AnchorMiddle, Color: ColorMuted})
	}
	for ci, c := range curves {
		var pts []Point
		for i := 0; i < n && i < len(c.values); i++ {
			pts = append(pts, pt(i, c.values[i]))
		}
		if len(pts) < 3 {
			continue
		}
		scene.addPolygon(Polygon{Points: pts, Fill: ColorNone, Stroke: ColorAccent, StrokeSize: 1.8, StrokeHex: piePalette[ci%len(piePalette)]})
		scene.addText(Text{X: cx + radius + 16, Y: cy - radius + float64(ci)*18, Content: c.name, Size: 10, Color: ColorMuted})
	}
	scene.Width = cx + radius + 120
	scene.Height = cy + radius + margin
	scene.fit()
	return scene, nil
}
