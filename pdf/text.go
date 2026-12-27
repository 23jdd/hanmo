package pdf

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"strings"
	"unicode/utf16"

	"github.com/23jdd/Hanmo/paint"
	xfont "golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

// Text is rendered invisibly (mode 3). A bundled font supplies legal PDF
// font resources, while CID widths and ToUnicode encode the exact shaped
// clusters. The actual visible text remains the original vector outlines.
type symbolKey struct {
	text  string
	width float64
}
type fontCode struct {
	bank int
	cid  uint16
}
type textBank struct {
	symbols []symbolKey
	object  int
}
type textLayer struct {
	codes map[symbolKey]fontCode
	banks []textBank
}

func clusterKey(c paint.TextCluster) (symbolKey, bool) {
	if c.Text == "" || c.Size <= 0 || c.Advance < 0 || math.IsNaN(c.Size) || math.IsInf(c.Size, 0) || math.IsNaN(c.Advance) || math.IsInf(c.Advance, 0) {
		return symbolKey{}, false
	}
	width := math.Round(c.Advance/c.Size*1e6) / 1000
	if math.IsNaN(width) || math.IsInf(width, 0) {
		return symbolKey{}, false
	}
	return symbolKey{c.Text, width}, true
}

func newTextLayer(o *objects, list paint.DisplayList) (*textLayer, error) {
	layer := &textLayer{codes: make(map[symbolKey]fontCode)}
	for _, page := range list.Pages {
		for _, c := range page.Text {
			key, ok := clusterKey(c)
			if !ok {
				continue
			}
			if _, exists := layer.codes[key]; exists {
				continue
			}
			if len(layer.banks) == 0 || len(layer.banks[len(layer.banks)-1].symbols) == 65535 {
				layer.banks = append(layer.banks, textBank{})
			}
			bank := len(layer.banks) - 1
			layer.banks[bank].symbols = append(layer.banks[bank].symbols, key)
			layer.codes[key] = fontCode{bank, uint16(len(layer.banks[bank].symbols))}
		}
	}
	if len(layer.banks) == 0 {
		return layer, nil
	}
	// Reuse the same permissively licensed Go font already bundled for
	// shaping; no font discovery or external font files are needed here.
	f, err := sfnt.Parse(goregular.TTF)
	if err != nil {
		return nil, err
	}
	var buf sfnt.Buffer
	glyph, err := f.GlyphIndex(&buf, 'M')
	if err != nil {
		return nil, err
	}
	if glyph == 0 {
		return nil, fmt.Errorf("PDF text layer font lacks placeholder glyph")
	}
	metrics, err := f.Metrics(&buf, fixed.I(1000), xfont.HintingNone)
	if err != nil {
		return nil, err
	}
	bounds, err := f.Bounds(&buf, fixed.I(1000), xfont.HintingNone)
	if err != nil {
		return nil, err
	}
	points := func(v fixed.Int26_6) float64 { return float64(v) / 64 }
	fontName := "GoRegular"
	if name, e := f.Name(&buf, sfnt.NameIDPostScript); e == nil && name != "" {
		// PDF name tokens cannot contain whitespace or delimiter characters.
		valid := true
		for _, ch := range name {
			if ch <= 32 || ch >= 127 || strings.ContainsRune("()<>[]{}/%#", ch) {
				valid = false
				break
			}
		}
		if valid {
			fontName = name
		}
	}
	fontFile, err := stream(fmt.Sprintf("/Length1 %d", len(goregular.TTF)), goregular.TTF)
	if err != nil {
		return nil, err
	}
	fileID := o.add(fontFile)
	descriptor := o.add([]byte(fmt.Sprintf("<< /Type /FontDescriptor /FontName /%s /Flags 32 /FontBBox [%s %s %s %s] /ItalicAngle 0 /Ascent %s /Descent %s /CapHeight %s /StemV 80 /FontFile2 %d 0 R >>", fontName, num(points(bounds.Min.X)), num(-points(bounds.Max.Y)), num(points(bounds.Max.X)), num(-points(bounds.Min.Y)), num(points(metrics.Ascent)), num(-points(metrics.Descent)), num(points(metrics.CapHeight)), fileID)))
	for i := range layer.banks {
		bank := &layer.banks[i]
		var widths strings.Builder
		mapping := make([]byte, 2*(len(bank.symbols)+1))
		for j, symbol := range bank.symbols {
			fmt.Fprintf(&widths, "%s ", num(symbol.width))
			binary.BigEndian.PutUint16(mapping[2*(j+1):], uint16(glyph))
		}
		mapped, err := stream("", mapping)
		if err != nil {
			return nil, err
		}
		mappedID := o.add(mapped)
		unicodeMap, err := stream("", toUnicode(bank.symbols))
		if err != nil {
			return nil, err
		}
		unicodeID := o.add(unicodeMap)
		cidID := o.add([]byte(fmt.Sprintf("<< /Type /Font /Subtype /CIDFontType2 /BaseFont /%s /CIDSystemInfo << /Registry (Adobe) /Ordering (Identity) /Supplement 0 >> /FontDescriptor %d 0 R /DW 1000 /W [1 [%s]] /CIDToGIDMap %d 0 R >>", fontName, descriptor, widths.String(), mappedID)))
		bank.object = o.add([]byte(fmt.Sprintf("<< /Type /Font /Subtype /Type0 /BaseFont /%s /Encoding /Identity-H /DescendantFonts [%d 0 R] /ToUnicode %d 0 R >>", fontName, cidID, unicodeID)))
	}
	return layer, nil
}

