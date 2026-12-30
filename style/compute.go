package style

import (
	"fmt"
	"image/color"
	"strconv"
	"strings"
)

type Edges struct{ Top, Right, Bottom, Left float64 }

func (e Edges) Horizontal() float64 { return e.Left + e.Right }
func (e Edges) Vertical() float64   { return e.Top + e.Bottom }

// Computed values use document points, with dimensions separate from auto.
type Computed struct {
	ZIndex                                       int
	ObjectFit                                    string
	FontFamily, FontWeight, FontStyle, TextAlign string
	FontSize, LineHeight                         float64
	Color, Background, BorderColor               color.NRGBA
	Width, Height                                float64
	HasWidth, HasHeight                          bool
	WidthFr, HeightFr                            float64
	AlignItems, AlignSelf                        string
	Margin, Padding                              Edges
	Gap, BorderWidth, Left, Top                  float64
	Typography
	RootFontSize float64
	boxPercent   map[string]float64
}

func Default() Computed {
	return Computed{ObjectFit: "fill", FontFamily: "sans-serif", FontWeight: "normal", FontStyle: "normal", TextAlign: "left", AlignItems: "start", AlignSelf: "auto", FontSize: 12, RootFontSize: 12, Color: color.NRGBA{A: 255}, BorderColor: color.NRGBA{A: 255}, Typography: defaultTypography()}
}

// Resolve inherits text properties only. A default style may be applied before
// the specified style to represent semantic defaults such as headings.
func Resolve(parent Computed, defaults, specified Style) (Computed, error) {
	c := Computed{ObjectFit: "fill", FontFamily: parent.FontFamily, FontWeight: parent.FontWeight, FontStyle: parent.FontStyle, TextAlign: parent.TextAlign, FontSize: parent.FontSize, LineHeight: parent.LineHeight, Color: parent.Color, BorderColor: parent.Color, Typography: parent.Typography, RootFontSize: parent.RootFontSize}
	// Paragraph-only properties and the inline alignment mode do not leak
	// into a new paragraph or nested layout box.
	c.TextIndent, c.ParagraphSpacing, c.MaxLines = 0, 0, 0
	c.AlignItems, c.AlignSelf = "start", "auto"

	if c.RootFontSize == 0 {
		c.RootFontSize = 12
	}
	if specified.FontSize.IsSet() {
		defaults.FontSize = Length{}
	}
	if err := apply(&c, defaults); err != nil {
		return c, err
	}
	if err := apply(&c, specified); err != nil {
		return c, err
	}
	return c, nil
}

