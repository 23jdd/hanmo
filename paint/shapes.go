package paint

import (
	"fmt"
	"image/color"
	"math"

	"github.com/23jdd/Hanmo/document"
	"github.com/23jdd/Hanmo/layout"
	"github.com/23jdd/Hanmo/style"
)

var parsePaintColor = style.ParseColor

// Arc appends cubic approximations of an elliptical arc, splitting at 90°
// intervals. Angle zero points right and positive angles travel clockwise.
func Arc(p *Path, r Rect, start, sweep float64, move bool) {
	cx, cy, rx, ry := r.X+r.W/2, r.Y+r.H/2, r.W/2, r.H/2
	a := start * math.Pi / 180
	at := func(t float64) Point { return Point{cx + rx*math.Cos(t), cy + ry*math.Sin(t)} }
	pt := at(a)
	if move {
		p.Move(pt.X, pt.Y)
	} else {
		p.Line(pt.X, pt.Y)
	}
	n := int(math.Ceil(math.Abs(sweep) / 90))
	if n == 0 {
		return
	}
	delta := sweep * math.Pi / 180 / float64(n)
	for i := 0; i < n; i++ {
		b := a + delta
		k := 4.0 / 3 * math.Tan(delta/4)
		u, v := at(a), at(b)
		p.Cubic(u.X-k*rx*math.Sin(a), u.Y+k*ry*math.Cos(a), v.X+k*rx*math.Sin(b), v.Y-k*ry*math.Cos(b), v.X, v.Y)
		a = b
	}
}

func RoundedRectangle(r Rect, radius float64) Path {
	radius = math.Max(0, math.Min(radius, math.Min(r.W, r.H)/2))
	if radius == 0 {
		return Rectangle(r)
	}
	x, y, w, h := r.X, r.Y, r.W, r.H
	var p Path
	p.Move(x+radius, y)
	p.Line(x+w-radius, y)
	k := radius * .5522847498307936
	p.Cubic(x+w-radius+k, y, x+w, y+radius-k, x+w, y+radius)
	p.Line(x+w, y+h-radius)
	p.Cubic(x+w, y+h-radius+k, x+w-radius+k, y+h, x+w-radius, y+h)
	p.Line(x+radius, y+h)
	p.Cubic(x+radius-k, y+h, x, y+h-radius+k, x, y+h-radius)
	p.Line(x, y+radius)
	p.Cubic(x, y+radius-k, x+radius-k, y, x+radius, y)
	p.Close()
	return p
}

