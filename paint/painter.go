package paint

import (
	"fmt"
	"github.com/23jdd/Hanmo/layout"

	"github.com/go-text/typesetting/font"
	ot "github.com/go-text/typesetting/font/opentype"
)

type glyphKey struct {
	face *font.Face
	id   font.GID
}
type Painter struct {
	outlines     map[glyphKey]Path
	FontLocation func(*font.Font) font.FontID
}

func NewPainter() *Painter { return &Painter{outlines: make(map[glyphKey]Path)} }

// Build consumes layout geometry, leaving backend implementations unaware
// of semantic nodes, fonts, shaping, and layout algorithms.
func (p *Painter) Build(result layout.Result) (DisplayList, error) {
	var list DisplayList
	for _, page := range result.Pages {
		r := NewRecorder(page.Width, page.Height)
		for _, box := range page.Boxes {
			rect := Rect(box.Rect)
			s := box.Style
			switch box.Kind {
			case layout.Decoration:
				r.DrawPath(Rectangle(rect), Brush{Fill: s.WithOpacity(s.Background)})
				if s.BorderWidth > 0 {
					// Strokes are inside the border box so content and adjacent tracks align.
					half := s.BorderWidth / 2
					var path Path
					path.Move(rect.X+half, rect.Y)
					path.Line(rect.X+half, rect.Y+rect.H)
					path.Move(rect.X+rect.W-half, rect.Y)
					path.Line(rect.X+rect.W-half, rect.Y+rect.H)
					if box.BorderTop {
						path.Move(rect.X, rect.Y+half)
						path.Line(rect.X+rect.W, rect.Y+half)
					}
					if box.BorderBottom {
						path.Move(rect.X, rect.Y+rect.H-half)
						path.Line(rect.X+rect.W, rect.Y+rect.H-half)
					}
					r.DrawPath(path, Brush{Stroke: s.WithOpacity(s.BorderColor), StrokeWidth: s.BorderWidth})
				}
			case layout.Shape:
				var path Path
				b := Brush{Fill: s.WithOpacity(s.Color)}
				switch box.Shape {
				case "ellipse":
					path = Ellipse(rect)
				case "path":
					for _, seg := range box.Path {
						a := seg.Args
						switch seg.Op {
						case "M":
							path.Move(rect.X+a[0], rect.Y+a[1])
						case "L":
							path.Line(rect.X+a[0], rect.Y+a[1])
						case "Q":
							path.Quad(rect.X+a[0], rect.Y+a[1], rect.X+a[2], rect.Y+a[3])
						case "C":
							path.Cubic(rect.X+a[0], rect.Y+a[1], rect.X+a[2], rect.Y+a[3], rect.X+a[4], rect.Y+a[5])
						case "Z":
							path.Close()
						}
					}
				case "line":
					path.Move(rect.X, rect.Y)
					path.Line(rect.X+rect.W, rect.Y+rect.H)
					b = Brush{Stroke: s.WithOpacity(s.Color), StrokeWidth: 1}
					if s.BorderWidth > 0 {
						b.StrokeWidth = s.BorderWidth
					}
				default:
					path = Rectangle(rect)
				}
				r.DrawPath(path, b)
			case layout.Image:
				r.DrawImage(box.Image, rect)
			case layout.LinkRegion:
				// Clip the clickable rectangle to the physical page.
				x, y := max(0, rect.X), max(0, rect.Y)
				w, h := min(page.Width, rect.X+rect.W)-x, min(page.Height, rect.Y+rect.H)-y
				if w > 0 && h > 0 {
					r.Page.Links = append(r.Page.Links, LinkRegion{Rect: Rect{X: x, Y: y, W: w, H: h}, Href: box.Href})
				}
			case layout.BookmarkRegion:
				if box.Bookmark != nil {
					r.Page.Bookmarks = append(r.Page.Bookmarks, Bookmark{Title: box.Bookmark.Title, Level: box.Bookmark.Level, Position: Point{X: rect.X, Y: rect.Y}})
				}
			case layout.PageField:
				return list, fmt.Errorf("unresolved page field")
			case layout.GlyphRun:
				if box.Run == nil {
					return list, fmt.Errorf("missing shaped glyph run")
				}
				if err := p.glyphRun(r, box); err != nil {
					return list, err
				}
				recordText(r, box)
			}
		}
		list.Pages = append(list.Pages, r.Page)
	}
	return list, nil
}

func (p *Painter) outline(face *font.Face, id font.GID) (Path, error) {
	key := glyphKey{face, id}
	if cached, ok := p.outlines[key]; ok {
		return cached, nil
	}
	outline, ok := face.GlyphDataOutline(id)
	if !ok {
		return Path{}, fmt.Errorf("glyph %d has no vector outline (bitmap-only or color-only fonts are unsupported)", id)
	}
	var path Path
	open := false
	for _, s := range outline.Segments {
		a, b, c := s.Args[0], s.Args[1], s.Args[2]
		switch s.Op {
		case ot.SegmentOpMoveTo:
			if open {
				path.Close()
			}
			path.Move(float64(a.X), float64(a.Y))
			open = true
		case ot.SegmentOpLineTo:
			path.Line(float64(a.X), float64(a.Y))
		case ot.SegmentOpQuadTo:
			path.Quad(float64(a.X), float64(a.Y), float64(b.X), float64(b.Y))
		case ot.SegmentOpCubeTo:
			path.Cubic(float64(a.X), float64(a.Y), float64(b.X), float64(b.Y), float64(c.X), float64(c.Y))
		}
	}
	if open {
		path.Close()
	}
	p.outlines[key] = path
	return path, nil
}
