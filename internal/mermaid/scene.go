// Package mermaid implements a dependency-free renderer for a practical
// subset of Mermaid diagram syntax. Diagrams are laid out once into a
// backend-independent [Scene], which can be serialised to SVG for the web or
// drawn as vector primitives by the PDF exporter.
package mermaid

import (
	"fmt"
	"html"
	"math"
	"strconv"
	"strings"
	"unicode"
)

// ColorRole is a semantic colour resolved by each output backend.
type ColorRole int

const (
	ColorText ColorRole = iota
	ColorMuted
	ColorAccent
	ColorBorder
	ColorSurface
	ColorSurfaceAlt
	ColorNone
)

// Anchor controls horizontal text alignment around Text.X.
type Anchor int

const (
	AnchorStart Anchor = iota
	AnchorMiddle
	AnchorEnd
)

// Point is a scene coordinate. Y grows downwards.
type Point struct {
	X float64
	Y float64
}

// Rect is an axis-aligned rectangle. RX rounds the corners.
type Rect struct {
	X, Y, W, H float64
	RX         float64
	Fill       ColorRole
	Stroke     ColorRole
	FillHex    string
	StrokeHex  string
	StrokeSize float64
	// Layer 1 draws the rectangle above edges (used for label backgrounds).
	Layer int
}

// Ellipse is an ellipse centred at CX, CY.
type Ellipse struct {
	CX, CY, RX, RY float64
	Fill           ColorRole
	Stroke         ColorRole
	FillHex        string
	StrokeHex      string
	StrokeSize     float64
}

// Polygon is a closed, optionally filled path.
type Polygon struct {
	Points     []Point
	Fill       ColorRole
	Stroke     ColorRole
	FillHex    string
	StrokeHex  string
	StrokeSize float64
}

// Line is a straight segment. Dash is an optional SVG/PDF dash pattern.
type Line struct {
	X1, Y1, X2, Y2 float64
	Stroke         ColorRole
	StrokeHex      string
	Width          float64
	Dash           []float64
	MarkerStart    string
	MarkerEnd      string
}

// Text is a single line of text. Y is the baseline.
type Text struct {
	X, Y     float64
	Content  string
	Size     float64
	Anchor   Anchor
	Bold     bool
	Color    ColorRole
	ColorHex string
	Href     string
	// Rotate is degrees clockwise around the anchor point.
	Rotate float64
}

// SceneNode is optional semantic geometry metadata for parity checks.
type SceneNode struct {
	ID, Label  string
	X, Y, W, H float64
}

// SceneEdge is optional semantic edge metadata for parity checks.
type SceneEdge struct {
	From, To, Label string
	Points          []Point
}

// Scene is a laid-out diagram independent of the output format.
type Scene struct {
	Width, Height float64
	Kind          string
	Title         string
	Description   string
	Style         string
	Colors        map[ColorRole]string
	Rects         []Rect
	Ellipses      []Ellipse
	Polygons      []Polygon
	Paths         []Path
	Lines         []Line
	Texts         []Text
	Groups        []Group
	Markers       []Marker
	Nodes         []SceneNode
	Edges         []SceneEdge
	Notes         []string
}

func (s *Scene) addRect(r Rect) { s.Rects = append(s.Rects, r) }
func (s *Scene) addEllipse(e Ellipse) {
	s.Ellipses = append(s.Ellipses, e)
}
func (s *Scene) addPolygon(p Polygon) { s.Polygons = append(s.Polygons, p) }
func (s *Scene) addLine(l Line)       { s.Lines = append(s.Lines, l) }
func (s *Scene) addText(t Text) {
	t.Content = cleanVisibleText(t.Content)
	s.Texts = append(s.Texts, t)
}
func (s *Scene) addPath(p Path)     { s.Paths = append(s.Paths, p) }
func (s *Scene) addGroup(g Group)   { s.Groups = append(s.Groups, g) }
func (s *Scene) addMarker(m Marker) { s.Markers = append(s.Markers, m) }

