package pdf

import (
	"fmt"
	"log"
	"math"
	"strconv"
	"strings"

	"mdssg/internal/markdown"
	"mdssg/internal/mermaid"
)

func (l *layout) codeBlockNode(n *markdown.Node, x, width float64) {
	lang := ""
	if fields := strings.Fields(n.Info); len(fields) > 0 {
		lang = fields[0]
	}
	if l.opts.Mermaid {
		if strings.EqualFold(lang, "mermaid") {
			if scene, err := mermaid.Render(n.Literal); err == nil {
				l.diagram(scene, x, width)
				return
			} else {
				log.Printf("warning: mermaid PDF render: %v", err)
			}
		}
	}
	l.codeBlock(n.Literal, lang, x, width)
}

func (l *layout) diagram(scene *mermaid.Scene, x, width float64) {
	if scene.Width <= 0 || scene.Height <= 0 {
		return
	}
	maxHeight := pageHeight - marginTop - marginBot - 16
	scale := math.Min(width/scene.Width, maxHeight/scene.Height)
	if scale > 1.25 {
		scale = 1.25
	}
	h := scene.Height * scale
	w := scene.Width * scale
	l.ensure(h + 14)
	top := l.top
	left := x + (width-w)/2
	l.drawScene(scene, left, top, scale)
	l.top = top - h - 14
}

func (l *layout) drawScene(scene *mermaid.Scene, ox, top, scale float64) {
	scene = scene.Flatten()
	tx := func(x, y float64) (float64, float64) {
		return ox + x*scale, top - y*scale
	}
	ops := l.ops()
	pal := buildScenePalette(scene)

	for _, r := range scene.Rects {
		if r.Layer == 0 {
			drawSceneRect(ops, r, tx, scale, pal)
		}
	}
	for _, e := range scene.Ellipses {
		drawSceneEllipse(ops, e, tx, scale, pal)
	}
	for _, p := range scene.Polygons {
		drawScenePolygon(ops, p, tx, scale, pal)
	}
	for _, p := range scene.Paths {
		if p.Layer == 0 {
			drawSceneMermaidPath(ops, p, tx, scale, pal)
		}
	}
	for _, ln := range scene.Lines {
		drawSceneLine(ops, ln, tx, scale, pal)
	}
	for _, ln := range scene.Lines {
		drawSceneMarkers(ops, scene, ln, tx, scale, pal)
	}
	for _, r := range scene.Rects {
		if r.Layer != 0 {
			drawSceneRect(ops, r, tx, scale, pal)
		}
	}
	for _, p := range scene.Paths {
		if p.Layer != 0 {
			drawSceneMermaidPath(ops, p, tx, scale, pal)
		}
	}
	for _, t := range scene.Texts {
		size := t.Size * scale
		if size < 4 {
			size = 4
		}
		x, y := tx(t.X, t.Y)
		switch t.Anchor {
		case mermaid.AnchorMiddle:
			x -= l.width(t.Content, size) / 2
		case mermaid.AnchorEnd:
			x -= l.width(t.Content, size)
		}
		if t.Rotate != 0 {
			l.emitTextRotated(ops, x, y, t.Content, size, t.Bold, scenePaint(t.Color, t.ColorHex, pal), t.Rotate)
		} else {
			l.emitText(ops, x, y, t.Content, size, t.Bold, scenePaint(t.Color, t.ColorHex, pal))
		}
	}
}

