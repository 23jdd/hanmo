package engine_test

import (
	"os"
	"testing"

	"github.com/23jdd/Hanmo/engine"
	"github.com/23jdd/Hanmo/layout"
	"github.com/23jdd/Hanmo/style"
)

func TestEnumExample(t *testing.T) {
	e, err := engine.New(true)
	if err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile("../examples/enums.lua")
	if err != nil {
		t.Fatal(err)
	}
	r, err := e.CompileString(string(source), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Layout.Pages) != 1 || len(r.Display.Pages) != 1 {
		t.Fatal("expected one rendered page")
	}
	navy, _ := style.ParseColor("#000080")
	teal, _ := style.ParseColor("#008080")
	centered, bold, shape := false, false, false
	for _, b := range r.Layout.Pages[0].Boxes {
		if b.Kind == layout.GlyphRun {
			centered = centered || b.Style.TextAlign == "center"
			bold = bold || (b.Style.FontWeight == "700" && b.Style.Color == navy)
		}
		if b.Kind == layout.Shape && b.Shape == "ellipse" && b.Style.Color == teal {
			shape = true
		}
	}
	if !centered || !bold || !shape {
		t.Fatalf("enum styles not propagated: centered=%v bold=%v ellipse=%v", centered, bold, shape)
	}
}
