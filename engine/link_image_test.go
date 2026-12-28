package engine_test

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/23jdd/Hanmo/backend"
	"github.com/23jdd/Hanmo/engine"
	"github.com/23jdd/Hanmo/layout"
	"github.com/23jdd/Hanmo/pdf"
	"github.com/23jdd/Hanmo/svg"
)

func TestLinkPipeline(t *testing.T) {
	e, err := engine.New(true)
	if err != nil {
		t.Fatal(err)
	}
	r, err := e.CompileString(`
        local h = require("hanmo")
        return Document {
            page = { width = pt(130), height = pt(100), margin = pt(8) },
            font_family = "Go",
            Paragraph { Text("Before "), h.Link { href = "https://example.com/?a=1&b=2",
                Text(string.rep("linked words ", 30)), Strong("bold") }, Text(" after") },
            Paragraph { Link { href = "mailto:hello@example.com" } }
        }`, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	count, linkedPages := 0, 0
	for _, page := range r.Display.Pages {
		if len(page.Links) > 0 {
			linkedPages++
		}
		for _, link := range page.Links {
			rect := link.Rect
			if rect.W <= 0 || rect.H <= 0 || rect.X < 0 || rect.Y < 0 ||
				rect.X+rect.W > page.Width+1e-6 || rect.Y+rect.H > page.Height+1e-6 {
				t.Fatalf("invalid link rect: %+v", rect)
			}
			count++
		}
	}
	if count < 5 || linkedPages < 2 {
		t.Fatalf("missing wrapped/paginated links: %d across %d pages", count, linkedPages)
	}
	for _, write := range []func() ([]byte, error){
		func() ([]byte, error) { var b bytes.Buffer; err := pdf.Write(&b, r.Display); return b.Bytes(), err },
		func() ([]byte, error) {
			var b bytes.Buffer
			err := pdf.WriteSearchable(&b, r.Display)
			return b.Bytes(), err
		},
	} {
		data, err := write()
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Count(data, []byte("/Subtype /Link")) != count || !bytes.Contains(data, []byte("/Annots [")) ||
			!bytes.Contains(data, []byte(fmt.Sprintf("/URI <%X>", []byte("https://example.com/?a=1&b=2")))) {
			t.Fatal("missing PDF URI annotations")
		}
	}
	var b bytes.Buffer
	if err := svg.Write(&b, r.Display.Pages[0]); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), `<a xlink:href="https://example.com/?a=1&amp;b=2">`) {
		t.Fatal("missing escaped SVG link")
	}
	for _, input := range []string{
		`Link { href = "javascript:alert(1)", Text("bad") }`,
		`Link { href = "https://", Text("bad") }`,
		`Link { href = "https://example.com", Span { Link { href = "https://example.org" } } }`,
	} {
		if _, err := e.CompileString("return Document { Paragraph { "+input+" } }", t.TempDir()); err == nil {
			t.Errorf("accepted invalid Link: %s", input)
		}
	}
}