func drawSceneEllipse(ops *strings.Builder, e mermaid.Ellipse, tx func(float64, float64) (float64, float64), scale float64, pal palette) {
	cx, cy := tx(e.CX, e.CY)
	rx, ry := e.RX*scale, e.RY*scale
	k := 0.5522847498
	fmt.Fprintf(ops, "q ")
	if e.Fill != mermaid.ColorNone {
		fmt.Fprintf(ops, "%s rg ", pdfColor(scenePaint(e.Fill, e.FillHex, pal)))
	}
	if e.StrokeSize <= 0 && e.Fill == mermaid.ColorNone {
		return
	}
	if e.StrokeSize > 0 {
		fmt.Fprintf(ops, "%s RG %.2f w ", pdfColor(scenePaint(e.Stroke, e.StrokeHex, pal)), e.StrokeSize*scale)
	}
	fmt.Fprintf(ops, "%.2f %.2f m ", cx+rx, cy)
	fmt.Fprintf(ops, "%.2f %.2f %.2f %.2f %.2f %.2f c ", cx+rx, cy+ry*k, cx+rx*k, cy+ry, cx, cy+ry)
	fmt.Fprintf(ops, "%.2f %.2f %.2f %.2f %.2f %.2f c ", cx-rx*k, cy+ry, cx-rx, cy+ry*k, cx-rx, cy)
	fmt.Fprintf(ops, "%.2f %.2f %.2f %.2f %.2f %.2f c ", cx-rx, cy-ry*k, cx-rx*k, cy-ry, cx, cy-ry)
	fmt.Fprintf(ops, "%.2f %.2f %.2f %.2f %.2f %.2f c h ", cx+rx*k, cy-ry, cx+rx, cy-ry*k, cx+rx, cy)
	switch {
	case e.Fill != mermaid.ColorNone && e.StrokeSize > 0:
		ops.WriteString("B Q\n")
	case e.Fill != mermaid.ColorNone:
		ops.WriteString("f Q\n")
	default:
		ops.WriteString("S Q\n")
	}
}

func drawScenePolygon(ops *strings.Builder, p mermaid.Polygon, tx func(float64, float64) (float64, float64), scale float64, pal palette) {
	if len(p.Points) == 0 || (p.Fill == mermaid.ColorNone && p.StrokeSize <= 0) {
		return
	}
	fmt.Fprintf(ops, "q ")
	if p.Fill != mermaid.ColorNone {
		fmt.Fprintf(ops, "%s rg ", pdfColor(scenePaint(p.Fill, p.FillHex, pal)))
	}
	if p.StrokeSize > 0 {
		fmt.Fprintf(ops, "%s RG %.2f w ", pdfColor(scenePaint(p.Stroke, p.StrokeHex, pal)), p.StrokeSize*scale)
	}
	writeScenePath(ops, p.Points, tx)
	switch {
	case p.Fill != mermaid.ColorNone && p.StrokeSize > 0:
		ops.WriteString(" h B Q\n")
	case p.Fill != mermaid.ColorNone:
		ops.WriteString(" h f Q\n")
	default:
		ops.WriteString(" h S Q\n")
	}
}

func drawSceneLine(ops *strings.Builder, ln mermaid.Line, tx func(float64, float64) (float64, float64), scale float64, pal palette) {
	x1, y1 := tx(ln.X1, ln.Y1)
	x2, y2 := tx(ln.X2, ln.Y2)
	fmt.Fprintf(ops, "q %s RG %.2f w ", pdfColor(scenePaint(ln.Stroke, ln.StrokeHex, pal)), ln.Width*scale)
	if len(ln.Dash) > 0 {
		ops.WriteString("[")
		for i, d := range ln.Dash {
			if i > 0 {
				ops.WriteByte(' ')
			}
			fmt.Fprintf(ops, "%.2f", d*scale)
		}
		ops.WriteString("] 0 d ")
	}
	fmt.Fprintf(ops, "%.2f %.2f m %.2f %.2f l S Q\n", x1, y1, x2, y2)
}

func drawSceneMarkers(ops *strings.Builder, scene *mermaid.Scene, ln mermaid.Line, tx func(float64, float64) (float64, float64), scale float64, pal palette) {
	if ln.MarkerStart == "" && ln.MarkerEnd == "" {
		return
	}
	byID := make(map[string]mermaid.Marker, len(scene.Markers))
	for _, m := range scene.Markers {
		byID[m.ID] = m
	}
	angle := math.Atan2(ln.Y2-ln.Y1, ln.X2-ln.X1) * 180 / math.Pi
	if m, ok := byID[ln.MarkerStart]; ok {
		drawMarkerAt(ops, m, mermaid.Point{X: ln.X1, Y: ln.Y1}, angle+180, tx, scale, pal)
	}
	if m, ok := byID[ln.MarkerEnd]; ok {
		drawMarkerAt(ops, m, mermaid.Point{X: ln.X2, Y: ln.Y2}, angle, tx, scale, pal)
	}
}

