package mermaid

import (
	"fmt"
	"math"
	"strings"
)

// Matrix is a 2D affine transform:
//
//	| A C E |
//	| B D F |
//	| 0 0 1 |
//
// The zero value is treated as the identity matrix.
type Matrix struct {
	A, B, C, D, E, F float64
}

func (m Matrix) isZero() bool { return m == Matrix{} }

// Mul returns the transform that applies n first, then m.
func (m Matrix) Mul(n Matrix) Matrix {
	if m.isZero() {
		return n
	}
	if n.isZero() {
		return m
	}
	return Matrix{
		A: m.A*n.A + m.C*n.B,
		B: m.B*n.A + m.D*n.B,
		C: m.A*n.C + m.C*n.D,
		D: m.B*n.C + m.D*n.D,
		E: m.A*n.E + m.C*n.F + m.E,
		F: m.B*n.E + m.D*n.F + m.F,
	}
}

// Apply transforms a point.
func (m Matrix) Apply(p Point) Point {
	if m.isZero() {
		return p
	}
	return Point{X: m.A*p.X + m.C*p.Y + m.E, Y: m.B*p.X + m.D*p.Y + m.F}
}

// ApplyVector transforms a direction vector (no translation).
func (m Matrix) ApplyVector(p Point) Point {
	if m.isZero() {
		return p
	}
	return Point{X: m.A*p.X + m.C*p.Y, Y: m.B*p.X + m.D*p.Y}
}

// ScaleFactor returns the uniform scale represented by the matrix.
func (m Matrix) ScaleFactor() float64 {
	if m.isZero() {
		return 1
	}
	return math.Sqrt(math.Abs(m.A*m.D - m.B*m.C))
}

// Rotation returns the rotation angle in degrees.
func (m Matrix) Rotation() float64 {
	if m.isZero() {
		return 0
	}
	return math.Atan2(m.B, m.A) * 180 / math.Pi
}

// Translate returns a translation matrix.
func Translate(x, y float64) Matrix { return Matrix{A: 1, D: 1, E: x, F: y} }

// Scale returns a scaling matrix.
func Scale(x, y float64) Matrix { return Matrix{A: x, D: y} }

// Rotate returns a rotation matrix in degrees.
func Rotate(deg float64) Matrix {
	r := deg * math.Pi / 180
	return Matrix{A: math.Cos(r), B: math.Sin(r), C: -math.Sin(r), D: math.Cos(r)}
}

// PathOp is a path segment operation.
type PathOp uint8

const (
	PathMove PathOp = iota
	PathLine
	PathQuad
	PathCubic
	PathClose
)

// PathSeg is one path command. P1 is the end point for Move/Line, the control
// point for Quad, and the first control point for Cubic.
type PathSeg struct {
	Op         PathOp
	P1, P2, P3 Point
}

// Path is an arbitrary filled/stroked path.
type Path struct {
	Segments   []PathSeg
	Fill       ColorRole
	Stroke     ColorRole
	FillHex    string
	StrokeHex  string
	StrokeSize float64
	Dash       []float64
	Layer      int
}

// NewPath builds a path from points.
func NewPath(points []Point, close bool) Path {
	var p Path
	for i, pt := range points {
		op := PathLine
		if i == 0 {
			op = PathMove
		}
		p.Segments = append(p.Segments, PathSeg{Op: op, P1: pt})
	}
	if close {
		p.Segments = append(p.Segments, PathSeg{Op: PathClose})
	}
	return p
}

// Clip is a rectangular or path clipping region.
type Clip struct {
	X, Y, W, H float64
	Path       *Path
}

// Group is a transformed, optionally clipped collection of primitives.
type Group struct {
	Transform Matrix
	Clip      *Clip
	Rects     []Rect
	Ellipses  []Ellipse
	Polygons  []Polygon
	Paths     []Path
	Lines     []Line
	Texts     []Text
	Groups    []Group
}

// Marker is a reusable line endpoint shape. Path coordinates are in marker
// local space; RefX/RefY is the anchor that meets the line.
type Marker struct {
	ID     string
	Path   Path
	RefX   float64
	RefY   float64
	Width  float64
	Height float64
}

// Flatten returns a copy with all group transforms applied. Clipping is not
// applied; PDF and fit use this approximation.
func (s *Scene) Flatten() *Scene {
	out := &Scene{
		Width:       s.Width,
		Height:      s.Height,
		Title:       s.Title,
		Description: s.Description,
		Markers:     append([]Marker(nil), s.Markers...),
	}
	out.Rects = append(out.Rects, s.Rects...)
	out.Ellipses = append(out.Ellipses, s.Ellipses...)
	out.Polygons = append(out.Polygons, s.Polygons...)
	out.Paths = append(out.Paths, s.Paths...)
	out.Lines = append(out.Lines, s.Lines...)
	out.Texts = append(out.Texts, s.Texts...)
	for _, g := range s.Groups {
		flattenGroup(out, g, Matrix{})
	}
	return out
}