func apply(c *Computed, s Style) error {
	// z_index is not inherited. Only the stable order of Canvas children uses it.
	c.ZIndex = s.ZIndex
	if s.ObjectFit != "" {
		switch s.ObjectFit {
		case "fill", "contain", "cover", "none", "scale-down":
			c.ObjectFit = s.ObjectFit
		default:
			return fmt.Errorf("invalid object_fit %q", s.ObjectFit)
		}
	}
	if s.FontFamily != "" {
		c.FontFamily = s.FontFamily
	}
	if s.FontWeight != "" {
		v := strings.ToLower(s.FontWeight)
		if v != "normal" && v != "bold" {
			n, e := strconv.Atoi(v)
			if e != nil || n < 100 || n > 900 {
				return fmt.Errorf("invalid font_weight %q", v)
			}
		}
		c.FontWeight = v
	}
	if s.FontStyle != "" {
		switch s.FontStyle {
		case "normal", "italic", "oblique":
			c.FontStyle = s.FontStyle
		default:
			return fmt.Errorf("invalid font_style %q", s.FontStyle)
		}
	}
	if s.TextAlign != "" {
		switch s.TextAlign {
		case "left", "center", "right", "justify", "start", "end":
			c.TextAlign = s.TextAlign
		default:
			return fmt.Errorf("unsupported text_align %q", s.TextAlign)
		}
	}
	for _, a := range []struct {
		name, value string
		dst         *string
	}{{"align_items", s.AlignItems, &c.AlignItems}, {"align_self", s.AlignSelf, &c.AlignSelf}} {
		if a.value == "" {
			continue
		}
		switch a.value {
		case "start", "center", "end", "stretch":
		case "auto":
			if a.name != "align_self" {
				return fmt.Errorf("invalid %s %q", a.name, a.value)
			}
		default:
			return fmt.Errorf("invalid %s %q", a.name, a.value)
		}
		*a.dst = a.value
	}
	// A relative font size is always based on the inherited size, never on
	// another declaration on the same element.
	if s.FontSize.IsSet() {
		p, e := s.FontSize.ResolveWith(c.FontSize, c.RootFontSize, c.FontSize)
		if e != nil || p <= 0 || p > 1e5 {
			return fmt.Errorf("invalid font_size")
		}
		c.FontSize = p
	}
	for _, v := range []struct {
		name string
		src  string
		dst  *color.NRGBA
	}{{"color", s.Color, &c.Color}, {"background", s.Background, &c.Background}, {"border_color", s.BorderColor, &c.BorderColor}} {
		if v.src != "" {
			col, e := ParseColor(v.src)
			if e != nil {
				return fmt.Errorf("%s: %w", v.name, e)
			}
			*v.dst = col
		}
	}
	for _, v := range []struct {
		name     string
		src      Length
		dst      *float64
		positive bool
	}{
		{"line_height", s.LineHeight, &c.LineHeight, true},
		{"width", s.Width, &c.Width, false}, {"height", s.Height, &c.Height, false}, {"gap", s.Gap, &c.Gap, false},
		{"border_width", s.BorderWidth, &c.BorderWidth, false}, {"left", s.Left, &c.Left, false}, {"top", s.Top, &c.Top, false},
	} {
		if v.src.IsSet() {
			var fraction *float64
			switch v.name {
			case "width":
				fraction = &c.WidthFr
			case "height":
				fraction = &c.HeightFr
			}
			if fraction != nil {
				*fraction = 0
				if v.src.Unit == Fr {
					if err := v.src.Validate(); err != nil {
						return fmt.Errorf("%s: %w", v.name, err)
					}
					c.clearPercent(v.name)
					*v.dst = 0
					*fraction = v.src.Value
					continue
				}
			}
			if v.src.Unit == Percent && v.name != "line_height" {
				if v.src.Value < 0 {
					return fmt.Errorf("invalid %s", v.name)
				}
				c.setPercent(v.name, v.src.Value)
				continue
			}
			c.clearPercent(v.name)
			p, e := v.src.ResolveWith(c.FontSize, c.RootFontSize, c.FontSize)
			if e != nil || p < 0 || (v.positive && p == 0) || p > 1e6 {
				return fmt.Errorf("invalid %s", v.name)
			}
			*v.dst = p
		}
	}
	if s.Width.IsSet() {
		c.HasWidth = s.Width.Unit != Fr
	}
	if s.Height.IsSet() {
		c.HasHeight = s.Height.Unit != Fr
	}
	if err := c.applyBoxEdges("margin", &c.Margin, s.Margin); err != nil {
		return fmt.Errorf("margin: %w", err)
	}
	if err := c.applyBoxEdges("padding", &c.Padding, s.Padding); err != nil {
		return fmt.Errorf("padding: %w", err)
	}
	return c.applyTypography(s)
}

func applyEdges(out *Edges, in Insets) error {
	for _, p := range []struct {
		src Length
		dst *float64
	}{{in.Top, &out.Top}, {in.Right, &out.Right}, {in.Bottom, &out.Bottom}, {in.Left, &out.Left}} {
		if !p.src.IsSet() {
			continue
		}
		v, e := p.src.ToPoints()
		if e != nil || v < 0 || v > 1e6 {
			return fmt.Errorf("invalid inset")
		}
		*p.dst = v
	}
	return nil
}
func ResolveInsets(in Insets) (Edges, error) { var e Edges; err := applyEdges(&e, in); return e, err }

func ParseColor(s string) (color.NRGBA, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	switch s {
	case "transparent":
		return color.NRGBA{}, nil
	case "black":
		s = "#000000"
	case "white":
		s = "#ffffff"
	case "red":
		s = "#ff0000"
	case "green":
		s = "#008000"
	case "blue":
		s = "#0000ff"
	}
	if !strings.HasPrefix(s, "#") {
		return color.NRGBA{}, fmt.Errorf("unsupported color %q", s)
	}
	h := s[1:]
	if len(h) == 3 || len(h) == 4 {
		var b strings.Builder
		for _, r := range h {
			b.WriteRune(r)
			b.WriteRune(r)
		}
		h = b.String()
	}
	if len(h) != 6 && len(h) != 8 {
		return color.NRGBA{}, fmt.Errorf("invalid color %q", s)
	}
	if len(h) == 6 {
		h += "ff"
	}
	v, e := strconv.ParseUint(h, 16, 32)
	if e != nil {
		return color.NRGBA{}, fmt.Errorf("invalid color %q", s)
	}
	return color.NRGBA{uint8(v >> 24), uint8(v >> 16), uint8(v >> 8), uint8(v)}, nil
}
