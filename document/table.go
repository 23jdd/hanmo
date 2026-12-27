package document

import "fmt"

// MaxTableSpan bounds an individual span and the number of implicit columns.
const MaxTableSpan = 10000

// CellPlacement records the zero-based grid position of a TableCell.
type CellPlacement struct {
	Column, RowSpan, ColSpan int
}

type TableGrid struct {
	Columns int
	Rows    [][]CellPlacement
}

// PlaceTable fills the next contiguous run of free columns for each cell.
// Rows may have different numbers of cells; occupied slots are not supplied again.
func PlaceTable(table *Table) (TableGrid, error) {
	if table == nil || len(table.Content) == 0 {
		return TableGrid{}, fmt.Errorf("table needs at least one row")
	}
	grid := TableGrid{Rows: make([][]CellPlacement, len(table.Content))}
	// Each entry is the exclusive final row index of the occupying cell.
	var occupied []int
	for r, node := range table.Content {
		row, ok := node.(*TableRow)
		if !ok || row == nil {
			return TableGrid{}, fmt.Errorf("table row %d must be a TableRow", r+1)
		}
		if len(row.Content) == 0 {
			covered := false
			for _, end := range occupied {
				if end > r {
					covered = true
					break
				}
			}
			if !covered {
				return TableGrid{}, fmt.Errorf("table row %d needs at least one cell or a preceding rowspan", r+1)
			}
		}
		cursor := 0
		for c, node := range row.Content {
			cell, ok := node.(*TableCell)
			if !ok || cell == nil {
				return TableGrid{}, fmt.Errorf("table row %d cell %d must be a TableCell", r+1, c+1)
			}
			rs, cs := cell.RowSpan, cell.ColSpan
			if rs < 0 || rs > MaxTableSpan || cs < 0 || cs > MaxTableSpan {
				return TableGrid{}, fmt.Errorf("table row %d cell %d: invalid rowspan or colspan", r+1, c+1)
			}
			rs, cs = max(1, rs), max(1, cs)
			if rs > len(table.Content)-r {
				return TableGrid{}, fmt.Errorf("table row %d cell %d: rowspan exceeds table rows", r+1, c+1)
			}
			// Skip occupied columns, including runs interrupted by a rowspan.
			for {
				if cursor > MaxTableSpan-cs {
					return TableGrid{}, fmt.Errorf("table exceeds %d columns", MaxTableSpan)
				}
				blocked := false
				for col := cursor; col < min(cursor+cs, len(occupied)); col++ {
					if occupied[col] > r {
						cursor = col + 1
						blocked = true
						break
					}
				}
				if !blocked {
					break
				}
			}
			end := cursor + cs
			if end > len(occupied) {
				occupied = append(occupied, make([]int, end-len(occupied))...)
			}
			for col := cursor; col < end; col++ {
				occupied[col] = r + rs
			}
			grid.Rows[r] = append(grid.Rows[r], CellPlacement{Column: cursor, RowSpan: rs, ColSpan: cs})
			cursor = end
		}
	}
	grid.Columns = len(occupied)
	return grid, nil
}