// fit expands the scene bounds so edge labels and arrowheads are not clipped
// by the SVG viewBox or the PDF drawing area.
func (s *Scene) fit() {
	flat := s.Flatten()
	maxX, maxY := s.Width, s.Height
	for _, r := range flat.Rects {
		maxX = maxFloat(maxX, r.X+r.W)
		maxY = maxFloat(maxY, r.Y+r.H)
	}
	for _, e := range flat.Ellipses {
		maxX = maxFloat(maxX, e.CX+e.RX)
		maxY = maxFloat(maxY, e.CY+e.RY)
	}
	for _, p := range flat.Polygons {
		for _, pt := range p.Points {
			maxX = maxFloat(maxX, pt.X)
			maxY = maxFloat(maxY, pt.Y)
		}
	}
	for _, p := range flat.Paths {
		if minX, minY, maxPX, maxPY, ok := pathBounds(p); ok {
			_ = minX
			_ = minY
			maxX = maxFloat(maxX, maxPX)
			maxY = maxFloat(maxY, maxPY)
		}
	}
	for _, l := range flat.Lines {
		maxX = maxFloat(maxX, maxFloat(l.X1, l.X2))
		maxY = maxFloat(maxY, maxFloat(l.Y1, l.Y2))
	}
	for _, t := range flat.Texts {
		w := textWidth(t.Content, t.Size)
		left := t.X
		switch t.Anchor {
		case AnchorMiddle:
			left -= w / 2
		case AnchorEnd:
			left -= w
		}
		maxX = maxFloat(maxX, left+w)
		maxY = maxFloat(maxY, t.Y+t.Size*0.4)
	}
	s.Width = maxX + 4
	s.Height = maxY + 4
}

// SVG serialises the scene to an inline SVG document. Colours use the site's
// CSS custom properties so diagrams follow the light/dark theme automatically.
func (s *Scene) SVG() string {
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %.2f %.2f" width="%.2f" height="%.2f" role="img">`,
		s.Width, s.Height, s.Width, s.Height)
	if s.Title != "" {
		fmt.Fprintf(&b, "<title>%s</title>", html.EscapeString(s.Title))
	}
	if s.Description != "" {
		fmt.Fprintf(&b, "<desc>%s</desc>", html.EscapeString(s.Description))
	}
	b.WriteString(`<defs>`)
	for _, m := range s.Markers {
		writeMarkerDef(&b, m)
	}
	writeClipDefs(&b, s.Groups, "g")
	b.WriteString(`</defs>`)
	if s.Style != "" {
		fmt.Fprintf(&b, `<style>%s</style>`, s.Style)
	}
	b.WriteString(`<g stroke-linecap="round" stroke-linejoin="round">`)
	writeShapeSet(&b, s.Rects, s.Ellipses, s.Polygons, s.Paths, s.Lines, s.Texts)
	for i, g := range s.Groups {
		writeGroup(&b, g, "g-"+strconv.Itoa(i))
	}
	b.WriteString(`</g></svg>`)
	return b.String()
}

func writeShapeSet(b *strings.Builder, rects []Rect, ellipses []Ellipse, polygons []Polygon,
	paths []Path, lines []Line, texts []Text) {
	for layer := 0; layer <= 1; layer++ {
		for _, r := range rects {
			if r.Layer == layer {
				writeRect(b, r)
			}
		}
		if layer == 0 {
			for _, e := range ellipses {
				writeEllipse(b, e)
			}
			for _, p := range polygons {
				writePolygon(b, p)
			}
		}
		for _, p := range paths {
			if p.Layer == layer {
				writePath(b, p)
			}
		}
		if layer == 0 {
			for _, l := range lines {
				writeLine(b, l)
			}
		}
	}
	for _, t := range texts {
		writeText(b, t)
	}
}

