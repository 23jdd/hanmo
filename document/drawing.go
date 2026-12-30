package document

import (
	"fmt"
	"math"

	"github.com/23jdd/Hanmo/style"
)

type Point struct{ X, Y float64 }

// ShapeDrawing describes the local geometry and paint of one Shape.
// Dimensions and points are in document points; angles are clockwise degrees.
type ShapeDrawing struct {
	Fill, Stroke           string
	Gradient               *ShapeGradient
	StrokeWidth, Radius    style.Length
	Dash                   []float64
	LineCap, LineJoin      string
	Points                 []Point
	Sides                  int
	StartAngle, SweepAngle *float64
	InnerRadius            *float64
	Rotate                 float64
	Scale, Origin          *Point
	Clip                   bool
}

type ShapeGradient struct{ Type, Direction, From, To string }

func validNumber(n float64) bool { return !math.IsNaN(n) && !math.IsInf(n, 0) && math.Abs(n) <= 1e6 }

func (d ShapeDrawing) Validate() error {
	for _, c := range []string{d.Fill, d.Stroke} {
		if c != "" && c != "none" {
			if _, err := style.ParseColor(c); err != nil {
				return err
			}
		}
	}
	if g := d.Gradient; g != nil {
		if g.Type != "" && g.Type != "linear" && g.Type != "radial" {
			return fmt.Errorf("gradient type must be linear or radial")
		}
		if g.Direction != "" && g.Direction != "horizontal" && g.Direction != "vertical" && g.Direction != "diagonal" {
			return fmt.Errorf("invalid gradient direction")
		}
		for _, c := range []string{g.From, g.To} {
			if _, err := style.ParseColor(c); err != nil {
				return err
			}
		}
	}
	for _, l := range []style.Length{d.StrokeWidth, d.Radius} {
		if l.IsSet() && (l.Unit == style.Fr || l.Value < 0 || l.Validate() != nil) {
			return fmt.Errorf("invalid shape length")
		}
	}
	if d.LineCap != "" && d.LineCap != "butt" && d.LineCap != "round" && d.LineCap != "square" {
		return fmt.Errorf("invalid line_cap")
	}
	if d.LineJoin != "" && d.LineJoin != "miter" && d.LineJoin != "round" && d.LineJoin != "bevel" {
		return fmt.Errorf("invalid line_join")
	}
	if len(d.Dash) > 128 {
		return fmt.Errorf("too many dash lengths")
	}
	for _, n := range d.Dash {
		if !validNumber(n) || n <= 0 {
			return fmt.Errorf("stroke_dash lengths must be positive")
		}
	}
	if d.Sides != 0 && (d.Sides < 3 || d.Sides > 360) {
		return fmt.Errorf("sides must be 3..360")
	}
	if len(d.Points) > 4096 {
		return fmt.Errorf("too many polygon points")
	}
	if len(d.Points) > 0 && len(d.Points) < 3 {
		return fmt.Errorf("polygon requires at least three points")
	}
	for _, p := range d.Points {
		if !validNumber(p.X) || !validNumber(p.Y) {
			return fmt.Errorf("invalid polygon point")
		}
	}
	for _, n := range []*float64{d.StartAngle, d.SweepAngle, d.InnerRadius} {
		if n != nil && !validNumber(*n) {
			return fmt.Errorf("invalid shape number")
		}
	}
	if d.SweepAngle != nil && math.Abs(*d.SweepAngle) > 360 {
		return fmt.Errorf("sweep_angle must be within -360..360")
	}
	if d.InnerRadius != nil && (*d.InnerRadius < 0 || *d.InnerRadius >= 1) {
		return fmt.Errorf("inner_radius must be in [0,1)")
	}
	if !validNumber(d.Rotate) {
		return fmt.Errorf("invalid rotate")
	}
	if d.Scale != nil && (!validNumber(d.Scale.X) || !validNumber(d.Scale.Y) || d.Scale.X == 0 || d.Scale.Y == 0 || math.Abs(d.Scale.X) > 100 || math.Abs(d.Scale.Y) > 100) {
		return fmt.Errorf("scale must be nonzero and within -100..100")
	}
	if d.Origin != nil && (!validNumber(d.Origin.X) || !validNumber(d.Origin.Y) || d.Origin.X < 0 || d.Origin.X > 1 || d.Origin.Y < 0 || d.Origin.Y > 1) {
		return fmt.Errorf("transform_origin must use fractions in [0,1]")
	}
	return nil
}

type ChartSeries struct {
	Name, Color string
	Values      []float64
}

// Chart is a block-level vector chart with labels and one or more data series.
type Chart struct {
	Base
	Type, Title            string
	Labels                 []string
	Series                 []ChartSeries
	Colors                 []string
	ShowLegend, ShowValues *bool
}

func (*Chart) Kind() Kind { return KindChart }

func (c *Chart) Validate() error {
	if c.Type != "bar" && c.Type != "line" && c.Type != "pie" && c.Type != "donut" {
		return fmt.Errorf("unsupported chart type %q", c.Type)
	}
	if len(c.Labels) < 1 || len(c.Labels) > 100 || len(c.Series) < 1 || len(c.Series) > 12 {
		return fmt.Errorf("chart requires 1..100 labels and 1..12 series")
	}
	pie := c.Type == "pie" || c.Type == "donut"
	if pie && len(c.Series) != 1 {
		return fmt.Errorf("pie/donut chart requires one series")
	}
	for _, s := range c.Series {
		if len(s.Values) != len(c.Labels) {
			return fmt.Errorf("chart values must match labels")
		}
		if s.Color != "" {
			if _, err := style.ParseColor(s.Color); err != nil {
				return err
			}
		}
		total := 0.0
		for _, v := range s.Values {
			if math.IsNaN(v) || math.IsInf(v, 0) || math.Abs(v) > 1e100 || (pie && v < 0) {
				return fmt.Errorf("invalid chart value")
			}
			total += v
		}
		if pie && total <= 0 {
			return fmt.Errorf("pie/donut total must be positive")
		}
	}
	if len(c.Colors) > 100 {
		return fmt.Errorf("too many chart colors")
	}
	for _, s := range c.Colors {
		if _, err := style.ParseColor(s); err != nil {
			return err
		}
	}
	return nil
}
