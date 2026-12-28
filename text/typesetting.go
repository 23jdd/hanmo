// Package text performs font matching, shaping, and Unicode line wrapping.
package text

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/23jdd/Hanmo/style"

	"github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/fontscan"
	"github.com/go-text/typesetting/shaping"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gobolditalic"
	"golang.org/x/image/font/gofont/goitalic"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/gomonobold"
	"golang.org/x/image/font/gofont/gomonobolditalic"
	"golang.org/x/image/font/gofont/gomonoitalic"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/math/fixed"
)

// Engine is intended to be reused for a document or a serial rendering session.
// FontMap and HarfbuzzShaper maintain internal font and rune caches.
type Engine struct {
	fonts          *fontscan.FontMap
	shaper         shaping.HarfbuzzShaper
	segmenter      shaping.Segmenter
	current        string
	Warnings       []string
	variants       map[variantKey]*font.Face
	variantShapers map[string]*shaping.HarfbuzzShaper
}

func New(systemFonts bool) (*Engine, error) {
	e := &Engine{fonts: fontscan.NewFontMap(log.New(io.Discard, "", 0)), variants: make(map[variantKey]*font.Face), variantShapers: make(map[string]*shaping.HarfbuzzShaper)}
	if systemFonts {
		cache := filepath.Join(os.TempDir(), "hanmo-font-cache")
		if err := os.MkdirAll(cache, 0700); err != nil {
			return nil, err
		}
		if err := e.fonts.UseSystemFonts(cache); err != nil {
			e.Warnings = append(e.Warnings, "system font discovery: "+err.Error())
		}
	}
	for i, data := range [][]byte{goregular.TTF, gobold.TTF, goitalic.TTF, gobolditalic.TTF} {
		if err := e.fonts.AddFont(bytes.NewReader(data), fmt.Sprintf("hanmo-go-%d", i), "Go"); err != nil {
			return nil, err
		}
	}
	for i, data := range [][]byte{gomono.TTF, gomonobold.TTF, gomonoitalic.TTF, gomonobolditalic.TTF} {
		if err := e.fonts.AddFont(bytes.NewReader(data), fmt.Sprintf("hanmo-mono-%d", i), "Go Mono"); err != nil {
			return nil, err
		}
	}
	return e, nil
}

// AddFont makes a TTF/OTF/TTC resource available for fallback and matching.
func (e *Engine) AddFont(path, family string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	e.current = ""
	return e.fonts.AddFont(file, path, family)
}

func (e *Engine) query(s style.Computed) {
	key := s.FontFamily + "\x00" + s.FontWeight + "\x00" + s.FontStyle + fmt.Sprint(s.FontStretch)
	if key == e.current {
		return
	}
	e.current = key
	aspect := font.Aspect{Style: font.StyleNormal, Weight: font.WeightNormal, Stretch: font.StretchNormal}
	if s.FontStretch > 0 {
		aspect.Stretch = font.Stretch(s.FontStretch)
	}
	if s.FontStyle == "italic" || s.FontStyle == "oblique" {
		aspect.Style = font.StyleItalic
	}
	if s.FontWeight == "bold" {
		aspect.Weight = font.WeightBold
	} else if n, err := strconv.Atoi(s.FontWeight); err == nil {
		aspect.Weight = font.Weight(n)
	}
	families := strings.Split(s.FontFamily, ",")
	for i := range families {
		families[i] = strings.TrimSpace(families[i])
	}
	for _, f := range families {
		if f == "monospace" {
			families = append(families, "Go Mono")
			break
		}
	}
	families = append(families, "Go")
	e.fonts.SetQuery(fontscan.Query{Families: families, Aspect: aspect})
}

// AttachmentMetrics represents the measured advance and baseline metrics of
// an indivisible inline object. Unlike an image, a text field has descent and gap.
type AttachmentMetrics struct {
	Advance, Ascent, Descent, Gap float64
}

// Span is text with its computed style or one atomic inline attachment,
// represented as a U+FFFC glyph with supplied image dimensions or metrics.
type Span struct {
	Metrics       *AttachmentMetrics
	Href          string
	Text          string
	Style         style.Computed
	Object        int // zero is not an attachment
	Width, Height float64
	Break         bool
}
type Run struct {
	Href   string
	Output shaping.Output
	Style  style.Computed
	Object int
	X      float64
	Source []rune
}
type Line struct {
	Runs                           []Run
	Width, Ascent, Descent, Height float64
	Indent                         float64
	Last                           bool
}

func Points(v fixed.Int26_6) float64 { return float64(v) / 64 }
func Fixed(v float64) fixed.Int26_6  { return fixed.Int26_6(math.Round(v * 64)) }

