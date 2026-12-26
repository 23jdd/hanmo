package engine_test

import (
	"bytes"
	"encoding/xml"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/23jdd/Hanmo/backend"
	"github.com/23jdd/Hanmo/engine"
	"github.com/23jdd/Hanmo/layout"
	"github.com/23jdd/Hanmo/paint"
)

func TestSevenLayerPipeline(t *testing.T) {
	dir := t.TempDir()
	img := image.NewNRGBA(image.Rect(0, 0, 16, 20))
	for y := 0; y < 20; y++ {
		for x := 0; x < 16; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 255, G: 80, B: 40, A: 128})
		}
	}
	f, err := os.Create(filepath.Join(dir, "icon.png"))
	if err != nil {
		t.Fatal(err)
	}
	if err = png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	f.Close()
	e, err := engine.New(true)
	if err != nil {
		t.Fatal(err)
	}
	source := `
 return Document {
   page={width=pt(220),height=pt(240),margin=pt(12)},
   font_family="Go",font_size=pt(10),
   Header { Paragraph {Text("Repeated header")} },
   Footer { Paragraph {Text("Repeated footer")} },
   Heading {level=2, Text("Hanmo")},
   Paragraph {Text("hello "),Span{font_size=pt(22),color="#2255ee",Text("World")},Text(" "),Image{src="icon.png",width=pt(12)},Text(" next"),LineBreak{},Text("next line")},
   Row {gap=4,Block {background="#e7eaf0",padding=4,Paragraph{Text("Left")}},Column{Paragraph{Text("Right")}}},
   Grid {columns=2,gap=4,Paragraph{Text("A")},Paragraph{Text("B")}},
   Table {TableRow {TableCell{Paragraph{Text("A")}},TableCell{Paragraph{Text("B")}}}},
   Canvas {height=pt(40),Shape{type="rect",width=30,height=20,color="#ff0000"},Shape{type="ellipse",left=40,width=20,height=20,color="#008000"},Shape{type="path",left=70,width=20,height=20,path={{"M",0,0},{"Q",10,20,20,0},{"Z"}}}},
   Image {src="icon.png",width=pt(20)},
   PageBreak {},
   Paragraph{Text(string.rep("automatic wrapping and pagination ",45))}
 }
 `
	result, err := e.CompileString(source, dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Layout.Pages) < 3 {
		t.Fatalf("expected automatic and explicit pagination, got %d", len(result.Layout.Pages))
	}
	if len(result.Display.Pages) != len(result.Layout.Pages) {
		t.Fatal("page mismatch")
	}
	mixed := false
	imgCount := 0
	for _, p := range result.Layout.Pages {
		for i, b := range p.Boxes {
			if b.Kind == layout.Image {
				imgCount++
			}
			if b.Kind == layout.GlyphRun && b.Style.FontSize == 22 {
				for _, other := range p.Boxes[:i] {
					if other.Kind == layout.GlyphRun && other.Style.FontSize == 10 && other.Rect.Y == b.Rect.Y {
						mixed = true
					}
				}
			}
		}
	}
	if !mixed || imgCount < 2 {
		t.Fatalf("mixed baseline=%v, images=%d", mixed, imgCount)
	}
	for _, ext := range []string{".pdf", ".svg", ".png"} {
		files, err := backend.Export(result.Display, filepath.Join(dir, "result"+ext), backend.Options{DPI: 72})
		if err != nil {
			t.Fatal(err)
		}
		want := len(result.Display.Pages)
		if ext == ".pdf" {
			want = 1
		}
		if len(files) != want {
			t.Fatalf("%s: got %d files, want %d", ext, len(files), want)
		}
		data, err := os.ReadFile(files[0])
		if err != nil {
			t.Fatal(err)
		}
		switch ext {
		case ".pdf":
			if !bytes.HasPrefix(data, []byte("%PDF-1.4")) || !bytes.Contains(data, []byte("/SMask")) {
				t.Fatal("PDF missing header or image alpha mask")
			}
		case ".svg":
			if !bytes.Contains(data, []byte("<path")) || !bytes.Contains(data, []byte("data:image/png;base64,")) {
				t.Fatal("SVG missing paths or images")
			}
			d := xml.NewDecoder(bytes.NewReader(data))
			for {
				_, err = d.Token()
				if err == io.EOF {
					break
				}
				if err != nil {
					t.Fatal(err)
				}
			}
		case ".png":
			raster, err := png.Decode(bytes.NewReader(data))
			if err != nil {
				t.Fatal(err)
			}
			if raster.Bounds().Dx() != 220 || raster.Bounds().Dy() != 240 {
				t.Fatal("incorrect PNG dimensions")
			}
			nonwhite := 0
			for y := 0; y < 240; y++ {
				for x := 0; x < 220; x++ {
					r, g, b, _ := raster.At(x, y).RGBA()
					if r != 65535 || g != 65535 || b != 65535 {
						nonwhite++
					}
				}
			}
			if nonwhite < 100 {
				t.Fatal("blank raster page")
			}
		}
	}
}

func TestPaintCommandsAndInvalidLayout(t *testing.T) {
	e, err := engine.New(true)
	if err != nil {
		t.Fatal(err)
	}
	result, err := e.CompileString(`return Document{Paragraph{Text("hello")}}`, ".")
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Display.Pages) != 1 || len(result.Display.Pages[0].Commands) == 0 || result.Display.Pages[0].Commands[0].Kind != paint.PathCommand {
		t.Fatal("text did not produce vector paths")
	}
	for _, source := range []string{
		`return Document{Paragraph{font_size=-1,Text("bad")}}`,
		`return Document{page={width=50,height=50,margin=30},Paragraph{Text("bad")}}`,
		`return Document{page={width=100,height=100},Shape{height=200}}`,
		`return Document{Shape{type="path",path={{"L",0,0}}}}`,
	} {
		if _, err := e.CompileString(source, "."); err == nil {
			t.Fatalf("accepted invalid layout: %s", source)
		}
	}
}

func TestLocalLuaModule(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "component.lua"), []byte(`return function() return Paragraph{Text("local module")} end`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.lua"), []byte(`return Document{require("component")()}`), 0600); err != nil {
		t.Fatal(err)
	}
	e, err := engine.New(true)
	if err != nil {
		t.Fatal(err)
	}
	result, err := e.CompileFile(filepath.Join(dir, "main.lua"))
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Display.Pages[0].Commands) == 0 {
		t.Fatal("empty output")
	}
	if !strings.Contains(string(result.Document.Content[0].Kind()), "Paragraph") {
		t.Fatal("module did not construct element")
	}
}
