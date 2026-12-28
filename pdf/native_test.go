package pdf

import (
	"bytes"
	"strings"
	"testing"

	"github.com/23jdd/Hanmo/engine"
	"github.com/go-text/typesetting/font"
	"golang.org/x/image/font/sfnt"
)

func TestNativePDF(t *testing.T) {
	e, err := engine.New(true)
	if err != nil {
		t.Fatal(err)
	}
	r, err := e.CompileString(`return Document {
		font_family="Go",
		metadata={title="墨",author="Hanmo",subject="Native text",keywords={"PDF","Lua"},creator="Test",language="zh-CN"},
		Heading {Text("Chapter")},
		Heading {level=2,bookmark="Section",Text("Subheading")},
		Heading {bookmark=false,Text("Hidden bookmark")},
		Paragraph {Text("Selectable text "),Link {href="https://example.com",Text("link")}},
		PageBreak {},
		Heading {Text("Second page")},
		Paragraph {Text("Page "),PageNumber(),Text(" / "),PageCount()}
	}`, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Display.Pages) != 2 || len(r.Display.Pages[0].Bookmarks) != 2 || len(r.Display.Pages[1].Bookmarks) != 1 {
		t.Fatalf("unexpected page bookmarks: %+v", r.Display.Pages)
	}
	if r.Display.Pages[0].Bookmarks[1].Title != "Section" || r.Display.Pages[1].Bookmarks[0].Position.Y <= 0 {
		t.Fatal("bookmarks not placed")
	}
	var b bytes.Buffer
	if err = WriteNativeEmbedded(&b, r.Display); err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"/Subtype /CIDFontType2", "/FontFile2", "/CIDToGIDMap", "/ToUnicode", "/Outlines", "/Count 3", "/Dest [", "/Info", "/Title " + pdfString("墨"), "/Author " + pdfString("Hanmo"), "/Keywords " + pdfString("PDF, Lua"), "/Lang " + pdfString("zh-CN"), "/Title " + pdfString("Section"), "/Title " + pdfString("Second page"), "/Subtype /Link", "/S /URI"} {
		if !bytes.Contains(b.Bytes(), []byte(part)) {
			t.Errorf("missing %s", part)
		}
	}
	if bytes.Contains(b.Bytes(), []byte("/Title "+pdfString("Hidden bookmark"))) {
		t.Error("disabled bookmark emitted")
	}
	full := false
	var contents string
	for _, s := range pdfStreams(t, b.Bytes()) {
		if strings.HasPrefix(s, "\x00\x01\x00\x00") {
			if _, err := sfnt.Parse([]byte(s)); err == nil && checksum([]byte(s)) == 0xB1B0AFBA {
				full = true
			}
		}
		if strings.HasPrefix(s, "q\n1 0 0 -1") {
			contents += s
		}
	}
	if !full {
		t.Error("no valid embedded TrueType file")
	}
	if !strings.Contains(contents, "0 Tr") || !strings.Contains(contents, " Tj") || strings.Contains(contents, "3 Tr") || strings.Contains(contents, "\nf\n") {
		t.Error("text is not painted by native text operators")
	}
	embeddedSize := b.Len()
	b.Reset()
	if err = WriteNative(&b, r.Display); err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"/FontFile", "/CharProcs"} {
		if bytes.Contains(b.Bytes(), []byte(part)) {
			t.Errorf("default TPDF unexpectedly embeds %s", part)
		}
	}
	for _, part := range []string{"/BaseFont /Go", "/FontDescriptor", "/ToUnicode", "/Outlines", "/Subtype /Link", "/Info"} {
		if !bytes.Contains(b.Bytes(), []byte(part)) {
			t.Errorf("reference TPDF missing %s", part)
		}
	}
	if b.Len() >= embeddedSize {
		t.Errorf("reference TPDF (%d) is not smaller than embedded (%d)", b.Len(), embeddedSize)
	}
	if !strings.Contains(strings.Join(pdfStreams(t, b.Bytes()), "\n"), "0 Tr") {
		t.Error("reference TPDF is missing visible text")
	}
	// Original vector and searchable export modes remain unchanged.
	b.Reset()
	if err = Write(&b, r.Display); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.Join(pdfStreams(t, b.Bytes()), "\n"), " Tj") {
		t.Error("vector PDF changed")
	}
	b.Reset()
	if err = WriteSearchable(&b, r.Display); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(pdfStreams(t, b.Bytes()), "\n"), "3 Tr") {
		t.Error("EPDF text layer missing")
	}
	// A face without a recoverable font program uses visible Type 3 glyphs.
	for i := range r.Display.Pages {
		for j := range r.Display.Pages[i].Commands {
			if n := r.Display.Pages[i].Commands[j].Native; n != nil {
				n.Location = font.FontID{}
			}
		}
	}
	b.Reset()
	if err = WriteNativeEmbedded(&b, r.Display); err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"/Subtype /Type3", "/CharProcs", "/ToUnicode"} {
		if !bytes.Contains(b.Bytes(), []byte(part)) {
			t.Errorf("missing %s", part)
		}
	}
	streams := strings.Join(pdfStreams(t, b.Bytes()), "\n")
	if !strings.Contains(streams, " d0") || !strings.Contains(streams, "0 Tr") || !strings.Contains(streams, " Tj") {
		t.Error("Type 3 glyphs are not visible native text")
	}
}
