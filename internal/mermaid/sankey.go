package mermaid

import (
	"strconv"
	"strings"
)

type sankeyLink struct {
	from, to string
	value    float64
}

func splitCSVLine(s string) []string {
	var out []string
	var b strings.Builder
	quote := byte(0)
	for i := 0; i < len(s); i++ {
		c := s[i]
		if quote != 0 {
			if c == quote {
				quote = 0
			} else {
				b.WriteByte(c)
			}
			continue
		}
		switch c {
		case '"', '\'':
			quote = c
		case ',':
			out = append(out, strings.TrimSpace(b.String()))
			b.Reset()
		default:
			b.WriteByte(c)
		}
	}
	out = append(out, strings.TrimSpace(b.String()))
	return out
}

func parseSankey(src string) (*Scene, error) {
	var links []sankeyLink
	order := []string{}
	index := map[string]int{}
	add := func(n string) {
		if _, ok := index[n]; !ok {
			index[n] = len(order)
			order = append(order, n)
		}
	}
	for _, raw := range strings.Split(src, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "%%") || strings.HasPrefix(strings.ToLower(line), "sankey") {
			continue
		}
		parts := splitCSVLine(line)
		if len(parts) < 3 {
			continue
		}
		v, err := strconv.ParseFloat(strings.TrimSpace(parts[2]), 64)
		if err != nil || v <= 0 {
			continue
		}
		from, to := unquote(strings.TrimSpace(parts[0])), unquote(strings.TrimSpace(parts[1]))
		add(from)
		add(to)
		links = append(links, sankeyLink{from: from, to: to, value: v})
	}
	if len(links) == 0 {
		return nil, errEmpty("sankey")
	}
	// Longest-path rank with cycle guard.
	rank := make([]int, len(order))
	for i := 0; i < len(order); i++ {
		changed := false
		for _, l := range links {
			a, b := index[l.from], index[l.to]
			if rank[b] < rank[a]+1 {
				rank[b] = rank[a] + 1
				changed = true
			}
		}
		if !changed {
			break
		}
	}
	cols := map[int][]string{}
	maxRank := 0
	for n, i := range index {
		cols[rank[i]] = append(cols[rank[i]], n)
		if rank[i] > maxRank {
			maxRank = rank[i]
		}
	}
	outFlow := map[string]float64{}
	inFlow := map[string]float64{}
	for _, l := range links {
		outFlow[l.from] += l.value
		inFlow[l.to] += l.value
	}
	const (
		margin = 24.0
		colW   = 170.0
		nodeW  = 16.0
		gap    = 24.0
	)
	pos := map[string]Point{}
	nodeH := map[string]float64{}
	scene := &Scene{}
	maxY := 0.0
	for r := 0; r <= maxRank; r++ {
		y := margin
		for _, n := range cols[r] {
			h := maxFloat(24, (outFlow[n]+inFlow[n])*3)
			nodeH[n] = h
			pos[n] = Point{X: margin + float64(r)*colW, Y: y}
			scene.addRect(Rect{X: pos[n].X, Y: y, W: nodeW, H: h, RX: 2, Fill: ColorAccent, Stroke: ColorAccent, StrokeSize: 1})
			scene.addText(Text{X: pos[n].X + nodeW + 8, Y: y + h/2 + 4, Content: n, Size: 11, Color: ColorText})
			y += h + gap
			maxY = maxFloat(maxY, y)
		}
	}
	usedOut := map[string]float64{}
	usedIn := map[string]float64{}
	for _, l := range links {
		a, b := pos[l.from], pos[l.to]
		ha, hb := nodeH[l.from], nodeH[l.to]
		y1 := a.Y + usedOut[l.from] + maxFloat(2, l.value*3)/2
		y2 := b.Y + usedIn[l.to] + maxFloat(2, l.value*3)/2
		usedOut[l.from] += maxFloat(2, l.value*3)
		usedIn[l.to] += maxFloat(2, l.value*3)
		w := maxFloat(2, l.value*3)
		scene.addPolygon(Polygon{Points: []Point{
			{X: a.X + nodeW, Y: y1 - w/2}, {X: b.X, Y: y2 - w/2},
			{X: b.X, Y: y2 + w/2}, {X: a.X + nodeW, Y: y1 + w/2},
		}, Fill: ColorMuted, Stroke: ColorMuted, StrokeSize: 0})
		_ = ha
		_ = hb
	}
	scene.Width = margin + float64(maxRank+1)*colW + margin
	scene.Height = maxY + margin
	scene.fit()
	return scene, nil
}
