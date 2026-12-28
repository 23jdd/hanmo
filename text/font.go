package text

import "github.com/go-text/typesetting/font"

func (e *Engine) FontLocation(f *font.Font) font.FontID {
	return e.fonts.FontLocation(f)
}
