package layout

import (
	"github.com/23jdd/Hanmo/document"
	"strings"
)

type Bookmark struct {
	Title string
	Level int
}

func headingTitle(h *document.Heading) string {
	if h.BookmarkTitle != "" {
		return h.BookmarkTitle
	}
	var b strings.Builder
	var walk func(document.Node)
	walk = func(n document.Node) {
		switch v := n.(type) {
		case *document.Text:
			b.WriteString(v.Value)
		case *document.Image:
			b.WriteString(v.Alt)
		case *document.LineBreak:
			b.WriteString(" ")
		default:
			for _, c := range n.Children() {
				walk(c)
			}
		}
	}
	walk(h)
	return strings.Join(strings.Fields(b.String()), " ")
}
