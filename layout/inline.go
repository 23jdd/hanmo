package layout

import (
	"fmt"

	"image/color"
	"math"
	"strings"

	"github.com/23jdd/Hanmo/document"
	"github.com/23jdd/Hanmo/style"
	"github.com/23jdd/Hanmo/text"
)

type inlineObject = imagePlacement

func (e *Engine) paragraph(n *document.Styled, width float64) ([]band, error) {
	s := n.Style
	vertical := s.WritingMode != "horizontal-tb"
	limit := width
	if vertical {
		limit = e.bodyHeight - s.Margin.Vertical() - s.Padding.Vertical() - 2*s.BorderWidth - s.ParagraphSpacing
		if s.HasHeight {
			limit = s.Height - s.Padding.Vertical() - 2*s.BorderWidth
		}
	}
	var spans []text.Span
	objects := map[int]inlineObject{}
	fields := map[int]*pageFieldSlot{}
	nextObject := 0
	var visit func(*document.Styled, color.NRGBA, string) error
	visit = func(node *document.Styled, bg color.NRGBA, href string) error {
		st := node.Style.ForBox(width, limit)
		if node.Node.Style().Background != "" || st.Background.A != 0 {
			bg = st.Background
		}
		st.Background = bg
		switch v := node.Node.(type) {
		case *document.Text:
			spans = append(spans, text.Span{Text: v.Value, Style: st, Href: href})
		case *document.LineBreak:
			spans = append(spans, text.Span{Break: true, Style: st})
		case *document.Image:
			p, err := e.imageSize(v, st, width)
			if err != nil {
				return err
			}
			nextObject++
			id := nextObject
			objects[id] = p
			spans = append(spans, text.Span{Object: id, Width: p.Width, Height: p.Height, Style: st, Href: href})
		case *document.PageNumber, *document.PageCount:
			slot, err := e.pageField(node, st, s)
			if err != nil {
				return err
			}
			nextObject++
			fields[nextObject] = slot
			metrics := slot.metrics
			spans = append(spans, text.Span{Object: nextObject, Metrics: &metrics, Style: st, Href: href})
		case *document.Link:
			for _, c := range node.Children {
				if err := visit(c, bg, v.Href); err != nil {
					return err
				}
			}
		case *document.Span, *document.SemanticInline:
			for _, c := range node.Children {
				if err := visit(c, bg, href); err != nil {
					return err
				}
			}
		default:
			return fmt.Errorf("unsupported inline element %s", node.Node.Kind())
		}
		return nil
	}
	for _, c := range n.Children {
		if err := visit(c, color.NRGBA{}, ""); err != nil {
			return nil, err
		}
	}
	lines, err := e.Text.Wrap(spans, limit, s)
	if err != nil {
		return nil, err
	}
	if vertical {
		b := band{}
		if s.HasHeight {
			b.height = limit
		}
		cursor := 0.0
		if s.WritingMode == "vertical-rl" {
			cursor = width
		}
		for _, line := range lines {
			left := cursor
			if s.WritingMode == "vertical-rl" {
				left -= line.Height
				cursor = left
			} else {
				cursor += line.Height
			}
			if left < -.05 || left+line.Height > width+.05 {
				return nil, fmt.Errorf("vertical text columns exceed paragraph width")
			}
			inline := lineOffset(s, line, limit)
			base := left + line.Descent + math.Max(0, (line.Height-line.Ascent-line.Descent)/2)
			b.height = math.Max(b.height, inline+line.Width)
			for _, run := range line.Runs {
				r := run
				y := inline + r.X
				advance := math.Abs(text.Points(r.Output.Advance))
				if r.Object != 0 && fields[r.Object] == nil {
					o := objects[r.Object]
					rect := o.Draw
					rect.X += left + (line.Height-o.Width)/2
					rect.Y += y
					b.boxes = append(b.boxes, Box{Kind: Image, Rect: rect, Image: o.Image})
					b.addLink(r.Href, rect)
					continue
				}
				st := backgroundStyle(r.Style)
				if st.Background.A != 0 {
					b.boxes = append(b.boxes, Box{Kind: Decoration, Rect: Rect{X: left, Y: y, W: line.Height, H: advance}, Style: st})
				}
				box := Box{Kind: GlyphRun, Rect: Rect{X: base + r.Style.BaselineShift, Y: y, W: line.Height, H: advance}, Style: r.Style, Run: &r}
				if field := fields[r.Object]; field != nil {
					box.Kind, box.field, box.Run = PageField, field, nil
				}
				b.boxes = append(b.boxes, box)
				b.addLink(r.Href, Rect{X: left, Y: y, W: line.Height, H: advance})
			}
		}
		return []band{b}, nil
	}
	var bands []band
	for _, line := range lines {
		b := band{height: line.Height}
		baseline := line.Ascent + math.Max(0, (line.Height-line.Ascent-line.Descent)/2)
		offset := lineOffset(s, line, width)
		for _, run := range line.Runs {
			r := run
			x := offset + r.X
			a, d := text.Points(r.Output.LineBounds.Ascent), -text.Points(r.Output.LineBounds.Descent)
			by := baseline
			switch r.Style.VerticalAlign {
			case "top":
				by = a
			case "bottom":
				by = line.Height - d
			case "middle":
				by = (line.Height + a - d) / 2
			}
			by -= r.Style.BaselineShift
			if r.Object != 0 && fields[r.Object] == nil {
				o := objects[r.Object]
				rect := o.Draw
				rect.X += x
				rect.Y += by - o.Height
				b.boxes = append(b.boxes, Box{Kind: Image, Rect: rect, Image: o.Image})
				b.addLink(r.Href, rect)
				continue
			}
			advance := math.Abs(text.Points(r.Output.Advance))
			st := backgroundStyle(r.Style)
			if st.Background.A != 0 {
				b.boxes = append(b.boxes, Box{Kind: Decoration, Rect: Rect{X: x, Y: math.Max(0, by-a), W: advance, H: math.Min(line.Height, a+d)}, Style: st})
			}
			box := Box{Kind: GlyphRun, Rect: Rect{X: x, Y: by, W: advance, H: line.Height}, Style: r.Style, Run: &r}
			if field := fields[r.Object]; field != nil {
				box.Kind, box.field, box.Run = PageField, field, nil
			}
			b.boxes = append(b.boxes, box)
			b.addLink(r.Href, Rect{X: x, Y: 0, W: advance, H: line.Height})
		}
		bands = append(bands, b)
	}
	return bands, nil
}

func lineOffset(s style.Computed, l text.Line, limit float64) float64 {
	a := s.TextAlign
	rtl := s.Direction == "rtl" && s.WritingMode == "horizontal-tb"
	if a == "start" || a == "justify" {
		if rtl {
			a = "right"
		} else {
			a = "left"
		}
	}
	if a == "end" {
		if rtl {
			a = "left"
		} else {
			a = "right"
		}
	}
	rest := math.Max(0, limit-l.Width-l.Indent)
	offset := 0.0
	if !rtl {
		offset = l.Indent
	}
	switch a {
	case "center":
		offset += rest / 2
	case "right":
		offset += rest
	}
	return offset
}
func backgroundStyle(s style.Computed) style.Computed {
	for _, d := range strings.Fields(s.TextDecoration) {
		if d == "highlight" {
			s.Background = color.NRGBA{R: 255, G: 235, B: 128, A: 255}
			if s.HasDecorationColor {
				s.Background = s.DecorationColor
			}
		}
	}
	return s
}

func (b *band) addLink(href string, rect Rect) {
	if href != "" && rect.W > 0 && rect.H > 0 {
		b.boxes = append(b.boxes, Box{Kind: LinkRegion, Rect: rect, Href: href})
	}
}
