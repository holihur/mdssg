package mermaid

import (
	"fmt"
	"strconv"
	"strings"
)

type xySeries struct {
	name   string
	vals   []float64
	labels []string
	bar    bool
}

func parseXYChart(src string) (*Scene, error) {
	title := ""
	xLabel := ""
	yLabel := ""
	var categories []string
	var series []xySeries
	yMin, yMax := 0.0, 1.0
	for _, raw := range strings.Split(src, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "%%") {
			continue
		}
		lower := strings.ToLower(line)
		switch {
		case strings.HasPrefix(lower, "xychart"):
			continue
		case strings.HasPrefix(lower, "title "):
			title = unquote(strings.TrimSpace(line[6:]))
		case strings.HasPrefix(lower, "x-axis "):
			body := strings.TrimSpace(line[7:])
			if i := strings.IndexByte(body, '['); i >= 0 {
				prefix := strings.TrimSpace(body[:i])
				if prefix != "" {
					xLabel = unquote(prefix)
				}
				if close := strings.IndexByte(body[i:], ']'); close >= 0 {
					for _, p := range strings.Split(body[i+1:i+close], ",") {
						categories = append(categories, strings.Trim(unquote(strings.TrimSpace(p)), `"'`))
					}
				}
			}
		case strings.HasPrefix(lower, "y-axis "):
			body := strings.TrimSpace(line[7:])
			if idx := strings.Index(body, "-->"); idx >= 0 {
				left := strings.Fields(body[:idx])
				right := strings.Fields(body[idx+3:])
				if len(left) > 1 {
					yLabel = unquote(strings.Join(left[:len(left)-1], " "))
				}
				if len(left) > 0 {
					yMin, _ = strconv.ParseFloat(left[len(left)-1], 64)
				}
				if len(right) > 0 {
					yMax, _ = strconv.ParseFloat(right[0], 64)
				}
			}
		case strings.HasPrefix(lower, "bar "), strings.HasPrefix(lower, "line "):
			bar := strings.HasPrefix(lower, "bar ")
			body := strings.TrimSpace(line[strings.IndexByte(line, ' ')+1:])
			name := ""
			if strings.HasPrefix(body, `"`) || strings.HasPrefix(body, `'`) {
				q := body[0]
				if end := strings.IndexByte(body[1:], q); end >= 0 {
					name = body[1 : 1+end]
					body = strings.TrimSpace(body[end+2:])
				}
			}
			if open := strings.IndexByte(body, '['); open >= 0 {
				if close := strings.IndexByte(body[open:], ']'); close >= 0 {
					body = body[open+1 : open+close]
				}
			}
			body = strings.TrimSpace(strings.Trim(body, "[]"))
			var vals []float64
			var labels []string
			for _, p := range strings.Split(body, ",") {
				p = strings.TrimSpace(p)
				if p == "" {
					continue
				}
				valText := p
				label := ""
				if q := strings.IndexAny(p, "\"'"); q >= 0 {
					valText = strings.TrimSpace(p[:q])
					if end := strings.IndexByte(p[q+1:], p[q]); end >= 0 {
						label = p[q+1 : q+1+end]
					}
				}
				if v, err := strconv.ParseFloat(strings.TrimSpace(valText), 64); err == nil {
					vals = append(vals, v)
					labels = append(labels, label)
					if v > yMax {
						yMax = v
					}
				}
			}
			if len(vals) > 0 {
				series = append(series, xySeries{name: name, vals: vals, labels: labels, bar: bar})
			}
		}
	}
	if yMax <= yMin {
		yMax = yMin + 1
	}
	n := len(categories)
	if n == 0 {
		for _, s := range series {
			if len(s.vals) > n {
				n = len(s.vals)
			}
		}
	}
	if n == 0 {
		return nil, errEmpty("xychart")
	}
	const (
		margin = 40.0
		left   = 90.0
		chartW = 480.0
		chartH = 260.0
	)
	top := 50.0
	bottom := top + chartH
	scene := &Scene{}
	if title != "" {
		scene.addText(Text{X: left + chartW/2, Y: 24, Content: title, Size: 15, Bold: true, Anchor: AnchorMiddle, Color: ColorText})
	}
	scene.addLine(Line{X1: left, Y1: top, X2: left, Y2: bottom, Stroke: ColorBorder, Width: 1})
	scene.addLine(Line{X1: left, Y1: bottom, X2: left + chartW, Y2: bottom, Stroke: ColorBorder, Width: 1})
	if yLabel != "" {
		scene.addText(Text{X: 16, Y: top + chartH/2, Content: yLabel, Size: 10, Anchor: AnchorMiddle, Color: ColorMuted, Rotate: -90})
	}
	if xLabel != "" {
		scene.addText(Text{X: left + chartW/2, Y: bottom + 34, Content: xLabel, Size: 10, Anchor: AnchorMiddle, Color: ColorMuted})
	}
	for i := 0; i <= 4; i++ {
		y := top + chartH*float64(i)/4
		scene.addLine(Line{X1: left, Y1: y, X2: left + chartW, Y2: y, Stroke: ColorBorder, Width: 0.6, Dash: []float64{3, 4}})
		scene.addText(Text{X: left - 8, Y: y + 4, Content: fmt.Sprintf("%.0f", yMax-(yMax-yMin)*float64(i)/4), Size: 9, Anchor: AnchorEnd, Color: ColorMuted})
	}
	slot := chartW / float64(n)
	for i := 0; i < n; i++ {
		if i < len(categories) {
			scene.addText(Text{X: left + slot*(float64(i)+0.5), Y: bottom + 18, Content: categories[i], Size: 9, Anchor: AnchorMiddle, Color: ColorMuted})
		}
	}
	barSeries := 0
	for _, s := range series {
		if s.bar {
			barSeries++
		}
	}
	barIdx := 0
	legendY := top + 8
	for si, s := range series {
		color := piePalette[si%len(piePalette)]
		if s.bar {
			offset := 0.0
			if barSeries > 1 {
				offset = float64(barIdx) / float64(barSeries) * slot * 0.6
			}
			for i, v := range s.vals {
				if i >= n {
					break
				}
				h := (v - yMin) / (yMax - yMin) * chartH
				w := slot * 0.6 / float64(maxInt(1, barSeries))
				scene.addRect(Rect{X: left + slot*float64(i) + slot*0.2 + offset, Y: bottom - h, W: w, H: h, RX: 2, Fill: ColorSurface, FillHex: color, Stroke: ColorBorder, StrokeSize: 1})
				if i < len(s.labels) && s.labels[i] != "" {
					scene.addText(Text{X: left + slot*(float64(i)+0.5) + offset + w/2, Y: bottom - h - 4, Content: s.labels[i], Size: 8, Anchor: AnchorMiddle, Color: ColorText})
				}
			}
			barIdx++
		} else if len(s.vals) >= 2 {
			for i := 0; i < len(s.vals)-1 && i < n-1; i++ {
				x1 := left + slot*(float64(i)+0.5)
				x2 := left + slot*(float64(i+1)+0.5)
				y1 := bottom - (s.vals[i]-yMin)/(yMax-yMin)*chartH
				y2 := bottom - (s.vals[i+1]-yMin)/(yMax-yMin)*chartH
				scene.addLine(Line{X1: x1, Y1: y1, X2: x2, Y2: y2, Stroke: ColorSurfaceAlt, StrokeHex: color, Width: 1.8})
			}
			for i, v := range s.vals {
				if i >= n || i >= len(s.labels) || s.labels[i] == "" {
					continue
				}
				x := left + slot*(float64(i)+0.5)
				y := bottom - (v-yMin)/(yMax-yMin)*chartH
				scene.addText(Text{X: x, Y: y - 6, Content: s.labels[i], Size: 8, Anchor: AnchorMiddle, Color: ColorText})
			}
		}
		if s.name != "" {
			scene.addLine(Line{X1: left + chartW - 110, Y1: legendY - 4, X2: left + chartW - 94, Y2: legendY - 4, Stroke: ColorSurfaceAlt, StrokeHex: color, Width: 2})
			scene.addText(Text{X: left + chartW - 88, Y: legendY, Content: s.name, Size: 9, Color: ColorText})
			legendY += 14
		}
	}
	scene.Width = left + chartW + margin
	scene.Height = bottom + 52
	scene.fit()
	return scene, nil
}
