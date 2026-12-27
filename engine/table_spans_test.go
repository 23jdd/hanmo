package engine_test

import (
	"image/color"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/23jdd/Hanmo/backend"
	"github.com/23jdd/Hanmo/engine"
	"github.com/23jdd/Hanmo/layout"
	"github.com/23jdd/Hanmo/style"
)

func TestTableSpans(t *testing.T) {
	e, err := engine.New(true)
	if err != nil {
		t.Fatal(err)
	}
	const page = `page={width=400,height=400,margin=0},`
	for _, tc := range []struct {
		name, source string
		want         map[string]layout.Rect
	}{
		{"merged rows and columns", `Table {width=320,gap=10,
			TableRow {TableCell {colspan=2,height=40,background="red"}, TableCell {rowspan=2,height=90,background="blue"}},
			TableRow {background="#eeeeee", TableCell {height=20,background="green"}, TableCell {height=30,background="#ffff00"}},
			TableRow {TableCell {colspan=3,height=20,background="#9933ff"}}
		}`, map[string]layout.Rect{
			"red": {W: 210, H: 45}, "blue": {X: 220, W: 100, H: 90},
			"green": {Y: 55, W: 100, H: 35}, "#ffff00": {X: 110, Y: 55, W: 100, H: 35},
			"#9933ff": {Y: 100, W: 320, H: 20}, "#eeeeee": {Y: 55, W: 320, H: 35},
		}},
		{"combined span", `Table {width=320,gap=10,
			TableRow {TableCell {rowspan=2,colspan=2,background="red"}, TableCell {height=30,background="green"}},
			TableRow {TableCell {height=40,background="blue"}}
		}`, map[string]layout.Rect{
			"red": {W: 210, H: 80}, "green": {X: 220, W: 100, H: 30}, "blue": {X: 220, Y: 40, W: 100, H: 40},
		}},
		{"covered empty row", `Table {width=100,gap=10,
			TableRow {TableCell {rowspan=2,height=60,background="red"}}, TableRow {},
			TableRow {height=20, TableCell {background="blue"}}
		}`, map[string]layout.Rect{
			"red": {W: 100, H: 60}, "blue": {Y: 70, W: 100, H: 20},
		}},
		{"normal table", `Table {width=210,gap=10,
			TableRow {TableCell {height=25,background="red"}, TableCell {height=15,background="green"}},
			TableRow {TableCell {height=20,background="blue"}}
		}`, map[string]layout.Rect{
			"red": {W: 100, H: 25}, "green": {X: 110, W: 100, H: 25}, "blue": {Y: 35, W: 100, H: 20},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, err := e.CompileString(`return Document {`+page+tc.source+`}`, t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			if len(r.Layout.Pages) != 1 {
				t.Fatal("expected one page")
			}
			seen := make(map[string]int)
			for _, b := range r.Layout.Pages[0].Boxes {
				if b.Kind != layout.Decoration {
					continue
				}
				for name, want := range tc.want {
					color, _ := style.ParseColor(name)
					if b.Style.Background != color {
						continue
					}
					seen[name]++
					if math.Abs(b.Rect.X-want.X) > 1e-6 || math.Abs(b.Rect.Y-want.Y) > 1e-6 || math.Abs(b.Rect.W-want.W) > 1e-6 || math.Abs(b.Rect.H-want.H) > 1e-6 {
						t.Errorf("%s: got %+v, want %+v", name, b.Rect, want)
					}
					if name != "#eeeeee" && (!b.BorderTop || !b.BorderBottom) {
						t.Errorf("%s has an incomplete outer border", name)
					}
				}
			}
			for name := range tc.want {
				if seen[name] != 1 {
					t.Errorf("%s: got %d cell decorations, want 1", name, seen[name])
				}
			}
		})
	}
	t.Run("content expands span", func(t *testing.T) {
		r, err := e.CompileString(`return Document {`+page+`Table {width=200,
			TableRow {TableCell {rowspan=2, background="red", Paragraph {Text("one")},Paragraph {Text("two")},Paragraph {Text("three")}}, TableCell {background="blue"}},
			TableRow {TableCell {background="green"}}
		}}`, t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		var merged, top, bottom layout.Rect
		for _, b := range r.Layout.Pages[0].Boxes {
			if b.Kind != layout.Decoration {
				continue
			}
			switch b.Style.Background {
			case mustTableColor("red"):
				merged = b.Rect
			case mustTableColor("blue"):
				top = b.Rect
			case mustTableColor("green"):
				bottom = b.Rect
			}
		}
		if merged.H <= 18 || math.Abs(merged.H-top.H-bottom.H) > 1e-6 || math.Abs(bottom.Y-top.H) > 1e-6 {
			t.Fatalf("bad content sizing: merged=%+v top=%+v bottom=%+v", merged, top, bottom)
		}
	})
	t.Run("pagination", func(t *testing.T) {
		r, err := e.CompileString(`return Document {page={width=200,height=100,margin=0},Table {gap=4,
			TableRow {TableCell {colspan=2,height=50,background="red"}},
			TableRow {TableCell {rowspan=2,background="blue"},TableCell {height=30,background="green"}},
			TableRow {TableCell {height=30,background="#ffff00"}},
			TableRow {TableCell {colspan=2,height=40,background="#9933ff"}}
		}}`, t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		if len(r.Layout.Pages) != 3 {
			t.Fatalf("got %d pages, want 3", len(r.Layout.Pages))
		}
		want := []int{1, 3, 1}
		for i, p := range r.Layout.Pages {
			if len(p.Boxes) != want[i] {
				t.Fatalf("page %d: got %d boxes, want %d", i+1, len(p.Boxes), want[i])
			}
		}
		if b := r.Layout.Pages[1].Boxes[0]; b.Style.Background != mustTableColor("blue") || math.Abs(b.Rect.H-64) > 1e-6 {
			t.Fatalf("bad merged page: %+v", b)
		}
	})
	t.Run("oversized rowspan", func(t *testing.T) {
		_, err := e.CompileString(`return Document {page={width=200,height=100,margin=0},Table {
			TableRow {TableCell {rowspan=2},TableCell {height=60}}, TableRow {TableCell {height=60}}
		}}`, t.TempDir())
		if err == nil || !strings.Contains(err.Error(), "exceeds page body") {
			t.Fatalf("got %v", err)
		}
	})
}

func mustTableColor(name string) color.NRGBA {
	c, err := style.ParseColor(name)
	if err != nil {
		panic(err)
	}
	return c
}

func TestTableSpansExport(t *testing.T) {
	e, err := engine.New(true)
	if err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile("../examples/table_spans.lua")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	r, err := e.CompileString(string(source), dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, ext := range []string{".svg", ".pdf", ".png"} {
		files, err := backend.Export(r.Display, filepath.Join(dir, "merged"+ext), backend.Options{DPI: 72})
		if err != nil {
			t.Fatalf("%s: %v", ext, err)
		}
		if len(files) != 1 {
			t.Fatalf("%s: got %d files", ext, len(files))
		}
		info, err := os.Stat(files[0])
		if err != nil || info.Size() == 0 {
			t.Fatalf("%s: invalid output: %v", ext, err)
		}
	}
}
