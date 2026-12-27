package layout

import (
	"fmt"
	"math"

	"github.com/23jdd/Hanmo/document"
	"github.com/23jdd/Hanmo/style"
)

// Linear containers allocate border-box dimensions, excluding margins and gaps.
func (e *Engine) linearChildren(nodes []*document.Styled, width float64) []document.Styled {
	children := make([]document.Styled, len(nodes))
	for i, n := range nodes {
		children[i] = *n
		children[i].Style = n.Style.ForBox(width, e.bodyHeight)
	}
	return children
}

func innerHeight(s style.Computed) float64 {
	if !s.HasHeight {
		return 0
	}
	return math.Max(0, s.Height-s.Padding.Vertical()-2*s.BorderWidth)
}

func alignment(parent, child style.Computed) string {
	if child.AlignSelf != "" && child.AlignSelf != "auto" {
		return child.AlignSelf
	}
	return parent.AlignItems
}

func alignOffset(mode string, free float64) float64 {
	free = math.Max(0, free)
	switch mode {
	case "center":
		return free / 2
	case "end":
		return free
	default:
		return 0
	}
}

// Paragraph spacing is applied as additional bottom margin by measure.
func verticalMargins(n *document.Styled) float64 {
	m := n.Style.Margin.Vertical()
	if n.Node.Kind() == document.KindParagraph || n.Node.Kind() == document.KindHeading {
		m += n.Style.ParagraphSpacing
	}
	return m
}

func (e *Engine) flexRow(nodes []*document.Styled, width float64, parent style.Computed) (band, error) {
	out := band{height: innerHeight(parent)}
	if len(nodes) == 0 {
		return out, nil
	}
	children := e.linearChildren(nodes, width)
	tracks := make([]float64, len(children))
	weights := make([]float64, len(children))
	space := width - parent.Gap*float64(len(children)-1)
	var weight float64
	for i := range children {
		s := children[i].Style
		tracks[i] = s.Margin.Horizontal()
		space -= tracks[i]
		if s.HasWidth {
			tracks[i] += s.Width
			space -= s.Width
		} else {
			// Auto width keeps the existing behavior: one share of the remainder.
			weights[i] = s.WidthFr
			if weights[i] == 0 {
				weights[i] = 1
			}
			weight += weights[i]
		}
	}
	if space < -1e-6 || (weight > 0 && space <= 0) {
		return band{}, fmt.Errorf("Row widths, margins and gaps exceed available space")
	}
	fragments := make([]band, len(children))
	stretch := make([]bool, len(children))
	for i := range children {
		n := &children[i]
		if weights[i] > 0 {
			allocated := space * (weights[i] / weight)
			tracks[i] += allocated
			if n.Style.WidthFr > 0 {
				n.Style.Width, n.Style.HasWidth, n.Style.WidthFr = allocated, true, 0
			}
		}
		stretch[i] = alignment(parent, n.Style) == "stretch" && !n.Style.HasHeight
		// A definite row height also allows a stretched nested Column to resolve fr.
		if stretch[i] && parent.HasHeight {
			n.Style.Height, n.Style.HasHeight = math.Max(0, innerHeight(parent)-verticalMargins(n)), true
		}
		bs, err := e.measure(n, tracks[i])
		if err != nil {
			return band{}, fmt.Errorf("Row child %d: %w", i+1, err)
		}
		b, err := flatten(bs)
		if err != nil {
			return band{}, err
		}
		fragments[i] = b
		out.height = math.Max(out.height, b.height)
	}
	// Stretch against the common cross size. A nested layout may have an
	// intrinsic minimum larger than the assigned height; retain that size
	// in the row so subsequent document fragments cannot overlap it.
	cross := out.height
	for i := range children {
		n := &children[i]
		b := fragments[i]
		if stretch[i] && b.height < cross-1e-6 {
			n.Style.HasHeight = true
			n.Style.Height = math.Max(0, cross-verticalMargins(n))
			bs, err := e.measure(n, tracks[i])
			if err != nil {
				return band{}, err
			}
			b, err = flatten(bs)
			if err != nil {
				return band{}, err
			}
		}
		fragments[i] = b
		out.height = math.Max(out.height, b.height)
	}
	x := 0.0
	for i := range children {
		n := &children[i]
		b := fragments[i]
		y := alignOffset(alignment(parent, n.Style), out.height-b.height)
		out.boxes = append(out.boxes, shifted(b.boxes, x, y)...)
		x += tracks[i] + parent.Gap
	}
	return out, nil
}

func (e *Engine) flexColumn(nodes []*document.Styled, width float64, parent style.Computed) ([]band, error) {
	children := e.linearChildren(nodes, width)
	fragments := make([][]band, len(children))
	var weight float64
	for i := range children {
		weight += children[i].Style.HeightFr
	}
	if weight > 0 && !parent.HasHeight {
		return nil, fmt.Errorf("Column with height fr children requires a definite height")
	}
	space := innerHeight(parent) - parent.Gap*float64(max(0, len(children)-1))
	for i := range children {
		n := &children[i]
		if n.Style.HeightFr > 0 {
			space -= verticalMargins(n)
			continue
		}
		bs, err := e.measure(n, width)
		if err != nil {
			return nil, fmt.Errorf("Column child %d: %w", i+1, err)
		}
		fragments[i] = bs
		space -= height(bs)
	}
	if weight > 0 && space <= 0 {
		return nil, fmt.Errorf("Column heights, margins and gaps leave no space for fr children")
	}
	var out []band
	for i := range children {
		n := &children[i]
		bs := fragments[i]
		if n.Style.HeightFr > 0 {
			n.Style.Height = space * (n.Style.HeightFr / weight)
			n.Style.HasHeight, n.Style.HeightFr = true, 0
			var err error
			bs, err = e.measure(n, width)
			if err != nil {
				return nil, fmt.Errorf("Column child %d: %w", i+1, err)
			}
		}
		// The normal Column keeps auto width filling its cross-axis. Explicit
		// widths can align in the remaining space, excluding outer margins.
		free := 0.0
		if n.Style.HasWidth {
			free = width - n.Style.Width - n.Style.Margin.Horizontal()
		}
		x := alignOffset(alignment(parent, n.Style), free)
		for j := range bs {
			if weight > 0 && bs[j].pageBreak {
				return nil, fmt.Errorf("PageBreak inside a Column with fr children")
			}
			bs[j].boxes = shifted(bs[j].boxes, x, 0)
		}
		if i > 0 && parent.Gap > 0 && len(bs) > 0 && !bs[0].pageBreak && len(out) > 0 && !out[len(out)-1].pageBreak {
			bs[0].boxes = shifted(bs[0].boxes, 0, parent.Gap)
			bs[0].height += parent.Gap
		}
		out = append(out, bs...)
	}
	return out, nil
}
