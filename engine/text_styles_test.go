package engine_test

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/23jdd/Hanmo/backend"
	"github.com/23jdd/Hanmo/engine"
	"github.com/23jdd/Hanmo/layout"
	"github.com/23jdd/Hanmo/paint"
)

func TestTextStylesPipeline(t *testing.T) {
	e, err := engine.New(true)
	if err != nil {
		t.Fatal(err)
	}
	result, err := e.CompileString(`
 return Document{
    font_size=pt(10),
    page={width=pt(320),height=pt(400),margin=pt(10)},
    Paragraph{
      Ins("I"), Del("D"), Em("E"), Strong("B"), Mark("M"), Code("C"), Ins{Del("nested")},
      Sub("2"), Sup("3"), Span{font_size=em(2),Text("large")},
      Span{font_size=rem(1.5),Text("root")},
      Text{value="Styled",text_decoration={"underline","overline"},decoration_style="wavy",decoration_color="#ff0000",
        font_size=pt(20),font_weight=600,text_fill={from="#ff0000",to="#0000ff"},opacity=.8,
        text_shadow={x=1,y=2,blur=2},text_stroke={width=.5,color="#000000"}}
    },
    Paragraph{writing_mode="vertical-rl",height=pt(100),Text("Vertical test")},
    Block{width=percent(50),background="#dddddd",Paragraph{Text("Half")}}
 }`, ".")
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]bool{}
	for _, page := range result.Layout.Pages {
		for _, b := range page.Boxes {
			if b.Kind == layout.GlyphRun {

				s := b.Style
				if s.TextDecoration == "underline" {
					found["ins"] = true
				}
				if s.TextDecoration == "line-through" {
					found["del"] = true
				}
				if s.FontStyle == "italic" {
					found["em"] = true
				}
				if s.FontWeight == "bold" {
					found["strong"] = true
				}
				if s.FontFamily == "monospace" {
					found["code"] = true
				}
				if s.BaselineShift < 0 {
					found["sub"] = true
				}
				if s.BaselineShift > 0 {
					found["sup"] = true
				}
				if s.FontSize == 20 {
					found["em unit"] = true
				}
				if s.FontSize == 15 {
					found["rem"] = true
				}
				if b.Run.Output.Direction.IsVertical() {
					found["vertical"] = true
				}
			} else if b.Kind == layout.Decoration {
				if b.Style.Background.R == 255 && b.Style.Background.G == 241 {
					found["mark"] = true
				}
				if b.Rect.W == 150 {
					found["percent"] = true
				}
			}
		}
	}
	for _, name := range []string{"ins", "del", "em", "strong", "mark", "code", "sub", "sup", "em unit", "rem", "vertical", "percent"} {
		if !found[name] {
			t.Errorf("missing %s", name)
		}
	}
	count := 0
	for _, p := range result.Display.Pages {
		for _, c := range p.Commands {
			if c.Kind == paint.PathCommand && c.Brush.Gradient != nil {
				count++
			}
		}
	}
	if count == 0 {
		t.Fatal("no gradient paint command")
	}
	dir := t.TempDir()
	for _, ext := range []string{".pdf", ".svg", ".png"} {
		files, err := backend.Export(result.Display, filepath.Join(dir, "styles"+ext), backend.Options{DPI: 72})
		if err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(files[0])
		if err != nil {
			t.Fatal(err)
		}
		switch ext {
		case ".pdf":
			if !bytes.Contains(data, []byte("/ShadingType 2")) {
				t.Fatal("missing PDF shading")
			}
		case ".svg":
			if !bytes.Contains(data, []byte("linearGradient")) {
				t.Fatal("missing SVG gradient")
			}
		case ".png":
			if _, err := png.Decode(bytes.NewReader(data)); err != nil {
				t.Fatal(err)
			}
		}
	}
}
