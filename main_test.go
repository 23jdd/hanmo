package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestParse(t *testing.T) {
	dir := t.TempDir()
	cases := []struct {
		args                        []string
		mode, entry, format, output string
	}{
		{[]string{"-dir", dir}, "export", "main.lua", "pdf", "main.pdf"},
		{[]string{"-dir", dir, "-t", "epdf"}, "export", "main.lua", "epdf", "main.pdf"},
		{[]string{"-dir", dir, "-t", "epdf", "-o", "searchable.pdf"}, "export", "main.lua", "epdf", "searchable.pdf"},
		{[]string{"-dir", dir, "-o", "a.epdf"}, "export", "main.lua", "epdf", "a.epdf"},
		{[]string{"-dir", dir, "-t", "tpdf"}, "export", "main.lua", "tpdf", "main.pdf"},
		{[]string{"-dir", dir, "-t", "tpdf", "-o", "native.pdf"}, "export", "main.lua", "tpdf", "native.pdf"},
		{[]string{"-dir", dir, "-o", "a.tpdf"}, "export", "main.lua", "tpdf", "a.tpdf"},
		{[]string{"-dir", dir, "-t", "jpeg"}, "export", "main.lua", "jpeg", "main.jpeg"},
		{[]string{"-dir", dir, "-t", "jpg", "-o", "a.jpeg"}, "export", "main.lua", "jpg", "a.jpeg"},
		{[]string{"-dir", dir, "-t", "tiff", "-o", "a.tif"}, "export", "main.lua", "tiff", "a.tif"},
		{[]string{"-dir", dir, "-t", "gif"}, "export", "main.lua", "gif", "main.gif"},
		{[]string{"-dir", dir, "-t", "bmp"}, "export", "main.lua", "bmp", "main.bmp"},
		{[]string{"-dir", dir, "-t", "svg"}, "export", "main.lua", "svg", "main.svg"},
		{[]string{"-dir", dir, "-t", "png", "-o", "out/image", "nested/doc.lua"}, "export", "nested/doc.lua", "png", "out/image.png"},
		{[]string{"-dir", dir, "-o", "abc.svg"}, "export", "main.lua", "svg", "abc.svg"},
		{[]string{"preview", "-dir", dir}, "preview", "main.lua", "", ""},
		{[]string{"validate", "-dir", dir, "test.lua"}, "validate", "test.lua", "", ""},
	}
	for _, tc := range cases {
		o, err := parse(tc.args, io.Discard)
		if err != nil {
			t.Fatal(err)
		}
		out := ""
		if tc.output != "" {
			out = filepath.Join(dir, tc.output)
		}
		if o.mode != tc.mode || o.entry != filepath.Join(dir, tc.entry) || o.format != tc.format || o.output != out {
			t.Errorf("%v => %+v", tc.args, o)
		}
	}
	for _, args := range [][]string{
		{"-dir", dir, "-t", "docx"},
		{"-dir", dir, "-t", "svg", "-o", "bad.pdf"},
		{"-dir", dir, "-t", "svg", "-e"},
		{"-dir", dir, "-t", "pdf", "-e"},
		{"-dir", dir, "-dpi", "0"},
		{"preview", "-dir", dir, "../other.lua"},
	} {
		if _, err := parse(args, io.Discard); err == nil {
			t.Errorf("accepted invalid flags %v", args)
		}
	}
	o, err := parse([]string{"-dir", dir, "-t", "tpdf", "-e"}, io.Discard)
	if err != nil || !o.embedFonts {
		t.Fatalf("-e not parsed: %v", err)
	}
	o, err = parse([]string{"-dir", dir, "-t", "tpdf"}, io.Discard)
	if err != nil || o.embedFonts {
		t.Fatalf("default TPDF should not embed: %v", err)
	}
}

func TestExportCommand(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.lua"), []byte(`return Document{Paragraph{Text("Hanmo")}}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"-dir", dir, "-t", "svg"}, io.Discard, io.Discard); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "main.svg"))
	if err != nil || len(data) == 0 {
		t.Fatalf("export failed: %v", err)
	}
	if err := run([]string{"-dir", dir, "-t", "epdf"}, io.Discard, io.Discard); err != nil {
		t.Fatal(err)
	}
	data, err = os.ReadFile(filepath.Join(dir, "main.pdf"))
	if err != nil || !bytes.HasPrefix(data, []byte("%PDF-")) || !bytes.Contains(data, []byte("/ToUnicode")) {
		t.Fatalf("searchable PDF export failed: %v", err)
	}
	if err := run([]string{"-dir", dir, "-t", "tpdf", "-o", "native.pdf"}, io.Discard, io.Discard); err != nil {
		t.Fatal(err)
	}
	data, err = os.ReadFile(filepath.Join(dir, "native.pdf"))
	if err != nil || !bytes.HasPrefix(data, []byte("%PDF-")) || !bytes.Contains(data, []byte("/ToUnicode")) || !bytes.Contains(data, []byte("/Info")) {
		t.Fatalf("native PDF export failed: %v", err)
	}
	if bytes.Contains(data, []byte("/FontFile")) || bytes.Contains(data, []byte("/CharProcs")) {
		t.Fatal("default TPDF embedded fonts")
	}
	if err := run([]string{"-dir", dir, "-t", "tpdf", "-e", "-o", "embedded.pdf"}, io.Discard, io.Discard); err != nil {
		t.Fatal(err)
	}
	data, err = os.ReadFile(filepath.Join(dir, "embedded.pdf"))
	if err != nil || !bytes.Contains(data, []byte("/FontFile2")) && !bytes.Contains(data, []byte("/CharProcs")) {
		t.Fatalf("embedded TPDF export failed: %v", err)
	}
}
