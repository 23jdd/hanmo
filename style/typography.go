package style

import (
	"fmt"
	"image/color"
	"math"
	"strconv"
	"strings"
)

type ComputedShadow struct {
	X, Y, Blur float64
	Color      color.NRGBA
}
type ComputedStroke struct {
	Width float64
	Color color.NRGBA
}
type ComputedGradient struct {
	From, To  color.NRGBA
	Direction string
}

type Typography struct {
	FontStretch                                                                                                          float64
	FontVariant, FontKerning                                                                                             string
	FontFeatures                                                                                                         map[string]uint32
	FontVariations                                                                                                       map[string]float32
	TextDecoration, DecorationStyle                                                                                      string
	DecorationColor                                                                                                      color.NRGBA
	HasDecorationColor                                                                                                   bool
	DecorationThickness, DecorationOffset                                                                                float64
	HasDecorationOffset                                                                                                  bool
	LetterSpacing, WordSpacing, TextIndent, ParagraphSpacing, BaselineShift                                              float64
	TabSize, MaxLines                                                                                                    int
	VerticalAlign, Direction, WritingMode, WhiteSpace, WordBreak, Hyphenation, OverflowWrap, TextOverflow, TextTransform string
	Shadow                                                                                                               *ComputedShadow
	Stroke                                                                                                               *ComputedStroke
	TextFill                                                                                                             *color.NRGBA
	Gradient                                                                                                             *ComputedGradient
	Opacity                                                                                                              float64
	HasOpacity                                                                                                           bool
}

func defaultTypography() Typography {
	return Typography{FontStretch: 1, FontVariant: "normal", FontKerning: "auto", DecorationStyle: "solid", TextDecoration: "none", TabSize: 4, VerticalAlign: "baseline", Direction: "ltr", WritingMode: "horizontal-tb", WhiteSpace: "pre-wrap", WordBreak: "normal", Hyphenation: "manual", OverflowWrap: "break-word", TextOverflow: "clip", TextTransform: "none", Opacity: 1}
}

func (c *Computed) setPercent(name string, v float64) {
	if c.boxPercent == nil {
		c.boxPercent = map[string]float64{}
	}
	c.boxPercent[name] = v
}
func (c *Computed) clearPercent(name string) { delete(c.boxPercent, name) }
func (c *Computed) applyBoxEdges(prefix string, out *Edges, in Insets) error {
	for _, p := range []struct {
		name string
		src  Length
		dst  *float64
	}{{"top", in.Top, &out.Top}, {"right", in.Right, &out.Right}, {"bottom", in.Bottom, &out.Bottom}, {"left", in.Left, &out.Left}} {
		if !p.src.IsSet() {
			continue
		}
		key := prefix + "_" + p.name
		if p.src.Unit == Percent {
			if p.src.Value < 0 {
				return fmt.Errorf("negative inset")
			}
			c.setPercent(key, p.src.Value)
			continue
		}
		c.clearPercent(key)
		v, e := p.src.ResolveWith(c.FontSize, c.RootFontSize, c.FontSize)
		if e != nil || v < 0 || v > 1e6 {
			return fmt.Errorf("invalid inset")
		}
		*p.dst = v
	}
	return nil
}

// ForBox resolves percentages against the available containing dimensions
// without mutating the styled tree. Vertical percentage margins/padding use
// width, as do horizontal margins/padding.
func (c Computed) ForBox(width, height float64) Computed {
	for k, v := range c.boxPercent {
		w, h := v*width/100, v*height/100
		switch k {
		case "width":
			c.Width = w
		case "height":
			c.Height = h
		case "margin_top":
			c.Margin.Top = w
		case "margin_right":
			c.Margin.Right = w
		case "margin_bottom":
			c.Margin.Bottom = w
		case "margin_left":
			c.Margin.Left = w
		case "padding_top":
			c.Padding.Top = w
		case "padding_right":
			c.Padding.Right = w
		case "padding_bottom":
			c.Padding.Bottom = w
		case "padding_left":
			c.Padding.Left = w
		case "gap":
			c.Gap = w
		case "border_width":
			c.BorderWidth = w
		case "top":
			c.Top = h
		case "left":
			c.Left = w
		case "text_indent":
			c.TextIndent = w
		}
	}
	c.boxPercent = nil
	return c
}

