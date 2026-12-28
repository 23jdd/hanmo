package engine_test

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/23jdd/Hanmo/engine"
	"github.com/23jdd/Hanmo/layout"
	"github.com/23jdd/Hanmo/style"
)

func canvasRect(t *testing.T, boxes []layout.Box, hex string, want layout.Rect) int {
	t.Helper()
	c, err := style.ParseColor(hex)
	if err != nil {
		t.Fatal(err)
	}
	first := -1
	var got layout.Rect
	for i, b := range boxes {
		if b.Kind != layout.Decoration || b.Style.Background != c {
			continue
		}
		if first < 0 {
			first, got = i, b.Rect
			continue
		}
		// Multi-band block decorations (e.g. a Column) are fragmented before
		// Canvas flattens them again; measure the full border-box extent.
		x, y := math.Min(got.X, b.Rect.X), math.Min(got.Y, b.Rect.Y)
		right, bottom := math.Max(got.X+got.W, b.Rect.X+b.Rect.W), math.Max(got.Y+got.H, b.Rect.Y+b.Rect.H)
		got = layout.Rect{X: x, Y: y, W: right - x, H: bottom - y}
	}
	if first < 0 {
		t.Fatalf("missing Canvas child %s", hex)
	}
	if math.Abs(got.X-want.X) > 1e-6 || math.Abs(got.Y-want.Y) > 1e-6 || math.Abs(got.W-want.W) > 1e-6 || math.Abs(got.H-want.H) > 1e-6 {
		t.Errorf("%s: got %+v, want %+v", hex, got, want)
	}
	return first
}

func TestCanvasBlockChildren(t *testing.T) {
	e, err := engine.New(true)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	f, err := os.Create(filepath.Join(dir, "sample.png"))
	if err != nil {
		t.Fatal(err)
	}
	img := image.NewNRGBA(image.Rect(0, 0, 8, 8))
	img.SetNRGBA(0, 0, color.NRGBA{A: 255})
	if err := png.Encode(f, img); err != nil {
		f.Close()
		t.Fatal(err)
	}
	f.Close()
	r, err := e.CompileString(`return Document {
		page={width=500,height=500,margin=0}, font_size=10,
		Canvas {width=400,height=280,padding=10,border_width=2,
			Paragraph {left=10,top=5,width=80,height=24,margin=0,background="#aa0001",Text("Paragraph")},
			Heading {left=100,top=5,width=80,height=24,margin=0,font_size=10,level=3,background="#aa0002",Text("Heading")},
			Block {left=10,top=40,width=80,height=35,background="#aa0003",Paragraph{margin=0,Text("Block")}},
			Row {left=100,top=40,width=100,height=35,background="#aa0004",
				Block{width=fr(1),height=15,background="#aa0014"},Block{width=fr(2),height=15}},
			Column {left=210,top=40,width=80,height=35,background="#aa0005",
				Block{height=fr(1),background="#aa0015"},Block{height=fr(1)}},
			Grid {left=10,top=90,width=80,height=30,columns=2,background="#aa0006",Block{height=12},Block{height=12}},
			Table {left=100,top=90,width=100,height=30,background="#aa0007",
				TableRow{TableCell{Paragraph{margin=0,Text("A")}},TableCell{Paragraph{margin=0,Text("B")}}}},
			Canvas {left=210,top=90,width=80,height=30,background="#aa0008",
				Block{left=4,top=3,width=12,height=12,background="#aa0018"}},
			Shape {left=10,top=140,width=20,height=20,type="rect",color="#aa0009"},
			Image {left=40,top=140,width=20,height=20,src="sample.png"},
			Divider {left=70,top=140,width=25,thickness=2,color="#aa000a"}
		}
	}`, dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Layout.Pages) != 1 {
		t.Fatalf("got %d pages, want 1", len(r.Layout.Pages))
	}
	boxes := r.Layout.Pages[0].Boxes
	for _, tc := range []struct {
		hex string
		box layout.Rect
	}{
		{"#aa0001", layout.Rect{X: 22, Y: 17, W: 80, H: 24}},
		{"#aa0002", layout.Rect{X: 112, Y: 17, W: 80, H: 24}},
		{"#aa0003", layout.Rect{X: 22, Y: 52, W: 80, H: 35}},
		{"#aa0004", layout.Rect{X: 112, Y: 52, W: 100, H: 35}},
		{"#aa0005", layout.Rect{X: 222, Y: 52, W: 80, H: 35}},
		{"#aa0006", layout.Rect{X: 22, Y: 102, W: 80, H: 30}},
		{"#aa0007", layout.Rect{X: 112, Y: 102, W: 100, H: 30}},
		{"#aa0008", layout.Rect{X: 222, Y: 102, W: 80, H: 30}},
		{"#aa0014", layout.Rect{X: 112, Y: 52, W: 100.0 / 3, H: 15}},
		{"#aa0015", layout.Rect{X: 222, Y: 52, W: 80, H: 17.5}},
		{"#aa0018", layout.Rect{X: 226, Y: 105, W: 12, H: 12}},
	} {
		canvasRect(t, boxes, tc.hex, tc.box)
	}
	var shape, image, divider, glyph bool
	for _, b := range boxes {
		switch {
		case b.Kind == layout.Shape && b.Rect == (layout.Rect{X: 22, Y: 152, W: 20, H: 20}):
			shape = true
		case b.Kind == layout.Image && b.Rect == (layout.Rect{X: 52, Y: 152, W: 20, H: 20}):
			image = true
		case b.Kind == layout.Shape && b.Rect == (layout.Rect{X: 82, Y: 152, W: 25, H: 2}):
			divider = true
		case b.Kind == layout.GlyphRun:
			glyph = true
		}
	}
	if !shape || !image || !divider || !glyph {
		t.Fatalf("shape=%v image=%v divider=%v glyph=%v", shape, image, divider, glyph)
	}
}