func val(v *float64, defaultValue float64) float64 {
	if v != nil {
		return *v
	}
	return defaultValue
}
func shapePath(box layout.Box) (Path, Brush, error) {
	r := Rect(box.Rect)
	s := box.Style
	d := document.ShapeDrawing{}
	if box.Drawing != nil {
		d = *box.Drawing
	}
	var p Path
	b := Brush{Fill: s.WithOpacity(s.Color), LineCap: d.LineCap, LineJoin: d.LineJoin, Dash: d.Dash}
	start := val(d.StartAngle, 0)
	sweep := val(d.SweepAngle, 90)
	switch box.Shape {
	case "ellipse":
		p = Ellipse(r)
	case "circle":
		size := math.Min(r.W, r.H)
		p = Ellipse(Rect{r.X + (r.W-size)/2, r.Y + (r.H-size)/2, size, size})
	case "line":
		p.Move(r.X, r.Y)
		p.Line(r.X+r.W, r.Y+r.H)
	case "arc":
		Arc(&p, r, start, sweep, true)
	case "sector":
		if math.Abs(sweep) == 360 {
			p = Ellipse(r)
		} else {
			p.Move(r.X+r.W/2, r.Y+r.H/2)
			Arc(&p, r, start, sweep, false)
			p.Close()
		}
	case "ring":
		sweep = val(d.SweepAngle, 360)
		inner := val(d.InnerRadius, .55)
		if inner == 0 && math.Abs(sweep) == 360 {
			p = Ellipse(r)
			break
		}
		ir := Rect{r.X + r.W*(1-inner)/2, r.Y + r.H*(1-inner)/2, r.W * inner, r.H * inner}
		Arc(&p, r, start, sweep, true)
		if math.Abs(sweep) == 360 {
			p.Close()
			if inner > 0 {
				Arc(&p, ir, start+sweep, -sweep, true)
				p.Close()
			}
		} else {
			Arc(&p, ir, start+sweep, -sweep, false)
			p.Close()
		}
	case "polygon", "star":
		if box.Shape == "polygon" && len(d.Points) > 0 {
			for i, v := range d.Points {
				if i == 0 {
					p.Move(r.X+v.X, r.Y+v.Y)
				} else {
					p.Line(r.X+v.X, r.Y+v.Y)
				}
			}
		} else {
			n := d.Sides
			if n == 0 {
				n = 5
			}
			if box.Shape == "star" {
				n *= 2
			}
			for i := 0; i < n; i++ {
				a := val(d.StartAngle, -90)*math.Pi/180 + float64(i)*2*math.Pi/float64(n)
				k := 1.0
				if box.Shape == "star" && i%2 == 1 {
					k = val(d.InnerRadius, .45)
				}
				x, y := r.X+r.W*(.5+.5*k*math.Cos(a)), r.Y+r.H*(.5+.5*k*math.Sin(a))
				if i == 0 {
					p.Move(x, y)
				} else {
					p.Line(x, y)
				}
			}
		}
		p.Close()
	case "arrow":
		for i, v := range []Point{{0, .3}, {.64, .3}, {.64, 0}, {1, .5}, {.64, 1}, {.64, .7}, {0, .7}} {
			x, y := r.X+v.X*r.W, r.Y+v.Y*r.H
			if i == 0 {
				p.Move(x, y)
			} else {
				p.Line(x, y)
			}
		}
		p.Close()
	case "path":
		for _, seg := range box.Path {
			a := seg.Args
			switch seg.Op {
			case "M":
				p.Move(r.X+a[0], r.Y+a[1])
			case "L":
				p.Line(r.X+a[0], r.Y+a[1])
			case "Q":
				p.Quad(r.X+a[0], r.Y+a[1], r.X+a[2], r.Y+a[3])
			case "C":
				p.Cubic(r.X+a[0], r.Y+a[1], r.X+a[2], r.Y+a[3], r.X+a[4], r.Y+a[5])
			case "Z":
				p.Close()
			}
		}
	default:
		radius := 0.0
		if box.Shape == "rounded_rect" {
			radius = 8
		}
		if d.Radius.IsSet() {
			var err error
			radius, err = d.Radius.ResolveWith(s.FontSize, s.RootFontSize, math.Min(r.W, r.H))
			if err != nil {
				return p, b, err
			}
		}
		p = RoundedRectangle(r, radius)
	}
	if box.Shape == "line" || box.Shape == "arc" {
		b.Stroke = b.Fill
		b.Fill = color.NRGBA{}
		b.StrokeWidth = 1
		if s.BorderWidth > 0 {
			b.StrokeWidth = s.BorderWidth
		}
	}
	if d.Fill != "" {
		if d.Fill == "none" {
			b.Fill = color.NRGBA{}
		} else {
			c, err := parsePaintColor(d.Fill)
			if err != nil {
				return p, b, err
			}
			b.Fill = s.WithOpacity(c)
		}
	}
	if d.Stroke != "" {
		if d.Stroke == "none" {
			b.Stroke = color.NRGBA{}
			b.StrokeWidth = 0
		} else {
			c, err := parsePaintColor(d.Stroke)
			if err != nil {
				return p, b, err
			}
			b.Stroke = s.WithOpacity(c)
			if b.StrokeWidth == 0 {
				b.StrokeWidth = 1
			}
		}
	}
	if d.StrokeWidth.IsSet() {
		v, err := d.StrokeWidth.ResolveWith(s.FontSize, s.RootFontSize, math.Min(r.W, r.H))
		if err != nil {
			return p, b, err
		}
		b.StrokeWidth = v
		if d.Stroke == "" && b.Stroke.A == 0 {
			b.Stroke = s.WithOpacity(s.Color)
		}
	}
	if g := d.Gradient; g != nil {
		from, err := parsePaintColor(g.From)
		if err != nil {
			return p, b, err
		}
		to, err := parsePaintColor(g.To)
		if err != nil {
			return p, b, err
		}
		v := &LinearGradient{From: s.WithOpacity(from), To: s.WithOpacity(to), Start: Point{r.X, r.Y}, End: Point{r.X + r.W, r.Y}}
		switch g.Direction {
		case "vertical":
			v.End = Point{r.X, r.Y + r.H}
		case "diagonal":
			v.End = Point{r.X + r.W, r.Y + r.H}
		}
		if g.Type == "radial" {
			v.Start = Point{r.X + r.W/2, r.Y + r.H/2}
			v.End = v.Start
			v.Radius = math.Max(r.W, r.H) / 2
		}
		if v.Start == v.End && v.Radius == 0 {
			v.End.X++
		}
		b.Gradient = v
	}
	if d.Clip {
		clip := r
		b.Clip = &clip
	}
	if d.Scale != nil || d.Rotate != 0 {
		sx, sy := 1.0, 1.0
		if d.Scale != nil {
			sx, sy = d.Scale.X, d.Scale.Y
		}
		ox, oy := .5, .5
		if d.Origin != nil {
			ox, oy = d.Origin.X, d.Origin.Y
		}
		x, y := r.X+r.W*ox, r.Y+r.H*oy
		a := d.Rotate * math.Pi / 180
		co, si := math.Cos(a), math.Sin(a)
		m0, m1, m2, m3 := co*sx, si*sx, -si*sy, co*sy
		tx, ty := x-m0*x-m2*y, y-m1*x-m3*y
		p = p.Affine(m0, m1, m2, m3, tx, ty)
		if g := b.Gradient; g != nil {
			f := func(p Point) Point { return Point{m0*p.X + m2*p.Y + tx, m1*p.X + m3*p.Y + ty} }
			g.Start, g.End = f(g.Start), f(g.End)
			g.Radius *= math.Max(math.Abs(sx), math.Abs(sy))
		}
	}
	if !finitePath(p) {
		return Path{}, Brush{}, fmt.Errorf("shape transform exceeded coordinate limits")
	}
	return p, b, nil
}

func finitePath(p Path) bool {
	for _, s := range p.Segments {
		for _, v := range s.Points {
			if math.IsNaN(v.X) || math.IsInf(v.X, 0) || math.IsNaN(v.Y) || math.IsInf(v.Y, 0) || math.Abs(v.X) > 1e8 || math.Abs(v.Y) > 1e8 {
				return false
			}
		}
	}
	return true
}
