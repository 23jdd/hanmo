// Package layout measures styled nodes and fragments vertical flow into pages.
package layout

import (
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"os"
	"path/filepath"

	"github.com/23jdd/Hanmo/document"
	"github.com/23jdd/Hanmo/style"
	"github.com/23jdd/Hanmo/text"
)

type Rect struct{ X, Y, W, H float64 }
type BoxKind uint8

const (
	Decoration BoxKind = iota
	GlyphRun
	Image
	Shape
)

// Box is positioned layout data in points, with a top-left origin.
// For GlyphRun, Y is the baseline.
type Box struct {
	Kind                    BoxKind
	Rect                    Rect
	Style                   style.Computed
	Run                     *text.Run
	Image                   image.Image
	Shape                   string
	Path                    []document.PathSegment
	BorderTop, BorderBottom bool
}
type Page struct {
	Width, Height float64
	Boxes         []Box
}
type Result struct{ Pages []Page }
type Engine struct {
	Text       *text.Engine
	BaseDir    string
	images     map[string]image.Image
	bodyHeight float64
}

func New(t *text.Engine, baseDir string) *Engine {
	return &Engine{Text: t, BaseDir: baseDir, images: make(map[string]image.Image)}
}

// band is a vertically indivisible fragment (line, grid row, image, etc.).
type band struct {
	height    float64
	boxes     []Box
	pageBreak bool
}

func shifted(boxes []Box, x, y float64) []Box {
	out := make([]Box, len(boxes))
	copy(out, boxes)
	for i := range out {
		out[i].Rect.X += x
		out[i].Rect.Y += y
	}
	return out
}
func height(bands []band) float64 {
	h := 0.0
	for _, b := range bands {
		h += b.height
	}
	return h
}
func flatten(bands []band) (band, error) {
	var out band
	for _, b := range bands {
		if b.pageBreak {
			return out, fmt.Errorf("PageBreak inside an indivisible layout")
		}
		out.boxes = append(out.boxes, shifted(b.boxes, 0, out.height)...)
		out.height += b.height
	}
	return out, nil
}

func (e *Engine) Layout(root *document.Styled) (Result, error) {
	if e.Text == nil {
		return Result{}, fmt.Errorf("layout requires a typography engine")
	}
	if root == nil {
		return Result{}, fmt.Errorf("nil styled document")
	}
	doc, ok := root.Node.(*document.Document)
	if !ok {
		return Result{}, fmt.Errorf("expected styled Document")
	}
	config := doc.Page
	if !config.Width.IsSet() && !config.Height.IsSet() {
		a := document.A4()
		config.Width = a.Width
		config.Height = a.Height
	}
	w, err := config.Width.ToPoints()
	if err != nil {
		return Result{}, err
	}
	h, err := config.Height.ToPoints()
	if err != nil {
		return Result{}, err
	}
	if w <= 0 || h <= 0 || w > 14400 || h > 14400 {
		return Result{}, fmt.Errorf("invalid page dimensions")
	}
	m, err := style.ResolvePageInsets(config.Margin, root.Style.FontSize, w)
	if err != nil {
		return Result{}, err
	}
	cw := w - m.Horizontal()
	ch := h - m.Vertical()
	if cw <= 0 || ch <= 0 {
		return Result{}, fmt.Errorf("page margins leave no content area")
	}
	e.bodyHeight = ch
	var header, footer band
	var body []*document.Styled
	for _, n := range root.Children {
		switch n.Node.Kind() {
		case document.KindHeader, document.KindFooter:
			bands, er := e.measure(n, cw)
			if er != nil {
				return Result{}, er
			}
			b, er := flatten(bands)
			if er != nil {
				return Result{}, er
			}
			if n.Node.Kind() == document.KindHeader {
				header = b
			} else {
				footer = b
			}
		default:
			body = append(body, n)
		}
	}
	top := m.Top + header.height
	bottom := h - m.Bottom - footer.height
	if bottom <= top {
		return Result{}, fmt.Errorf("header/footer leave no body space")
	}
	e.bodyHeight = bottom - top
	bands, err := e.vertical(body, cw, root.Style.ForBox(cw, e.bodyHeight).Gap)
	if err != nil {
		return Result{}, err
	}
	var result Result
	newPage := func() {
		page := Page{Width: w, Height: h}
		if root.Style.Background.A != 0 {
			page.Boxes = append(page.Boxes, Box{Kind: Decoration, Rect: Rect{W: w, H: h}, Style: root.Style})
		}
		page.Boxes = append(page.Boxes, shifted(header.boxes, m.Left, m.Top)...)
		page.Boxes = append(page.Boxes, shifted(footer.boxes, m.Left, bottom)...)
		result.Pages = append(result.Pages, page)
	}
	newPage()
	y := top
	for _, b := range bands {
		if b.pageBreak {
			newPage()
			y = top
			continue
		}
		if b.height > bottom-top+1e-6 {
			return Result{}, fmt.Errorf("indivisible fragment %.2fpt exceeds page body %.2fpt", b.height, bottom-top)
		}
		if y+b.height > bottom+1e-6 {
			newPage()
			y = top
		}
		p := &result.Pages[len(result.Pages)-1]
		p.Boxes = append(p.Boxes, shifted(b.boxes, m.Left, y)...)
		y += b.height
	}
	return result, nil
}

