package mermaid

import (
	"fmt"
	"strconv"
	"strings"
)

func parseQuadrant(src string) (*Scene, error) {
	title := ""
	xLow, xHigh, yLow, yHigh := "Low", "High", "Low", "High"
	quads := [4]string{}
	type point struct {
		name string
		x, y float64
	}
	var points []point
	for lineNo, raw := range strings.Split(src, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "%%") {
			continue
		}
		lower := strings.ToLower(line)
		switch {
		case strings.HasPrefix(lower, "quadrantchart"):
			continue
		case strings.HasPrefix(lower, "title "):
			title = strings.TrimSpace(line[6:])
		case strings.HasPrefix(lower, "x-axis "):
			xLow, xHigh = splitAxis(line[7:], "Low", "High")
		case strings.HasPrefix(lower, "y-axis "):
			yLow, yHigh = splitAxis(line[7:], "Low", "High")
		case strings.HasPrefix(lower, "classdef "), strings.HasPrefix(lower, "style "):
			continue
		case strings.HasPrefix(lower, "quadrant-"):
			rest := strings.TrimSpace(line[len("quadrant-"):])
			fields := strings.Fields(rest)
			if len(fields) > 0 {
				if n, err := strconv.Atoi(fields[0]); err == nil && n >= 1 && n <= 4 {
					quads[n-1] = strings.TrimSpace(strings.TrimPrefix(rest, fields[0]))
				}
			}
		default:
			name, x, y, ok := parseQuadrantPoint(line)
			if !ok {
				return nil, diagnose("quadrantChart", lineNo+1, "invalid quadrant point %q", line)
			}
			points = append(points, point{name: name, x: x, y: y})
		}
	}
	const (
		margin = 40.0
		size   = 360.0
	)
	scene := &Scene{}
	if title != "" {
		scene.addText(Text{X: margin + size/2, Y: 24, Content: title, Size: 15, Bold: true, Anchor: AnchorMiddle, Color: ColorText})
	}
	top := 50.0
	left := margin + 40
	right := left + size
	bottom := top + size
	scene.addRect(Rect{X: left, Y: top, W: size, H: size, RX: 2, Fill: ColorSurfaceAlt, Stroke: ColorBorder, StrokeSize: 1.2})
	scene.addLine(Line{X1: left + size/2, Y1: top, X2: left + size/2, Y2: bottom, Stroke: ColorBorder, Width: 1, Dash: []float64{4, 4}})
	scene.addLine(Line{X1: left, Y1: top + size/2, X2: right, Y2: top + size/2, Stroke: ColorBorder, Width: 1, Dash: []float64{4, 4}})
	labels := [4]struct{ x, y float64 }{
		{left + 8, top + 16}, {right - 8, top + 16},
		{left + 8, bottom - 8}, {right - 8, bottom - 8},
	}
	anchors := [4]Anchor{AnchorStart, AnchorEnd, AnchorStart, AnchorEnd}
	for i, q := range quads {
		if q == "" {
			continue
		}
		scene.addText(Text{X: labels[i].x, Y: labels[i].y, Content: q, Size: 11, Anchor: anchors[i], Color: ColorMuted})
	}
	scene.addText(Text{X: left + 6, Y: bottom + 20, Content: xLow, Size: 10, Anchor: AnchorStart, Color: ColorMuted})
	scene.addText(Text{X: right - 6, Y: bottom + 20, Content: xHigh, Size: 10, Anchor: AnchorEnd, Color: ColorMuted})
	scene.addText(Text{X: left - 12, Y: bottom - 6, Content: yLow, Size: 10, Anchor: AnchorEnd, Color: ColorMuted, Rotate: -90})
	scene.addText(Text{X: left - 12, Y: top + 6, Content: yHigh, Size: 10, Anchor: AnchorStart, Color: ColorMuted, Rotate: -90})
	for _, p := range points {
		px := left + p.x*size
		py := bottom - p.y*size
		scene.addEllipse(Ellipse{CX: px, CY: py, RX: 5, RY: 5, Fill: ColorAccent, Stroke: ColorAccent, StrokeSize: 1})
		scene.addText(Text{X: px + 8, Y: py + 4, Content: p.name, Size: 10, Color: ColorText})
	}
	scene.Width = right + margin
	scene.Height = bottom + 40
	scene.fit()
	return scene, nil
}

func splitAxis(body, lowDefault, highDefault string) (string, string) {
	body = strings.TrimSpace(body)
	if idx := strings.Index(body, "-->"); idx >= 0 {
		low := strings.TrimSpace(body[:idx])
		high := strings.TrimSpace(body[idx+3:])
		return unquote(low), unquote(high)
	}
	return lowDefault, highDefault
}

func parseQuadrantPoint(line string) (string, float64, float64, bool) {
	name := ""
	body := line
	if idx := strings.IndexByte(line, ':'); idx >= 0 {
		name = stripStyleClass(strings.TrimSpace(line[:idx]))
		body = strings.TrimSpace(line[idx+1:])
	}
	if open := strings.IndexByte(body, '['); open >= 0 {
		if close := strings.IndexByte(body[open:], ']'); close >= 0 {
			body = body[open+1 : open+close]
		}
	}
	parts := strings.Split(body, ",")
	if len(parts) != 2 {
		return "", 0, 0, false
	}
	x, err1 := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
	y, err2 := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
	if err1 != nil || err2 != nil {
		return "", 0, 0, false
	}
	if name == "" {
		name = fmt.Sprintf("(%.2f, %.2f)", x, y)
	}
	return name, x, y, true
}
