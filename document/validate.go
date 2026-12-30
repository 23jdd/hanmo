package document

import (
	"fmt"
	"math"
	"net/url"
	"reflect"
	"strings"
	"unicode"

	"github.com/23jdd/Hanmo/style"
)

// Validate checks semantic structure without measuring or painting anything.
// A node may be reused, but cycles in its ancestor chain are forbidden.
func Validate(root *Document) error {
	if root == nil {
		return fmt.Errorf("Document: nil root")
	}
	return validate(root, "Document", make(map[uintptr]bool), false)
}

func validate(node Node, path string, ancestors map[uintptr]bool, inLink bool) error {
	if node == nil {
		return fmt.Errorf("%s: nil node", path)
	}
	value := reflect.ValueOf(node)
	if value.Kind() == reflect.Pointer {
		if value.IsNil() {
			return fmt.Errorf("%s: nil node", path)
		}
		id := value.Pointer()
		if ancestors[id] {
			return fmt.Errorf("%s: cycle in document tree", path)
		}
		ancestors[id] = true
		defer delete(ancestors, id)
	}

	switch n := node.(type) {
	case *Document:
		if n.Style().Width.Unit == style.Fr || n.Style().Height.Unit == style.Fr {
			return fmt.Errorf("%s: fr requires a Row or Column parent", path)
		}
		if n.Page.Width.IsSet() || n.Page.Height.IsSet() {
			w, e1 := n.Page.Width.ToPoints()
			h, e2 := n.Page.Height.ToPoints()
			if e1 != nil || e2 != nil || w <= 0 || h <= 0 {
				return fmt.Errorf("%s: page dimensions must be positive absolute lengths", path)
			}
		}
	case *Heading:
		if n.Level < 1 || n.Level > 6 {
			return fmt.Errorf("%s: heading level must be between 1 and 6", path)
		}
	case *Link:
		if inLink {
			return fmt.Errorf("%s: nested Link is not allowed", path)
		}
		inLink = true
		u, err := url.Parse(n.Href)
		if err != nil || strings.IndexFunc(n.Href, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) >= 0 ||
			!((u.Scheme == "https" || u.Scheme == "http") && u.Hostname() != "" ||
				(u.Scheme == "mailto" || u.Scheme == "tel") && (u.Opaque != "" || u.Path != "")) {
			return fmt.Errorf("%s: Link href must be an absolute http, https, mailto or tel URL", path)
		}
	case *Image:
		if c := n.Crop; c != nil {
			for _, v := range []float64{c.X, c.Y, c.Width, c.Height} {
				if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
					return fmt.Errorf("%s: invalid image crop", path)
				}
			}
			if c.Width <= 0 || c.Height <= 0 {
				return fmt.Errorf("%s: crop width and height must be positive", path)
			}
		}
		if strings.TrimSpace(n.Source) == "" {
			return fmt.Errorf("%s: image source is required", path)
		}
	case *Divider:
		if n.Thickness.IsSet() {
			if n.Thickness.Unit == style.Fr || n.Thickness.Value <= 0 || n.Thickness.Validate() != nil {
				return fmt.Errorf("%s: Divider thickness must be a positive, non-fractional length", path)
			}
		}
	case *Shape:
		switch n.Type {
		case "", "rect", "rounded_rect", "ellipse", "circle", "line", "path", "polygon", "arc", "sector", "arrow", "star", "ring":
		default:
			return fmt.Errorf("%s: unsupported shape %q", path, n.Type)
		}
		if err := n.Drawing.Validate(); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		if n.Type == "path" {
			if len(n.Path) == 0 || n.Path[0].Op != "M" {
				return fmt.Errorf("%s: path must begin with M", path)
			}
			counts := map[string]int{"M": 2, "L": 2, "Q": 4, "C": 6, "Z": 0}
			for _, seg := range n.Path {
				count, ok := counts[seg.Op]
				if !ok || len(seg.Args) != count {
					return fmt.Errorf("%s: invalid path command %q", path, seg.Op)
				}
				for _, v := range seg.Args {
					if math.IsNaN(v) || math.IsInf(v, 0) || math.Abs(v) > 1e6 {
						return fmt.Errorf("%s: invalid path coordinate", path)
					}
				}
			}
		}
	case *Chart:
		if err := n.Validate(); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
	case *Grid:
		if n.Columns < 1 || n.Columns > 100 {
			return fmt.Errorf("%s: grid columns must be 1..100", path)
		}
	case *Table:
		if len(n.Content) == 0 {
			return fmt.Errorf("%s: table needs at least one row", path)
		}
	}

	regions := map[Kind]bool{}
	for i, child := range node.Children() {
		childPath := fmt.Sprintf("%s.children[%d]", path, i)
		if child == nil || (reflect.ValueOf(child).Kind() == reflect.Pointer && reflect.ValueOf(child).IsNil()) {
			return fmt.Errorf("%s: nil node", childPath)
		}
		if !allows(node.Kind(), child.Kind()) {
			return fmt.Errorf("%s: %s cannot contain %s", childPath, node.Kind(), child.Kind())
		}
		if child.Style().Width.Unit == style.Fr && node.Kind() != KindRow {
			return fmt.Errorf("%s: width fr requires a Row parent", childPath)
		}
		if child.Style().Height.Unit == style.Fr && (node.Kind() != KindColumn || child.Kind() == KindPageBreak) {
			return fmt.Errorf("%s: height fr requires a Column parent and a layout box", childPath)
		}
		if child.Kind() == KindHeader || child.Kind() == KindFooter {
			if regions[child.Kind()] {
				return fmt.Errorf("%s: duplicate %s", childPath, child.Kind())
			}
			regions[child.Kind()] = true
		}
		if err := validate(child, childPath, ancestors, inLink); err != nil {
			return err
		}
	}
	if table, ok := node.(*Table); ok {
		if _, err := PlaceTable(table); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
	}
	return nil
}

func allows(parent, child Kind) bool {
	switch parent {
	case KindDocument:
		if child == KindHeader || child == KindFooter {
			return true
		}
		fallthrough
	case KindBlock, KindColumn:
		if child == KindPageBreak {
			return true
		}
		fallthrough
	case KindRow, KindGrid, KindCanvas, KindTableCell, KindHeader, KindFooter:
		switch child {
		case KindBlock, KindParagraph, KindHeading, KindImage, KindRow, KindColumn, KindShape, KindChart, KindDivider, KindTable, KindGrid, KindCanvas:
			return true
		}
	case KindTable:
		return child == KindTableRow
	case KindTableRow:
		return child == KindTableCell
	case KindParagraph, KindHeading, KindSpan, KindLink, KindIns, KindDel, KindEm, KindStrong, KindMark, KindSub, KindSup, KindCode:
		if IsSemanticInline(child) {
			return true
		}
		switch child {
		case KindText, KindSpan, KindImage, KindLineBreak, KindLink, KindPageNumber, KindPageCount:
			return true
		}
	}
	return false
}