func toUnicode(symbols []symbolKey) []byte {
	var b bytes.Buffer
	b.WriteString("/CIDInit /ProcSet findresource begin\n12 dict begin\nbegincmap\n/CIDSystemInfo << /Registry (Adobe) /Ordering (UCS) /Supplement 0 >> def\n/CMapName /HanmoUnicode def\n/CMapType 2 def\n1 begincodespacerange\n<0000> <FFFF>\nendcodespacerange\n")
	for start := 0; start < len(symbols); start += 100 {
		end := min(start+100, len(symbols))
		fmt.Fprintf(&b, "%d beginbfchar\n", end-start)
		for i := start; i < end; i++ {
			fmt.Fprintf(&b, "<%04X> <", i+1)
			for _, u := range utf16.Encode([]rune(symbols[i].text)) {
				fmt.Fprintf(&b, "%04X", u)
			}
			b.WriteString(">\n")
		}
		b.WriteString("endbfchar\n")
	}
	b.WriteString("endcmap\nCMapName currentdict /CMap defineresource pop\nend\nend\n")
	return b.Bytes()
}

func (l *textLayer) writePage(b *bytes.Buffer, clusters []paint.TextCluster) string {
	if len(clusters) == 0 || len(l.banks) == 0 {
		return ""
	}
	used := make([]bool, len(l.banks))
	lastBank, lastSize := -1, 0.0
	b.WriteString("BT\n3 Tr\n")
	for _, c := range clusters {
		key, ok := clusterKey(c)
		if !ok {
			continue
		}
		code, ok := l.codes[key]
		if !ok {
			continue
		}
		used[code.bank] = true
		if code.bank != lastBank || c.Size != lastSize {
			fmt.Fprintf(b, "/HT%d %s Tf\n", code.bank+1, num(c.Size))
			lastBank, lastSize = code.bank, c.Size
		}
		// The outer page transform uses top-left coordinates. Undo the
		// vertical font flip, or rotate the inline axis for vertical text.
		matrix := "1 0 0 -1"
		if c.Vertical {
			matrix = "0 1 1 0"
		}
		fmt.Fprintf(b, "%s %s %s Tm\n<%04X> Tj\n", matrix, num(c.Origin.X), num(c.Origin.Y), code.cid)
	}
	b.WriteString("ET\n")
	var resource strings.Builder
	resource.WriteString("/Font << ")
	for i, yes := range used {
		if yes {
			fmt.Fprintf(&resource, "/HT%d %d 0 R ", i+1, l.banks[i].object)
		}
	}
	resource.WriteString(">>")
	return resource.String()
}
