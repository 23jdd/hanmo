package engine_test

import (
	"image/color"
	"math"
	"path/filepath"
	"strings"
	"testing"

	"github.com/23jdd/Hanmo/backend"
	"github.com/23jdd/Hanmo/engine"
	"github.com/23jdd/Hanmo/layout"
)

func TestDivider(t *testing.T) {
	e, err := engine.New(true)
	if err != nil {
		t.Fatal(err)
	}
	t.Run("geometry and export", func(t *testing.T) {
		dir := t.TempDir()
		r, err := e.CompileString(`local h = require("hanmo")
		return Document {page={width=200,height=100,margin=10}, color="#112233",
			Block {width=100,padding=5,
				h.Divider(),
				Divider {width=percent(50), thickness=pt(2), height=10, color="red", margin={top=3,bottom=4}},
				Divider {width=30, thickness="0.5em", font_size=8, padding=1, color="blue"}
			}
		}`, dir)
		if err != nil {
			t.Fatal(err)
		}
		if len(r.Layout.Pages) != 1 {
			t.Fatal("expected one page")
		}
		want := []struct {
			rect  layout.Rect
			color color.NRGBA
		}{
			{layout.Rect{X: 15, Y: 15, W: 90, H: 1}, color.NRGBA{R: 17, G: 34, B: 51, A: 255}},
			{layout.Rect{X: 15, Y: 23, W: 45, H: 2}, color.NRGBA{R: 255, A: 255}},
			{layout.Rect{X: 16, Y: 34, W: 28, H: 4}, color.NRGBA{B: 255, A: 255}},
		}
		var lines []layout.Box
		for _, b := range r.Layout.Pages[0].Boxes {
			if b.Kind == layout.Shape {
				lines = append(lines, b)
			}
		}
		if len(lines) != len(want) {
			t.Fatalf("got %d dividers", len(lines))
		}
		for i, b := range lines {
			w := want[i]
			if b.Shape != "rect" || b.Style.Color != w.color || math.Abs(b.Rect.X-w.rect.X) > 1e-6 || math.Abs(b.Rect.Y-w.rect.Y) > 1e-6 || math.Abs(b.Rect.W-w.rect.W) > 1e-6 || math.Abs(b.Rect.H-w.rect.H) > 1e-6 {
				t.Errorf("divider %d: got %+v, want %+v", i, b, w)
			}
		}
		for _, ext := range []string{".pdf", ".svg", ".png"} {
			files, err := backend.Export(r.Display, filepath.Join(dir, "divider"+ext), backend.Options{DPI: 72})
			if err != nil || len(files) != 1 {
				t.Fatalf("%s: files=%v err=%v", ext, files, err)
			}
		}
	})
	t.Run("row allocation", func(t *testing.T) {
		r, err := e.CompileString(`return Document { page={width=200,height=100,margin=0}, Row {height=40,align_items="stretch",gap=10,
			Block {width=fr(1)}, Divider {width=fr(1),thickness=2,color="red"}
		}}`, t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		if len(r.Layout.Pages) != 1 || len(r.Layout.Pages[0].Boxes) != 1 {
			t.Fatal("expected one divider")
		}
		if got := r.Layout.Pages[0].Boxes[0].Rect; got != (layout.Rect{X: 105, Y: 19, W: 95, H: 2}) {
			t.Fatalf("got %+v", got)
		}
	})
	t.Run("pagination", func(t *testing.T) {
		r, err := e.CompileString(`return Document {page={width=100,height=100,margin=0}, Block {height=95}, Divider {thickness=10}}`, t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		if len(r.Layout.Pages) != 2 || len(r.Layout.Pages[1].Boxes) != 1 || r.Layout.Pages[1].Boxes[0].Rect != (layout.Rect{W: 100, H: 10}) {
			t.Fatal("divider should move intact to next page")
		}
	})
	for _, tc := range []struct{ source, want string }{
		{`Divider {thickness=0}`, "thickness must be a positive"},
		{`Divider {thickness=-1}`, "thickness must be a positive"},
		{`Divider {thickness=fr(1)}`, "thickness must be a positive"},
		{`Divider {Paragraph {Text("invalid")}}`, "leaf elements cannot contain children"},
		{`Paragraph {Divider {}}`, "cannot contain Divider"},
	} {
		if _, err := e.CompileString(`return Document {`+tc.source+`}`, t.TempDir()); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: got %v, want %q", tc.source, err, tc.want)
		}
	}
}
