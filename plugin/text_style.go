package plugin

import (
	"fmt"
	"github.com/23jdd/Hanmo/style"
	lua "github.com/yuin/gopher-lua"
	"math"
	"strconv"
	"strings"
)

func numberValue(value lua.LValue, name string) (float64, error) {
	n, ok := value.(lua.LNumber)
	if !ok || math.IsNaN(float64(n)) || math.IsInf(float64(n), 0) {
		return 0, fmt.Errorf("%s must be a finite number", name)
	}
	return float64(n), nil
}
func intValue(value lua.LValue, name string) (*int, error) {
	n, e := numberValue(value, name)
	if e != nil || math.Trunc(n) != n || math.Abs(n) > 1e6 {
		return nil, fmt.Errorf("%s must be an integer", name)
	}
	v := int(n)
	return &v, nil
}
func properties(value lua.LValue, fn func(string, lua.LValue) error) error {
	t, ok := value.(*lua.LTable)
	if !ok {
		return fmt.Errorf("expected property table")
	}
	var err error
	t.ForEach(func(k, v lua.LValue) {
		if err != nil {
			return
		}
		name, ok := k.(lua.LString)
		if !ok {
			err = fmt.Errorf("property keys must be strings")
			return
		}
		err = fn(string(name), v)
	})
	return err
}
func setTextStyle(s *style.Style, name string, value lua.LValue) error {
	var err error
	switch name {
	case "font_stretch":
		if v, ok := value.(lua.LNumber); ok {
			s.FontStretch = strconv.FormatFloat(float64(v), 'f', -1, 64) + "%"
		} else {
			s.FontStretch, err = stringValue(value, name)
		}
	case "font_variant":
		s.FontVariant, err = stringValue(value, name)
	case "font_kerning":
		if b, ok := value.(lua.LBool); ok {
			if b {
				s.FontKerning = "normal"
			} else {
				s.FontKerning = "none"
			}
		} else {
			s.FontKerning, err = stringValue(value, name)
		}
	case "font_features":
		s.FontFeatures = map[string]uint32{}
		err = properties(value, func(key string, v lua.LValue) error {
			if b, ok := v.(lua.LBool); ok {
				if b {
					s.FontFeatures[key] = 1
				} else {
					s.FontFeatures[key] = 0
				}
				return nil
			}
			n, e := numberValue(v, key)
			if e != nil || n < 0 || n > math.MaxUint32 || math.Trunc(n) != n {
				return fmt.Errorf("invalid feature %s", key)
			}
			s.FontFeatures[key] = uint32(n)
			return nil
		})
	case "font_variations":
		s.FontVariations = map[string]float32{}
		err = properties(value, func(key string, v lua.LValue) error {
			n, e := numberValue(v, key)
			if e != nil || math.Abs(n) > 1e6 {
				return fmt.Errorf("invalid axis %s", key)
			}
			s.FontVariations[key] = float32(n)
			return nil
		})
	case "text_decoration":
		if t, ok := value.(*lua.LTable); ok {
			var lines []string
			for i := 1; i <= t.Len(); i++ {
				v, e := stringValue(t.RawGetInt(i), name)
				if e != nil {
					return e
				}
				lines = append(lines, v)
			}
			s.TextDecoration = strings.Join(lines, " ")
		} else {
			s.TextDecoration, err = stringValue(value, name)
		}
	case "decoration_style":
		s.DecorationStyle, err = stringValue(value, name)
	case "decoration_color":
		s.DecorationColor, err = stringValue(value, name)
	case "decoration_thickness":
		s.DecorationThickness, err = lengthValue(value)
	case "decoration_offset":
		s.DecorationOffset, err = lengthValue(value)
	case "letter_spacing":
		s.LetterSpacing, err = lengthValue(value)
	case "word_spacing":
		s.WordSpacing, err = lengthValue(value)
	case "text_indent":
		s.TextIndent, err = lengthValue(value)
	case "paragraph_spacing":
		s.ParagraphSpacing, err = lengthValue(value)
	case "baseline_shift":
		s.BaselineShift, err = lengthValue(value)
	case "tab_size":
		s.TabSize, err = intValue(value, name)
	case "max_lines":
		s.MaxLines, err = intValue(value, name)
	case "vertical_align":
		s.VerticalAlign, err = stringValue(value, name)
	case "direction":
		s.Direction, err = stringValue(value, name)
	case "writing_mode":
		s.WritingMode, err = stringValue(value, name)
	case "white_space":
		s.WhiteSpace, err = stringValue(value, name)
	case "word_break":
		s.WordBreak, err = stringValue(value, name)
	case "hyphenation":
		if b, ok := value.(lua.LBool); ok {
			if b {
				s.Hyphenation = "auto"
			} else {
				s.Hyphenation = "none"
			}
		} else {
			s.Hyphenation, err = stringValue(value, name)
		}
	case "overflow_wrap":
		s.OverflowWrap, err = stringValue(value, name)
	case "text_overflow":
		s.TextOverflow, err = stringValue(value, name)
	case "text_transform":
		s.TextTransform, err = stringValue(value, name)
	case "opacity":
		n, e := numberValue(value, name)
		err = e
		s.Opacity = &n
	case "text_shadow":
		sh := style.Shadow{}
		err = properties(value, func(k string, v lua.LValue) error {
			var e error
			switch k {
			case "x":
				sh.X, e = lengthValue(v)
			case "y":
				sh.Y, e = lengthValue(v)
			case "blur":
				sh.Blur, e = lengthValue(v)
			case "color":
				sh.Color, e = stringValue(v, k)
			default:
				return fmt.Errorf("unknown shadow field %s", k)
			}
			return e
		})
		s.TextShadow = &sh
	case "text_stroke":
		stroke := style.Stroke{Width: style.Points(1)}
		err = properties(value, func(k string, v lua.LValue) error {
			var e error
			switch k {
			case "width":
				stroke.Width, e = lengthValue(v)
			case "color":
				stroke.Color, e = stringValue(v, k)
			default:
				return fmt.Errorf("unknown stroke field %s", k)
			}
			return e
		})
		s.TextStroke = &stroke
	case "text_fill":
		if str, ok := value.(lua.LString); ok {
			s.TextFill = string(str)
			s.TextGradient = nil
		} else {
			g := style.Gradient{}
			err = properties(value, func(k string, v lua.LValue) error {
				var e error
				switch k {
				case "from":
					g.From, e = stringValue(v, k)
				case "to":
					g.To, e = stringValue(v, k)
				case "direction":
					g.Direction, e = stringValue(v, k)
				default:
					return fmt.Errorf("unknown gradient field %s", k)
				}
				return e
			})
			s.TextFill = ""
			s.TextGradient = &g
		}
	default:
		return fmt.Errorf("unknown property %q", name)
	}
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}
