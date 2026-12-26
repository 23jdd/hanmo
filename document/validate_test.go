package document

import (
	"strings"
	"testing"

	"github.com/23jdd/Hanmo/style"
)

func TestValidDocument(t *testing.T) {
	img := &Image{Source: "logo.png"}
	doc := New(&Heading{Level: 2, Content: []Node{&Text{Value: "Title"}}},
		&Block{Content: []Node{
			&Paragraph{Content: []Node{
				&Text{Value: "Hello "},
				&Span{Content: []Node{&Text{Value: "世界"}, img}},
				&LineBreak{},
			}},
			img,
		}})
	if err := Validate(doc); err != nil {
		t.Fatal(err)
	}
}

func TestInvalidDocument(t *testing.T) {
	cycle := &Block{}
	cycle.Content = []Node{cycle}
	invalidPage := New()
	invalidPage.Page.Width = style.Points(-1)
	tests := []struct {
		name string
		doc  *Document
		want string
	}{
		{"nil", nil, "nil root"},
		{"nil child", New(nil), "nil node"},
		{"typed nil child", New((*Block)(nil)), "nil node"},
		{"inline at root", New(&Text{}), "cannot contain Text"},
		{"block in paragraph", New(&Paragraph{Content: []Node{&Block{}}}), "cannot contain Block"},
		{"invalid heading", New(&Heading{Level: 7}), "heading level"},
		{"empty image", New(&Image{}), "image source"},
		{"cycle", New(cycle), "cycle"},
		{"invalid page", invalidPage, "page dimensions"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Validate(tt.doc)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("got %v; want error containing %q", err, tt.want)
			}
		})
	}
}