func writeRect(b *strings.Builder, r Rect) {
	fmt.Fprintf(b, `<rect x="%.2f" y="%.2f" width="%.2f" height="%.2f"`, r.X, r.Y, r.W, r.H)
	if r.RX > 0 {
		fmt.Fprintf(b, ` rx="%.2f"`, r.RX)
	}
	fmt.Fprintf(b, ` fill="%s"`, svgPaint(r.Fill, r.FillHex))
	if r.StrokeSize > 0 {
		fmt.Fprintf(b, ` stroke="%s" stroke-width="%.2f"`, svgPaint(r.Stroke, r.StrokeHex), r.StrokeSize)
	}
	b.WriteString(`/>`)
}

func writeEllipse(b *strings.Builder, e Ellipse) {
	fmt.Fprintf(b, `<ellipse cx="%.2f" cy="%.2f" rx="%.2f" ry="%.2f" fill="%s" stroke="%s" stroke-width="%.2f"/>`,
		e.CX, e.CY, e.RX, e.RY, svgPaint(e.Fill, e.FillHex), svgPaint(e.Stroke, e.StrokeHex), e.StrokeSize)
}

func writePolygon(b *strings.Builder, p Polygon) {
	b.WriteString(`<polygon points="`)
	for i, pt := range p.Points {
		if i > 0 {
			b.WriteByte(' ')
		}
		fmt.Fprintf(b, "%.2f,%.2f", pt.X, pt.Y)
	}
	fmt.Fprintf(b, `" fill="%s"`, svgPaint(p.Fill, p.FillHex))
	if p.StrokeSize > 0 {
		fmt.Fprintf(b, ` stroke="%s" stroke-width="%.2f"`, svgPaint(p.Stroke, p.StrokeHex), p.StrokeSize)
	}
	b.WriteString(`/>`)
}

func writePath(b *strings.Builder, p Path) {
	fmt.Fprintf(b, `<path d="%s" fill="%s"`, p.PathD(), svgPaint(p.Fill, p.FillHex))
	if p.StrokeSize > 0 {
		fmt.Fprintf(b, ` stroke="%s" stroke-width="%.2f"`, svgPaint(p.Stroke, p.StrokeHex), p.StrokeSize)
	}
	if len(p.Dash) > 0 {
		b.WriteString(` stroke-dasharray="`)
		for i, d := range p.Dash {
			if i > 0 {
				b.WriteByte(' ')
			}
			b.WriteString(strconv.FormatFloat(d, 'f', -1, 64))
		}
		b.WriteString(`"`)
	}
	b.WriteString(`/>`)
}

func writeLine(b *strings.Builder, l Line) {
	fmt.Fprintf(b, `<line x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" stroke="%s" stroke-width="%.2f"`,
		l.X1, l.Y1, l.X2, l.Y2, svgPaint(l.Stroke, l.StrokeHex), l.Width)
	if len(l.Dash) > 0 {
		b.WriteString(` stroke-dasharray="`)
		for i, d := range l.Dash {
			if i > 0 {
				b.WriteByte(' ')
			}
			b.WriteString(strconv.FormatFloat(d, 'f', -1, 64))
		}
		b.WriteString(`"`)
	}
	if l.MarkerStart != "" {
		fmt.Fprintf(b, ` marker-start="url(#%s)"`, html.EscapeString(l.MarkerStart))
	}
	if l.MarkerEnd != "" {
		fmt.Fprintf(b, ` marker-end="url(#%s)"`, html.EscapeString(l.MarkerEnd))
	}
	b.WriteString(`/>`)
}

func writeText(b *strings.Builder, t Text) {
	if strings.TrimSpace(t.Content) == "" {
		return
	}
	anchor := "start"
	switch t.Anchor {
	case AnchorMiddle:
		anchor = "middle"
	case AnchorEnd:
		anchor = "end"
	}
	weight := ""
	if t.Bold {
		weight = ` font-weight="600"`
	}
	rotate := ""
	if t.Rotate != 0 {
		rotate = fmt.Sprintf(` transform="rotate(%.2f %.2f %.2f)"`, t.Rotate, t.X, t.Y)
	}
	body := fmt.Sprintf(`<text x="%.2f" y="%.2f" font-size="%.2f" text-anchor="%s"%s%s fill="%s">%s</text>`,
		t.X, t.Y, t.Size, anchor, weight, rotate, svgPaint(t.Color, t.ColorHex), html.EscapeString(t.Content))
	if t.Href != "" {
		fmt.Fprintf(b, `<a href="%s">%s</a>`, html.EscapeString(t.Href), body)
	} else {
		b.WriteString(body)
	}
}

