package plugin

import (
	"strings"
	"testing"

	"github.com/23jdd/Hanmo/document"
)

func TestLuaTableSpans(t *testing.T) {
	r := New()
	defer r.Close()
	doc, err := r.LoadString(`local h=require("hanmo"); return h.Document {h.Table {h.TableRow {h.TableCell {rowspan=2,colspan=3}},h.TableRow {}}}`)
	if err != nil {
		t.Fatal(err)
	}
	cell := doc.Content[0].(*document.Table).Content[0].(*document.TableRow).Content[0].(*document.TableCell)
	if cell.RowSpan != 2 || cell.ColSpan != 3 {
		t.Fatalf("unexpected span: %+v", cell)
	}
	for _, tc := range []struct{ source, want string }{
		{`Table {TableRow {TableCell {rowspan=0}}}`, "rowspan must be an integer"},
		{`Table {TableRow {TableCell {colspan=-1}}}`, "colspan must be an integer"},
		{`Table {TableRow {TableCell {colspan=1.5}}}`, "colspan must be an integer"},
		{`Table {TableRow {TableCell {colspan="2"}}}`, "colspan must be an integer"},
		{`Table {TableRow {TableCell {rowspan=10001}}}`, "rowspan must be an integer"},
		{`Table {TableRow {TableCell {rowspan=2}}}`, "rowspan exceeds table rows"},
		{`Table {TableRow {}}`, "needs at least one cell"},
		{`Block {colspan=2}`, "unknown property"},
	} {
		if _, err := r.LoadString(`return Document {` + tc.source + `}`); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: got %v, want %q", tc.source, err, tc.want)
		}
	}
}
