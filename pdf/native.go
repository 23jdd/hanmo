package pdf

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"strings"
	"unicode/utf16"

	"github.com/23jdd/Hanmo/paint"
	"github.com/go-text/typesetting/font"
	ot "github.com/go-text/typesetting/font/opentype"
	"github.com/go-text/typesetting/font/opentype/tables"
	xfont "golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

type nativeKey struct {
	gid   font.GID
	text  string
	width float64
}
type nativeSymbol struct {
	nativeKey
	outline paint.Path
}
type nativeCode struct {
	bank *nativeBank
	cid  int
}
type nativeBank struct {
	index, object int
	symbols       []nativeSymbol
}
type nativeFont struct {
	face       *font.Face
	name       string
	descriptor int // zero for a Type 3 font
	codes      map[nativeKey]nativeCode
	banks      []*nativeBank
}
type nativeLayer struct {
	fonts map[*font.Face]*nativeFont
	banks []*nativeBank
}

func glyphKey(run *paint.NativeText, c paint.NativeCluster, i int) nativeKey {
	g := c.Glyphs[i]
	value := ""
	if i == 0 {
		value = c.Text
	}
	return nativeKey{g.ID, value, math.Round(g.Advance/run.Size*1e6) / 1000}
}

func newNativeLayer(o *objects, list paint.DisplayList, embedFonts bool) (*nativeLayer, error) {
	l := &nativeLayer{fonts: make(map[*font.Face]*nativeFont)}
	var fonts []*nativeFont
	for _, page := range list.Pages {
		for _, cmd := range page.Commands {
			run := cmd.Native
			if run == nil || run.Face == nil || run.Size <= 0 {
				continue
			}
			f := l.fonts[run.Face]
			if f == nil {
				f = &nativeFont{face: run.Face, codes: make(map[nativeKey]nativeCode)}
				if embedFonts {
					data, err := staticFont(run.Location)
					if err != nil {
						return nil, err
					}
					if len(data) > 0 {
						f.name, f.descriptor, err = embeddedDescriptor(o, data)
						if err != nil {
							return nil, err
						}
					}
				} else {
					var err error
					f.name, f.descriptor, err = referenceDescriptor(o, run)
					if err != nil {
						return nil, err
					}
				}
				l.fonts[run.Face] = f
				fonts = append(fonts, f)
			}
			limit := 65535
			if f.descriptor == 0 {
				limit = 255
			}
			for _, c := range run.Clusters {
				for i, g := range c.Glyphs {
					key := glyphKey(run, c, i)
					if _, ok := f.codes[key]; ok {
						continue
					}
					if len(f.banks) == 0 || len(f.banks[len(f.banks)-1].symbols) == limit {
						bank := &nativeBank{index: len(l.banks) + 1}
						l.banks = append(l.banks, bank)
						f.banks = append(f.banks, bank)
					}
					bank := f.banks[len(f.banks)-1]
					bank.symbols = append(bank.symbols, nativeSymbol{key, g.Outline})
					f.codes[key] = nativeCode{bank, len(bank.symbols)}
				}
			}
		}
	}
	for _, f := range fonts {
		for _, b := range f.banks {
			if err := f.writeBank(o, b); err != nil {
				return nil, err
			}
		}
	}
	return l, nil
}

// pdfName escapes a font's actual PostScript name as a PDF name token.
func pdfName(name string) string {
	var escaped strings.Builder
	for _, c := range []byte(name) {
		if c <= 32 || c >= 127 || strings.ContainsRune("()<>[]{}/%#", rune(c)) {
			fmt.Fprintf(&escaped, "#%02X", c)
		} else {
			escaped.WriteByte(c)
		}
	}
	return escaped.String()
}

