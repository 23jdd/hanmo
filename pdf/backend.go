// Package pdf encodes a multipage PDF 1.4 with vector paths, raster objects,
// and an optional searchable Unicode text layer.
package pdf

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"github.com/23jdd/Hanmo/paint"
	"image"
	"image/color"
	"io"
	"strconv"
	"strings"
)

type objects struct{ data [][]byte }

func (o *objects) add(data []byte) int     { o.data = append(o.data, data); return len(o.data) }
func (o *objects) set(id int, data string) { o.data[id-1] = []byte(data) }
func compress(data []byte) ([]byte, error) {
	var b bytes.Buffer
	z := zlib.NewWriter(&b)
	if _, err := z.Write(data); err != nil {
		return nil, err
	}
	if err := z.Close(); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}
func stream(dict string, data []byte) ([]byte, error) {
	compressed, err := compress(data)
	if err != nil {
		return nil, err
	}
	var b bytes.Buffer
	fmt.Fprintf(&b, "<< %s /Length %d /Filter /FlateDecode >>\nstream\n", dict, len(compressed))
	b.Write(compressed)
	b.WriteString("\nendstream")
	return b.Bytes(), nil
}
func num(v float64) string { return strconv.FormatFloat(v, 'f', 5, 64) }
func rgb(c color.NRGBA) string {
	return num(float64(c.R)/255) + " " + num(float64(c.G)/255) + " " + num(float64(c.B)/255)
}
func point(p paint.Point) string { return num(p.X) + " " + num(p.Y) }

func gradientObject(o *objects, g *paint.LinearGradient) int {
	kind := 2
	coords := point(g.Start) + " " + point(g.End)
	if g.Radius > 0 {
		kind = 3
		coords = point(g.Start) + " 0 " + point(g.Start) + " " + num(g.Radius)
	}
	return o.add([]byte(fmt.Sprintf("<< /ShadingType %d /ColorSpace /DeviceRGB /Coords [%s] /Function << /FunctionType 2 /Domain [0 1] /C0 [%s] /C1 [%s] /N 1 >> /Extend [true true] >>", kind, coords, rgb(g.From), rgb(g.To))))
}
func path(b *bytes.Buffer, p paint.Path) {
	var cur, start paint.Point
	for _, s := range p.Segments {
		a, c, d := s.Points[0], s.Points[1], s.Points[2]
		switch s.Op {
		case paint.MoveTo:
			fmt.Fprintf(b, "%s m\n", point(a))
			cur = a
			start = a
		case paint.LineTo:
			fmt.Fprintf(b, "%s l\n", point(a))
			cur = a
		case paint.QuadTo:
			c1 := paint.Point{X: cur.X + (a.X-cur.X)*2/3, Y: cur.Y + (a.Y-cur.Y)*2/3}
			c2 := paint.Point{X: c.X + (a.X-c.X)*2/3, Y: c.Y + (a.Y-c.Y)*2/3}
			fmt.Fprintf(b, "%s %s %s c\n", point(c1), point(c2), point(c))
			cur = c
		case paint.CubicTo:
			fmt.Fprintf(b, "%s %s %s c\n", point(a), point(c), point(d))
			cur = d
		case paint.Close:
			b.WriteString("h\n")
			cur = start
		}
	}
}
func imageObject(o *objects, img image.Image) (int, error) {
	bounds := img.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	if width <= 0 || height <= 0 {
		return 0, fmt.Errorf("empty image")
	}
	data := make([]byte, 0, width*height*3)
	alpha := make([]byte, 0, width*height)
	transparent := false
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			data = append(data, c.R, c.G, c.B)
			alpha = append(alpha, c.A)
			transparent = transparent || c.A != 255
		}
	}
	mask := ""
	if transparent {
		s, e := stream(fmt.Sprintf("/Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceGray /BitsPerComponent 8", width, height), alpha)
		if e != nil {
			return 0, e
		}
		mask = fmt.Sprintf("/SMask %d 0 R", o.add(s))
	}
	s, e := stream(fmt.Sprintf("/Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceRGB /BitsPerComponent 8 %s", width, height, mask), data)
	if e != nil {
		return 0, e
	}
	return o.add(s), nil
}
func Write(w io.Writer, list paint.DisplayList) error {
	return write(w, list, false, false, false)
}

