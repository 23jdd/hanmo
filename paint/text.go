package paint

import (
	"fmt"
	"math"
	"strings"

	"github.com/23jdd/Hanmo/layout"
	"github.com/23jdd/Hanmo/text"
)

func (p *Painter) glyphRun(r *Recorder, b layout.Box) error {
	o, s := b.Run.Output, b.Style
	if o.Face == nil {
		return fmt.Errorf("glyph run has no font face")
	}
	scale := text.Points(o.Size) / float64(o.Face.Upem())
	rect := Rect(b.Rect)
	vertical := o.Direction.IsVertical()
	x, y := rect.X, rect.Y
	var run Path
	native := &NativeText{Face: o.Face, Size: text.Points(o.Size)}
	if p.FontLocation != nil {
		native.Location = p.FontLocation(o.Face.Font)
	}
	for i, g := range o.Glyphs {
		path, err := p.outline(o.Face, g.GlyphID)
		if err != nil {
			return err
		}
		tx, ty := x+text.Points(g.XOffset), y-text.Points(g.YOffset)
		outline := path
		if o.Direction.IsSideways() {
			// Sideways shaping reports the rotated bounding-box offset,
			// not the unrotated outline origin.
			if ext, ok := o.Face.GlyphExtents(g.GlyphID); ok {
				ty -= text.Points(g.YBearing) + float64(ext.XBearing)*scale
			}
			path = path.Affine(0, scale, scale, 0, tx, ty)
		} else {
			path = path.Transform(scale, -scale, tx, ty)
		}
		run.Segments = append(run.Segments, path.Segments...)
		if i == 0 || g.TextIndex() != o.Glyphs[i-1].TextIndex() {
			count := g.RuneCount
			for j := i + 1; j < len(o.Glyphs) && o.Glyphs[j].TextIndex() == g.TextIndex(); j++ {
				count = max(count, o.Glyphs[j].RuneCount)
			}
			native.Clusters = append(native.Clusters, NativeCluster{Text: clusterValue(b.Run.Source, g.TextIndex(), count)})
		}
		c := &native.Clusters[len(native.Clusters)-1]
		c.Glyphs = append(c.Glyphs, NativeGlyph{ID: g.GlyphID, Origin: Point{X: tx, Y: ty}, Advance: math.Abs(text.Points(g.Advance)), Sideways: o.Direction.IsSideways(), Outline: outline})
		if vertical {
			y += math.Abs(text.Points(g.Advance))
		} else {
			x += text.Points(g.Advance)
		}
	}
	if sh := s.Shadow; sh != nil {
		col := s.WithOpacity(sh.Color)
		if sh.Blur > 0 {
			// Distributed vector samples approximate a soft shadow consistently in all backends.
			a := col
			a.A = uint8(math.Round(float64(a.A) / 9))
			for i := 0; i < 8; i++ {
				angle := float64(i) * math.Pi / 4
				r.DrawPath(run.Transform(1, 1, sh.X+math.Cos(angle)*sh.Blur*.65, sh.Y+math.Sin(angle)*sh.Blur*.65), Brush{Fill: a})
			}
			r.DrawPath(run.Transform(1, 1, sh.X, sh.Y), Brush{Fill: a})
		} else {
			r.DrawPath(run.Transform(1, 1, sh.X, sh.Y), Brush{Fill: col})
		}
	}
	fill := s.Color
	if s.TextFill != nil {
		fill = *s.TextFill
	}
	brush := Brush{Fill: s.WithOpacity(fill)}
	if g := s.Gradient; g != nil {
		start := Point{rect.X, rect.Y}
		end := Point{rect.X + rect.W, rect.Y}
		if !vertical {
			start.Y -= text.Points(o.LineBounds.Ascent)
			end.Y = start.Y
		}
		if vertical {
			end = Point{rect.X + rect.W, rect.Y}
		}
		if g.Direction == "vertical" {
			end = Point{start.X, start.Y + rect.H}
		}
		if start == end {
			end.X++
		}
		brush.Gradient = &LinearGradient{Start: start, End: end, From: s.WithOpacity(g.From), To: s.WithOpacity(g.To)}
	}
	// A text command retains the original path for vector/raster/EPDF
	// backends, and semantic glyphs for TPDF. Record empty space glyphs too.
	r.Page.Commands = append(r.Page.Commands, Command{Kind: PathCommand, Path: run, Brush: brush, Native: native})
	if st := s.Stroke; st != nil && st.Width > 0 {
		r.DrawPath(run, Brush{Stroke: s.WithOpacity(st.Color), StrokeWidth: st.Width})
	}
	size := s.FontSize
	length := rect.W
	if vertical {
		length = rect.H
	}
	thickness := s.DecorationThickness
	if thickness <= 0 {
		thickness = math.Max(.5, size/16)
	}
	col := s.Color
	if s.HasDecorationColor {
		col = s.DecorationColor
	}
	col = s.WithOpacity(col)
	for _, dec := range strings.Fields(s.TextDecoration) {
		offset := 0.0
		switch dec {
		case "underline":
			offset = size * .12
		case "overline":
			offset = -text.Points(o.LineBounds.Ascent)
		case "line-through":
			offset = -size * .30
		default:
			continue
		}
		if s.HasDecorationOffset {
			offset += s.DecorationOffset
		}
		at := func(u, v float64) Point {
			if vertical {
				return Point{rect.X - offset - v, rect.Y + u}
			}
			return Point{rect.X + u, rect.Y + offset + v}
		}
		var path Path
		seg := func(a, b, v float64) { p, q := at(a, v), at(b, v); path.Move(p.X, p.Y); path.Line(q.X, q.Y) }
		switch s.DecorationStyle {
		case "double":
			seg(0, length, -thickness)
			seg(0, length, thickness)
		case "dotted":
			for i := 0.0; i < length; i += thickness * 2.5 {
				p := at(i+thickness/2, 0)
				r.DrawPath(Ellipse(Rect{p.X - thickness/2, p.Y - thickness/2, thickness, thickness}), Brush{Fill: col})
			}
		case "dashed":
			for i := 0.0; i < length; i += thickness * 6 {
				seg(i, math.Min(i+thickness*4, length), 0)
			}
		case "wavy":
			q := at(0, 0)
			path.Move(q.X, q.Y)
			step := math.Max(thickness, 1)
			for i := step; i < length+step; i += step {
				u := math.Min(i, length)
				q = at(u, math.Sin(u/(step*4)*2*math.Pi)*thickness)
				path.Line(q.X, q.Y)
			}
		default:
			seg(0, length, 0)
		}
		r.DrawPath(path, Brush{Stroke: col, StrokeWidth: thickness})
	}
	return nil
}