func TestCanvasSizingAndPagination(t *testing.T) {
	e, err := engine.New(true)
	if err != nil {
		t.Fatal(err)
	}
	t.Run("percentage positioning", func(t *testing.T) {
		r, err := e.CompileString(`return Document{page={width=300,height=300,margin=0},
			Canvas{width=200,height=100,padding=10,
				Block{left=percent(25),top=percent(50),width=percent(50),height=percent(25),background="red"}}}`, t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		canvasRect(t, r.Layout.Pages[0].Boxes, "red", layout.Rect{X: 55, Y: 50, W: 67.5, H: 20})
	})
	t.Run("auto height and overlapping paint order", func(t *testing.T) {
		r, err := e.CompileString(`return Document{page={width=200,height=200,margin=0},
			Canvas{width=100,height=20,padding=5,
				Block{left=10,top=20,width=40,height=30,background="red"},
				Block{left=15,top=25,width=20,height=10,background="blue"}},
			Block{width=100,height=10,background="green"}}`, t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		boxes := r.Layout.Pages[0].Boxes
		red := canvasRect(t, boxes, "red", layout.Rect{X: 15, Y: 25, W: 40, H: 30})
		blue := canvasRect(t, boxes, "blue", layout.Rect{X: 20, Y: 30, W: 20, H: 10})
		canvasRect(t, boxes, "green", layout.Rect{Y: 60, W: 100, H: 10})
		if red >= blue {
			t.Fatal("children are not painted in declaration order")
		}
	})
	t.Run("indivisible", func(t *testing.T) {
		r, err := e.CompileString(`return Document{page={width=150,height=100,margin=0},
			Block{height=60}, Canvas{Block{left=10,top=10,width=40,height=40,background="red"},
			Block{left=50,top=20,width=30,height=30,background="blue"}}}`, t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		if len(r.Layout.Pages) != 2 {
			t.Fatalf("got %d pages, want 2", len(r.Layout.Pages))
		}
		canvasRect(t, r.Layout.Pages[1].Boxes, "red", layout.Rect{X: 10, Y: 10, W: 40, H: 40})
		canvasRect(t, r.Layout.Pages[1].Boxes, "blue", layout.Rect{X: 50, Y: 20, W: 30, H: 30})
	})
}

func TestCanvasInvalidChildren(t *testing.T) {
	e, err := engine.New(true)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ child, want string }{
		{`Text("inline")`, "Canvas cannot contain Text"},
		{`Span{Text("inline")}`, "Canvas cannot contain Span"},
		{`PageBreak{}`, "Canvas cannot contain PageBreak"},
		{`TableRow{TableCell{}}`, "Canvas cannot contain TableRow"},
		{`TableCell{}`, "Canvas cannot contain TableCell"},
		{`Header{}`, "Canvas cannot contain Header"},
		{`Block{PageBreak{}}`, "PageBreak inside an indivisible layout"},
		{`Block{width=fr(1)}`, "width fr requires a Row"},
		{`Column{height=fr(1)}`, "height fr requires a Column"},
		{`Block{left=100}`, "left outside content width"},
		{`Block{left=70,width=40}`, "exceeds"},
	} {
		t.Run(tc.child, func(t *testing.T) {
			_, err := e.CompileString(`return Document{Canvas{width=100,`+tc.child+`}}`, t.TempDir())
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want %q", err, tc.want)
			}
		})
	}
}

func TestCanvasExample(t *testing.T) {
	e, err := engine.New(true)
	if err != nil {
		t.Fatal(err)
	}
	r, err := e.CompileFile(filepath.Join("..", "examples", "canvas.lua"))
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Display.Pages) != 1 {
		t.Fatalf("Canvas example produced %d pages, want 1", len(r.Display.Pages))
	}
}