func (e *Engine) vertical(nodes []*document.Styled, width, gap float64) ([]band, error) {
	var out []band
	for i, n := range nodes {
		bs, err := e.measure(n, width)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", n.Node.Kind(), err)
		}
		if i > 0 && gap > 0 && len(bs) > 0 && !bs[0].pageBreak && len(out) > 0 && !out[len(out)-1].pageBreak {
			bs[0].boxes = shifted(bs[0].boxes, 0, gap)
			bs[0].height += gap
		}
		out = append(out, bs...)
	}
	return out, nil
}

func (e *Engine) measure(n *document.Styled, available float64) ([]band, error) {
	s := n.Style.ForBox(available, e.bodyHeight)
	local := *n
	local.Style = s
	n = &local
	if s.WidthFr > 0 || s.HeightFr > 0 {
		return nil, fmt.Errorf("unresolved fr dimension: use width in a Row or height in a Column")
	}
	if n.Node.Kind() == document.KindPageBreak {
		return []band{{pageBreak: true}}, nil
	}
	w := available - s.Margin.Horizontal()
	if s.HasWidth {
		w = s.Width
	}
	if w < 0 || w > available-s.Margin.Horizontal()+1e-6 {
		return nil, fmt.Errorf("width %.2fpt exceeds %.2fpt available", w, available)
	}
	inner := w - s.Padding.Horizontal() - 2*s.BorderWidth
	if inner <= 0 {
		return nil, fmt.Errorf("box has no inner width")
	}
	var bs []band
	var err error
	switch v := n.Node.(type) {
	case *document.Paragraph, *document.Heading:
		bs, err = e.paragraph(n, inner)
		s.Margin.Bottom += s.ParagraphSpacing
	case *document.Image:
		var img image.Image
		var iw, ih float64
		imageStyle := s
		if s.HasWidth {
			imageStyle.Width = inner
		}
		if s.HasHeight {
			imageStyle.Height = math.Max(0, s.Height-s.Padding.Vertical()-2*s.BorderWidth)
		}
		img, iw, ih, err = e.imageSize(v.Source, imageStyle, inner)
		if err == nil {
			bs = []band{{height: ih, boxes: []Box{{Kind: Image, Rect: Rect{W: iw, H: ih}, Image: img}}}}
		}
	case *document.Shape:
		sw, sh := inner, 48.0
		if !s.HasWidth {
			sw = math.Min(72, inner)
		}
		if s.HasHeight {
			sh = math.Max(0, s.Height-s.Padding.Vertical()-2*s.BorderWidth)
		}
		bs = []band{{height: sh, boxes: []Box{{Kind: Shape, Rect: Rect{W: sw, H: sh}, Style: s, Shape: v.Type, Path: v.Path}}}}
	case *document.Divider:
		// Use a filled rectangle rather than a zero-height stroke. This keeps
		// the rule inside its layout bounds on every vector/raster backend.
		thickness := 1.0
		if v.Thickness.IsSet() {
			thickness, err = v.Thickness.ResolveWith(s.FontSize, s.RootFontSize, inner)
			if err != nil || thickness <= 0 || thickness > 1e6 {
				return nil, fmt.Errorf("invalid Divider thickness")
			}
		}
		h := math.Max(thickness, innerHeight(s))
		bs = []band{{height: h, boxes: []Box{{Kind: Shape, Rect: Rect{Y: (h - thickness) / 2, W: inner, H: thickness}, Style: s, Shape: "rect"}}}}
	case *document.Row:
		var b band
		b, err = e.flexRow(n.Children, inner, s)
		bs = []band{b}
	case *document.Column:
		bs, err = e.flexColumn(n.Children, inner, s)
	case *document.TableRow:
		var b band
		b, err = e.row(n.Children, inner, s.Gap, 0)
		bs = []band{b}
	case *document.Grid:
		for i := 0; i < len(n.Children); i += v.Columns {
			end := min(i+v.Columns, len(n.Children))
			var b band
			b, err = e.row(n.Children[i:end], inner, s.Gap, v.Columns)
			if err != nil {
				break
			}
			if i > 0 {
				b.boxes = shifted(b.boxes, 0, s.Gap)
				b.height += s.Gap
			}
			bs = append(bs, b)
		}
	case *document.Table:
		bs, err = e.table(n, v, inner, s.Gap)
	case *document.Canvas:
		var b band
		for _, child := range n.Children {
			resolved := *child
			resolved.Style = child.Style.ForBox(inner, e.bodyHeight)
			child = &resolved
			if child.Style.Left >= inner {
				return nil, fmt.Errorf("canvas child outside width")
			}
			fragments, er := e.measure(child, inner-child.Style.Left)
			if er != nil {
				return nil, er
			}
			f, er := flatten(fragments)
			if er != nil {
				return nil, er
			}
			b.boxes = append(b.boxes, shifted(f.boxes, child.Style.Left, child.Style.Top)...)
			b.height = math.Max(b.height, child.Style.Top+f.height)
		}
		bs = []band{b}
	default:
		bs, err = e.vertical(n.Children, inner, s.Gap)
	}
	if err != nil {
		return nil, err
	}
	return wrapBox(bs, s, w), nil
}

