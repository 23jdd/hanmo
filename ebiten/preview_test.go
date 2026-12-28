package ebiten

import (
	"math"
	"testing"

	"github.com/23jdd/Hanmo/gg"
	"github.com/23jdd/Hanmo/paint"
)

func TestRenderScaleFitsPhysicalScreen(t *testing.T) {
	page := paint.Page{Width: 595.2755905511812, Height: 841.8897637795277}
	v := &viewer{screenW: 1380, screenH: 1350, deviceScale: 1.5}
	scale := v.renderScale(page)

	img, err := gg.Render(page, scale*72)
	if err != nil {
		t.Fatal(err)
	}
	bounds := img.Bounds()
	margin := 2 * previewMargin * 1.5
	availW := 1380 - margin
	availH := 1350 - margin - navigationHeight*1.5
	if float64(bounds.Dx()) > availW || float64(bounds.Dy()) > availH {
		t.Fatalf("raster %dx%d does not fit in the available %vx%v", bounds.Dx(), bounds.Dy(), availW, availH)
	}
	if math.Abs(float64(bounds.Dx())-availW) > 1 && math.Abs(float64(bounds.Dy())-availH) > 1 {
		t.Fatalf("raster %dx%d does not fill the available %vx%v", bounds.Dx(), bounds.Dy(), availW, availH)
	}
}

func TestRenderScaleFollowsDeviceScale(t *testing.T) {
	page := paint.Page{Width: 600, Height: 800}
	normal := &viewer{screenW: 920, screenH: 900, deviceScale: 1}
	hidpi := &viewer{screenW: 1840, screenH: 1800, deviceScale: 2}
	if got, want := hidpi.renderScale(page), 2*normal.renderScale(page); math.Abs(got-want) > 1e-9 {
		t.Fatalf("high-DPI scale = %v, want %v", got, want)
	}
}

func TestRenderScaleExplicitDPI(t *testing.T) {
	page := paint.Page{Width: 600, Height: 800}
	v := &viewer{dpi: 288, screenW: 920, screenH: 900, deviceScale: 1}
	if got, want := v.renderScale(page), 288.0/72; math.Abs(got-want) > 1e-9 {
		t.Fatalf("explicit DPI scale = %v, want %v", got, want)
	}
}
