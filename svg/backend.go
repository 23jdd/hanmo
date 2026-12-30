// Package svg writes an independent SVG page using vector paths and embedded images.
package svg

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"github.com/23jdd/Hanmo/paint"
	"html"
	"image/color"
	"image/png"
	"io"
	"strconv"
	"strings"
)

func number(v float64) string         { return strconv.FormatFloat(v, 'f', 4, 64) }
func colorValue(c color.NRGBA) string { return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B) }
func pathData(p paint.Path) string {
	var b strings.Builder
	for _, s := range p.Segments {
		a, c, d := s.Points[0], s.Points[1], s.Points[2]
		switch s.Op {
		case paint.MoveTo:
			fmt.Fprintf(&b, "M%s %s ", number(a.X), number(a.Y))
		case paint.LineTo:
			fmt.Fprintf(&b, "L%s %s ", number(a.X), number(a.Y))
		case paint.QuadTo:
			fmt.Fprintf(&b, "Q%s %s %s %s ", number(a.X), number(a.Y), number(c.X), number(c.Y))
		case paint.CubicTo:
			fmt.Fprintf(&b, "C%s %s %s %s %s %s ", number(a.X), number(a.Y), number(c.X), number(c.Y), number(d.X), number(d.Y))
		case paint.Close:
			b.WriteString("Z ")
		}
	}
	return b.String()
}
func Write(w io.Writer, page paint.Page) error {
	var b bytes.Buffer
	fmt.Fprintf(&b, "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<svg xmlns=\"http://www.w3.org/2000/svg\" xmlns:xlink=\"http://www.w3.org/1999/xlink\" width=\"%spt\" height=\"%spt\" viewBox=\"0 0 %s %s\">\n", number(page.Width), number(page.Height), number(page.Width), number(page.Height))
	b.WriteString("<rect width=\"100%\" height=\"100%\" fill=\"white\"/>\n")
	for i, c := range page.Commands {
		switch c.Kind {
		case paint.PathCommand:
			if len(c.Path.Segments) == 0 {
				continue
			}
			brush := c.Brush
			fill, stroke := "none", "none"
			if g := brush.Gradient; g != nil {
				tag := "linearGradient"
				if g.Radius > 0 {
					tag = "radialGradient"
					fmt.Fprintf(&b, "<defs><radialGradient id=\"g%d\" gradientUnits=\"userSpaceOnUse\" cx=\"%s\" cy=\"%s\" r=\"%s\">", i, number(g.Start.X), number(g.Start.Y), number(g.Radius))
				} else {
					fmt.Fprintf(&b, "<defs><linearGradient id=\"g%d\" gradientUnits=\"userSpaceOnUse\" x1=\"%s\" y1=\"%s\" x2=\"%s\" y2=\"%s\">", i, number(g.Start.X), number(g.Start.Y), number(g.End.X), number(g.End.Y))
				}
				fmt.Fprintf(&b, "<stop offset=\"0\" stop-color=\"%s\" stop-opacity=\"%s\"/><stop offset=\"1\" stop-color=\"%s\" stop-opacity=\"%s\"/></%s></defs>\n", colorValue(g.From), number(float64(g.From.A)/255), colorValue(g.To), number(float64(g.To.A)/255), tag)
				fill = fmt.Sprintf("url(#g%d)", i)
				brush.Fill.A = 255
			} else if brush.Fill.A > 0 {
				fill = colorValue(brush.Fill)
			}
			if brush.Stroke.A > 0 && brush.StrokeWidth > 0 {
				stroke = colorValue(brush.Stroke)
			}
			cap, join := brush.LineCap, brush.LineJoin
			if cap == "" {
				cap = "round"
			}
			if join == "" {
				join = "round"
			}
			extra := ""
			if len(brush.Dash) > 0 {
				var a []string
				for _, v := range brush.Dash {
					a = append(a, number(v))
				}
				extra += " stroke-dasharray=\"" + strings.Join(a, " ") + "\""
			}
			if clip := brush.Clip; clip != nil {
				fmt.Fprintf(&b, "<defs><clipPath id=\"clip%d\" clipPathUnits=\"userSpaceOnUse\"><rect x=\"%s\" y=\"%s\" width=\"%s\" height=\"%s\"/></clipPath></defs>\n", i, number(clip.X), number(clip.Y), number(clip.W), number(clip.H))
				extra += fmt.Sprintf(" clip-path=\"url(#clip%d)\"", i)
			}
			fmt.Fprintf(&b, "<path d=\"%s\" fill=\"%s\" fill-opacity=\"%s\" fill-rule=\"nonzero\" stroke=\"%s\" stroke-opacity=\"%s\" stroke-width=\"%s\" stroke-linejoin=\"%s\" stroke-linecap=\"%s\"%s/>\n", pathData(c.Path), fill, number(float64(brush.Fill.A)/255), stroke, number(float64(brush.Stroke.A)/255), number(brush.StrokeWidth), html.EscapeString(join), html.EscapeString(cap), extra)
		case paint.ImageCommand:
			var img bytes.Buffer
			if err := png.Encode(&img, c.Image); err != nil {
				return err
			}
			r := c.Rect
			fmt.Fprintf(&b, "<image x=\"%s\" y=\"%s\" width=\"%s\" height=\"%s\" preserveAspectRatio=\"none\" xlink:href=\"data:image/png;base64,%s\"/>\n", number(r.X), number(r.Y), number(r.W), number(r.H), base64.StdEncoding.EncodeToString(img.Bytes()))
		}
	}
	for _, link := range page.Links {
		r := link.Rect
		fmt.Fprintf(&b, "<a xlink:href=\"%s\"><rect x=\"%s\" y=\"%s\" width=\"%s\" height=\"%s\" fill=\"transparent\" pointer-events=\"all\"/></a>\n", html.EscapeString(link.Href), number(r.X), number(r.Y), number(r.W), number(r.H))
	}
	b.WriteString("</svg>\n")
	_, err := w.Write(b.Bytes())
	return err
}
