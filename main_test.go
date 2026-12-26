package main

import (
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
		{"-dir", dir, "-dpi", "0"},
		{"preview", "-dir", dir, "../other.lua"},
	} {
		if _, err := parse(args, io.Discard); err == nil {
			t.Errorf("accepted invalid flags %v", args)
		}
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
}