// Wrap shapes whole style runs with paragraph context, then uses the
// go-text UAX#14 line wrapper to split glyph clusters and assign visual order.
// Explicit newlines are handled separately to preserve empty lines.
func (e *Engine) Wrap(spans []Span, width float64, base style.Computed) ([]Line, error) {
	if width <= 0 || width > 1e6 {
		return nil, fmt.Errorf("invalid text width %.2f", width)
	}
	var lines []Line
	var group []Span
	flush := func() error {
		indent := 0.0
		if len(lines) == 0 {
			indent = base.TextIndent
		}
		out, err := e.wrapGroup(group, width, base, indent)
		if err != nil {
			return err
		}
		lines = append(lines, out...)
		group = nil
		return nil
	}
	for _, span := range prepareSpans(spans) {
		if span.Break {
			if err := flush(); err != nil {
				return nil, err
			}
			continue
		}
		if span.Object != 0 {
			group = append(group, span)
			continue
		}
		parts := strings.Split(strings.ReplaceAll(strings.ReplaceAll(span.Text, "\r\n", "\n"), "\r", "\n"), "\n")
		for i, p := range parts {
			if i > 0 {
				if err := flush(); err != nil {
					return nil, err
				}
			}
			if p != "" {
				s := span
				s.Text = p
				group = append(group, s)
			}
		}
	}
	if err := flush(); err != nil {
		return nil, err
	}
	truncated := base.MaxLines > 0 && len(lines) > base.MaxLines
	if truncated {
		lines = lines[:base.MaxLines]
	}
	for i := range lines {
		l := &lines[i]
		available := width - l.Indent
		overflow := l.Width > available+.05
		if overflow || truncated && i == len(lines)-1 {
			if err := e.fitLine(l, available, base, base.TextOverflow == "ellipsis"); err != nil {
				return nil, err
			}
			l.Last = true
		}
		if base.TextAlign == "justify" && !l.Last {
			l.Justify(available)
		}
	}
	return lines, nil
}

