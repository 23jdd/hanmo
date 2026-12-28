// Package engine orchestrates Hanmo's seven layers without a rendering backend
// having to depend on Lua or on the document authoring API.
package engine

import (
	"path/filepath"

	"github.com/23jdd/Hanmo/document"
	"github.com/23jdd/Hanmo/layout"
	"github.com/23jdd/Hanmo/paint"
	"github.com/23jdd/Hanmo/plugin"
	"github.com/23jdd/Hanmo/text"
)

type Engine struct{ Typography *text.Engine }
type Result struct {
	Document *document.Document
	Styled   *document.Styled
	Layout   layout.Result
	Display  paint.DisplayList
}

// New discovers system fonts unless disableSystemFonts is true (useful for
// reproducible tests). Bundled Go fonts always provide a Latin fallback.
func New(disableSystemFonts bool) (*Engine, error) {
	t, err := text.New(!disableSystemFonts)
	if err != nil {
		return nil, err
	}
	return &Engine{Typography: t}, nil
}
func (e *Engine) Compile(doc *document.Document, baseDir string) (*Result, error) {
	styled, err := document.Resolve(doc)
	if err != nil {
		return nil, err
	}
	positioned, err := layout.New(e.Typography, baseDir).Layout(styled)
	if err != nil {
		return nil, err
	}
	painter := paint.NewPainter()
	painter.FontLocation = e.Typography.FontLocation
	display, err := painter.Build(positioned)
	if err != nil {
		return nil, err
	}
	display.Metadata = paint.Metadata(doc.Metadata)
	return &Result{Document: doc, Styled: styled, Layout: positioned, Display: display}, nil
}
func (e *Engine) CompileFile(path string) (*Result, error) {
	r := plugin.New()
	defer r.Close()
	doc, err := r.LoadFile(path)
	if err != nil {
		return nil, err
	}
	return e.Compile(doc, filepath.Dir(path))
}
func (e *Engine) CompileString(source, baseDir string) (*Result, error) {
	r := plugin.New()
	defer r.Close()
	doc, err := r.LoadString(source)
	if err != nil {
		return nil, err
	}
	return e.Compile(doc, baseDir)
}
