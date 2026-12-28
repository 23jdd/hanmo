package document

import (
	"fmt"
	"github.com/23jdd/Hanmo/style"
	"strings"
)

type Styled struct {
	Node     Node
	Style    style.Computed
	Children []*Styled
}

func Resolve(doc *Document) (*Styled, error) {
	if err := Validate(doc); err != nil {
		return nil, err
	}
	return resolve(doc, style.Default())
}
func resolve(n Node, parent style.Computed) (*Styled, error) {
	var defaults style.Style
	switch v := n.(type) {
	case *Heading:
		defaults.FontSize = style.Points([]float64{26, 21, 17, 15, 13, 12}[v.Level-1])
		defaults.FontWeight = "bold"
		defaults.Margin = style.Insets{Top: style.Points(8), Bottom: style.Points(6)}
	case *Paragraph:
		defaults.Margin.Bottom = style.Points(5)
	case *TableCell:
		defaults.Padding = style.UniformInsets(style.Points(4))
		defaults.BorderWidth = style.Points(.5)
		defaults.BorderColor = "#b6bdc6"
	case *Link:
		defaults.Color = "#2563eb"
		defaults.TextDecoration = "underline"
	case *SemanticInline:
		switch v.Type {
		case KindIns:
			defaults.TextDecoration = "underline"
		case KindDel:
			defaults.TextDecoration = "line-through"
		case KindEm:
			defaults.FontStyle = "italic"
		case KindStrong:
			defaults.FontWeight = "bold"
		case KindMark:
			defaults.Background = "#fff1a8"
		case KindSub:
			defaults.FontSize = style.Ems(.7)
			defaults.BaselineShift = style.Ems(-.35)
		case KindSup:
			defaults.FontSize = style.Ems(.7)
			defaults.BaselineShift = style.Ems(.65)
		case KindCode:
			defaults.FontFamily = "monospace"
			defaults.Background = "#edf0f3"
		}
	}
	if defaults.TextDecoration != "" && parent.TextDecoration != "" && parent.TextDecoration != "none" {
		if !strings.Contains(" "+parent.TextDecoration+" ", " "+defaults.TextDecoration+" ") {
			defaults.TextDecoration = parent.TextDecoration + " " + defaults.TextDecoration
		} else {
			defaults.TextDecoration = parent.TextDecoration
		}
	}
	c, e := style.Resolve(parent, defaults, n.Style())
	if e != nil {
		return nil, fmt.Errorf("%s: %w", n.Kind(), e)
	}
	out := &Styled{Node: n, Style: c}
	if n.Kind() == KindDocument {
		c.RootFontSize = c.FontSize
		out.Style = c
	}
	for _, child := range n.Children() {
		p, e := resolve(child, c)
		if e != nil {
			return nil, e
		}
		out.Children = append(out.Children, p)
	}
	return out, nil
}