func TestImageFitPipeline(t *testing.T) {
	dir := t.TempDir()
	img := image.NewNRGBA(image.Rect(0, 0, 80, 40))
	for y := 0; y < 40; y++ {
		for x := 0; x < 80; x++ {
			c := color.NRGBA{R: 255, A: 255}
			if x >= 20 && x < 60 {
				c = color.NRGBA{G: 255, A: 255}
			}
			img.SetNRGBA(x, y, c)
		}
	}
	f, err := os.Create(filepath.Join(dir, "wide.png"))
	if err != nil {
		t.Fatal(err)
	}
	if err = png.Encode(f, img); err != nil {
		f.Close()
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "wide.svg"), []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="80" height="40" viewBox="0 0 80 40"><rect width="80" height="40" fill="#ff0000"/><rect x="20" width="40" height="40" fill="#00ff00"/></svg>`), 0600); err != nil {
		t.Fatal(err)
	}
	e, err := engine.New(true)
	if err != nil {
		t.Fatal(err)
	}

	for _, src := range []string{"wide.png", "wide.svg"} {
		for _, tc := range []struct {
			fit                string
			w, h, drawW, drawH float64
			green              bool
		}{
			{"fill", 60, 60, 60, 60, false},
			{"contain", 60, 60, 60, 30, false},
			{"cover", 60, 60, 60, 60, true},
			{"none", 30, 30, 30, 30, true},
			{"scale-down", 100, 100, 60, 30, false},
		} {
			t.Run(src+"/"+tc.fit, func(t *testing.T) {
				r, err := e.CompileString(fmt.Sprintf(`return Document { Image { src=%q, width=%g, height=%g, style={object_fit=%q} } }`, src, tc.w, tc.h, tc.fit), dir)
				if err != nil {
					t.Fatal(err)
				}
				found := false
				for _, box := range r.Layout.Pages[0].Boxes {
					if box.Kind != layout.Image {
						continue
					}
					found = true
					if math.Abs(box.Rect.W-tc.drawW) > 1e-6 || math.Abs(box.Rect.H-tc.drawH) > 1e-6 {
						t.Fatalf("draw rect: %+v", box.Rect)
					}
					c := color.NRGBAModel.Convert(box.Image.At(0, box.Image.Bounds().Dy()/2)).(color.NRGBA)
					if tc.green && c.G < 240 {
						t.Fatalf("expected green cropped edge, got %+v", c)
					}
					if !tc.green && c.R < 240 {
						t.Fatalf("expected red edge, got %+v", c)
					}
				}
				if !found {
					t.Fatal("no image")
				}
			})
		}
	}
	// Test manual cropping before fitting and inline images through every backend.
	r, err := e.CompileString(`return Document {
        Paragraph { Link { href="https://example.com", Image { src="wide.svg",
            crop={x=20,y=0,width=40,height=40}, width=pt(30), height=pt(40), object_fit=ObjectFit.CONTAIN } } },
        Canvas { width=pt(100), height=pt(60), Image { src="wide.png", left=10, top=5,
            crop={x=20,y=0,width=40,height=40}, width=pt(30), height=pt(30) } }
    }`, dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Display.Pages[0].Links) != 1 {
		t.Fatal("expected one clickable image")
	}
	for _, box := range r.Layout.Pages[0].Boxes {
		if box.Kind == layout.Image {
			c := color.NRGBAModel.Convert(box.Image.At(0, 0)).(color.NRGBA)
			if c.G < 240 {
				t.Fatalf("manual crop not green: %+v", c)
			}
		}
	}
	for _, ext := range []string{".pdf", ".png", ".svg"} {
		if _, err := backend.Export(r.Display, filepath.Join(dir, "fit"+ext), backend.Options{DPI: 72}); err != nil {
			t.Fatal(err)
		}
	}
	for _, extra := range []string{`object_fit="invalid"`, `crop={width=100,height=10}`, `crop={x=-1,width=1,height=1}`, `crop={width="1",height=1}`} {
		if _, err := e.CompileString(`return Document { Image { src="wide.png", `+extra+` } }`, dir); err == nil {
			t.Errorf("accepted %s", extra)
		}
	}
	if _, err := e.CompileFile("../examples/link_image.lua"); err != nil {
		t.Fatal(err)
	}
}

// A one-pixel WebP image. Kept inline so the test does not require an encoder.
func TestWebPInput(t *testing.T) {
	dir := t.TempDir()
	data, err := base64.StdEncoding.DecodeString("UklGRhYAAABXRUJQVlA4TAkAAAAvAAAAAIiI/gcA")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(dir, "pixel.webp"), data, 0600); err != nil {
		t.Fatal(err)
	}
	e, err := engine.New(true)
	if err != nil {
		t.Fatal(err)
	}
	r, err := e.CompileString(`return Document { Image { src="pixel.webp", width=20, height=20 } }`, dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Display.Pages) != 1 {
		t.Fatal("missing WebP page")
	}
}

func TestSVGViewport(t *testing.T) {
	dir := t.TempDir()
	data := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="80" height="40" viewBox="10 20 40 40"><rect x="10" y="20" width="40" height="40" fill="#00ff00"/></svg>`)
	if err := os.WriteFile(filepath.Join(dir, "viewport.svg"), data, 0600); err != nil {
		t.Fatal(err)
	}
	e, err := engine.New(true)
	if err != nil {
		t.Fatal(err)
	}
	r, err := e.CompileString(`return Document { Image {src="viewport.svg"} }`, dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range r.Layout.Pages[0].Boxes {
		if b.Kind != layout.Image {
			continue
		}
		if b.Rect.W != 60 || b.Rect.H != 30 {
			t.Fatalf("incorrect natural viewport: %+v", b.Rect)
		}
		bounds := b.Image.Bounds()
		center := color.NRGBAModel.Convert(b.Image.At(bounds.Dx()/2, bounds.Dy()/2)).(color.NRGBA)
		edge := color.NRGBAModel.Convert(b.Image.At(0, bounds.Dy()/2)).(color.NRGBA)
		if center.G != 255 || center.A != 255 || edge.A != 0 {
			t.Fatalf("incorrect viewBox aspect/origin: center=%+v edge=%+v", center, edge)
		}
		return
	}
	t.Fatal("missing SVG")
}