// WriteSearchable preserves vector rendering and overlays invisible Unicode
// text objects used for selection, copy, and search by PDF readers.
func WriteSearchable(w io.Writer, list paint.DisplayList) error {
	return write(w, list, true, false, false)
}

// WriteNative draws shaped glyphs with visible PDF text operators and adds
// document information and hierarchical heading bookmarks. Font programs
// are referenced, not embedded; PDF readers may substitute missing fonts.
func WriteNative(w io.Writer, list paint.DisplayList) error {
	return write(w, list, false, true, false)
}

// WriteNativeEmbedded is the self-contained, font-embedding TPDF mode.
func WriteNativeEmbedded(w io.Writer, list paint.DisplayList) error {
	return write(w, list, false, true, true)
}

func write(w io.Writer, list paint.DisplayList, searchable, nativeText, embedFonts bool) error {
	if len(list.Pages) == 0 {
		return fmt.Errorf("no PDF pages")
	}
	var o objects
	catalog := o.add(nil)
	pages := o.add(nil)
	var layer *textLayer
	var native *nativeLayer
	if nativeText {
		var err error
		native, err = newNativeLayer(&o, list, embedFonts)
		if err != nil {
			return err
		}
	}
	if searchable {
		var err error
		layer, err = newTextLayer(&o, list)
		if err != nil {
			return err
		}
	}
	var pageIDs []string
	var pageObjects []int
	type alphaKey struct{ fill, stroke uint8 }
	states := map[alphaKey]int{}
	for _, page := range list.Pages {
		var content bytes.Buffer
		var images, ext, shades strings.Builder
		used := map[int]bool{}
		nativeUsed := map[int]bool{}
		fmt.Fprintf(&content, "q\n1 0 0 -1 0 %s cm\n", num(page.Height))
		for _, c := range page.Commands {
			switch c.Kind {
			case paint.PathCommand:
				b := c.Brush
				if g := b.Gradient; g != nil {
					b.Fill = g.From
				}
				fill, stroke := b.Fill.A > 0, b.Stroke.A > 0 && b.StrokeWidth > 0
				isText := native != nil && c.Native != nil && native.fonts[c.Native.Face] != nil
				if !isText && ((!fill && !stroke) || len(c.Path.Segments) == 0) {
					continue
				}
				content.WriteString("q\n")
				if clip := b.Clip; clip != nil {
					fmt.Fprintf(&content, "%s %s %s %s re W n\n", num(clip.X), num(clip.Y), num(clip.W), num(clip.H))
				}
				key := alphaKey{b.Fill.A, b.Stroke.A}
				id := states[key]
				if id == 0 {
					id = o.add([]byte(fmt.Sprintf("<< /Type /ExtGState /ca %s /CA %s >>", num(float64(key.fill)/255), num(float64(key.stroke)/255))))
					states[key] = id
				}
				if !used[id] {
					fmt.Fprintf(&ext, "/GS%d %d 0 R ", id, id)
					used[id] = true
				}
				fmt.Fprintf(&content, "/GS%d gs\n", id)
				if fill || isText {
					fmt.Fprintf(&content, "%s rg\n", rgb(b.Fill))
				}
				if stroke {
					cap, join := 1, 1
					switch b.LineCap {
					case "butt":
						cap = 0
					case "square":
						cap = 2
					}
					switch b.LineJoin {
					case "miter":
						join = 0
					case "bevel":
						join = 2
					}
					fmt.Fprintf(&content, "%s RG\n%s w %d J %d j\n", rgb(b.Stroke), num(b.StrokeWidth), cap, join)
					if len(b.Dash) > 0 {
						content.WriteString("[")
						for _, v := range b.Dash {
							fmt.Fprintf(&content, "%s ", num(v))
						}
						content.WriteString("] 0 d\n")
					}
				}
				if isText {
					// TrueType text can itself establish the gradient clip.
					// Type 3 uses the first stop, as text clipping is not
					// supported consistently for Type 3 fonts.
					if g := b.Gradient; g != nil && fill && native.fonts[c.Native.Face].descriptor != 0 {
						sh := gradientObject(&o, g)
						fmt.Fprintf(&shades, "/Sh%d %d 0 R ", sh, sh)
						native.writeRun(&content, c.Native, nativeUsed, 7)
						fmt.Fprintf(&content, "/Sh%d sh\n", sh)
					} else {
						native.writeRun(&content, c.Native, nativeUsed, 0)
					}
					content.WriteString("Q\n")
					continue
				}
				if g := b.Gradient; g != nil && fill {
					sh := gradientObject(&o, g)
					fmt.Fprintf(&shades, "/Sh%d %d 0 R ", sh, sh)
					content.WriteString("q\n")
					path(&content, c.Path)
					fmt.Fprintf(&content, "W n\n/Sh%d sh\n", sh)
					content.WriteString("Q\n")
					if stroke {
						path(&content, c.Path)
						content.WriteString("S\n")
					}
					content.WriteString("Q\n")
					continue
				}
				path(&content, c.Path)
				if fill && stroke {
					content.WriteString("B\n")
				} else if fill {
					content.WriteString("f\n")
				} else {
					content.WriteString("S\n")
				}
				content.WriteString("Q\n")
			case paint.ImageCommand:
				id, err := imageObject(&o, c.Image)
				if err != nil {
					return err
				}
				fmt.Fprintf(&images, "/Im%d %d 0 R ", id, id)
				r := c.Rect
				fmt.Fprintf(&content, "q\n%s 0 0 %s %s %s cm\n/Im%d Do\nQ\n", num(r.W), num(-r.H), num(r.X), num(r.Y+r.H), id)
			}
		}
		fonts := ""
		if layer != nil {
			fonts = layer.writePage(&content, page.Text)
		}
		if native != nil {
			fonts = native.resources(nativeUsed)
		}
		content.WriteString("Q\n")
		s, err := stream("", content.Bytes())
		if err != nil {
			return err
		}
		contents := o.add(s)
		var annotations strings.Builder
		if len(page.Links) > 0 {
			annotations.WriteString("/Annots [")
			for _, link := range page.Links {
				r := link.Rect
				id := o.add([]byte(fmt.Sprintf("<< /Type /Annot /Subtype /Link /Rect [%s %s %s %s] /Border [0 0 0] /A << /S /URI /URI <%X> >> >>", num(r.X), num(page.Height-r.Y-r.H), num(r.X+r.W), num(page.Height-r.Y), []byte(link.Href))))
				fmt.Fprintf(&annotations, "%d 0 R ", id)
			}
			annotations.WriteString("]")
		}
		pageID := o.add([]byte(fmt.Sprintf("<< /Type /Page /Parent %d 0 R /MediaBox [0 0 %s %s] /Resources << /XObject << %s >> /ExtGState << %s >> /Shading << %s >> %s >> /Contents %d 0 R %s >>", pages, num(page.Width), num(page.Height), images.String(), ext.String(), shades.String(), fonts, contents, annotations.String())))
		pageIDs = append(pageIDs, fmt.Sprintf("%d 0 R", pageID))
		pageObjects = append(pageObjects, pageID)
	}
	extra, info := "", ""
	if nativeText {
		info = fmt.Sprintf(" /Info %d 0 R", writeInfo(&o, list.Metadata))
		if id := writeOutlines(&o, list, pageObjects); id != 0 {
			extra += fmt.Sprintf(" /Outlines %d 0 R /PageMode /UseOutlines", id)
		}
		if list.Metadata.Language != "" {
			extra += " /Lang " + pdfString(list.Metadata.Language)
		}
	}
	o.set(catalog, fmt.Sprintf("<< /Type /Catalog /Pages %d 0 R%s >>", pages, extra))
	o.set(pages, fmt.Sprintf("<< /Type /Pages /Count %d /Kids [%s] >>", len(pageIDs), strings.Join(pageIDs, " ")))
	var out bytes.Buffer
	out.WriteString("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n")
	offsets := make([]int, len(o.data)+1)
	for i, data := range o.data {
		offsets[i+1] = out.Len()
		fmt.Fprintf(&out, "%d 0 obj\n", i+1)
		out.Write(data)
		out.WriteString("\nendobj\n")
	}
	xref := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n0000000000 65535 f \n", len(offsets))
	for _, off := range offsets[1:] {
		fmt.Fprintf(&out, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&out, "trailer\n<< /Size %d /Root %d 0 R%s >>\nstartxref\n%d\n%%%%EOF\n", len(offsets), catalog, info, xref)
	_, err := w.Write(out.Bytes())
	return err
}
