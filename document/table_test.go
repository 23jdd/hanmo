package document

import (
	"reflect"
	"strings"
	"testing"
)

func TestPlaceTable(t *testing.T) {
	table := &Table{Content: []Node{
		&TableRow{Content: []Node{&TableCell{}, &TableCell{RowSpan: 2}, &TableCell{}}},
		&TableRow{Content: []Node{&TableCell{ColSpan: 2}}},
		&TableRow{Content: []Node{&TableCell{ColSpan: 4}}},
	}}
	grid, err := PlaceTable(table)
	if err != nil {
		t.Fatal(err)
	}
	want := TableGrid{Columns: 4, Rows: [][]CellPlacement{
		{{Column: 0, RowSpan: 1, ColSpan: 1}, {Column: 1, RowSpan: 2, ColSpan: 1}, {Column: 2, RowSpan: 1, ColSpan: 1}},
		{{Column: 2, RowSpan: 1, ColSpan: 2}},
		{{Column: 0, RowSpan: 1, ColSpan: 4}},
	}}
	if !reflect.DeepEqual(grid, want) {
		t.Fatalf("got %+v, want %+v", grid, want)
	}
	if err := Validate(New(table)); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		cell *TableCell
		want string
	}{
		{&TableCell{RowSpan: -1}, "invalid rowspan or colspan"},
		{&TableCell{ColSpan: MaxTableSpan + 1}, "invalid rowspan or colspan"},
		{&TableCell{RowSpan: 2}, "rowspan exceeds table rows"},
	} {
		if err := Validate(New(&Table{Content: []Node{&TableRow{Content: []Node{tc.cell}}}})); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("got %v, want %q", err, tc.want)
		}
	}
}
