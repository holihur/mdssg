package mermaid

import (
	"fmt"
	"strconv"
	"strings"
)

func parseXYChart(src string) (*Scene, error) {
	title := ""
	var categories []string
	var bars, lines []float64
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
			title = strings.TrimSpace(line[6:])
		case strings.HasPrefix(lower, "x-axis "):
			body := strings.TrimSpace(line[7:])
			if open := strings.IndexByte(body, '['); open >= 0 {
				if close := strings.IndexByte(body, ']'); close > open {
					for _, p := range strings.Split(body[open+1:close], ",") {
						categories = append(categories, strings.Trim(strings.TrimSpace(p), `"'`))
					}
				}
			}
		case strings.HasPrefix(lower, "y-axis "):
			body := strings.TrimSpace(line[7:])
			if idx := strings.Index(body, "-->"); idx >= 0 {
				left := strings.Fields(body[:idx])
				right := strings.Fields(body[idx+3:])
				if len(left) > 0 {
					yMin, _ = strconv.ParseFloat(left[len(left)-1], 64)
				}
				if len(right) > 0 {
					yMax, _ = strconv.ParseFloat(right[0], 64)
				}
			}
		case strings.HasPrefix(lower, "bar "), strings.HasPrefix(lower, "line "):
			body := strings.TrimSpace(line[strings.IndexByte(line, ' ')+1:])
			body = strings.Trim(body, "[]")
			var vals []float64
			for _, p := range strings.Split(body, ",") {
				if v, err := strconv.ParseFloat(strings.TrimSpace(p), 64); err == nil {
					vals = append(vals, v)
				}
			}
			if strings.HasPrefix(lower, "bar ") {
				bars = vals
			} else {
				lines = vals
			}
		}
	}
	if yMax <= yMin {
		yMax = yMin + 1
	}
	n := len(categories)
	if n == 0 {
		n = len(bars)
	}
	if n == 0 {
		n = len(lines)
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
		if i < len(bars) {
			h := (bars[i] - yMin) / (yMax - yMin) * chartH
			scene.addRect(Rect{X: left + slot*float64(i) + slot*0.2, Y: bottom - h, W: slot * 0.6, H: h, RX: 2, Fill: ColorAccent, Stroke: ColorAccent, StrokeSize: 1})
		}
	}
	if len(lines) >= 2 {
		for i := 0; i < len(lines)-1; i++ {
			x1 := left + slot*(float64(i)+0.5)
			x2 := left + slot*(float64(i+1)+0.5)
			y1 := bottom - (lines[i]-yMin)/(yMax-yMin)*chartH
			y2 := bottom - (lines[i+1]-yMin)/(yMax-yMin)*chartH
			scene.addLine(Line{X1: x1, Y1: y1, X2: x2, Y2: y2, Stroke: ColorText, Width: 1.8})
		}
	}
	scene.Width = left + chartW + margin
	scene.Height = bottom + 40
	scene.fit()
	return scene, nil
}
