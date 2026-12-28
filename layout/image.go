package layout

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/23jdd/Hanmo/document"
	"github.com/23jdd/Hanmo/style"
	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"
)

type imageResource struct {
	Image         image.Image
	Width, Height float64 // natural source dimensions in pixels
}

type imagePlacement struct {
	Image         image.Image
	Width, Height float64 // viewport in points
	Draw          Rect    // fitted image, relative to viewport
}

func (e *Engine) loadImage(src string) (imageResource, error) {
	path := src
	if !filepath.IsAbs(path) {
		path = filepath.Join(e.BaseDir, path)
	}
	path = filepath.Clean(path)
	if resource, ok := e.images[path]; ok {
		return resource, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return imageResource{}, err
	}
	defer f.Close()
	var resource imageResource
	if strings.EqualFold(filepath.Ext(path), ".svg") {
		resource, err = decodeSVG(f)
	} else {
		var config image.Config
		config, _, err = image.DecodeConfig(f)
		if err == nil {
			if config.Width <= 0 || config.Height <= 0 || int64(config.Width)*int64(config.Height) > 50_000_000 {
				return resource, fmt.Errorf("%s: image dimensions exceed limit", src)
			}
			if _, err = f.Seek(0, 0); err == nil {
				resource.Image, _, err = image.Decode(f)
				if err == nil {
					resource.Width = float64(resource.Image.Bounds().Dx())
					resource.Height = float64(resource.Image.Bounds().Dy())
				}
			}
		}
	}
	if err != nil {
		return resource, fmt.Errorf("decode image %q: %w", src, err)
	}
	e.images[path] = resource
	return resource, nil
}

func decodeSVG(r io.Reader) (imageResource, error) {
	const limit = 16 << 20
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return imageResource{}, err
	}
	if len(data) > limit {
		return imageResource{}, fmt.Errorf("SVG exceeds 16 MiB limit")
	}
	root, err := svgRoot(data)
	if err != nil {
		return imageResource{}, err
	}
	icon, err := oksvg.ReadIconStream(bytes.NewReader(data), oksvg.StrictErrorMode)
	if err != nil {
		return imageResource{}, err
	}
	vw, vh := icon.ViewBox.W, icon.ViewBox.H
	if !validSVGSize(vw, vh) {
		return imageResource{}, fmt.Errorf("invalid SVG viewBox")
	}
	w, h := vw, vh
	aspect := "xMidYMid meet"
	for _, a := range root.Attr {
		switch a.Name.Local {
		case "width", "height":
			v, err := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSpace(a.Value), "px"), 64)
			if err != nil {
				return imageResource{}, fmt.Errorf("SVG %s must be in pixels", a.Name.Local)
			}
			if a.Name.Local == "width" {
				w = v
			} else {
				h = v
			}
		case "preserveAspectRatio":
			aspect = a.Value
		}
	}
	if !validSVGSize(w, h) {
		return imageResource{}, fmt.Errorf("invalid SVG dimensions")
	}
	// Rasterize at a useful resolution even for small icons, with a bounded
	// memory footprint. Natural dimensions remain independent of this raster.
	edge := math.Max(w, h)
	scale := math.Min(math.Max(2, 1024/edge), 4096/edge)
	rw, rh := max(1, int(math.Ceil(w*scale))), max(1, int(math.Ceil(h*scale)))
	img := image.NewNRGBA(image.Rect(0, 0, rw, rh))
	sx, sy := float64(rw)/vw, float64(rh)/vh
	x, y := 0.0, 0.0
	if !strings.HasPrefix(strings.TrimSpace(aspect), "none") {
		uniform := math.Min(sx, sy)
		if strings.Contains(aspect, "slice") {
			uniform = math.Max(sx, sy)
		}
		sx, sy = uniform, uniform
		x, y = (float64(rw)-vw*sx)/2, (float64(rh)-vh*sy)/2
		if strings.Contains(aspect, "xMin") {
			x = 0
		} else if strings.Contains(aspect, "xMax") {
			x *= 2
		}
		if strings.Contains(aspect, "YMin") {
			y = 0
		} else if strings.Contains(aspect, "YMax") {
			y *= 2
		}
	}
	icon.Transform = rasterx.Identity.Translate(x, y).Scale(sx, sy).Translate(-icon.ViewBox.X, -icon.ViewBox.Y)
	scanner := rasterx.NewScannerGV(rw, rh, img, img.Bounds())
	icon.Draw(rasterx.NewDasher(rw, rh, scanner), 1)
	return imageResource{Image: img, Width: w, Height: h}, nil
}

