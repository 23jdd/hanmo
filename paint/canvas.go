package paint

import "image"

// Canvas records vector paths and images with already-resolved geometry.
type Canvas interface {
	DrawPath(Path, Brush)
	DrawImage(image.Image, Rect)
}
type CommandKind uint8

const (
	PathCommand CommandKind = iota
	ImageCommand
)

type Command struct {
	Kind  CommandKind
	Path  Path
	Brush Brush
	Image image.Image
	Rect  Rect
}
type Page struct {
	Width, Height float64
	Commands      []Command
	// Text holds semantic character clusters at their shaped positions.
	// It is intentionally separate from drawing commands: vector and raster
	// backends retain identical appearance, while searchable PDF can use it.
	Text  []TextCluster
	Links []LinkRegion
}

type LinkRegion struct {
	Rect Rect
	Href string
}

type TextCluster struct {
	Text          string
	Origin        Point // baseline, in document points (top-left origin)
	Advance, Size float64
	Vertical      bool
}
type DisplayList struct{ Pages []Page }
type Recorder struct{ Page Page }

func NewRecorder(width, height float64) *Recorder {
	return &Recorder{Page: Page{Width: width, Height: height}}
}
func (r *Recorder) DrawPath(p Path, b Brush) {
	if len(p.Segments) == 0 || (b.Gradient == nil && b.Fill.A == 0 && (b.Stroke.A == 0 || b.StrokeWidth <= 0)) {
		return
	}
	p.Segments = append([]Segment(nil), p.Segments...)
	r.Page.Commands = append(r.Page.Commands, Command{Kind: PathCommand, Path: p, Brush: b})
}
func (r *Recorder) DrawImage(img image.Image, rect Rect) {
	if img == nil || rect.W <= 0 || rect.H <= 0 {
		return
	}
	r.Page.Commands = append(r.Page.Commands, Command{Kind: ImageCommand, Image: img, Rect: rect})
}