func writeMarkerDef(b *strings.Builder, m Marker) {
	width, height := m.Width, m.Height
	if width <= 0 {
		width = 10
	}
	if height <= 0 {
		height = 10
	}
	fmt.Fprintf(b, `<marker id="%s" viewBox="0 0 %.2f %.2f" refX="%.2f" refY="%.2f" markerWidth="%.2f" markerHeight="%.2f" markerUnits="userSpaceOnUse" orient="auto-start-reverse">`,
		html.EscapeString(m.ID), width, height, m.RefX, m.RefY, width, height)
	writePath(b, m.Path)
	b.WriteString(`</marker>`)
}

func writeClipDefs(b *strings.Builder, groups []Group, prefix string) {
	for i, g := range groups {
		id := prefix + "-" + strconv.Itoa(i)
		if g.Clip != nil {
			fmt.Fprintf(b, `<clipPath id="clip-%s">`, id)
			if g.Clip.Path != nil {
				fmt.Fprintf(b, `<path d="%s"/>`, g.Clip.Path.PathD())
			} else {
				fmt.Fprintf(b, `<rect x="%.2f" y="%.2f" width="%.2f" height="%.2f"/>`,
					g.Clip.X, g.Clip.Y, g.Clip.W, g.Clip.H)
			}
			b.WriteString(`</clipPath>`)
		}
		writeClipDefs(b, g.Groups, id)
	}
}

func writeGroup(b *strings.Builder, g Group, prefix string) {
	b.WriteString(`<g`)
	if !g.Transform.isZero() {
		fmt.Fprintf(b, ` transform="matrix(%.6f %.6f %.6f %.6f %.6f %.6f)"`,
			g.Transform.A, g.Transform.B, g.Transform.C, g.Transform.D, g.Transform.E, g.Transform.F)
	}
	if g.Clip != nil {
		fmt.Fprintf(b, ` clip-path="url(#clip-%s)"`, prefix)
	}
	b.WriteString(`>`)
	writeShapeSet(b, g.Rects, g.Ellipses, g.Polygons, g.Paths, g.Lines, g.Texts)
	for i, child := range g.Groups {
		writeGroup(b, child, prefix+"-"+strconv.Itoa(i))
	}
	b.WriteString(`</g>`)
}

func svgPaint(c ColorRole, hex string) string {
	if hex != "" {
		return hex
	}
	return svgColor(c)
}

func svgColor(c ColorRole) string {
	switch c {
	case ColorMuted:
		return "var(--muted)"
	case ColorAccent:
		return "var(--accent)"
	case ColorBorder:
		return "var(--border)"
	case ColorSurface:
		return "var(--code-bg)"
	case ColorSurfaceAlt:
		return "var(--bg)"
	case ColorNone:
		return "none"
	default:
		return "var(--fg)"
	}
}

// textWidth approximates the rendered width of a single line. It is shared by
// every backend so layout geometry is stable even though the PDF font has more
// precise metrics.
func textWidth(s string, size float64) float64 {
	var w float64
	for _, r := range s {
		switch {
		case unicode.Is(unicode.Han, r), unicode.Is(unicode.Hiragana, r),
			unicode.Is(unicode.Katakana, r), unicode.Is(unicode.Hangul, r):
			w += size
		case r == ' ':
			w += size * 0.3
		case r == '\t':
			w += size * 1.2
		case unicode.IsUpper(r) || unicode.IsDigit(r):
			w += size * 0.62
		default:
			w += size * 0.55
		}
	}
	return w
}