func validSVGSize(w, h float64) bool { return w > 0 && h > 0 && w <= 1e6 && h <= 1e6 }

func svgRoot(data []byte) (xml.StartElement, error) {
	d := xml.NewDecoder(bytes.NewReader(data))
	for {
		tok, err := d.Token()
		if err != nil {
			return xml.StartElement{}, err
		}
		if root, ok := tok.(xml.StartElement); ok {
			if root.Name.Local != "svg" {
				return xml.StartElement{}, fmt.Errorf("expected an svg root element")
			}
			return root, nil
		}
	}
}

// A zero-origin view makes cropping work equally for PNG encoding, raster
// rendering and PDF embedding without allocating a second full image.
type croppedImage struct {
	image.Image
	rect image.Rectangle
}

func (c croppedImage) Bounds() image.Rectangle { return image.Rect(0, 0, c.rect.Dx(), c.rect.Dy()) }
func (c croppedImage) At(x, y int) color.Color {
	if !(image.Point{X: x, Y: y}.In(c.Bounds())) {
		return color.NRGBA{}
	}
	return c.Image.At(x+c.rect.Min.X, y+c.rect.Min.Y)
}

func cropFraction(img image.Image, x, y, w, h float64) image.Image {
	b := img.Bounds()
	dx, dy := float64(b.Dx()), float64(b.Dy())
	r := image.Rect(
		b.Min.X+int(math.Floor(x*dx)), b.Min.Y+int(math.Floor(y*dy)),
		b.Min.X+int(math.Ceil((x+w)*dx)), b.Min.Y+int(math.Ceil((y+h)*dy)),
	).Intersect(b)
	if r == b && b.Min == (image.Point{}) {
		return img
	}
	return croppedImage{Image: img, rect: r}
}

func (e *Engine) imageSize(n *document.Image, s style.Computed, available float64) (imagePlacement, error) {
	resource, err := e.loadImage(n.Source)
	if err != nil {
		return imagePlacement{}, err
	}
	img, sw, sh := resource.Image, resource.Width, resource.Height
	if c := n.Crop; c != nil {
		if !(c.X >= 0 && c.Y >= 0 && c.Width > 0 && c.Height > 0 && c.X+c.Width <= sw && c.Y+c.Height <= sh) {
			return imagePlacement{}, fmt.Errorf("image crop exceeds source bounds (%.2f x %.2f px)", sw, sh)
		}
		img = cropFraction(img, c.X/sw, c.Y/sh, c.Width/sw, c.Height/sh)
		sw, sh = c.Width, c.Height
	}
	nw, nh := sw*.75, sh*.75
	w, h := nw, nh
	if s.HasWidth {
		w = math.Min(s.Width, available)
		h = nh * w / nw
	}
	if s.HasHeight {
		if !s.HasWidth {
			w = nw * s.Height / nh
		}
		h = s.Height
	}
	if w > available {
		h *= available / w
		w = available
	}
	p := imagePlacement{Image: img, Width: w, Height: h, Draw: Rect{W: w, H: h}}
	if w <= 0 || h <= 0 {
		return p, nil
	}
	scale := 1.0
	switch s.ObjectFit {
	case "", "fill":
		return p, nil
	case "contain":
		scale = math.Min(w/nw, h/nh)
	case "cover":
		scale = math.Max(w/nw, h/nh)
	case "none":
	case "scale-down":
		scale = math.Min(1, math.Min(w/nw, h/nh))
	default:
		return p, fmt.Errorf("invalid object_fit %q", s.ObjectFit)
	}
	dw, dh := math.Min(w, nw*scale), math.Min(h, nh*scale)
	fw, fh := math.Min(1, dw/(nw*scale)), math.Min(1, dh/(nh*scale))
	p.Image = cropFraction(img, (1-fw)/2, (1-fh)/2, fw, fh)
	p.Draw = Rect{X: (w - dw) / 2, Y: (h - dh) / 2, W: dw, H: dh}
	return p, nil
}
