package engine_test

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/23jdd/Hanmo/engine"
	"github.com/23jdd/Hanmo/layout"
	"github.com/23jdd/Hanmo/paint"
	"github.com/23jdd/Hanmo/pdf"
	"github.com/23jdd/Hanmo/svg"
)

func pageText(page paint.Page) string {
	var out strings.Builder
	for _, cluster := range page.Text {
		out.WriteString(cluster.Text)
	}
	return out.String()
}

func TestPageFieldsAcrossExplicitPages(t *testing.T) {
	e, err := engine.New(true)
	if err != nil {
		t.Fatal(err)
	}
	r, err := e.CompileString(`
        local h = require("hanmo")
        local nodes = {
            page = { width = pt(180), height = pt(120), margin = pt(8) },
            font_family = "Go", font_size = pt(10),
            Header { Paragraph { Text("HEADER "), h.PageNumber(), Text("/"), h.PageCount() } },
            Footer { Paragraph { text_align = "center", Text("FOOTER "), PageNumber { font_weight = "bold" }, Text("/"), PageCount {} } }
        }
        for i=1,12 do
            if i>1 then nodes[#nodes+1] = PageBreak {} end
            nodes[#nodes+1] = Paragraph {
                Text("BODY "),
                Link { href="https://example.com", Strong { PageNumber() } },
                Text("/"), Span { PageCount() }
            }
        end
        return Document(nodes)
    `, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Display.Pages) != 12 {
		t.Fatalf("got %d pages", len(r.Display.Pages))
	}
	for i, page := range r.Display.Pages {
		number := strconv.Itoa(i + 1)
		want := "HEADER " + number + "/12FOOTER " + number + "/12BODY " + number + "/12"
		if got := pageText(page); got != want {
			t.Fatalf("page %d: got %q want %q", i+1, got, want)
		}
		if len(page.Links) != 1 {
			t.Fatalf("page %d: expected link around page number", i+1)
		}
		for _, box := range r.Layout.Pages[i].Boxes {
			if box.Kind == layout.PageField {
				t.Fatal("unresolved field")
			}
			if box.Kind == layout.GlyphRun && box.Run == nil {
				t.Fatal("missing glyph run")
			}
		}
	}
	var data bytes.Buffer
	if err := pdf.WriteSearchable(&data, r.Display); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(data.Bytes(), []byte("/ToUnicode")) {
		t.Fatal("no searchable PDF text layer")
	}
	data.Reset()
	if err := svg.Write(&data, r.Display.Pages[11]); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(data.Bytes(), []byte("<path")) {
		t.Fatal("missing rendered glyphs")
	}
}

func TestPageFieldsAutomaticPagination(t *testing.T) {
	e, err := engine.New(true)
	if err != nil {
		t.Fatal(err)
	}
	r, err := e.CompileString(`
        return Document {
            page = { width=pt(180), height=pt(100), margin=pt(6) },
            font_family="Go", font_size=pt(10),
            Header { Paragraph { Text("H"), PageNumber(), Text("/"), PageCount() } },
            Footer { Paragraph { Text("F"), PageNumber(), Text("/"), PageCount() } },
            Paragraph { Text(string.rep("Automatic pages are counted. ",180)), Text(" END "), PageNumber(), Text("/"), PageCount() }
        }
    `, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	n := len(r.Display.Pages)
	if n < 10 {
		t.Fatalf("expected at least 10 automatic pages, got %d", n)
	}
	for i, p := range r.Display.Pages {
		want := fmt.Sprintf("H%d/%dF%d/%d", i+1, n, i+1, n)
		if !strings.HasPrefix(pageText(p), want) {
			t.Fatalf("page %d: missing correct header/footer in %q", i+1, pageText(p))
		}
	}
	last := pageText(r.Display.Pages[n-1])
	prefix := fmt.Sprintf("H%d/%dF%d/%d", n, n, n, n)
	// The label may wrap onto the preceding page, but the field must refer
	// to the physical page that actually contains it, not the paragraph start.
	if body := strings.TrimPrefix(last, prefix); !strings.HasSuffix(body, fmt.Sprintf("%d/%d", n, n)) {
		t.Fatalf("last body number missing: %q", last)
	}
}

func TestPageFieldsReflowHeader(t *testing.T) {
	e, err := engine.New(true)
	if err != nil {
		t.Fatal(err)
	}
	compile := func(n int) *engine.Result {
		t.Helper()
		r, err := e.CompileString(fmt.Sprintf(`
            local nodes = {
                page = { width = pt(71), height = pt(100), margin = pt(5) },
                font_family="Go Mono", font_size=pt(10),
                Header { Paragraph { margin=0, Text("12345678 "), PageCount() } }
            }
            for i=1,%d do
                if i>1 then nodes[#nodes+1]=PageBreak{} end
                nodes[#nodes+1]=Paragraph {Text("BODY")}
            end
            return Document(nodes)
        `, n), t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	bodyY := func(r *engine.Result) float64 {
		t.Helper()
		for _, b := range r.Layout.Pages[0].Boxes {
			if b.Kind == layout.GlyphRun && string(b.Run.Source) == "BODY" {
				return b.Rect.Y
			}
		}
		t.Fatal("body not found")
		return 0
	}
	one, many := compile(1), compile(12)
	if len(many.Display.Pages) != 12 {
		t.Fatal("wrong page count after reflow")
	}
	if bodyY(many) <= bodyY(one)+5 {
		t.Fatalf("header did not reflow to fit two-digit page count: single=%v multi=%v", bodyY(one), bodyY(many))
	}
	if !strings.Contains(pageText(many.Display.Pages[0]), "12BODY") {
		t.Fatalf("wrong count after reflow: %q", pageText(many.Display.Pages[0]))
	}
}

func TestPageFieldsVerticalAndValidation(t *testing.T) {
	e, err := engine.New(true)
	if err != nil {
		t.Fatal(err)
	}
	r, err := e.CompileString(`
        return Document {
            page = { width=pt(150), height=pt(150), margin=pt(10) },
            font_family="Go", font_size=pt(12),
            Paragraph { writing_mode="vertical-rl", width=pt(40), height=pt(80), PageNumber(), Text("/"), PageCount() },
            PageBreak{},
            Paragraph { direction="rtl", PageNumber(), Text("/"), PageCount() }
        }
    `, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Display.Pages) != 2 {
		t.Fatal("expected two pages")
	}
	for i, p := range r.Display.Pages {
		found := false
		for _, c := range p.Text {
			if c.Text == strconv.Itoa(i+1) {
				found = true
			}
		}
		if !found {
			t.Fatalf("missing page number on page %d: %q", i+1, pageText(p))
		}
	}
	for _, source := range []string{
		`return Document { PageNumber() }`,
		`return Document { Paragraph { PageCount { Text("child") } } }`,
		`return Document { Paragraph { PageNumber("1") } }`,
	} {
		if _, err := e.CompileString(source, t.TempDir()); err == nil {
			t.Fatalf("accepted invalid field: %s", source)
		}
	}
}

func TestPageFieldsExample(t *testing.T) {
	e, err := engine.New(true)
	if err != nil {
		t.Fatal(err)
	}
	r, err := e.CompileFile("../examples/page_fields.lua")
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Display.Pages) != 2 {
		t.Fatalf("example has %d pages", len(r.Display.Pages))
	}
	for i, p := range r.Display.Pages {
		if !strings.Contains(pageText(p), fmt.Sprintf("Page %d of 2", i+1)) {
			t.Fatalf("example page %d: %q", i+1, pageText(p))
		}
	}
}
