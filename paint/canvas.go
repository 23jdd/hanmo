package paint

import (
	"github.com/go-text/typesetting/font"
	"image"
)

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
	Kind   CommandKind
	Path   Path
	Brush  Brush
	Image  image.Image
	Rect   Rect
	Native *NativeText
}
type Page struct {
	Width, Height float64
	Commands      []Command
	// Text holds semantic character clusters at their shaped positions.
	// It is intentionally separate from drawing commands: vector and raster
	// backends retain identical appearance, while searchable PDF can use it.
	Text      []TextCluster
	Links     []LinkRegion
	Bookmarks []Bookmark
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
type Metadata struct{ Title, Author, Subject, Keywords, Creator, Language string }
type Bookmark struct {
	Title    string
	Level    int
	Position Point
}

// NativeText carries shaped font and glyph data alongside the vector fallback.
type NativeText struct {
	Face     *font.Face
	Location font.FontID
	Size     float64
	Clusters []NativeCluster
}
type NativeCluster struct {
	Text   string
	Glyphs []NativeGlyph
}
type NativeGlyph struct {
	ID       font.GID
	Origin   Point
	Advance  float64
	Sideways bool
	Outline  Path // in font units; shared, immutable
}
type DisplayList struct {
	Pages    []Page
	Metadata Metadata
}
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
