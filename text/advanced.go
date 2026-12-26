package text

import (
	"fmt"
	"github.com/23jdd/Hanmo/style"
	"github.com/go-text/typesetting/di"
	"github.com/go-text/typesetting/font"
	ot "github.com/go-text/typesetting/font/opentype"
	"github.com/go-text/typesetting/shaping"
	"math"
	"sort"
	"strings"
	"unicode"
)

type variantKey struct {
	font     *font.Font
	settings string
}

func direction(s style.Computed) di.Direction {
	if s.WritingMode == "vertical-rl" || s.WritingMode == "vertical-lr" {
		return di.DirectionTTB
	}
	if s.Direction == "rtl" {
		return di.DirectionRTL
	}
	return di.DirectionLTR
}
func (e *Engine) shape(input shaping.Input, s style.Computed) shaping.Output {
	features := map[string]uint32{}
	switch s.FontVariant {
	case "small-caps":
		features["smcp"] = 1
	case "all-small-caps":
		features["smcp"] = 1
		features["c2sc"] = 1
	}
	switch s.FontKerning {
	case "none":
		features["kern"] = 0
	case "normal":
		features["kern"] = 1
	}
	for k, v := range s.FontFeatures {
		features[k] = v
	}
	keys := make([]string, 0, len(features))
	for k := range features {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	input.FontFeatures = nil
	for _, k := range keys {
		input.FontFeatures = append(input.FontFeatures, shaping.FontFeature{Tag: ot.MustNewTag(k), Value: features[k]})
	}
	if len(s.FontVariations) == 0 {
		return e.shaper.Shape(input)
	}
	keys = keys[:0]
	for k := range s.FontVariations {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var buf strings.Builder
	var vars []font.Variation
	for _, k := range keys {
		v := s.FontVariations[k]
		fmt.Fprintf(&buf, "%s=%g;", k, v)
		vars = append(vars, font.Variation{Tag: ot.MustNewTag(k), Value: v})
	}
	settings := buf.String()
	key := variantKey{input.Face.Font, settings}
	face := e.variants[key]
	if face == nil {
		face = font.NewFace(input.Face.Font)
		face.SetVariations(vars)
		e.variants[key] = face
	}
	input.Face = face
	shaper := e.variantShapers[settings]
	if shaper == nil {
		shaper = &shaping.HarfbuzzShaper{}
		e.variantShapers[settings] = shaper
	}
	return shaper.Shape(input)
}
func transform(s string, mode string) string {
	switch mode {
	case "uppercase":
		return strings.ToUpper(s)
	case "lowercase":
		return strings.ToLower(s)
	case "capitalize":
		first := true
		return strings.Map(func(r rune) rune {
			if unicode.IsLetter(r) || unicode.IsNumber(r) {
				if first {
					r = unicode.ToTitle(r)
				}
				first = false
			} else if !unicode.IsMark(r) {
				first = true
			}
			return r
		}, s)
	}
	return s
}
func containsSoftHyphen(rs []rune) bool {
	for _, r := range rs {
		if r == '\u00ad' {
			return true
		}
	}
	return false
}
func cjk(r rune) bool {
	return unicode.Is(unicode.Han, r) || unicode.Is(unicode.Hiragana, r) || unicode.Is(unicode.Katakana, r) || unicode.Is(unicode.Hangul, r)
}
func asciiLetter(r rune) bool { return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' }
func vowel(r rune) bool       { return strings.ContainsRune("aeiouy", unicode.ToLower(r)) }

// Dictionary-free discretionary hyphenation for longer Latin words. Manual
// soft hyphens are always preferable when exact language rules matter.
func autoHyphenate(s string) string {
	r := []rune(s)
	var b strings.Builder
	for i := 0; i < len(r); {
		if !asciiLetter(r[i]) {
			b.WriteRune(r[i])
			i++
			continue
		}
		start := i
		for i < len(r) && asciiLetter(r[i]) {
			i++
		}
		for j := start; j < i; j++ {
			b.WriteRune(r[j])
			if i-start >= 7 && j-start >= 2 && i-j >= 4 && vowel(r[j]) && !vowel(r[j+1]) && vowel(r[j+2]) {
				b.WriteRune('\u00ad')
			}
		}
	}
	return b.String()
}
func prepareSpans(spans []Span) []Span {
	var out []Span
	space := false
	column := 0
	for _, s := range spans {
		if s.Break {
			out = append(out, s)
			space = false
			column = 0
			continue
		}
		if s.Object != 0 {
			out = append(out, s)
			space = false
			column++
			continue
		}
		v := transform(strings.ReplaceAll(strings.ReplaceAll(s.Text, "\r\n", "\n"), "\r", "\n"), s.Style.TextTransform)
		var b strings.Builder
		previous := rune(0)
		for _, r := range v {
			collapse := s.Style.WhiteSpace == "normal" || s.Style.WhiteSpace == "nowrap" || s.Style.WhiteSpace == "pre-line"
			if r == '\n' && s.Style.WhiteSpace != "normal" && s.Style.WhiteSpace != "nowrap" {
				b.WriteRune(r)
				space = false
				column = 0
				previous = 0
				continue
			}
			if collapse && (r == ' ' || r == '\t' || r == '\n' || r == '\f') {
				if !space {
					b.WriteRune(' ')
					column++
				}
				space = true
				previous = ' '
				continue
			}
			if r == '\t' {
				size := s.Style.TabSize
				if size < 1 {
					size = 4
				}
				n := size - column%size
				b.WriteString(strings.Repeat(" ", n))
				column += n
				previous = ' '
				continue
			}
			if r == '\u00ad' && s.Style.Hyphenation == "none" {
				continue
			}
			if s.Style.WordBreak == "keep-all" && cjk(previous) && cjk(r) {
				b.WriteRune('\u2060')
			}
			b.WriteRune(r)
			space = r == ' '
			previous = r
			column++
		}
		s.Text = b.String()
		if s.Style.Hyphenation == "auto" {
			s.Text = autoHyphenate(s.Text)
		}
		out = append(out, s)
	}
	return out
}
func (e *Engine) shortRuns(value string, s style.Computed, d di.Direction) []Run {
	r := []rune(value)
	e.query(s)
	var runs []Run
	in := shaping.Input{Text: r, RunEnd: len(r), Size: Fixed(s.FontSize), Direction: d}
	for _, part := range e.segmenter.Split(in, e.fonts) {
		runs = append(runs, Run{Output: e.shape(part, s), Style: s, Source: r})
	}
	return runs
}
func (l *Line) reposition() {
	l.Width = 0
	for i := range l.Runs {
		l.Runs[i].X = l.Width
		l.Width += math.Abs(Points(l.Runs[i].Output.Advance))
	}
}
func (l *Line) Justify(width float64) {
	extra := width - l.Width
	if extra <= 0 {
		return
	}
	type location struct{ r, g int }
	var spaces []location
	for i, r := range l.Runs {
		if r.Object != 0 {
			continue
		}
		for j, g := range r.Output.Glyphs {
			idx := g.TextIndex()
			if idx >= 0 && idx < len(r.Source) && r.Source[idx] == ' ' && g.Advance != 0 {
				spaces = append(spaces, location{i, j})
			}
		}
	}
	if len(spaces) == 0 {
		return
	}
	amount := Fixed(extra / float64(len(spaces)))
	for _, p := range spaces {
		o := &l.Runs[p.r].Output
		d := amount
		if o.Direction.IsVertical() {
			d = -d
			o.Glyphs[p.g].YAdvance += d
		} else {
			o.Glyphs[p.g].XAdvance += d
		}
		o.Glyphs[p.g].Advance += d
		o.RecomputeAdvance()
	}
	l.reposition()
}
func (e *Engine) fitLine(l *Line, width float64, base style.Computed, ellipsis bool) error {
	if width <= 0 {
		return fmt.Errorf("no space for text")
	}
	d := direction(base)
	rtl := !d.IsVertical() && base.Direction == "rtl"
	var tail []Run
	reserve := 0.0
	if ellipsis {
		s := base
		if len(l.Runs) > 0 {
			s = l.Runs[len(l.Runs)-1].Style
		}
		tail = e.shortRuns("\u2026", s, d)
		for _, r := range tail {
			reserve += math.Abs(Points(r.Output.Advance))
		}
		if reserve > width {
			tail = nil
			reserve = 0
		}
	}
	for l.Width > width-reserve+.01 && len(l.Runs) > 0 {
		i := len(l.Runs) - 1
		if rtl {
			i = 0
		}
		r := &l.Runs[i]
		g := r.Output.Glyphs
		if len(g) > 0 && r.Object == 0 {
			if rtl {
				cluster := g[0].TextIndex()
				j := 0
				for j < len(g) && g[j].TextIndex() == cluster {
					j++
				}
				r.Output.Glyphs = g[j:]
			} else {
				cluster := g[len(g)-1].TextIndex()
				j := len(g)
				for j > 0 && g[j-1].TextIndex() == cluster {
					j--
				}
				r.Output.Glyphs = g[:j]
			}
			r.Output.RecomputeAdvance()
		} else {
			r.Output.Glyphs = nil
		}
		if len(r.Output.Glyphs) == 0 {
			l.Runs = append(l.Runs[:i], l.Runs[i+1:]...)
		}
		l.reposition()
	}
	if rtl {
		l.Runs = append(tail, l.Runs...)
	} else {
		l.Runs = append(l.Runs, tail...)
	}
	l.reposition()
	return nil
}
