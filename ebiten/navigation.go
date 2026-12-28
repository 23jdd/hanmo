package ebiten

import (
	"fmt"
	"image/color"
	"math"
	"strings"

	eb "github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	navWidth       = 320
	navHeight      = 32
	navButtonWidth = 92
)

type navigationAction uint8

const (
	navNone navigationAction = iota
	navPrevious
	navNext
)

type navigationKey struct {
	index, count int
	hover        navigationAction
}

type navigationLayout struct {
	x, y, scale float64
}

func (v *viewer) scaleFactor() float64 {
	if v.deviceScale <= 0 {
		return 1
	}
	return v.deviceScale
}

// Keep the navigation bar outside the page area; at automatic DPI the page
// still fits entirely in the remaining physical framebuffer.
func (v *viewer) contentHeight(screenHeight float64) float64 {
	return math.Max(1, screenHeight-navigationHeight*v.scaleFactor())
}

func (v *viewer) navigationLayout(w, h float64) navigationLayout {
	s := v.scaleFactor()
	// The panel also fits a narrow window or an unusual DPI scaling factor.
	scale := math.Min(s, math.Max(1, w-16*s)/navWidth)
	top := v.contentHeight(h)
	return navigationLayout{x: (w - navWidth*scale) / 2, y: top + (h-top-navHeight*scale)/2, scale: scale}
}

func (n navigationLayout) hit(x, y float64) navigationAction {
	x, y = (x-n.x)/n.scale, (y-n.y)/n.scale
	if y < 0 || y >= navHeight || x < 0 || x >= navWidth {
		return navNone
	}
	if x < navButtonWidth {
		return navPrevious
	}
	if x >= navWidth-navButtonWidth {
		return navNext
	}
	return navNone
}

func clampPage(index, count int) int {
	return max(0, min(index, count-1))
}

// Wheel, buttons and keyboard all navigate through the same bounded state.
type navigationInput struct {
	previous, next, first, last bool
	click                       navigationAction
	wheel                       int // positive wheel movement goes to the previous page
}

func targetPage(index, count int, in navigationInput) int {
	if count <= 0 {
		return 0
	}
	switch {
	case in.first:
		index = 0
	case in.last:
		index = count - 1
	case in.click == navPrevious:
		index--
	case in.click == navNext:
		index++
	case in.previous:
		index--
	case in.next:
		index++
	default:
		index -= in.wheel
	}
	return clampPage(index, count)
}

func (v *viewer) pageNavigation() int {
	in := navigationInput{
		previous: inpututil.IsKeyJustPressed(eb.KeyLeft) || inpututil.IsKeyJustPressed(eb.KeyUp) || inpututil.IsKeyJustPressed(eb.KeyPageUp),
		next:     inpututil.IsKeyJustPressed(eb.KeyRight) || inpututil.IsKeyJustPressed(eb.KeyDown) || inpututil.IsKeyJustPressed(eb.KeyPageDown),
		first:    inpututil.IsKeyJustPressed(eb.KeyHome),
		last:     inpututil.IsKeyJustPressed(eb.KeyEnd),
	}
	if inpututil.IsMouseButtonJustPressed(eb.MouseButtonLeft) {
		x, y := eb.CursorPosition()
		in.click = v.navigationLayout(float64(v.screenW), float64(v.screenH)).hit(float64(x), float64(y))
	}
	// Trackpads may emit fractional wheel deltas; accumulate a full step.
	_, dy := eb.Wheel()
	v.wheelRemainder += dy
	steps := math.Trunc(v.wheelRemainder)
	v.wheelRemainder -= steps
	// Bound unusual wheel deltas before converting to an index.
	in.wheel = int(math.Max(-float64(len(v.list.Pages)), math.Min(float64(len(v.list.Pages)), steps)))
	return targetPage(v.index, len(v.list.Pages), in)
}

// Keep the last good raster and current index if rasterization fails. A
// successful page switch must not hide an outstanding source reload error.
func (v *viewer) switchPage(index int) error {
	status := v.status
	if err := v.load(v.list, index); err != nil {
		return err
	}
	if strings.HasPrefix(status, "Reload failed") {
		v.status = status
		v.title()
	}
	return nil
}

func (v *viewer) drawNavigation(screen *eb.Image) {
	w, h := float64(screen.Bounds().Dx()), float64(screen.Bounds().Dy())
	top := v.contentHeight(h)
	ebitenutil.DrawRect(screen, 0, top, w, h-top, color.RGBA{R: 30, G: 35, B: 44, A: 255})
	ebitenutil.DrawRect(screen, 0, top, w, math.Max(1, v.scaleFactor()), color.RGBA{R: 55, G: 63, B: 76, A: 255})
	panel := v.navigationLayout(w, h)
	x, y := eb.CursorPosition()
	hover := panel.hit(float64(x), float64(y))
	count := len(v.list.Pages)
	if hover == navPrevious && v.index == 0 || hover == navNext && v.index >= count-1 {
		hover = navNone
	}
	key := navigationKey{index: v.index, count: count, hover: hover}
	if v.navigationImage == nil || v.navigationKey != key {
		if v.navigationImage != nil {
			v.navigationImage.Deallocate()
		}
		img := eb.NewImage(navWidth, navHeight)
		button := func(action navigationAction, x float64, label string, enabled bool) {
			col := color.RGBA{R: 44, G: 50, B: 61, A: 255}
			if enabled {
				col = color.RGBA{R: 59, G: 69, B: 84, A: 255}
				if action == hover {
					col = color.RGBA{R: 78, G: 94, B: 113, A: 255}
				}
			}
			ebitenutil.DrawRect(img, x, 0, navButtonWidth, navHeight, col)
			// An inactive button never changes the index at page boundaries.
			ebitenutil.DebugPrintAt(img, label, int(x)+(navButtonWidth-len(label)*6)/2, (navHeight-16)/2)
		}
		button(navPrevious, 0, "< Prev", v.index > 0)
		button(navNext, navWidth-navButtonWidth, "Next >", v.index < count-1)
		label := fmt.Sprintf("Page %d / %d", v.index+1, count)
		ebitenutil.DebugPrintAt(img, label, (navWidth-len(label)*6)/2, (navHeight-16)/2)
		v.navigationImage, v.navigationKey = img, key
	}
	op := &eb.DrawImageOptions{Filter: eb.FilterLinear}
	op.GeoM.Scale(panel.scale, panel.scale)
	op.GeoM.Translate(math.Round(panel.x), math.Round(panel.y))
	screen.DrawImage(v.navigationImage, op)
}