// referenceDescriptor reads only descriptive font tables, never serializing
// the font program or outlines. The reader resolves the font by PostScript
// name and may substitute a different installed font.
func referenceDescriptor(o *objects, run *paint.NativeText) (string, int, error) {
	face := run.Face
	desc := face.Font.Describe()
	name := desc.Family
	scale := 1000 / float64(face.Upem())
	x0, y0, x1, y1 := -1000.0, -1000.0, 2000.0, 2000.0
	angle, flags := 0.0, 4
	l, closeFont, err := openFont(run.Location)
	if err != nil {
		// The face is already loaded; a missing original font file does
		// not prevent a non-embedded export.
		l = nil
	}
	defer closeFont()
	if l != nil {
		if data, err := l.RawTable(ot.MustNewTag("name")); err == nil {
			if names, _, err := tables.ParseName(data); err == nil {
				if ps := names.Name(tables.NameID(6)); ps != "" {
					name = ps
				}
			}
		}
		if data, err := l.RawTable(ot.MustNewTag("head")); err == nil && len(data) >= 44 {
			metric := func(off int) float64 {
				return float64(int16(binary.BigEndian.Uint16(data[off:]))) * scale
			}
			x0, y0, x1, y1 = metric(36), metric(38), metric(40), metric(42)
		}
		if data, err := l.RawTable(ot.MustNewTag("post")); err == nil && len(data) >= 16 {
			angle = float64(int32(binary.BigEndian.Uint32(data[4:]))) / 65536
			if binary.BigEndian.Uint32(data[12:]) != 0 {
				flags |= 1 // FixedPitch
			}
		}
	}
	if angle != 0 {
		flags |= 64 // Italic
	}
	if name == "" {
		name = "Helvetica"
	}
	name = pdfName(name)
	asc, dsc := 800.0, -200.0
	if ext, ok := face.FontHExtents(); ok {
		asc, dsc = float64(ext.Ascender)*scale, float64(ext.Descender)*scale
	}
	weight := float64(desc.Aspect.Weight)
	if weight < 100 || weight > 900 {
		weight = 400
	}
	descriptor := o.add([]byte(fmt.Sprintf("<< /Type /FontDescriptor /FontName /%s /FontWeight %s /Flags %d /FontBBox [%s %s %s %s] /ItalicAngle %s /Ascent %s /Descent %s /CapHeight %s /StemV 80 >>", name, num(weight), flags, num(x0), num(y0), num(x1), num(y1), num(angle), num(asc), num(dsc), num(asc))))
	return name, descriptor, nil
}

func embeddedDescriptor(o *objects, data []byte) (string, int, error) {
	f, err := sfnt.Parse(data)
	if err != nil {
		return "", 0, err
	}
	var buf sfnt.Buffer
	metrics, err := f.Metrics(&buf, fixed.I(1000), xfont.HintingNone)
	if err != nil {
		return "", 0, err
	}
	bounds, err := f.Bounds(&buf, fixed.I(1000), xfont.HintingNone)
	if err != nil {
		return "", 0, err
	}
	name, err := f.Name(&buf, sfnt.NameIDPostScript)
	if err != nil || name == "" {
		name = fmt.Sprintf("HanmoFont%d", len(o.data)+1)
	}
	name = pdfName(name)
	file, err := stream(fmt.Sprintf("/Length1 %d", len(data)), data)
	if err != nil {
		return "", 0, err
	}
	fileID := o.add(file)
	p := func(v fixed.Int26_6) float64 { return float64(v) / 64 }
	descriptor := o.add([]byte(fmt.Sprintf("<< /Type /FontDescriptor /FontName /%s /Flags 4 /FontBBox [%s %s %s %s] /ItalicAngle 0 /Ascent %s /Descent %s /CapHeight %s /StemV 80 /FontFile2 %d 0 R >>", name, num(p(bounds.Min.X)), num(-p(bounds.Max.Y)), num(p(bounds.Max.X)), num(-p(bounds.Min.Y)), num(p(metrics.Ascent)), num(-p(metrics.Descent)), num(p(metrics.CapHeight)), fileID)))
	return name, descriptor, nil
}

func (f *nativeFont) writeBank(o *objects, b *nativeBank) error {
	type3 := f.descriptor == 0
	u, err := stream("", nativeUnicode(b.symbols, type3))
	if err != nil {
		return err
	}
	uid := o.add(u)
	var widths strings.Builder
	for _, s := range b.symbols {
		fmt.Fprintf(&widths, "%s ", num(s.width))
	}
	if !type3 {
		mapping := make([]byte, 2*(len(b.symbols)+1))
		for i, s := range b.symbols {
			if s.gid > 65535 {
				return fmt.Errorf("invalid TrueType glyph %d", s.gid)
			}
			binary.BigEndian.PutUint16(mapping[2*(i+1):], uint16(s.gid))
		}
		m, err := stream("", mapping)
		if err != nil {
			return err
		}
		mid := o.add(m)
		cid := o.add([]byte(fmt.Sprintf("<< /Type /Font /Subtype /CIDFontType2 /BaseFont /%s /CIDSystemInfo << /Registry (Adobe) /Ordering (Identity) /Supplement 0 >> /FontDescriptor %d 0 R /DW 1000 /W [1 [%s]] /CIDToGIDMap %d 0 R >>", f.name, f.descriptor, widths.String(), mid)))
		b.object = o.add([]byte(fmt.Sprintf("<< /Type /Font /Subtype /Type0 /BaseFont /%s /Encoding /Identity-H /DescendantFonts [%d 0 R] /ToUnicode %d 0 R >>", f.name, cid, uid)))
		return nil
	}
	// Type 3 text is painted by the PDF text operator itself, using the
	// exact shaped outlines (also works for non-default variable instances).
	var procs, names strings.Builder
	scale := 1000 / float64(f.face.Upem())
	var x0, y0, x1, y1 float64
	for i, s := range b.symbols {
		var glyph bytes.Buffer
		fmt.Fprintf(&glyph, "%s 0 d0\n", num(s.width))
		outline := s.outline.Transform(scale, scale, 0, 0)
		for _, segment := range outline.Segments {
			for _, p := range segment.Points {
				x0 = min(x0, p.X)
				y0 = min(y0, p.Y)
				x1 = max(x1, p.X)
				y1 = max(y1, p.Y)
			}
		}
		if len(outline.Segments) > 0 {
			path(&glyph, outline)
			glyph.WriteString("f\n")
		}
		data, err := stream("", glyph.Bytes())
		if err != nil {
			return err
		}
		fmt.Fprintf(&procs, "/g%d %d 0 R ", i+1, o.add(data))
		fmt.Fprintf(&names, "/g%d ", i+1)
	}
	b.object = o.add([]byte(fmt.Sprintf("<< /Type /Font /Subtype /Type3 /FontBBox [%s %s %s %s] /FontMatrix [0.001 0 0 0.001 0 0] /CharProcs << %s >> /Encoding << /Type /Encoding /Differences [1 %s] >> /FirstChar 1 /LastChar %d /Widths [%s] /Resources << >> /ToUnicode %d 0 R >>", num(x0), num(y0), num(x1), num(y1), procs.String(), names.String(), len(b.symbols), widths.String(), uid)))
	return nil
}

