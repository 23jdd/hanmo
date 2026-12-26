package paint

type Point struct{ X, Y float64 }
type Rect struct{ X, Y, W, H float64 }
type Op uint8

const (
	MoveTo Op = iota
	LineTo
	QuadTo
	CubicTo
	Close
)

type Segment struct {
	Op     Op
	Points [3]Point
}
type Path struct{ Segments []Segment }

func (p *Path) Move(x, y float64) {
	p.Segments = append(p.Segments, Segment{Op: MoveTo, Points: [3]Point{{x, y}}})
}
func (p *Path) Line(x, y float64) {
	p.Segments = append(p.Segments, Segment{Op: LineTo, Points: [3]Point{{x, y}}})
}
func (p *Path) Quad(cx, cy, x, y float64) {
	p.Segments = append(p.Segments, Segment{Op: QuadTo, Points: [3]Point{{cx, cy}, {x, y}}})
}
func (p *Path) Cubic(ax, ay, bx, by, x, y float64) {
	p.Segments = append(p.Segments, Segment{Op: CubicTo, Points: [3]Point{{ax, ay}, {bx, by}, {x, y}}})
}
func (p *Path) Close() { p.Segments = append(p.Segments, Segment{Op: Close}) }
func Rectangle(r Rect) Path {
	var p Path
	p.Move(r.X, r.Y)
	p.Line(r.X+r.W, r.Y)
	p.Line(r.X+r.W, r.Y+r.H)
	p.Line(r.X, r.Y+r.H)
	p.Close()
	return p
}
func Ellipse(r Rect) Path {
	const k = .5522847498307936
	x, y, rx, ry := r.X+r.W/2, r.Y+r.H/2, r.W/2, r.H/2
	var p Path
	p.Move(x+rx, y)
	p.Cubic(x+rx, y+k*ry, x+k*rx, y+ry, x, y+ry)
	p.Cubic(x-k*rx, y+ry, x-rx, y+k*ry, x-rx, y)
	p.Cubic(x-rx, y-k*ry, x-k*rx, y-ry, x, y-ry)
	p.Cubic(x+k*rx, y-ry, x+rx, y-k*ry, x+rx, y)
	p.Close()
	return p
}
func (p Path) Transform(sx, sy, tx, ty float64) Path {
	s := make([]Segment, len(p.Segments))
	copy(s, p.Segments)
	for i := range s {
		for j := range s[i].Points {
			v := &s[i].Points[j]
			v.X = v.X*sx + tx
			v.Y = v.Y*sy + ty
		}
	}
	return Path{Segments: s}
}

// Affine applies a general two-dimensional affine transform.
func (p Path) Affine(a, b, c, d, tx, ty float64) Path {
	s := append([]Segment(nil), p.Segments...)
	for i := range s {
		for j := range s[i].Points {
			v := &s[i].Points[j]
			x, y := v.X, v.Y
			v.X = a*x + c*y + tx
			v.Y = b*x + d*y + ty
		}
	}
	return Path{Segments: s}
}
