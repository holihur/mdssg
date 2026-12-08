package mermaid

import (
	"strconv"
	"strings"
)

func parsePacket(src string) (*Scene, error) {
	type field struct {
		start, end int
		label      string
	}
	var fields []field
	for _, raw := range strings.Split(src, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "%%") || strings.HasPrefix(strings.ToLower(line), "packet") {
			continue
		}
		idx := strings.IndexByte(line, ':')
		if idx < 0 {
			continue
		}
		span := strings.TrimSpace(line[:idx])
		label := unquote(strings.TrimSpace(line[idx+1:]))
		parts := strings.Split(span, "-")
		if len(parts) != 2 {
			continue
		}
		a, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
		b, err2 := strconv.Atoi(strings.TrimSpace(parts[1]))
		if err1 != nil || err2 != nil || b < a {
			continue
		}
		fields = append(fields, field{start: a, end: b, label: label})
	}
	if len(fields) == 0 {
		return nil, errEmpty("packet")
	}
	bits := 0
	for _, f := range fields {
		if f.end+1 > bits {
			bits = f.end + 1
		}
	}
	const (
		margin = 24.0
		width  = 560.0
		rowH   = 34.0
	)
	scene := &Scene{}
	for i, f := range fields {
		x := margin + width*float64(f.start)/float64(bits)
		w := width * float64(f.end-f.start+1) / float64(bits)
		y := margin + float64(i)*rowH
		scene.addRect(Rect{X: x, Y: y, W: w, H: 26, RX: 3, Fill: ColorSurface, Stroke: ColorBorder, StrokeSize: 1})
		scene.addText(Text{X: x + w/2, Y: y + 17, Content: f.label, Size: 10, Anchor: AnchorMiddle, Color: ColorText})
		scene.addText(Text{X: x + 2, Y: y - 3, Content: strconv.Itoa(f.start), Size: 8, Color: ColorMuted})
	}
	scene.Width = margin*2 + width
	scene.Height = margin + float64(len(fields))*rowH + margin
	scene.fit()
	return scene, nil
}
