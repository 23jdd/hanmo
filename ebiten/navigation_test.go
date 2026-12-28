package ebiten

import (
	"math"
	"testing"

	"github.com/23jdd/Hanmo/paint"
)

func TestNavigationTargets(t *testing.T) {
	cases := []struct {
		name         string
		index, count int
		in           navigationInput
		want         int
	}{
		{"next click", 0, 3, navigationInput{click: navNext}, 1},
		{"previous click", 2, 3, navigationInput{click: navPrevious}, 1},
		{"right / down", 0, 3, navigationInput{next: true}, 1},
		{"left / up", 1, 3, navigationInput{previous: true}, 0},
		{"wheel down", 0, 3, navigationInput{wheel: -1}, 1},
		{"wheel up", 2, 3, navigationInput{wheel: 1}, 1},
		{"home", 2, 3, navigationInput{first: true}, 0},
		{"end", 0, 3, navigationInput{last: true}, 2},
		{"first boundary", 0, 3, navigationInput{click: navPrevious}, 0},
		{"last boundary", 2, 3, navigationInput{click: navNext}, 2},
		{"large wheel delta", 0, 3, navigationInput{wheel: -99}, 2},
		{"single page", 0, 1, navigationInput{next: true}, 0},
		{"no pages", 0, 0, navigationInput{next: true}, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := targetPage(tc.index, tc.count, tc.in); got != tc.want {
				t.Fatalf("target page = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestNavigationHitTesting(t *testing.T) {
	for _, s := range []float64{1, 1.25, 1.5, 2} {
		for _, w := range []float64{320, 920} {
			v := &viewer{deviceScale: s}
			n := v.navigationLayout(w*s, 900*s)
			if n.x < 0 || n.x+navWidth*n.scale > w*s+1e-6 || n.y < v.contentHeight(900*s)-1e-6 {
				t.Fatalf("toolbar out of viewport: %+v (scale %v)", n, s)
			}
			click := func(x, y float64) navigationAction { return n.hit(n.x+x*n.scale, n.y+y*n.scale) }
			if click(20, 16) != navPrevious || click(navWidth-20, 16) != navNext ||
				click(navWidth/2, 16) != navNone || click(20, -1) != navNone {
				t.Fatalf("wrong hit test at %vx, %v width", s, w)
			}
			if math.Abs(v.contentHeight(900*s)-(900-navigationHeight)*s) > 1e-6 {
				t.Fatal("page fit overlaps toolbar")
			}
		}
	}
}

// Different page sizes prove that navigation replaces the actual raster,
// not just the title or page counter. Reloading a shorter list clamps the
// preserved index, and a failed page render retains the last good image.
func TestSwitchPageRerasterizesAndPreservesReload(t *testing.T) {
	v := &viewer{dpi: 72, deviceScale: 1}
	defer func() {
		if v.page != nil {
			v.page.Deallocate()
		}
	}()
	list := paint.DisplayList{Pages: []paint.Page{
		{Width: 100, Height: 120},
		{Width: 140, Height: 160},
		{Width: 0, Height: 160}, // deliberate render failure
	}}
	if err := v.load(list, 0); err != nil {
		t.Fatal(err)
	}
	if v.page.Bounds().Dx() != 100 || v.index != 0 {
		t.Fatal("wrong initial page")
	}
	v.status = "Reload failed - see terminal"
	if err := v.switchPage(1); err != nil {
		t.Fatal(err)
	}
	if v.index != 1 || v.page.Bounds().Dx() != 140 || v.status != "Reload failed - see terminal" {
		t.Fatal("page switch did not preserve the reload error or replace the page")
	}
	previous := v.page
	if err := v.switchPage(2); err == nil {
		t.Fatal("accepted invalid page")
	}
	if v.index != 1 || v.page != previous {
		t.Fatal("failed switch discarded last good page")
	}
	if err := v.load(paint.DisplayList{Pages: list.Pages[:1]}, v.index); err != nil {
		t.Fatal(err)
	}
	if v.index != 0 || v.page.Bounds().Dx() != 100 || v.status != "" {
		t.Fatal("reload did not clamp current index")
	}
}
