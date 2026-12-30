package plugin

import (
	"fmt"
	"math"

	"github.com/23jdd/Hanmo/document"
	lua "github.com/yuin/gopher-lua"
)

func drawingProperty(name string) bool {
	switch name {
	case "fill", "stroke", "stroke_width", "border_radius", "radius", "stroke_dash", "line_cap", "line_join", "points", "sides", "start_angle", "sweep_angle", "inner_radius", "rotate", "scale", "transform_origin", "clip":
		return true
	}
	return false
}

func numeric(v lua.LValue, name string) (float64, error) {
	n, ok := v.(lua.LNumber)
	if !ok || math.IsNaN(float64(n)) || math.IsInf(float64(n), 0) {
		return 0, fmt.Errorf("%s must be a finite number", name)
	}
	return float64(n), nil
}
func boolean(v lua.LValue, name string) (bool, error) {
	b, ok := v.(lua.LBool)
	if !ok {
		return false, fmt.Errorf("%s must be a boolean", name)
	}
	return bool(b), nil
}
func array(v lua.LValue, name string, limit int) ([]lua.LValue, error) {
	t, ok := v.(*lua.LTable)
	if !ok || t.Len() > limit {
		return nil, fmt.Errorf("%s must be an array of at most %d entries", name, limit)
	}
	result := make([]lua.LValue, t.Len())
	count := 0
	var err error
	t.ForEach(func(k, v lua.LValue) {
		n, ok := k.(lua.LNumber)
		if !ok || n < 1 || float64(n) > float64(len(result)) || math.Trunc(float64(n)) != float64(n) {
			err = fmt.Errorf("%s must be a consecutive array", name)
			return
		}
		result[int(n)-1] = v
		count++
	})
	if err != nil {
		return nil, err
	}
	if count != len(result) {
		return nil, fmt.Errorf("%s cannot contain holes", name)
	}
	return result, nil
}
func pointValue(v lua.LValue, absolute bool, name string) (document.Point, error) {
	a, err := array(v, name, 2)
	if err != nil || len(a) != 2 {
		return document.Point{}, fmt.Errorf("%s requires {x,y}", name)
	}
	read := func(v lua.LValue) (float64, error) {
		if !absolute {
			return numeric(v, name)
		}
		l, err := lengthValue(v)
		if err != nil {
			return 0, err
		}
		return l.ToPoints()
	}
	x, err := read(a[0])
	if err != nil {
		return document.Point{}, err
	}
	y, err := read(a[1])
	return document.Point{X: x, Y: y}, err
}

func setDrawing(d *document.ShapeDrawing, name string, v lua.LValue) (err error) {
	switch name {
	case "fill":
		if t, ok := v.(*lua.LTable); ok {
			g := &document.ShapeGradient{Type: "linear", Direction: "horizontal"}
			t.ForEach(func(k, v lua.LValue) {
				if err != nil {
					return
				}
				s, e := stringValue(v, k.String())
				if e != nil {
					err = e
					return
				}
				switch k.String() {
				case "type":
					g.Type = s
				case "from":
					g.From = s
				case "to":
					g.To = s
				case "direction":
					g.Direction = s
				default:
					err = fmt.Errorf("unknown gradient property %s", k)
				}
			})
			d.Gradient = g
		} else {
			d.Fill, err = stringValue(v, name)
		}
	case "stroke":
		d.Stroke, err = stringValue(v, name)
	case "stroke_width":
		d.StrokeWidth, err = lengthValue(v)
	case "radius", "border_radius":
		d.Radius, err = lengthValue(v)
	case "line_cap":
		d.LineCap, err = stringValue(v, name)
	case "line_join":
		d.LineJoin, err = stringValue(v, name)
	case "clip":
		d.Clip, err = boolean(v, name)
	case "rotate":
		d.Rotate, err = numeric(v, name)
	case "sides":
		n, e := numeric(v, name)
		if e != nil || math.Trunc(n) != n || n < 3 || n > 360 {
			return fmt.Errorf("sides must be an integer 3..360")
		}
		d.Sides = int(n)
	case "start_angle", "sweep_angle", "inner_radius":
		n, e := numeric(v, name)
		if e != nil {
			return e
		}
		switch name {
		case "start_angle":
			d.StartAngle = &n
		case "sweep_angle":
			d.SweepAngle = &n
		case "inner_radius":
			d.InnerRadius = &n
		}
	case "scale":
		if n, ok := v.(lua.LNumber); ok {
			p := document.Point{X: float64(n), Y: float64(n)}
			d.Scale = &p
		} else {
			p, e := pointValue(v, false, name)
			d.Scale = &p
			err = e
		}
	case "transform_origin":
		p, e := pointValue(v, false, name)
		d.Origin = &p
		err = e
	case "points":
		a, e := array(v, name, 4096)
		if e != nil {
			return e
		}
		for _, item := range a {
			p, e := pointValue(item, true, name)
			if e != nil {
				return e
			}
			d.Points = append(d.Points, p)
		}
	case "stroke_dash":
		a, e := array(v, name, 128)
		if e != nil {
			return e
		}
		for _, item := range a {
			l, e := lengthValue(item)
			if e != nil {
				return e
			}
			n, e := l.ToPoints()
			if e != nil {
				return e
			}
			d.Dash = append(d.Dash, n)
		}
	}
	return
}
func chartProperty(name string) bool {
	switch name {
	case "type", "title", "labels", "values", "series", "colors", "show_legend", "show_values":
		return true
	}
	return false
}
func numberArray(v lua.LValue, name string) ([]float64, error) {
	a, err := array(v, name, 100)
	if err != nil {
		return nil, err
	}
	out := make([]float64, 0, len(a))
	for _, v := range a {
		n, e := numeric(v, name)
		if e != nil {
			return nil, e
		}
		out = append(out, n)
	}
	return out, nil
}
func stringArray(v lua.LValue, name string) ([]string, error) {
	a, err := array(v, name, 100)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(a))
	for _, v := range a {
		n, e := stringValue(v, name)
		if e != nil {
			return nil, e
		}
		out = append(out, n)
	}
	return out, nil
}
func setChart(c *document.Chart, values *[]float64, name string, v lua.LValue) (err error) {
	switch name {
	case "type":
		c.Type, err = stringValue(v, name)
	case "title":
		c.Title, err = stringValue(v, name)
	case "labels":
		c.Labels, err = stringArray(v, name)
	case "colors":
		c.Colors, err = stringArray(v, name)
	case "values":
		*values, err = numberArray(v, name)
	case "show_legend", "show_values":
		b, e := boolean(v, name)
		if e != nil {
			return e
		}
		if name == "show_legend" {
			c.ShowLegend = &b
		} else {
			c.ShowValues = &b
		}
	case "series":
		a, e := array(v, name, 12)
		if e != nil {
			return e
		}
		for _, item := range a {
			t, ok := item.(*lua.LTable)
			if !ok {
				return fmt.Errorf("chart series must be tables")
			}
			var s document.ChartSeries
			t.ForEach(func(k, v lua.LValue) {
				if err != nil {
					return
				}
				switch k.String() {
				case "name":
					s.Name, err = stringValue(v, "name")
				case "color":
					s.Color, err = stringValue(v, "color")
				case "values":
					s.Values, err = numberArray(v, "values")
				default:
					err = fmt.Errorf("unknown series property %s", k)
				}
			})
			if err != nil {
				return err
			}
			c.Series = append(c.Series, s)
		}
	}
	return
}
