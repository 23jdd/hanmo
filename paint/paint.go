package paint

import "image/color"

// LinearGradient is a two-stop brush in page coordinates.
type LinearGradient struct {
	Start, End Point
	From, To   color.NRGBA
}

// Brush configures a solid or gradient fill and/or stroke.
type Brush struct {
	Fill, Stroke color.NRGBA
	StrokeWidth  float64
	Gradient     *LinearGradient
}
type Paint = Brush
