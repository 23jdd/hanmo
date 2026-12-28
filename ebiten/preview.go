// Package ebiten provides Hanmo's native display-list preview.
package ebiten

import (
	"context"
	"fmt"
	"image/color"
	"math"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/23jdd/Hanmo/gg"
	"github.com/23jdd/Hanmo/paint"
	"github.com/23jdd/Hanmo/watch"
	eb "github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	// previewMargin is the gap around the page, in device-independent pixels.
	previewMargin = 16
	// resizeDelay debounces rasterization while the window is being dragged.
	resizeDelay      = 150 * time.Millisecond
	navigationHeight = 44 // height of the page toolbar in device-independent pixels
)

type viewer struct {
	list      paint.DisplayList
	index     int
	page      *eb.Image
	pageScale float64 // physical pixels per page point used to rasterize page
	// dpi overrides the raster resolution. Zero auto-fits the display so the
	// page bitmap maps 1:1 to physical pixels; a positive value keeps the old
	// fixed-resolution behavior and is useful for comparing output.
	dpi         float64
	updates     <-chan watch.Result[paint.DisplayList]
	watchErrors <-chan error
	status      string

	// Ebiten lays games out in device-independent pixels and then scales the
	// result to the native framebuffer. Keeping screenW/screenH in physical
	// pixels makes that final scale 1:1, so nothing samples the frame twice.
	screenW, screenH int
	deviceScale      float64
	pendingScale     float64
	resizeAt         time.Time

	statusImage     *eb.Image
	statusKey       string
	navigationImage *eb.Image
	navigationKey   navigationKey
	wheelRemainder  float64
}

func (v *viewer) title() {
	base := "Hanmo"
	if len(v.list.Pages) > 0 {
		base += fmt.Sprintf(" | Page %d/%d", v.index+1, len(v.list.Pages))
	}
	if v.status != "" {
		base += " | " + v.status
	}
	eb.SetWindowTitle(base)
}

// fitScale returns the physical pixels per page point needed to fit a page
// inside the preview area.
func fitScale(pageWidth, pageHeight, screenWidth, screenHeight, margin float64) float64 {
	if pageWidth <= 0 || pageHeight <= 0 {
		return 1
	}
	availW := math.Max(1, screenWidth-2*margin)
	availH := math.Max(1, screenHeight-2*margin)
	return math.Min(availW/pageWidth, availH/pageHeight)
}

// renderScale returns the scale at which the page should be rasterized so
// that it is drawn 1:1 on the physical screen. Rasterizing at any other scale
// makes Ebiten resample the page image and blurs text.
func (v *viewer) renderScale(page paint.Page) float64 {
	if v.dpi > 0 {
		return v.dpi / 72
	}
	s := v.deviceScale
	if s <= 0 {
		s = 1
	}
	if v.screenW <= 0 || v.screenH <= 0 {
		return 2 // 144 DPI fallback before the first Layout call
	}
	return fitScale(page.Width, page.Height, float64(v.screenW), v.contentHeight(float64(v.screenH)), previewMargin*s)
}

func (v *viewer) rasterize(page paint.Page) (*eb.Image, float64, error) {
	scale := v.renderScale(page)
	raster, err := gg.Render(page, scale*72)
	if err != nil {
		return nil, 0, err
	}
	return eb.NewImageFromImage(raster), scale, nil
}

func (v *viewer) replacePage(page *eb.Image, scale float64) {
	if v.page != nil {
		v.page.Deallocate()
	}
	v.page, v.pageScale = page, scale
}

func (v *viewer) clearStatusImage() {
	if v.statusImage != nil {
		v.statusImage.Deallocate()
	}
	v.statusImage = nil
	v.statusKey = ""
}

// load commits a new page only after rasterization succeeds.
func (v *viewer) load(list paint.DisplayList, index int) error {
	if len(list.Pages) == 0 {
		return fmt.Errorf("no pages to preview")
	}
	index = clampPage(index, len(list.Pages))
	page, scale, err := v.rasterize(list.Pages[index])
	if err != nil {
		return err
	}
	v.replacePage(page, scale)
	v.list, v.index = list, index
	v.pendingScale = scale
	v.resizeAt = time.Time{}
	v.status = ""
	v.clearStatusImage()
	v.title()
	return nil
}

func (v *viewer) showError(err error) {
	v.status = "Reload failed - see terminal"
	fmt.Fprintln(os.Stderr, "Preview:", err)
	v.title()
}

// syncRaster rerasterizes the current page after the window size or device
// scale changes. It waits until resizing stops so a drag does not trigger a
// full-page rasterization on every frame.
func (v *viewer) syncRaster() {
	if v.page == nil || v.screenW <= 0 || v.screenH <= 0 || len(v.list.Pages) == 0 {
		return
	}
	page := v.list.Pages[v.index]
	scale := v.renderScale(page)
	if math.Abs(scale-v.pageScale) < 1e-9 {
		v.pendingScale = scale
		v.resizeAt = time.Time{}
		return
	}
	now := time.Now()
	if v.pendingScale != scale || v.resizeAt.IsZero() {
		v.pendingScale = scale
		v.resizeAt = now
		return
	}
	if now.Sub(v.resizeAt) < resizeDelay {
		return
	}
	img, rasterScale, err := v.rasterize(page)
	if err != nil {
		v.showError(err)
		v.resizeAt = now
		return
	}
	v.replacePage(img, rasterScale)
	v.pendingScale = rasterScale
	v.resizeAt = time.Time{}
}