func nativeUnicode(symbols []nativeSymbol, type3 bool) []byte {
	var b bytes.Buffer
	b.WriteString("/CIDInit /ProcSet findresource begin\n12 dict begin\nbegincmap\n/CIDSystemInfo << /Registry (Adobe) /Ordering (UCS) /Supplement 0 >> def\n/CMapName /HanmoNativeUnicode def\n/CMapType 2 def\n1 begincodespacerange\n")
	digits := 4
	if type3 {
		b.WriteString("<00> <FF>\n")
		digits = 2
	} else {
		b.WriteString("<0000> <FFFF>\n")
	}
	b.WriteString("endcodespacerange\n")
	var lines []string
	for i, s := range symbols {
		if s.text == "" {
			continue
		}
		var value strings.Builder
		for _, u := range utf16.Encode([]rune(s.text)) {
			fmt.Fprintf(&value, "%04X", u)
		}
		lines = append(lines, fmt.Sprintf("<%0*X> <%s>\n", digits, i+1, value.String()))
	}
	for i := 0; i < len(lines); i += 100 {
		j := min(i+100, len(lines))
		fmt.Fprintf(&b, "%d beginbfchar\n", j-i)
		for _, line := range lines[i:j] {
			b.WriteString(line)
		}
		b.WriteString("endbfchar\n")
	}
	b.WriteString("endcmap\nCMapName currentdict /CMap defineresource pop\nend\nend\n")
	return b.Bytes()
}

func (l *nativeLayer) writeRun(b *bytes.Buffer, run *paint.NativeText, used map[int]bool, mode int) {
	f := l.fonts[run.Face]
	if f == nil || len(f.banks) == 0 {
		return
	}
	fmt.Fprintf(b, "BT\n%d Tr\n", mode)
	last := 0
	digits := 4
	if f.descriptor == 0 {
		digits = 2
	}
	for _, c := range run.Clusters {
		actual := len(c.Glyphs) > 1 && c.Text != ""
		if actual {
			fmt.Fprintf(b, "/Span << /ActualText %s >> BDC\n", pdfString(c.Text))
		}
		for i, g := range c.Glyphs {
			code, ok := f.codes[glyphKey(run, c, i)]
			if !ok {
				continue
			}
			used[code.bank.index] = true
			if last != code.bank.index {
				last = code.bank.index
				fmt.Fprintf(b, "/NT%d %s Tf\n", last, num(run.Size))
			}
			matrix := "1 0 0 -1"
			if g.Sideways {
				matrix = "0 1 1 0"
			}
			fmt.Fprintf(b, "%s %s %s Tm\n<%0*X> Tj\n", matrix, num(g.Origin.X), num(g.Origin.Y), digits, code.cid)
		}
		if actual {
			b.WriteString("EMC\n")
		}
	}
	b.WriteString("ET\n")
}

func (l *nativeLayer) resources(used map[int]bool) string {
	var b strings.Builder
	b.WriteString("/Font << ")
	for _, bank := range l.banks {
		if used[bank.index] {
			fmt.Fprintf(&b, "/NT%d %d 0 R ", bank.index, bank.object)
		}
	}
	b.WriteString(">>")
	return b.String()
}
