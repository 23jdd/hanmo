package layout

import (
	"fmt"
	"math"
	"sort"

	"github.com/23jdd/Hanmo/document"
	"github.com/23jdd/Hanmo/style"
)

// canvas positions ordinary block layouts in local content coordinates. Every
// child keeps its normal measurement rules (including wrapping, padding and
// internal layout). Flattening makes the entire canvas indivisible for paging.
func (e *Engine) canvas(children []*document.Styled, width float64, parent style.Computed) (band, error) {
	var out band
	referenceHeight := e.bodyHeight
	if parent.HasHeight {
		// The declared height is a minimum, but percentage positions cannot
		// depend on the eventual auto-grown height without creating a cycle.
		referenceHeight = innerHeight(parent)
	}
	children = append([]*document.Styled(nil), children...)
	sort.SliceStable(children, func(i, j int) bool { return children[i].Style.ZIndex < children[j].Style.ZIndex })
	for i, child := range children {
		s := child.Style.ForBox(width, referenceHeight)
		if math.IsNaN(s.Left) || math.IsInf(s.Left, 0) || s.Left < 0 || s.Left >= width {
			return band{}, fmt.Errorf("Canvas child %d (%s): left outside content width", i+1, child.Node.Kind())
		}
		if math.IsNaN(s.Top) || math.IsInf(s.Top, 0) || s.Top < 0 {
			return band{}, fmt.Errorf("Canvas child %d (%s): invalid top", i+1, child.Node.Kind())
		}
		// As before, auto and percentage widths are based on the horizontal
		// space remaining after the left offset. Margins are measured normally.
		fragments, err := e.measureIn(child, width-s.Left, referenceHeight)
		if err != nil {
			return band{}, fmt.Errorf("Canvas child %d (%s): %w", i+1, child.Node.Kind(), err)
		}
		fragment, err := flatten(fragments)
		if err != nil {
			return band{}, fmt.Errorf("Canvas child %d (%s): %w", i+1, child.Node.Kind(), err)
		}
		out.boxes = append(out.boxes, shifted(fragment.boxes, s.Left, s.Top)...)
		out.height = math.Max(out.height, s.Top+fragment.height)
	}
	return out, nil
}
