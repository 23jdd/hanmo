package pdf

import (
	"fmt"
	"strings"
	"unicode/utf16"

	"github.com/23jdd/Hanmo/paint"
)

func pdfString(value string) string {
	var b strings.Builder
	b.WriteString("<FEFF")
	for _, u := range utf16.Encode([]rune(value)) {
		fmt.Fprintf(&b, "%04X", u)
	}
	b.WriteString(">")
	return b.String()
}

func writeInfo(o *objects, m paint.Metadata) int {
	var b strings.Builder
	b.WriteString("<< /Producer (Hanmo)")
	for _, field := range []struct{ key, value string }{
		{"Title", m.Title}, {"Author", m.Author}, {"Subject", m.Subject},
		{"Keywords", m.Keywords}, {"Creator", m.Creator},
	} {
		if field.value != "" {
			fmt.Fprintf(&b, " /%s %s", field.key, pdfString(field.value))
		}
	}
	b.WriteString(" >>")
	return o.add([]byte(b.String()))
}

type outlineNode struct {
	id, level, page int
	title           string
	y               float64
	children        []*outlineNode
}

func writeOutlines(o *objects, list paint.DisplayList, pageIDs []int) int {
	root := &outlineNode{}
	stack := []*outlineNode{root}
	for i, page := range list.Pages {
		for _, bookmark := range page.Bookmarks {
			node := &outlineNode{level: max(1, bookmark.Level), page: pageIDs[i], title: bookmark.Title, y: max(0, min(page.Height, page.Height-bookmark.Position.Y))}
			for len(stack) > 1 && stack[len(stack)-1].level >= node.level {
				stack = stack[:len(stack)-1]
			}
			parent := stack[len(stack)-1]
			parent.children = append(parent.children, node)
			stack = append(stack, node)
		}
	}
	if len(root.children) == 0 {
		return 0
	}
	var allocate func(*outlineNode)
	allocate = func(n *outlineNode) {
		n.id = o.add(nil)
		for _, c := range n.children {
			allocate(c)
		}
	}
	allocate(root)
	var writeChildren func(*outlineNode) int
	writeChildren = func(parent *outlineNode) int {
		count := 0
		for i, n := range parent.children {
			sub := writeChildren(n)
			var b strings.Builder
			fmt.Fprintf(&b, "<< /Title %s /Parent %d 0 R /Dest [%d 0 R /XYZ null %s null]", pdfString(n.title), parent.id, n.page, num(n.y))
			if i > 0 {
				fmt.Fprintf(&b, " /Prev %d 0 R", parent.children[i-1].id)
			}
			if i+1 < len(parent.children) {
				fmt.Fprintf(&b, " /Next %d 0 R", parent.children[i+1].id)
			}
			if sub > 0 {
				fmt.Fprintf(&b, " /First %d 0 R /Last %d 0 R /Count %d", n.children[0].id, n.children[len(n.children)-1].id, sub)
			}
			b.WriteString(" >>")
			o.set(n.id, b.String())
			count += 1 + sub
		}
		return count
	}
	count := writeChildren(root)
	o.set(root.id, fmt.Sprintf("<< /Type /Outlines /First %d 0 R /Last %d 0 R /Count %d >>", root.children[0].id, root.children[len(root.children)-1].id, count))
	return root.id
}
