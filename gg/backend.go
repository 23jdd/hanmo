// Package gg implements the raster backend using fogleman/gg.
package gg

import (
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"math"
	"strings"

	"github.com/23jdd/Hanmo/paint"
	raster "github.com/fogleman/gg"
	"golang.org/x/image/bmp"
	"golang.org/x/image/tiff"
)

func Render(page paint.Page, dpi float64) (image.Image, error) {
	if dpi <= 0 || math.IsNaN(dpi) || math.IsInf(dpi, 0) {
		return nil, fmt.Errorf("invalid DPI")
	}
	scale := dpi / 72
	w, h := math.Ceil(page.Width*scale), math.Ceil(page.Height*scale)
	if w <= 0 || h <= 0 || w*h > 100_000_000 {
		return nil, fmt.Errorf("raster page dimensions exceed limit")
	}
	dc := raster.NewContext(int(w), int(h))
	dc.SetColor(color.White)
	dc.Clear()
	dc.Scale(scale, scale)
	dc.SetFillRuleWinding()
	for _, c := range page.Commands {
		if c.Kind == paint.ImageCommand {
			size := c.Image.Bounds().Size()
			if size.X <= 0 || size.Y <= 0 {
				continue
			}
			dc.Push()
			dc.Translate(c.Rect.X, c.Rect.Y)
			dc.Scale(c.Rect.W/float64(size.X), c.Rect.H/float64(size.Y))
			dc.DrawImage(c.Image, 0, 0)
			dc.Pop()
			continue
		}
		if len(c.Path.Segments) == 0 {
			continue
		}
		if clip := c.Brush.Clip; clip != nil {
			dc.Push()
			dc.ClearPath()
			dc.DrawRectangle(clip.X, clip.Y, clip.W, clip.H)
			dc.Clip()
		}
		dc.ClearPath()
		for _, s := range c.Path.Segments {
			a, b, d := s.Points[0], s.Points[1], s.Points[2]
			switch s.Op {
			case paint.MoveTo:
				dc.MoveTo(a.X, a.Y)
			case paint.LineTo:
				dc.LineTo(a.X, a.Y)
			case paint.QuadTo:
				dc.QuadraticTo(a.X, a.Y, b.X, b.Y)
			case paint.CubicTo:
				dc.CubicTo(a.X, a.Y, b.X, b.Y, d.X, d.Y)
			case paint.Close:
				dc.ClosePath()
			}
		}
		if g := c.Brush.Gradient; g != nil {
			var gradient raster.Gradient
			if g.Radius > 0 {
				gradient = raster.NewRadialGradient(g.Start.X*scale, g.Start.Y*scale, 0, g.Start.X*scale, g.Start.Y*scale, g.Radius*scale)
			} else {
				gradient = raster.NewLinearGradient(g.Start.X*scale, g.Start.Y*scale, g.End.X*scale, g.End.Y*scale)
			}
			gradient.AddColorStop(0, g.From)
			gradient.AddColorStop(1, g.To)
			dc.SetFillStyle(gradient)
			dc.FillPreserve()
		} else if c.Brush.Fill.A > 0 {
			dc.SetColor(c.Brush.Fill)
			dc.FillPreserve()
		}
		if c.Brush.Stroke.A > 0 && c.Brush.StrokeWidth > 0 {
			dc.SetColor(c.Brush.Stroke)
			dc.SetLineWidth(c.Brush.StrokeWidth * scale)
			switch c.Brush.LineCap {
			case "butt":
				dc.SetLineCapButt()
			case "square":
				dc.SetLineCapSquare()
			default:
				dc.SetLineCapRound()
			}
			switch c.Brush.LineJoin {
			case "bevel", "miter":
				dc.SetLineJoinBevel()
			default:
				dc.SetLineJoinRound()
			}
			dash := make([]float64, len(c.Brush.Dash))
			for i, v := range c.Brush.Dash {
				dash[i] = v * scale
			}
			dc.SetDash(dash...)
			dc.Stroke()
		}
		if c.Brush.Clip != nil {
			dc.Pop()
			// gg.Pop intentionally preserves the current mask.
			dc.ResetClip()
		}
	}
	return dc.Image(), nil
}
func Write(w io.Writer, page paint.Page, dpi float64) error {
	return WriteFormat(w, page, dpi, "png")
}

// SupportsFormat reports the raster formats with a bundled Go encoder.
func SupportsFormat(format string) bool {
	switch strings.ToLower(strings.TrimPrefix(format, ".")) {
	case "png", "jpg", "jpeg", "gif", "bmp", "tif", "tiff":
		return true
	default:
		return false
	}
}

// WriteFormat rasterizes one page and encodes it in the requested image
// format. GIF is a single static image, not an animated document.
func WriteFormat(w io.Writer, page paint.Page, dpi float64, format string) error {
	format = strings.ToLower(strings.TrimPrefix(format, "."))
	if !SupportsFormat(format) {
		return fmt.Errorf("unsupported raster format %q", format)
	}
	img, err := Render(page, dpi)
	if err != nil {
		return err
	}
	switch format {
	case "jpg", "jpeg":
		return jpeg.Encode(w, img, &jpeg.Options{Quality: 90})
	case "gif":
		return gif.Encode(w, img, &gif.Options{NumColors: 256})
	case "bmp":
		return bmp.Encode(w, img)
	case "tif", "tiff":
		return tiff.Encode(w, img, &tiff.Options{Compression: tiff.Deflate, Predictor: true})
	default:
		return png.Encode(w, img)
	}
}
