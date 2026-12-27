package layout

import (
	"fmt"
	"math"
	"sort"

	"github.com/23jdd/Hanmo/document"
	"github.com/23jdd/Hanmo/style"
)

type tableCellLayout struct {
	document.CellPlacement
	row              int
	width, minHeight float64
	style            style.Computed
	content          band
}

// Measure content once at the allocated span width. Wrapping the flattened
// content only after the rows are sized produces a single cell background
// and a continuous outer border, without borders between the spanned tracks.
func (e *Engine) measureTableCell(n *document.Styled, tableWidth, available float64) (tableCellLayout, error) {
	s := n.Style.ForBox(tableWidth, e.bodyHeight)
	w := available - s.Margin.Horizontal()
	if s.HasWidth {
		w = s.Width
	}
	if w < 0 || w > available-s.Margin.Horizontal()+1e-6 {
		return tableCellLayout{}, fmt.Errorf("cell width %.2fpt exceeds span width %.2fpt", w, available)
	}
	inner := w - s.Padding.Horizontal() - 2*s.BorderWidth
	if inner <= 0 {
		return tableCellLayout{}, fmt.Errorf("table cell has no inner width")
	}
	bs, err := e.vertical(n.Children, inner, s.Gap)
	if err != nil {
		return tableCellLayout{}, err
	}
	content, err := flatten(bs)
	if err != nil {
		return tableCellLayout{}, err
	}
	h := content.height + s.Padding.Vertical() + 2*s.BorderWidth
	if s.HasHeight {
		h = math.Max(h, s.Height)
	}
	return tableCellLayout{width: w, minHeight: h + s.Margin.Vertical(), style: s, content: content}, nil
}

func (e *Engine) table(n *document.Styled, table *document.Table, width, gap float64) ([]band, error) {
	grid, err := document.PlaceTable(table)
	if err != nil {
		return nil, err
	}
	space := width - gap*float64(grid.Columns-1)
	if space <= 0 {
		return nil, fmt.Errorf("table column gaps exceed width")
	}
	track := space / float64(grid.Columns)
	rows := make([][]tableCellLayout, len(grid.Rows))
	heights := make([]float64, len(rows))
	rowStyles := make([]style.Computed, len(rows))
	var spans []tableCellLayout
	for r, placements := range grid.Rows {
		rowStyles[r] = n.Children[r].Style.ForBox(width, e.bodyHeight)
		if rowStyles[r].HasHeight {
			heights[r] = rowStyles[r].Height
		}
		for c, p := range placements {
			available := track*float64(p.ColSpan) + gap*float64(p.ColSpan-1)
			cell, err := e.measureTableCell(n.Children[r].Children[c], width, available)
			if err != nil {
				return nil, fmt.Errorf("table row %d cell %d: %w", r+1, c+1, err)
			}
			cell.CellPlacement, cell.row = p, r
			rows[r] = append(rows[r], cell)
			if p.RowSpan == 1 {
				heights[r] = math.Max(heights[r], cell.minHeight)
			} else {
				spans = append(spans, cell)
			}
		}
	}
	// First satisfy one-row cells, then grow the covered rows to meet the
	// minimum height of each spanning cell. Shorter constraints go first.
	sort.SliceStable(spans, func(i, j int) bool { return spans[i].RowSpan < spans[j].RowSpan })
	for _, cell := range spans {
		h := gap * float64(cell.RowSpan-1)
		for r := cell.row; r < cell.row+cell.RowSpan; r++ {
			h += heights[r]
		}
		if deficit := cell.minHeight - h; deficit > 0 {
			share := deficit / float64(cell.RowSpan)
			for r := cell.row; r < cell.row+cell.RowSpan; r++ {
				heights[r] += share
			}
		}
	}
	// Prefix sums make the positioning of rows and spans independent of
	// the order in which their minimum heights were calculated.
	offsets := make([]float64, len(rows)+1)
	for r, h := range heights {
		offsets[r+1] = offsets[r] + h + gap
	}
	var result []band
	for start := 0; start < len(rows); {
		// A page break is safe only if no cell crosses the row boundary.
		// Transitively connected rowspan intervals form one indivisible band.
		end := start + 1
		for r := start; r < end; r++ {
			for _, cell := range rows[r] {
				end = max(end, r+cell.RowSpan)
			}
		}
		lead := 0.0
		if start > 0 {
			lead = gap
		}
		b := band{height: offsets[end] - offsets[start] - gap + lead}
		// Paint all row backgrounds before cells so a later row cannot cover
		// a spanning cell originating in an earlier row.
		for r := start; r < end; r++ {
			if rowStyles[r].Background.A != 0 && heights[r] > 0 {
				b.boxes = append(b.boxes, Box{Kind: Decoration, Rect: Rect{Y: lead + offsets[r] - offsets[start], W: width, H: heights[r]}, Style: rowStyles[r]})
			}
		}
		for r := start; r < end; r++ {
			for _, cell := range rows[r] {
				x := float64(cell.Column) * (track + gap)
				y := lead + offsets[r] - offsets[start]
				h := offsets[r+cell.RowSpan] - offsets[r] - gap
				s := cell.style
				s.HasHeight = true
				s.Height = math.Max(0, h-s.Margin.Vertical())
				wrapped := wrapBox([]band{cell.content}, s, cell.width)
				b.boxes = append(b.boxes, shifted(wrapped[0].boxes, x, y)...)
			}
		}
		result = append(result, b)
		start = end
	}
	return result, nil
}