func (e *Engine) wrapGroup(spans []Span, width float64, base style.Computed, indent float64) ([]Line, error) {
	dir := direction(base)
	type spanRange struct {
		start, end int
		span       Span
	}
	var runes []rune
	var ranges []spanRange
	for _, s := range spans {
		start := len(runes)
		if s.Object != 0 {
			runes = append(runes, '\ufffc')
		} else {
			runes = append(runes, []rune(s.Text)...)
		}
		if len(runes) > start {
			ranges = append(ranges, spanRange{start, len(runes), s})
		}
	}
	if len(runes) == 0 {
		// Use the default face's actual metrics for blank lines.
		e.query(base)
		f := e.fonts.ResolveFace('M')
		out := e.shape(shaping.Input{Text: []rune{'M'}, RunEnd: 1, Direction: dir, Face: f, Size: Fixed(base.FontSize)}, base)
		a, d := Points(out.LineBounds.Ascent), -Points(out.LineBounds.Descent)
		h := math.Max(a+d+math.Max(0, Points(out.LineBounds.Gap)), base.LineHeight)
		return []Line{{Ascent: a, Descent: d, Height: h, Indent: indent, Last: true}}, nil
	}
	var outputs []shaping.Output
	for _, r := range ranges {
		s := r.span
		if s.Object != 0 {
			a, h := Fixed(s.Width), Fixed(s.Height)
			var descent, gap fixed.Int26_6
			if s.Metrics != nil {
				a = Fixed(s.Metrics.Advance)
				h, descent, gap = Fixed(s.Metrics.Ascent), Fixed(s.Metrics.Descent), Fixed(s.Metrics.Gap)
				if dir.IsVertical() {
					a = -a
				}
			} else if dir.IsVertical() {
				a, h = -h, a
			}
			bounds := shaping.Bounds{Ascent: h, Descent: -descent, Gap: gap}
			o := shaping.Output{Advance: a, Direction: dir, Size: Fixed(s.Style.FontSize), LineBounds: bounds, GlyphBounds: bounds, Glyphs: []shaping.Glyph{{Advance: a, XAdvance: a, Width: a, Height: -(h + descent), YBearing: h, ClusterIndex: r.start, RuneCount: 1, GlyphCount: 1}}}
			o.Runes.Offset = r.start
			o.Runes.Count = 1
			outputs = append(outputs, o)
			continue
		}
		e.query(s.Style)
		input := shaping.Input{Text: runes, RunStart: r.start, RunEnd: r.end, Direction: dir, Size: Fixed(s.Style.FontSize)}
		for _, part := range e.segmenter.Split(input, e.fonts) {
			o := e.shape(part, s.Style)
			sign := 1.0
			if dir.IsVertical() {
				sign = -1
			}
			if s.Style.WordSpacing != 0 {
				o.AddWordSpacing(runes, Fixed(sign*s.Style.WordSpacing))
			}
			if s.Style.LetterSpacing != 0 {
				o.AddLetterSpacing(Fixed(sign*s.Style.LetterSpacing), part.RunStart == 0, part.RunEnd == len(runes))
			}
			outputs = append(outputs, o)
		}
	}
	policy := shaping.WhenNecessary
	if base.WordBreak == "break-all" || base.OverflowWrap == "anywhere" {
		policy = shaping.Always
	} else if base.WordBreak == "keep-all" || base.OverflowWrap == "normal" {
		policy = shaping.Never
	}
	config := shaping.WrapConfig{Direction: dir, BreakPolicy: policy, DisableTrailingWhitespaceTrim: base.WhiteSpace == "pre"}
	// The wrapper measures positive inline distances, while HarfBuzz uses
	// negative advances on the top-to-bottom axis.
	if dir.IsVertical() {
		for i := range outputs {
			for j := range outputs[i].Glyphs {
				outputs[i].Glyphs[j].Advance = -outputs[i].Glyphs[j].Advance
			}
			outputs[i].RecomputeAdvance()
		}
	}
	var wrapper shaping.LineWrapper
	wrapper.Prepare(config, runes, shaping.NewSliceIterator(outputs))
	var lines []Line
	lastOffset := -1
	for {
		lineIndent := 0.0
		if len(lines) == 0 {
			lineIndent = indent
		}
		space := width - lineIndent
		if base.WhiteSpace == "nowrap" || base.WhiteSpace == "pre" {
			space = 1e6
		}
		if space <= 0 {
			return nil, fmt.Errorf("text indent leaves no line space")
		}
		// Reserve a small advance for a discretionary hyphen.
		if containsSoftHyphen(runes) && space < 1e6 {
			space = math.Max(1, space-base.FontSize*.5)
		}
		wrapped, done := wrapper.WrapNextLineF(Fixed(space))
		group := append(shaping.Line(nil), wrapped.Line...)
		if len(group) == 0 {
			if done {
				break
			}
			return nil, fmt.Errorf("line wrapper produced no progress")
		}
		if wrapped.NextLine == lastOffset && !done {
			return nil, fmt.Errorf("line wrapper did not advance")
		}
		lastOffset = wrapped.NextLine
		if dir.IsVertical() {
			// Upright and sideways direction flags must not reverse the order
			// of vertical font/script runs. Their reading order is top-to-bottom.
			sort.SliceStable(group, func(i, j int) bool { return group[i].Runes.Offset < group[j].Runes.Offset })
			for i := range group {
				group[i].Glyphs = append([]shaping.Glyph(nil), group[i].Glyphs...)
			}
			group.AdjustBaselines()
		} else {
			sort.SliceStable(group, func(i, j int) bool { return group[i].VisualIndex < group[j].VisualIndex })
		}
		line := Line{Indent: lineIndent, Last: done}
		gap := 0.0
		for _, o := range group {
			o.Glyphs = append([]shaping.Glyph(nil), o.Glyphs...)
			if dir.IsVertical() {
				for j := range o.Glyphs {
					o.Glyphs[j].Advance = -o.Glyphs[j].Advance
				}
				o.RecomputeAdvance()
			}
			index := sort.Search(len(ranges), func(i int) bool { return ranges[i].end > o.Runes.Offset })
			if index == len(ranges) {
				return nil, fmt.Errorf("invalid shaped run offset")
			}
			s := ranges[index].span
			if len(o.Glyphs) == 0 {
				continue
			}
			line.Runs = append(line.Runs, Run{Href: s.Href, Output: o, Style: s.Style, Object: s.Object, X: line.Width, Source: runes})
			line.Width += math.Abs(Points(o.Advance))
			shift := s.Style.BaselineShift
			line.Ascent = math.Max(line.Ascent, math.Max(Points(o.LineBounds.Ascent), Points(o.GlyphBounds.Ascent))+shift)
			line.Descent = math.Max(line.Descent, math.Max(-Points(o.LineBounds.Descent), -Points(o.GlyphBounds.Descent))-shift)
			gap = math.Max(gap, math.Max(0, Points(o.LineBounds.Gap)))
			line.Height = math.Max(line.Height, s.Style.LineHeight)
			if dir.IsVertical() {
				line.Height = math.Max(line.Height, s.Style.FontSize*1.25)
			}
		}
		line.Height = math.Max(line.Height, line.Ascent+line.Descent+gap)
		if line.Height <= 0 {
			line.Height = base.FontSize
		}
		if !done && wrapped.NextLine > 0 && wrapped.NextLine <= len(runes) && runes[wrapped.NextLine-1] == '\u00ad' {
			s := base
			if len(line.Runs) > 0 {
				s = line.Runs[len(line.Runs)-1].Style
			}
			r := e.shortRuns("-", s, dir)
			if len(line.Runs) > 0 {
				for i := range r {
					r[i].Href = line.Runs[len(line.Runs)-1].Href
				}
			}
			line.Runs = append(line.Runs, r...)
			line.reposition()
		}
		lines = append(lines, line)
		if done {
			break
		}
	}
	return lines, nil
}