func ResolvePageInsets(in Insets, font, width float64) (Edges, error) {
	c := Computed{FontSize: font, RootFontSize: font}
	if err := c.applyBoxEdges("margin", &c.Margin, in); err != nil {
		return Edges{}, err
	}
	return c.ForBox(width, width).Margin, nil
}

func (c *Computed) applyTypography(s Style) error {
	if s.FontStretch != "" {
		stretch := map[string]float64{"ultra-condensed": .5, "extra-condensed": .625, "condensed": .75, "semi-condensed": .875, "normal": 1, "semi-expanded": 1.125, "expanded": 1.25, "extra-expanded": 1.5, "ultra-expanded": 2}
		if v, ok := stretch[s.FontStretch]; ok {
			c.FontStretch = v
		} else {
			n, e := strconv.ParseFloat(strings.TrimSuffix(s.FontStretch, "%"), 64)
			if e != nil || math.IsNaN(n) || n < 50 || n > 200 {
				return fmt.Errorf("invalid font_stretch")
			}
			c.FontStretch = n / 100
		}
	}
	for _, v := range []struct {
		name, src string
		dst       *string
		values    string
	}{
		{"font_variant", s.FontVariant, &c.FontVariant, "normal small-caps all-small-caps"},
		{"font_kerning", s.FontKerning, &c.FontKerning, "auto normal none"},
		{"decoration_style", s.DecorationStyle, &c.DecorationStyle, "solid double dotted dashed wavy"},
		{"vertical_align", s.VerticalAlign, &c.VerticalAlign, "baseline top middle bottom"},
		{"direction", s.Direction, &c.Direction, "ltr rtl"},
		{"writing_mode", s.WritingMode, &c.WritingMode, "horizontal-tb vertical-rl vertical-lr"},
		{"white_space", s.WhiteSpace, &c.WhiteSpace, "normal nowrap pre pre-wrap pre-line"},
		{"word_break", s.WordBreak, &c.WordBreak, "normal break-all keep-all"},
		{"hyphenation", s.Hyphenation, &c.Hyphenation, "none manual auto"},
		{"overflow_wrap", s.OverflowWrap, &c.OverflowWrap, "normal break-word anywhere"},
		{"text_overflow", s.TextOverflow, &c.TextOverflow, "clip ellipsis"},
		{"text_transform", s.TextTransform, &c.TextTransform, "none uppercase lowercase capitalize"},
	} {
		if v.src == "" {
			continue
		}
		if !strings.Contains(" "+v.values+" ", " "+v.src+" ") {
			return fmt.Errorf("invalid %s %q", v.name, v.src)
		}
		*v.dst = v.src
	}
	if s.TextDecoration != "" {
		for _, v := range strings.Fields(s.TextDecoration) {
			switch v {
			case "none", "underline", "overline", "line-through", "highlight":
			default:
				return fmt.Errorf("unknown text decoration %q", v)
			}
		}
		c.TextDecoration = s.TextDecoration
	}
	if s.DecorationColor != "" {
		col, e := ParseColor(s.DecorationColor)
		if e != nil {
			return e
		}
		c.DecorationColor = col
		c.HasDecorationColor = true
	}
	length := func(l Length) (float64, error) {
		v, e := l.ResolveWith(c.FontSize, c.RootFontSize, c.FontSize)
		if e != nil || math.Abs(v) > 1e6 {
			return 0, fmt.Errorf("invalid length")
		}
		return v, nil
	}
	for _, p := range []struct {
		name     string
		src      Length
		dst      *float64
		negative bool
	}{
		{"decoration_thickness", s.DecorationThickness, &c.DecorationThickness, false}, {"decoration_offset", s.DecorationOffset, &c.DecorationOffset, true},
		{"letter_spacing", s.LetterSpacing, &c.LetterSpacing, true}, {"word_spacing", s.WordSpacing, &c.WordSpacing, true}, {"text_indent", s.TextIndent, &c.TextIndent, false},
		{"paragraph_spacing", s.ParagraphSpacing, &c.ParagraphSpacing, false}, {"baseline_shift", s.BaselineShift, &c.BaselineShift, true},
	} {
		if !p.src.IsSet() {
			continue
		}
		if p.name == "text_indent" && p.src.Unit == Percent {
			if p.src.Value < 0 {
				return fmt.Errorf("negative text_indent")
			}
			c.setPercent(p.name, p.src.Value)
			continue
		}
		c.clearPercent(p.name)
		v, e := length(p.src)
		if e != nil || (!p.negative && v < 0) {
			return fmt.Errorf("invalid %s", p.name)
		}
		// Baseline shifts compose through nested inline elements.
		if p.name == "baseline_shift" {
			*p.dst += v
		} else {
			*p.dst = v
		}
		if p.name == "decoration_offset" {
			c.HasDecorationOffset = true
		}
	}
	if s.TabSize != nil {
		if *s.TabSize < 1 || *s.TabSize > 64 {
			return fmt.Errorf("tab_size must be 1..64")
		}
		c.TabSize = *s.TabSize
	}
	if s.MaxLines != nil {
		if *s.MaxLines < 0 || *s.MaxLines > 100000 {
			return fmt.Errorf("invalid max_lines")
		}
		c.MaxLines = *s.MaxLines
	}
	if s.FontFeatures != nil {
		c.FontFeatures = s.FontFeatures
		for k := range s.FontFeatures {
			if !tag(k) {
				return fmt.Errorf("invalid OpenType feature %q", k)
			}
		}
	}
	if s.FontVariations != nil {
		c.FontVariations = s.FontVariations
		for k, v := range s.FontVariations {
			if !tag(k) || math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
				return fmt.Errorf("invalid variation %q", k)
			}
		}
	}
	if s.TextShadow != nil {
		sh := s.TextShadow
		get := func(l Length) (float64, error) {
			if !l.IsSet() {
				return 0, nil
			}
			return length(l)
		}
		x, e := get(sh.X)
		if e != nil {
			return e
		}
		y, e := get(sh.Y)
		if e != nil {
			return e
		}
		blur, e := get(sh.Blur)
		if e != nil || blur < 0 || blur > 100 {
			return fmt.Errorf("invalid shadow blur")
		}
		col := color.NRGBA{A: 100}
		if sh.Color != "" {
			col, e = ParseColor(sh.Color)
			if e != nil {
				return e
			}
		}
		c.Shadow = &ComputedShadow{x, y, blur, col}
	}
	if s.TextStroke != nil {
		v, e := length(s.TextStroke.Width)
		if e != nil || v < 0 {
			return fmt.Errorf("invalid text stroke width")
		}
		col := c.Color
		if s.TextStroke.Color != "" {
			col, e = ParseColor(s.TextStroke.Color)
			if e != nil {
				return e
			}
		}
		c.Stroke = &ComputedStroke{v, col}
	}
	if s.TextFill != "" {
		col, e := ParseColor(s.TextFill)
		if e != nil {
			return e
		}
		c.TextFill = &col
		c.Gradient = nil
	}
	if s.TextGradient != nil {
		a, e := ParseColor(s.TextGradient.From)
		if e != nil {
			return e
		}
		b, e := ParseColor(s.TextGradient.To)
		if e != nil {
			return e
		}
		if a.A != b.A {
			return fmt.Errorf("gradient stops must have the same alpha")
		}
		dir := s.TextGradient.Direction
		if dir == "" {
			dir = "horizontal"
		}
		if dir != "horizontal" && dir != "vertical" {
			return fmt.Errorf("invalid gradient direction")
		}
		c.Gradient = &ComputedGradient{a, b, dir}
		c.TextFill = nil
	}
	if s.Opacity != nil {
		if math.IsNaN(*s.Opacity) || *s.Opacity < 0 || *s.Opacity > 1 {
			return fmt.Errorf("opacity must be 0..1")
		}
		if !c.HasOpacity {
			c.Opacity = 1
		}
		c.Opacity *= *s.Opacity
		c.HasOpacity = true
	}
	return nil
}
func tag(s string) bool {
	if len(s) != 4 {
		return false
	}
	for _, r := range s {
		if r < 32 || r > 126 {
			return false
		}
	}
	return true
}
func (c Computed) WithOpacity(col color.NRGBA) color.NRGBA {
	if c.HasOpacity {
		col.A = uint8(math.Round(float64(col.A) * c.Opacity))
	}
	return col
}
