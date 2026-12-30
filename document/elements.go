package document

import "github.com/23jdd/Hanmo/style"

const (
	KindRow       Kind = "Row"
	KindColumn    Kind = "Column"
	KindPageBreak Kind = "PageBreak"
	KindShape     Kind = "Shape"
	KindChart     Kind = "Chart"
	KindDivider   Kind = "Divider"
	KindTable     Kind = "Table"
	KindTableRow  Kind = "TableRow"
	KindTableCell Kind = "TableCell"
	KindGrid      Kind = "Grid"
	KindCanvas    Kind = "Canvas"
	KindHeader    Kind = "Header"
	KindFooter    Kind = "Footer"
)

type Row struct {
	Base
	Content []Node
}

func (*Row) Kind() Kind         { return KindRow }
func (n *Row) Children() []Node { return n.Content }

type Column struct {
	Base
	Content []Node
}

func (*Column) Kind() Kind         { return KindColumn }
func (n *Column) Children() []Node { return n.Content }

type PageBreak struct{ Base }

func (*PageBreak) Kind() Kind { return KindPageBreak }

// Shape is a vector rectangle, ellipse or diagonal line. Canvas children can
// set left/top positions, otherwise a shape participates in normal block flow.
type Shape struct {
	Base
	Type    string
	Path    []PathSegment
	Drawing ShapeDrawing
}

// PathSegment is a semantic vector command in local point coordinates.
// M/L take two coordinates, Q four, C six and Z none.
type PathSegment struct {
	Op   string
	Args []float64
}

func (*Shape) Kind() Kind { return KindShape }

// Divider is a horizontal rule in block flow. An unset thickness is 1pt.
type Divider struct {
	Base
	Thickness style.Length
}

func (*Divider) Kind() Kind { return KindDivider }

type Table struct {
	Base
	Content []Node
}

func (*Table) Kind() Kind         { return KindTable }
func (n *Table) Children() []Node { return n.Content }

type TableRow struct {
	Base
	Content []Node
}

func (*TableRow) Kind() Kind         { return KindTableRow }
func (n *TableRow) Children() []Node { return n.Content }

type TableCell struct {
	Base
	Content []Node
	// Zero is the Go zero-value default (one row/column).
	RowSpan, ColSpan int
}

func (*TableCell) Kind() Kind         { return KindTableCell }
func (n *TableCell) Children() []Node { return n.Content }

type Grid struct {
	Base
	Columns int
	Content []Node
}

func (*Grid) Kind() Kind         { return KindGrid }
func (n *Grid) Children() []Node { return n.Content }

// Canvas is an absolute-positioned block container. Each child is measured
// normally and positioned by its left/top offset from the content origin.
// Children may overlap and are painted in document order.
type Canvas struct {
	Base
	Content []Node
}

func (*Canvas) Kind() Kind         { return KindCanvas }
func (n *Canvas) Children() []Node { return n.Content }

type Header struct {
	Base
	Content []Node
}

func (*Header) Kind() Kind         { return KindHeader }
func (n *Header) Children() []Node { return n.Content }

type Footer struct {
	Base
	Content []Node
}

func (*Footer) Kind() Kind         { return KindFooter }
func (n *Footer) Children() []Node { return n.Content }