func drawMarkerAt(ops *strings.Builder, m mermaid.Marker, tip mermaid.Point, angle float64, tx func(float64, float64) (float64, float64), scale float64, pal palette) {
	mat := mermaid.Translate(tip.X, tip.Y).Mul(mermaid.Rotate(angle)).Mul(mermaid.Translate(-m.RefX, -m.RefY))
	p := m.Path
	for i := range p.Segments {
		p.Segments[i].P1 = mat.Apply(p.Segments[i].P1)
		p.Segments[i].P2 = mat.Apply(p.Segments[i].P2)
		p.Segments[i].P3 = mat.Apply(p.Segments[i].P3)
	}
	drawSceneMermaidPath(ops, p, tx, scale, pal)
}

func drawSceneMermaidPath(ops *strings.Builder, p mermaid.Path, tx func(float64, float64) (float64, float64), scale float64, pal palette) {
	if len(p.Segments) == 0 || (p.Fill == mermaid.ColorNone && p.StrokeSize <= 0) {
		return
	}
	fmt.Fprintf(ops, "q ")
	if p.Fill != mermaid.ColorNone {
		fmt.Fprintf(ops, "%s rg ", pdfColor(scenePaint(p.Fill, p.FillHex, pal)))
	}
	if p.StrokeSize > 0 {
		fmt.Fprintf(ops, "%s RG %.2f w ", pdfColor(scenePaint(p.Stroke, p.StrokeHex, pal)), p.StrokeSize*scale)
	}
	if len(p.Dash) > 0 {
		ops.WriteString("[")
		for i, d := range p.Dash {
			if i > 0 {
				ops.WriteByte(' ')
			}
			fmt.Fprintf(ops, "%.2f", d*scale)
		}
		ops.WriteString("] 0 d ")
	}
	var cur, start mermaid.Point
	haveCur := false
	for _, seg := range p.Segments {
		switch seg.Op {
		case mermaid.PathMove:
			x, y := tx(seg.P1.X, seg.P1.Y)
			fmt.Fprintf(ops, "%.2f %.2f m ", x, y)
			cur, start, haveCur = seg.P1, seg.P1, true
		case mermaid.PathLine:
			x, y := tx(seg.P1.X, seg.P1.Y)
			fmt.Fprintf(ops, "%.2f %.2f l ", x, y)
			cur = seg.P1
		case mermaid.PathQuad:
			c1 := mermaid.Point{X: cur.X + 2*(seg.P1.X-cur.X)/3, Y: cur.Y + 2*(seg.P1.Y-cur.Y)/3}
			c2 := mermaid.Point{X: seg.P2.X + 2*(seg.P1.X-seg.P2.X)/3, Y: seg.P2.Y + 2*(seg.P1.Y-seg.P2.Y)/3}
			x1, y1 := tx(c1.X, c1.Y)
			x2, y2 := tx(c2.X, c2.Y)
			x3, y3 := tx(seg.P2.X, seg.P2.Y)
			fmt.Fprintf(ops, "%.2f %.2f %.2f %.2f %.2f %.2f c ", x1, y1, x2, y2, x3, y3)
			cur = seg.P2
		case mermaid.PathCubic:
			x1, y1 := tx(seg.P1.X, seg.P1.Y)
			x2, y2 := tx(seg.P2.X, seg.P2.Y)
			x3, y3 := tx(seg.P3.X, seg.P3.Y)
			fmt.Fprintf(ops, "%.2f %.2f %.2f %.2f %.2f %.2f c ", x1, y1, x2, y2, x3, y3)
			cur = seg.P3
		case mermaid.PathClose:
			ops.WriteString("h ")
			cur = start
		}
	}
	_ = haveCur
	switch {
	case p.Fill != mermaid.ColorNone && p.StrokeSize > 0:
		ops.WriteString("B Q\n")
	case p.Fill != mermaid.ColorNone:
		ops.WriteString("f Q\n")
	default:
		ops.WriteString("S Q\n")
	}
}