func wrapBox(bs []band, s style.Computed, w float64) []band {
	top := s.Padding.Top + s.BorderWidth
	bottom := s.Padding.Bottom + s.BorderWidth
	if len(bs) == 0 {
		bs = []band{{}}
	}
	first, last := -1, -1
	for i, b := range bs {
		if !b.pageBreak {
			if first < 0 {
				first = i
			}
			last = i
		}
	}
	if first < 0 {
		return bs
	}
	extra := 0.0
	if s.HasHeight {
		extra = math.Max(0, s.Height-height(bs)-top-bottom)
	}
	for i := range bs {
		b := &bs[i]
		if b.pageBreak {
			continue
		}
		t, bt, mt, mb := 0.0, 0.0, 0.0, 0.0
		if i == first {
			t = top
			mt = s.Margin.Top
		}
		if i == last {
			bt = bottom + extra
			mb = s.Margin.Bottom
		}
		b.boxes = shifted(b.boxes, s.Margin.Left+s.Padding.Left+s.BorderWidth, mt+t)
		b.height += t + bt + mt + mb
		if (s.Background.A != 0 || s.BorderWidth > 0) && b.height-mt-mb > 0 {
			b.boxes = append([]Box{{Kind: Decoration, Rect: Rect{X: s.Margin.Left, Y: mt, W: w, H: b.height - mt - mb}, Style: s, BorderTop: i == first, BorderBottom: i == last}}, b.boxes...)
		}
	}
	return bs
}

