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
	title := ""
	prevEnd := -1
	for _, raw := range strings.Split(src, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "%%") || strings.HasPrefix(strings.ToLower(line), "packet") {
			continue
		}
		lower := strings.ToLower(line)
		if strings.HasPrefix(lower, "title ") {
			title = unquote(strings.TrimSpace(line[6:]))
			continue
		}
		idx := strings.IndexByte(line, ':')
		if idx < 0 {
			continue
		}
		span := strings.TrimSpace(line[:idx])
		label := unquote(strings.TrimSpace(line[idx+1:]))
		var a, b int
		if strings.HasPrefix(span, "+") {
			n, err := strconv.Atoi(strings.TrimSpace(span[1:]))
			if err != nil || n <= 0 {
				continue
			}
			a = prevEnd + 1
			b = a + n - 1
		} else {
			parts := strings.Split(span, "-")
			if len(parts) == 1 {
				var err error
				a, err = strconv.Atoi(strings.TrimSpace(parts[0]))
				if err != nil {
					continue
				}
				b = a
			} else if len(parts) == 2 {
				var err1, err2 error
				a, err1 = strconv.Atoi(strings.TrimSpace(parts[0]))
				b, err2 = strconv.Atoi(strings.TrimSpace(parts[1]))
				if err1 != nil || err2 != nil || b < a {
					continue
				}
			} else {
				continue
			}
		}
		fields = append(fields, field{start: a, end: b, label: label})
		if b > prevEnd {
			prevEnd = b
		}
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
	top := margin
	if title != "" {
		scene.addText(Text{X: margin + width/2, Y: 20, Content: title, Size: 14, Bold: true, Anchor: AnchorMiddle, Color: ColorText})
		top += 30
	}
	for i, f := range fields {
		x := margin + width*float64(f.start)/float64(bits)
		w := width * float64(f.end-f.start+1) / float64(bits)
		y := top + float64(i)*rowH
		scene.addRect(Rect{X: x, Y: y, W: w, H: 26, RX: 3, Fill: ColorSurface, Stroke: ColorBorder, StrokeSize: 1})
		scene.addText(Text{X: x + w/2, Y: y + 17, Content: f.label, Size: 10, Anchor: AnchorMiddle, Color: ColorText})
		scene.addText(Text{X: x + 2, Y: y - 3, Content: strconv.Itoa(f.start), Size: 8, Color: ColorMuted})
		id := "packet-" + strconv.Itoa(i)
		scene.Nodes = append(scene.Nodes, SceneNode{ID: id, Label: f.label, X: x + w/2, Y: y + 13, W: w, H: 26})
	}
	scene.Width = margin*2 + width
	scene.Height = top + float64(len(fields))*rowH + margin
	scene.fit()
	return scene, nil
}
