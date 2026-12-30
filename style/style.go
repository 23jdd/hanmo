// Package style defines specified styles independently from document layout.
package style

// Style contains properties explicitly specified on a document element.
// An unset property is not a computed default. Inheritance and computed
// styles will be resolved later by the style engine.
type Style struct {
	ZIndex                                                                                                               int
	ObjectFit                                                                                                            string
	FontFamily                                                                                                           string
	FontSize                                                                                                             Length
	FontWeight                                                                                                           string
	FontStyle                                                                                                            string
	Color                                                                                                                string
	Background                                                                                                           string
	TextAlign                                                                                                            string
	AlignItems, AlignSelf                                                                                                string
	Width                                                                                                                Length
	Height                                                                                                               Length
	Margin                                                                                                               Insets
	Padding                                                                                                              Insets
	Gap                                                                                                                  Length
	LineHeight                                                                                                           Length
	BorderWidth                                                                                                          Length
	BorderColor                                                                                                          string
	Left                                                                                                                 Length
	Top                                                                                                                  Length
	FontStretch                                                                                                          string
	FontVariant                                                                                                          string
	FontFeatures                                                                                                         map[string]uint32
	FontVariations                                                                                                       map[string]float32
	FontKerning                                                                                                          string
	TextDecoration                                                                                                       string
	DecorationStyle                                                                                                      string
	DecorationColor                                                                                                      string
	DecorationThickness, DecorationOffset                                                                                Length
	LetterSpacing, WordSpacing, TextIndent, ParagraphSpacing, BaselineShift                                              Length
	TabSize, MaxLines                                                                                                    *int
	VerticalAlign, Direction, WritingMode, WhiteSpace, WordBreak, Hyphenation, OverflowWrap, TextOverflow, TextTransform string
	TextShadow                                                                                                           *Shadow
	TextStroke                                                                                                           *Stroke
	TextFill                                                                                                             string
	TextGradient                                                                                                         *Gradient
	Opacity                                                                                                              *float64
}

type Shadow struct {
	X, Y, Blur Length
	Color      string
}
type Stroke struct {
	Width Length
	Color string
}

// Gradient is a two-stop solid-color linear gradient in run-local space.
type Gradient struct{ From, To, Direction string }