func drawSceneRect(ops *strings.Builder, r mermaid.Rect, tx func(float64, float64) (float64, float64), scale float64, pal palette) {
	x, yTop := tx(r.X, r.Y)
	_, yBottom := tx(r.X, r.Y+r.H)
	height := yTop - yBottom
	width := r.W * scale
	if r.Fill == mermaid.ColorNone && r.StrokeSize <= 0 {
		return
	}
	fmt.Fprintf(ops, "q ")
	if r.Fill != mermaid.ColorNone {
		fmt.Fprintf(ops, "%s rg ", pdfColor(scenePaint(r.Fill, r.FillHex, pal)))
	}
	if r.StrokeSize > 0 {
		fmt.Fprintf(ops, "%s RG %.2f w ", pdfColor(scenePaint(r.Stroke, r.StrokeHex, pal)), r.StrokeSize*scale)
	}
	fmt.Fprintf(ops, "%.2f %.2f %.2f %.2f re ", x, yBottom, width, height)
	switch {
	case r.Fill != mermaid.ColorNone && r.StrokeSize > 0:
		ops.WriteString("B Q\n")
	case r.Fill != mermaid.ColorNone:
		ops.WriteString("f Q\n")
	default:
		ops.WriteString("S Q\n")
	}
}

func writeScenePath(ops *strings.Builder, points []mermaid.Point, tx func(float64, float64) (float64, float64)) {
	for i, p := range points {
		x, y := tx(p.X, p.Y)
		if i == 0 {
			fmt.Fprintf(ops, "%.2f %.2f m ", x, y)
		} else {
			fmt.Fprintf(ops, "%.2f %.2f l ", x, y)
		}
	}
}

func pdfColor(c [3]float64) string {
	return fmt.Sprintf("%.3f %.3f %.3f", c[0], c[1], c[2])
}

var colorAccent = [3]float64{0.043, 0.42, 0.796}
var colorSurfaceAlt = [3]float64{1, 1, 1}

type palette map[mermaid.ColorRole][3]float64

func buildScenePalette(scene *mermaid.Scene) palette {
	pal := palette{}
	for role, value := range scene.Colors {
		if rgb, ok := parseHexColor(value); ok {
			pal[role] = rgb
		}
	}
	return pal
}

func parseHexColor(s string) ([3]float64, bool) {
	var out [3]float64
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, "#") {
		return out, false
	}
	s = s[1:]
	switch len(s) {
	case 3:
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	case 6:
	default:
		return out, false
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return out, false
	}
	out[0] = float64((v>>16)&0xff) / 255
	out[1] = float64((v>>8)&0xff) / 255
	out[2] = float64(v&0xff) / 255
	return out, true
}

func scenePaint(role mermaid.ColorRole, hex string, pal palette) [3]float64 {
	if rgb, ok := parseHexColor(hex); ok {
		return rgb
	}
	return sceneColor(role, pal)
}

func sceneColor(role mermaid.ColorRole, pal palette) [3]float64 {
	if c, ok := pal[role]; ok {
		return c
	}
	switch role {
	case mermaid.ColorMuted:
		return colorMuted
	case mermaid.ColorAccent:
		return colorAccent
	case mermaid.ColorBorder:
		return colorRule
	case mermaid.ColorSurface:
		return colorCodeBg
	case mermaid.ColorSurfaceAlt:
		return colorSurfaceAlt
	case mermaid.ColorNone:
		return colorSurfaceAlt
	default:
		return colorText
	}
}
