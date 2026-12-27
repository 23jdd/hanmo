package style

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Unit identifies a length unit. Points are the canonical document unit.
type Unit string

const (
	Unset   Unit = ""
	Pt      Unit = "pt"
	Mm      Unit = "mm"
	Cm      Unit = "cm"
	In      Unit = "in"
	Px      Unit = "px"
	Em      Unit = "em"
	Rem     Unit = "rem"
	Percent Unit = "%"
	Fr      Unit = "fr"
)

type Length struct {
	Value float64
	Unit  Unit
}

func Points(value float64) Length      { return Length{value, Pt} }
func Millimeters(value float64) Length { return Length{value, Mm} }
func Centimeters(value float64) Length { return Length{value, Cm} }
func Inches(value float64) Length      { return Length{value, In} }
func Pixels(value float64) Length      { return Length{value, Px} }
func Ems(value float64) Length         { return Length{value, Em} }
func Rems(value float64) Length        { return Length{value, Rem} }
func Percentage(value float64) Length  { return Length{value, Percent} }
func Fraction(value float64) Length    { return Length{value, Fr} }

func (l Length) IsSet() bool { return l.Unit != Unset }

// ToPoints converts an absolute length using 96 CSS pixels per inch.
func (l Length) ToPoints() (float64, error) {
	return l.Resolve(0, 0, 0, false)
}

// ResolveWith uses the element font size, document root font size and
// the property-specific reference dimension for percentages.
func (l Length) ResolveWith(em, rem, reference float64) (float64, error) {
	return l.Resolve(em, rem, reference, true)
}
func (l Length) Validate() error {
	if l.Unit == Fr {
		if math.IsNaN(l.Value) || math.IsInf(l.Value, 0) || l.Value <= 0 || l.Value > 1e6 {
			return fmt.Errorf("fr weight must be positive and at most 1e6")
		}
		return nil
	}
	_, err := l.ResolveWith(1, 1, 1)
	return err
}
func (l Length) Resolve(em, rem, reference float64, relative bool) (float64, error) {
	if math.IsNaN(l.Value) || math.IsInf(l.Value, 0) {
		return 0, fmt.Errorf("non-finite length")
	}
	var factor float64
	switch l.Unit {
	case Fr:
		return 0, fmt.Errorf("fr requires main-axis space allocation in a Row or Column")
	case Pt:
		factor = 1
	case Mm:
		factor = 72 / 25.4
	case Cm:
		factor = 72 / 2.54
	case In:
		factor = 72
	case Px:
		factor = 72.0 / 96
	case Em:
		if !relative {
			return 0, fmt.Errorf("em requires font context")
		}
		factor = em
	case Rem:
		if !relative {
			return 0, fmt.Errorf("rem requires root font context")
		}
		factor = rem
	case Percent:
		if !relative {
			return 0, fmt.Errorf("percentage requires a reference dimension")
		}
		factor = reference / 100
	default:
		return 0, fmt.Errorf("unsupported length unit %q", l.Unit)
	}
	points := l.Value * factor
	if math.IsInf(points, 0) || math.IsNaN(points) {
		return 0, fmt.Errorf("length overflows point range")
	}
	return points, nil
}

// ParseLength accepts a number with an explicit unit, such as "12pt".
func ParseLength(s string) (Length, error) {
	s = strings.TrimSpace(s)
	for _, unit := range []Unit{Rem, Em, Percent, Pt, Mm, Cm, In, Px, Fr} {
		if !strings.HasSuffix(s, string(unit)) {
			continue
		}
		value, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(s, string(unit))), 64)
		if err != nil {
			return Length{}, fmt.Errorf("invalid length %q: %w", s, err)
		}
		l := Length{value, unit}
		if err := l.Validate(); err != nil {
			return Length{}, err
		}
		return l, nil
	}
	return Length{}, fmt.Errorf("invalid or missing unit in %q", s)
}

type Insets struct {
	Top, Right, Bottom, Left Length
}

func UniformInsets(length Length) Insets {
	return Insets{length, length, length, length}
}