func maxFloat(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

func minFloat(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

// labelLines splits Mermaid labels on explicit line breaks.
func labelLines(s string) []string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "<br/>", "\n")
	s = strings.ReplaceAll(s, "<br>", "\n")
	lines := strings.Split(s, "\n")
	for i := range lines {
		lines[i] = strings.TrimSpace(lines[i])
	}
	return lines
}

func cleanVisibleText(s string) string {
	s = html.UnescapeString(s)
	for {
		i := strings.IndexByte(s, '#')
		if i < 0 || i+1 >= len(s) {
			break
		}
		j := i + 1
		for j < len(s) && s[j] != ';' {
			j++
		}
		if j >= len(s) || s[j] != ';' {
			break
		}
		ent := s[i+1 : j]
		repl := ""
		switch ent {
		case "quot":
			repl = "\""
		case "amp":
			repl = "&"
		case "lt":
			repl = "<"
		case "gt":
			repl = ">"
		case "nbsp":
			repl = " "
		default:
			if n, err := strconv.Atoi(ent); err == nil {
				repl = string(rune(n))
			} else if decoded := html.UnescapeString("&" + ent + ";"); decoded != "&"+ent+";" {
				repl = decoded
			}
		}
		if repl == "" {
			break
		}
		s = s[:i] + repl + s[j+1:]
	}
	s = strings.ReplaceAll(s, "**", "")
	s = strings.ReplaceAll(s, "$$", "")
	s = stripEmphasis(s, '*')
	s = stripEmphasis(s, '_')
	s = strings.ReplaceAll(s, "`", "")
	for _, br := range []string{"<br/>", "<br />", "<br>"} {
		s = strings.ReplaceAll(s, br, " ")
	}
	return strings.TrimSpace(s)
}

func stripEmphasis(s string, marker byte) string {
	for {
		i := strings.IndexByte(s, marker)
		if i < 0 || (i > 0 && isWordByte(s[i-1])) {
			break
		}
		j := strings.IndexByte(s[i+1:], marker)
		if j < 0 {
			break
		}
		j += i + 1
		if j+1 < len(s) && isWordByte(s[j+1]) {
			// Skip markers that are part of an identifier such as foo_bar_baz.
			next := strings.IndexByte(s[j+1:], marker)
			if next < 0 {
				break
			}
			// retry from the next candidate opening
			s = s[:i] + s[i:] // no-op; move search by replacing last examined segment
			rest := s[i+1:]
			if k := strings.IndexByte(rest, marker); k >= 0 {
				_ = k
			}
			break
		}
		s = s[:i] + s[i+1:j] + s[j+1:]
	}
	return s
}

func isWordByte(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}

func unquote(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 {
		if (s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'') {
			return s[1 : len(s)-1]
		}
	}
	return s
}

// rectEdgePoint returns the intersection of a ray from the rectangle centre
// towards target with the rectangle boundary.
func rectEdgePoint(cx, cy, w, h float64, target Point) Point {
	dx := target.X - cx
	dy := target.Y - cy
	if math.Abs(dx) < 0.001 && math.Abs(dy) < 0.001 {
		return Point{X: cx, Y: cy}
	}
	hw, hh := w/2, h/2
	sx := math.Inf(1)
	sy := math.Inf(1)
	if math.Abs(dx) > 0.001 {
		sx = hw / math.Abs(dx)
	}
	if math.Abs(dy) > 0.001 {
		sy = hh / math.Abs(dy)
	}
	scale := math.Min(sx, sy)
	return Point{X: cx + dx*scale, Y: cy + dy*scale}
}

