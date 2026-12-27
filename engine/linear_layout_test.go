package engine_test

import (
	"image/color"
	"math"
	"strings"
	"testing"

	"github.com/23jdd/Hanmo/engine"
	"github.com/23jdd/Hanmo/layout"
)

func TestLinearLayout(t *testing.T) {
	e, err := engine.New(true)
	if err != nil {
		t.Fatal(err)
	}
	red := color.NRGBA{R: 255, A: 255}
	green := color.NRGBA{G: 128, A: 255}
	blue := color.NRGBA{B: 255, A: 255}
	const page = `page={width=400,height=400,margin=0},`
	tests := []struct {
		name, script string
		want         map[color.NRGBA]layout.Rect
	}{
		{"row", `Row {width=300,height=100,gap=10,align_items="center",
			Block {width=80,height=40,background="red"},
			Block {width=fr(1),height=20,align_self="end",background="green"},
			Block {width="2fr",align_self="stretch",background="blue"}
		}`, map[color.NRGBA]layout.Rect{
			red:   {X: 0, Y: 30, W: 80, H: 40},
			green: {X: 90, Y: 80, W: 200.0 / 3, H: 20},
			blue:  {X: 100 + 200.0/3, W: 400.0 / 3, H: 100},
		}},
		{"column", `Column {width=300,height=300,gap=10,align_items="center",
			Block {width=80,height=50,background="red"},
			Block {width=100,height=fr(1),align_self="end",background="green"},
			Block {height=fr(2),background="blue"}
		}`, map[color.NRGBA]layout.Rect{
			red:   {X: 110, W: 80, H: 50},
			green: {X: 200, Y: 60, W: 100, H: 230.0 / 3},
			blue:  {Y: 70 + 230.0/3, W: 300, H: 460.0 / 3},
		}},
		{"auto and margins", `Row {width=300,padding=10,gap=10,align_items="stretch",
			Block {width=80,height=50,margin=5,background="red"},
			Block {margin=5,background="green"},
			Block {width=fr(2),margin=5,height=10,align_self="end",background="blue"}
		}`, map[color.NRGBA]layout.Rect{
			red:   {X: 15, Y: 15, W: 80, H: 50},
			green: {X: 115, Y: 15, W: 50, H: 50},
			blue:  {X: 185, Y: 55, W: 100, H: 10},
		}},
		{"nested", `Row {width=300,height=100,align_items="stretch",
			Column {width=fr(1),gap=10,
				Block {height=fr(1),background="red"},
				Block {height=fr(2),background="green"}},
			Block {width=fr(2),background="blue"}
		}`, map[color.NRGBA]layout.Rect{
			red:   {W: 100, H: 30},
			green: {Y: 40, W: 100, H: 60},
			blue:  {X: 100, W: 200, H: 100},
		}},
		{"style table and non-inherited alignment", `Column {width=300,style={align_items="end"},
			Row {width=100,height=30,Block {width=50,height=10,background="red"}},
			Block {width=80,height=20,style={align_self="center"},background="blue"}
		}`, map[color.NRGBA]layout.Rect{
			red:  {X: 200, W: 50, H: 10},
			blue: {X: 110, Y: 30, W: 80, H: 20},
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r, err := e.CompileString(`return Document {`+page+tc.script+`}`, t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			if len(r.Layout.Pages) != 1 {
				t.Fatal("expected one page")
			}
			seen := make(map[color.NRGBA]bool)
			for _, b := range r.Layout.Pages[0].Boxes {
				want, ok := tc.want[b.Style.Background]
				if b.Kind != layout.Decoration || !ok {
					continue
				}
				seen[b.Style.Background] = true
				if math.Abs(b.Rect.X-want.X) > 1e-6 || math.Abs(b.Rect.Y-want.Y) > 1e-6 || math.Abs(b.Rect.W-want.W) > 1e-6 || math.Abs(b.Rect.H-want.H) > 1e-6 {
					t.Errorf("color %v: got %+v, want %+v", b.Style.Background, b.Rect, want)
				}
			}
			if len(seen) != len(tc.want) {
				t.Errorf("found %d decorations, want %d", len(seen), len(tc.want))
			}
		})
	}
	t.Run("pagination", func(t *testing.T) {
		r, err := e.CompileString(`return Document {page={width=100,height=100,margin=0}, Column {gap=5, align_items="end", Block {width=50,height=40,background="red"},PageBreak{},Block {width=50,height=40,background="blue"}}}`, t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		if len(r.Layout.Pages) != 2 {
			t.Fatalf("got %d pages", len(r.Layout.Pages))
		}
		for _, p := range r.Layout.Pages {
			if len(p.Boxes) != 1 || p.Boxes[0].Rect.X != 50 || p.Boxes[0].Rect.Y != 0 {
				t.Fatalf("unexpected page boxes %+v", p.Boxes)
			}
		}
	})
	for _, tc := range []struct{ script, want string }{
		{`Row {Block {height=fr(1)}}`, "height fr requires a Column"},
		{`Column {Block {width=fr(1)}}`, "width fr requires a Row"},
		{`Column {Block {height=fr(1)}}`, "requires a definite height"},
		{`Row {Block {width=fr(0)}}`, "fr weight must be positive"},
		{`Row {align_items="auto",Block {}}`, "invalid align_items"},
		{`Row {Block {align_self="invalid"}}`, "invalid align_self"},
		{`Row {width=20,Block {width=20},Block {width=fr(1)}}`, "exceed available space"},
		{`Column {height=20,Block {height=20},Block {height=fr(1)}}`, "leave no space"},
		{`Column {height=100,Block {height=fr(1)},PageBreak{}}`, "PageBreak inside"},
		{`Grid {columns=1,Block {width="1fr"}}`, "width fr requires a Row"},
		{`Paragraph {font_size=fr(1), Text("bad")}`, "invalid font_size"},
	} {
		t.Run(tc.want, func(t *testing.T) {
			_, err := e.CompileString(`return Document {`+page+tc.script+`}`, t.TempDir())
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want %q", err, tc.want)
			}
		})
	}
}
