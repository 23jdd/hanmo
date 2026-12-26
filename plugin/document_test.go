package plugin

import (
	"strings"
	"testing"

	"github.com/23jdd/Hanmo/document"
	"github.com/23jdd/Hanmo/style"
)

func TestLoadDocument(t *testing.T) {
	r := New()
	defer r.Close()
	doc, err := r.LoadString(`
		local h = require("hanmo")
		return h.Document {
			page = {size = "A4", margin = mm(20)},
			Heading { level = 2, Text("Hanmo") },
			Paragraph {
				style = {font_size = "11pt", color = "#111111"},
				font_size = pt(12),
				Text("Hello "),
				Span {font_size = pt(24), Text("世界")},
				LineBreak(),
				Text {value = "下一行"},
				Image {src = "icon.png", width = mm(10)}
			}
		}
	`)
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Children()) != 2 || doc.Page.Margin.Top != style.Millimeters(20) {
		t.Fatalf("unexpected document: %+v", doc)
	}
	h, ok := doc.Content[0].(*document.Heading)
	if !ok || h.Level != 2 {
		t.Fatal("invalid heading")
	}
	p := doc.Content[1].(*document.Paragraph)
	if p.Style().FontSize != style.Points(12) || p.Style().Color != "#111111" {
		t.Fatalf("unexpected paragraph style: %+v", p.Style())
	}
	span := p.Content[1].(*document.Span)
	if span.Style().FontSize != style.Points(24) || span.Content[0].(*document.Text).Value != "世界" {
		t.Fatal("invalid span")
	}
	if p.Content[2].Kind() != document.KindLineBreak {
		t.Fatal("invalid line break")
	}
	image := p.Content[4].(*document.Image)
	if image.Source != "icon.png" || image.Style().Width != style.Millimeters(10) {
		t.Fatal("invalid image")
	}
	if r.state.GetTop() != 0 {
		t.Fatal("Lua stack leaked values")
	}
}

func TestLoadDocumentErrors(t *testing.T) {
	r := New()
	defer r.Close()
	for _, tt := range []struct{ source, want string }{
		{`return Text("not a document")`, "expected Document"},
		{`return 1`, "must return a Document"},
		{`return Document { Text("not block content") }`, "cannot contain Text"},
		{`return Document { Paragraph { Block {} } }`, "cannot contain Block"},
		{`return Document { Image {} }`, "image source"},
		{`return Document { Heading { level = 1.5 } }`, "level must be"},
		{`return Document { [3] = Block {} }`, "child"},
		{`return Document { no_such_property = true }`, "unknown property"},
		{`return Document { Paragraph { font_size = "12unknown" } }`, "font_size"},
		{`return Document { Paragraph { Text { Text("invalid") } } }`, "leaf elements"},
		{`error("user error")`, "user error"},
		{`return Document {`, "syntax error"},
	} {
		_, err := r.LoadString(tt.source)
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: got %v, want %q", tt.source, err, tt.want)
		}
		if r.state.GetTop() != 0 {
			t.Fatalf("Lua stack leaked after %q", tt.source)
		}
	}
	if _, err := r.LoadString(`return Document {}`); err != nil {
		t.Fatalf("runtime did not recover: %v", err)
	}
}