// arrowPolygon builds a filled triangular arrowhead at tip pointing away from
// from.
func arrowPolygon(tip, from Point, size float64) Polygon {
	dx := tip.X - from.X
	dy := tip.Y - from.Y
	length := math.Hypot(dx, dy)
	if length < 0.001 {
		return Polygon{}
	}
	ux, uy := dx/length, dy/length
	// Perpendicular vector.
	px, py := -uy, ux
	baseX := tip.X - ux*size
	baseY := tip.Y - uy*size
	half := size * 0.45
	return Polygon{
		Points: []Point{
			{X: tip.X, Y: tip.Y},
			{X: baseX + px*half, Y: baseY + py*half},
			{X: baseX - px*half, Y: baseY - py*half},
		},
		Fill: ColorMuted,
	}
}

// lineLabel draws a small surface-backed label centred at x, y.
func (s *Scene) lineLabel(text string, x, y, size float64) {
	if strings.TrimSpace(text) == "" {
		return
	}
	text = strings.NewReplacer("<br/>", "\n", "<br />", "\n", "<br>", "\n").Replace(text)
	lines := strings.Split(text, "\n")
	w := 0.0
	for _, line := range lines {
		w = maxFloat(w, textWidth(line, size))
	}
	w += 8
	h := float64(len(lines))*size*1.2 + 4
	s.addRect(Rect{X: x - w/2, Y: y - h/2, W: w, H: h, RX: 3, Fill: ColorSurfaceAlt, Layer: 1})
	for i, line := range lines {
		s.addText(Text{X: x, Y: y - h/2 + size*0.9 + float64(i)*size*1.2, Content: line, Size: size, Anchor: AnchorMiddle, Color: ColorMuted})
	}
}

// Translate shifts all scene geometry by dx/dy.
func (s *Scene) Translate(dx, dy float64) {
	for i := range s.Rects {
		s.Rects[i].X += dx
		s.Rects[i].Y += dy
	}
	for i := range s.Ellipses {
		s.Ellipses[i].CX += dx
		s.Ellipses[i].CY += dy
	}
	for i := range s.Polygons {
		for j := range s.Polygons[i].Points {
			s.Polygons[i].Points[j].X += dx
			s.Polygons[i].Points[j].Y += dy
		}
	}
	for i := range s.Paths {
		for j := range s.Paths[i].Segments {
			s.Paths[i].Segments[j].P1.X += dx
			s.Paths[i].Segments[j].P1.Y += dy
			s.Paths[i].Segments[j].P2.X += dx
			s.Paths[i].Segments[j].P2.Y += dy
			s.Paths[i].Segments[j].P3.X += dx
			s.Paths[i].Segments[j].P3.Y += dy
		}
	}
	for i := range s.Lines {
		s.Lines[i].X1 += dx
		s.Lines[i].Y1 += dy
		s.Lines[i].X2 += dx
		s.Lines[i].Y2 += dy
	}
	for i := range s.Texts {
		s.Texts[i].X += dx
		s.Texts[i].Y += dy
	}
	for i := range s.Nodes {
		s.Nodes[i].X += dx
		s.Nodes[i].Y += dy
	}
	for i := range s.Edges {
		for j := range s.Edges[i].Points {
			s.Edges[i].Points[j].X += dx
			s.Edges[i].Points[j].Y += dy
		}
	}
	for i := range s.Groups {
		translateGroup(&s.Groups[i], dx, dy)
	}
}

func translateGroup(g *Group, dx, dy float64) {
	for i := range g.Rects {
		g.Rects[i].X += dx
		g.Rects[i].Y += dy
	}
	for i := range g.Ellipses {
		g.Ellipses[i].CX += dx
		g.Ellipses[i].CY += dy
	}
	for i := range g.Polygons {
		for j := range g.Polygons[i].Points {
			g.Polygons[i].Points[j].X += dx
			g.Polygons[i].Points[j].Y += dy
		}
	}
	for i := range g.Lines {
		g.Lines[i].X1 += dx
		g.Lines[i].Y1 += dy
		g.Lines[i].X2 += dx
		g.Lines[i].Y2 += dy
	}
	for i := range g.Texts {
		g.Texts[i].X += dx
		g.Texts[i].Y += dy
	}
	for i := range g.Groups {
		translateGroup(&g.Groups[i], dx, dy)
	}
}
