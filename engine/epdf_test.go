package engine_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/23jdd/Hanmo/engine"
	"github.com/23jdd/Hanmo/pdf"
)

func TestSearchablePDFPipeline(t *testing.T) {
	e, err := engine.New(true)
	if err != nil {
		t.Fatal(err)
	}
	result, err := e.CompileString(`return Document {
		font_family="Go", font_size=pt(12),
		Paragraph { Text("Hello "), Strong("Hanmo"), Text(" 中文") },
		PageBreak {},
		Paragraph { Text("Café office") }
	}`, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"Hello Hanmo 中文", "Café office"}
	if len(result.Display.Pages) != len(want) {
		t.Fatalf("pages: %d", len(result.Display.Pages))
	}
	for i, page := range result.Display.Pages {
		var text strings.Builder
		for _, c := range page.Text {
			text.WriteString(c.Text)
		}
		if text.String() != want[i] {
			t.Fatalf("page %d: %q, want %q", i, text.String(), want[i])
		}
	}
	var plain, enhanced bytes.Buffer
	if err = pdf.Write(&plain, result.Display); err != nil {
		t.Fatal(err)
	}
	if err = pdf.WriteSearchable(&enhanced, result.Display); err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(plain.Bytes(), []byte("/ToUnicode")) || !bytes.Contains(enhanced.Bytes(), []byte("/ToUnicode")) {
		t.Fatal("PDF formats not distinguished")
	}
}