func (e *Engine) row(nodes []*document.Styled, width, gap float64, columns int) (band, error) {
	var out band
	if len(nodes) == 0 {
		return out, nil
	}
	resolved := make([]*document.Styled, len(nodes))
	for i, n := range nodes {
		copy := *n
		copy.Style = n.Style.ForBox(width, e.bodyHeight)
		resolved[i] = &copy
	}
	nodes = resolved
	equal := columns > 0
	if columns == 0 {
		columns = len(nodes)
	}
	space := width - gap*float64(columns-1)
	if space <= 0 {
		return out, fmt.Errorf("row gaps exceed width")
	}
	tracks := make([]float64, columns)
	if equal {
		for i := range tracks {
			tracks[i] = space / float64(columns)
		}
	} else {
		fixed, flex := 0.0, 0
		for i, n := range nodes {
			if n.Style.HasWidth {
				tracks[i] = n.Style.Width + n.Style.Margin.Horizontal()
				fixed += tracks[i]
			} else {
				flex++
			}
		}
		if fixed > space || flex > 0 && fixed >= space {
			return out, fmt.Errorf("row widths exceed available space")
		}
		if flex > 0 {
			for i, n := range nodes {
				if !n.Style.HasWidth {
					tracks[i] = (space - fixed) / float64(flex)
				}
			}
		}
	}
	fragments := make([]band, len(nodes))
	for i, n := range nodes {
		bs, err := e.measure(n, tracks[i])
		if err != nil {
			return out, err
		}
		b, err := flatten(bs)
		if err != nil {
			return out, err
		}
		fragments[i] = b
		out.height = math.Max(out.height, b.height)
	}
	x := 0.0
	for i, n := range nodes {
		b := fragments[i]
		// Stretch each cell's border box to the tallest cell in the row.
		if n.Node.Kind() == document.KindTableCell && b.height < out.height {
			cell := *n
			cell.Style.HasHeight = true
			cell.Style.Height = out.height - cell.Style.Margin.Vertical()
			bs, err := e.measure(&cell, tracks[i])
			if err != nil {
				return out, err
			}
			b, err = flatten(bs)
			if err != nil {
				return out, err
			}
		}
		out.boxes = append(out.boxes, shifted(b.boxes, x, 0)...)
		x += tracks[i] + gap
	}
	return out, nil
}

func (e *Engine) imageSize(src string, s style.Computed, available float64) (image.Image, float64, float64, error) {
	path := src
	if !filepath.IsAbs(path) {
		path = filepath.Join(e.BaseDir, path)
	}
	path = filepath.Clean(path)
	img := e.images[path]
	if img == nil {
		f, err := os.Open(path)
		if err != nil {
			return nil, 0, 0, err
		}
		defer f.Close()
		config, _, err := image.DecodeConfig(f)
		if err != nil {
			return nil, 0, 0, err
		}
		if config.Width <= 0 || config.Height <= 0 || int64(config.Width)*int64(config.Height) > 50_000_000 {
			return nil, 0, 0, fmt.Errorf("image dimensions exceed limit")
		}
		if _, err = f.Seek(0, 0); err != nil {
			return nil, 0, 0, err
		}
		img, _, err = image.Decode(f)
		if err != nil {
			return nil, 0, 0, err
		}
		e.images[path] = img
	}
	bounds := img.Bounds()
	w, h := float64(bounds.Dx())*.75, float64(bounds.Dy())*.75
	if s.HasWidth {
		nw := math.Min(s.Width, available)
		h *= nw / w
		w = nw
	}
	if s.HasHeight {
		if !s.HasWidth {
			w *= s.Height / h
		}
		h = s.Height
	}
	if w > available {
		h *= available / w
		w = available
	}
	return img, w, h, nil
}