func flattenGroup(out *Scene, g Group, parent Matrix) {
	m := parent.Mul(g.Transform)
	for _, r := range g.Rects {
		appendTransformedRect(out, r, m)
	}
	for _, e := range g.Ellipses {
		appendTransformedEllipse(out, e, m)
	}
	for _, p := range g.Polygons {
		pts := append([]Point(nil), p.Points...)
		for i := range pts {
			pts[i] = m.Apply(pts[i])
		}
		p.Points = pts
		out.Polygons = append(out.Polygons, p)
	}
	for _, p := range g.Paths {
		out.Paths = append(out.Paths, transformPath(p, m))
	}
	for _, l := range g.Lines {
		p1 := m.Apply(Point{X: l.X1, Y: l.Y1})
		p2 := m.Apply(Point{X: l.X2, Y: l.Y2})
		l.X1, l.Y1 = p1.X, p1.Y
		l.X2, l.Y2 = p2.X, p2.Y
		out.Lines = append(out.Lines, l)
	}
	for _, t := range g.Texts {
		p := m.Apply(Point{X: t.X, Y: t.Y})
		t.X, t.Y = p.X, p.Y
		t.Size *= m.ScaleFactor()
		t.Rotate += m.Rotation()
		out.Texts = append(out.Texts, t)
	}
	for _, child := range g.Groups {
		flattenGroup(out, child, m)
	}
}

func appendTransformedRect(out *Scene, r Rect, m Matrix) {
	if m.isZero() || (m.B == 0 && m.C == 0) {
		if m.isZero() {
			out.Rects = append(out.Rects, r)
			return
		}
		p1 := m.Apply(Point{X: r.X, Y: r.Y})
		p2 := m.Apply(Point{X: r.X + r.W, Y: r.Y + r.H})
		out.Rects = append(out.Rects, Rect{
			X: math.Min(p1.X, p2.X), Y: math.Min(p1.Y, p2.Y),
			W: math.Abs(p2.X - p1.X), H: math.Abs(p2.Y - p1.Y),
			RX: r.RX * m.ScaleFactor(), Fill: r.Fill, Stroke: r.Stroke,
			StrokeSize: r.StrokeSize * m.ScaleFactor(), Layer: r.Layer,
		})
		return
	}
	pts := []Point{
		{X: r.X, Y: r.Y}, {X: r.X + r.W, Y: r.Y},
		{X: r.X + r.W, Y: r.Y + r.H}, {X: r.X, Y: r.Y + r.H},
	}
	for i := range pts {
		pts[i] = m.Apply(pts[i])
	}
	out.Polygons = append(out.Polygons, Polygon{
		Points: pts, Fill: r.Fill, Stroke: r.Stroke,
		StrokeSize: r.StrokeSize * m.ScaleFactor(),
	})
}

func appendTransformedEllipse(out *Scene, e Ellipse, m Matrix) {
	if m.isZero() {
		out.Ellipses = append(out.Ellipses, e)
		return
	}
	if m.B == 0 && m.C == 0 {
		p := m.Apply(Point{X: e.CX, Y: e.CY})
		out.Ellipses = append(out.Ellipses, Ellipse{
			CX: p.X, CY: p.Y,
			RX: e.RX * m.ScaleFactor(), RY: e.RY * m.ScaleFactor(),
			Fill: e.Fill, Stroke: e.Stroke, StrokeSize: e.StrokeSize * m.ScaleFactor(),
		})
		return
	}
	const steps = 48
	var pts []Point
	for i := 0; i < steps; i++ {
		a := 2 * math.Pi * float64(i) / steps
		pts = append(pts, m.Apply(Point{X: e.CX + e.RX*math.Cos(a), Y: e.CY + e.RY*math.Sin(a)}))
	}
	out.Polygons = append(out.Polygons, Polygon{
		Points: pts, Fill: e.Fill, Stroke: e.Stroke,
		StrokeSize: e.StrokeSize * m.ScaleFactor(),
	})
}

func transformPath(p Path, m Matrix) Path {
	segs := append([]PathSeg(nil), p.Segments...)
	p.Segments = segs
	for i := range p.Segments {
		seg := &p.Segments[i]
		seg.P1 = m.Apply(seg.P1)
		seg.P2 = m.Apply(seg.P2)
		seg.P3 = m.Apply(seg.P3)
	}
	if p.StrokeSize > 0 {
		p.StrokeSize *= m.ScaleFactor()
	}
	return p
}

// PathD serialises the path segments to an SVG path data string.
func (p Path) PathD() string {
	var b strings.Builder
	for _, seg := range p.Segments {
		switch seg.Op {
		case PathMove:
			fmt.Fprintf(&b, "M%.2f %.2f ", seg.P1.X, seg.P1.Y)
		case PathLine:
			fmt.Fprintf(&b, "L%.2f %.2f ", seg.P1.X, seg.P1.Y)
		case PathQuad:
			fmt.Fprintf(&b, "Q%.2f %.2f %.2f %.2f ", seg.P1.X, seg.P1.Y, seg.P2.X, seg.P2.Y)
		case PathCubic:
			fmt.Fprintf(&b, "C%.2f %.2f %.2f %.2f %.2f %.2f ", seg.P1.X, seg.P1.Y, seg.P2.X, seg.P2.Y, seg.P3.X, seg.P3.Y)
		case PathClose:
			b.WriteString("Z ")
		}
	}
	return strings.TrimSpace(b.String())
}

func pathBounds(p Path) (minX, minY, maxX, maxY float64, ok bool) {
	for _, seg := range p.Segments {
		pts := []Point{seg.P1, seg.P2, seg.P3}
		for _, pt := range pts {
			if !ok {
				minX, minY, maxX, maxY = pt.X, pt.Y, pt.X, pt.Y
				ok = true
				continue
			}
			minX = math.Min(minX, pt.X)
			minY = math.Min(minY, pt.Y)
			maxX = math.Max(maxX, pt.X)
			maxY = math.Max(maxY, pt.Y)
		}
	}
	return
}
