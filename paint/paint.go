package paint

import "image/color"

// LinearGradient is a two-stop brush in page coordinates.
type LinearGradient struct {
	Start, End Point
	From, To   color.NRGBA
	// Radius > 0 selects a circular radial gradient centered at Start.
	Radius float64
}

// Brush configures a solid or gradient fill and/or stroke.
type Brush struct {
	Fill, Stroke      color.NRGBA
	StrokeWidth       float64
	Gradient          *LinearGradient
	Dash              []float64
	LineCap, LineJoin string
	Clip              *Rect
}
type Paint = Brush