func (v *viewer) Update() error {
	if inpututil.IsKeyJustPressed(eb.KeyEscape) {
		return eb.Termination
	}
	if v.watchErrors != nil {
		select {
		case err, ok := <-v.watchErrors:
			if !ok {
				v.watchErrors = nil
			} else {
				fmt.Fprintln(os.Stderr, "File watch:", err)
			}
		default:
		}
	}
	if v.updates != nil {
		select {
		case r, ok := <-v.updates:
			if !ok {
				v.updates = nil
			} else if r.Err != nil {
				v.showError(r.Err)
			} else if err := v.load(r.Value, v.index); err != nil {
				v.showError(err)
			} else {
				fmt.Printf("Preview reloaded: %d page(s)\n", len(r.Value.Pages))
			}
		default:
		}
	}
	if len(v.list.Pages) == 0 {
		return nil
	}
	next := v.pageNavigation()
	if v.page == nil || next != v.index {
		if err := v.switchPage(next); err != nil {
			v.status = "Page render failed - see terminal"
			fmt.Fprintln(os.Stderr, "Preview:", err)
			v.title()
		}
	}
	v.syncRaster()
	return nil
}

func (v *viewer) drawStatus(screen *eb.Image, message string) {
	s := v.deviceScale
	if s <= 0 {
		s = 1
	}
	key := fmt.Sprintf("%g\n%s", s, message)
	if v.statusImage == nil || v.statusKey != key {
		v.clearStatusImage()
		lines := strings.Split(message, "\n")
		width := 0
		for _, line := range lines {
			width = max(width, utf8.RuneCountInString(line))
		}
		img := eb.NewImage(max(1, width*6+2), max(1, len(lines)*16+2))
		ebitenutil.DebugPrintAt(img, message, 0, 0)
		v.statusImage, v.statusKey = img, key
	}
	op := &eb.DrawImageOptions{Filter: eb.FilterLinear}
	op.GeoM.Scale(s, s)
	op.GeoM.Translate(math.Round(8*s), math.Round(8*s))
	screen.DrawImage(v.statusImage, op)
}

func (v *viewer) Draw(screen *eb.Image) {
	screen.Fill(color.RGBA{R: 35, G: 40, B: 50, A: 255})
	w, h := float64(screen.Bounds().Dx()), float64(screen.Bounds().Dy())
	if v.page != nil {
		pw, ph := float64(v.page.Bounds().Dx()), float64(v.page.Bounds().Dy())
		scale := 1.0
		if v.pageScale > 0 && v.index < len(v.list.Pages) {
			scale = v.renderScale(v.list.Pages[v.index]) / v.pageScale
		}
		op := &eb.DrawImageOptions{Filter: eb.FilterNearest}
		op.GeoM.Scale(scale, scale)
		x, y := (w-pw*scale)/2, (v.contentHeight(h)-ph*scale)/2
		if math.Abs(scale-1) < 1e-9 {
			// Keep the 1:1 raster pixel-aligned so text edges stay sharp.
			x, y = math.Round(x), math.Round(y)
		} else {
			op.Filter = eb.FilterLinear
		}
		op.GeoM.Translate(x, y)
		screen.DrawImage(v.page, op)
	}
	if len(v.list.Pages) > 0 {
		v.drawNavigation(screen)
	}
	if v.status != "" {
		// Keep the last good page in view and make failures visible without a modal.
		message := v.status
		if strings.HasPrefix(message, "Reload failed") {
			message += "\nSave a corrected file to retry."
		}
		v.drawStatus(screen, message)
	} else if v.statusImage != nil {
		v.clearStatusImage()
	}
}

// Layout reports the surface in physical pixels. Ebiten calls LayoutF when it
// is available, which preserves the fractional outside size that Windows
// reports at scale factors such as 125% and 150%; Layout remains as the
// integer fallback required by ebiten.Game.
func (v *viewer) Layout(w, h int) (int, int) {
	sw, sh := v.layout(float64(w), float64(h))
	return int(sw), int(sh)
}

func (v *viewer) LayoutF(w, h float64) (float64, float64) {
	return v.layout(w, h)
}

func (v *viewer) layout(w, h float64) (float64, float64) {
	s := eb.Monitor().DeviceScaleFactor()
	if s <= 0 {
		s = 1
	}
	v.deviceScale = s
	v.screenW = max(1, int(math.Round(w*s)))
	v.screenH = max(1, int(math.Round(h*s)))
	return float64(v.screenW), float64(v.screenH)
}

func run(v *viewer) error {
	if v.deviceScale == 0 {
		v.deviceScale = 1
	}
	eb.SetWindowSize(920, 900)
	eb.SetWindowSizeLimits(320, 240, -1, -1)
	eb.SetWindowResizingMode(eb.WindowResizingModeEnabled)
	v.title()
	return eb.RunGame(v)
}

// Run previews an already compiled display list. A dpi of zero renders at the
// display's physical resolution so text stays sharp.
func Run(list paint.DisplayList, dpi float64) error {
	if len(list.Pages) == 0 {
		return fmt.Errorf("no pages to preview")
	}
	return run(&viewer{list: list, dpi: dpi})
}

// RunWatched starts a preview that recompiles on project source changes.
// A failed reload does not discard the last successful preview.
func RunWatched(dir string, compile func() (paint.DisplayList, error), dpi float64) error {
	if compile == nil {
		return fmt.Errorf("missing preview compiler")
	}
	tree, err := watch.New(dir, 180*time.Millisecond)
	if err != nil {
		return err
	}
	defer tree.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	updates := watch.Reload(ctx, tree, compile)
	return run(&viewer{updates: updates, watchErrors: tree.Errors(), status: "Compiling document...", dpi: dpi})
}
