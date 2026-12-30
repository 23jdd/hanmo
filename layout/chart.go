package layout

import (
	"fmt"
	"image/color"
	"math"
	"strconv"

	"github.com/23jdd/Hanmo/document"
	"github.com/23jdd/Hanmo/style"
	"github.com/23jdd/Hanmo/text"
)

var chartPalette = []string{"#3465A4", "#24988B", "#E7A243", "#AF557B", "#7662BB", "#4E9DCA", "#6E9B5C", "#D06A51"}

func chartColor(c *document.Chart, i int, series bool) color.NRGBA {
	name := chartPalette[i%len(chartPalette)]
	if len(c.Colors) > 0 {
		name = c.Colors[i%len(c.Colors)]
	}
	if series && c.Series[i].Color != "" {
		name = c.Series[i].Color
	}
	col, _ := style.ParseColor(name)
	return col
}
func chartNumber(v float64) string {
	if v == 0 {
		return "0"
	}
	return strconv.FormatFloat(v, 'g', 4, 64)
}
func truth(v *bool, def bool) bool {
	if v == nil {
		return def
	}
	return *v
}

// Chart graphics and text are ordinary layout boxes, so all existing
// pagination, vector export, font shaping and preview paths apply.
func (e *Engine) chart(c *document.Chart, s style.Computed, w, h float64) (band, error) {
	b := band{height: h}
	if w < 60 || h < 60 || w > 1e6 || h > 1e6 {
		return b, fmt.Errorf("Chart requires at least 60pt width and height")
	}
	pie := c.Type == "pie" || c.Type == "donut"
	showLegend := truth(c.ShowLegend, pie || len(c.Series) > 1 || c.Series[0].Name != "")
	showValues := truth(c.ShowValues, false)
	ink := color.NRGBA{R: 48, G: 59, B: 73, A: 255}
	grid := color.NRGBA{R: 222, G: 228, B: 236, A: 255}
	fs := math.Min(10, math.Max(6, s.FontSize))
	const pad = 6.0
	rect := func(x, y, w, h float64, col color.NRGBA) {
		if w <= 0 || h <= 0 {
			return
		}
		st := s
		st.Color = col
		b.boxes = append(b.boxes, Box{Kind: Shape, Rect: Rect{x, y, w, h}, Style: st, Shape: "rect"})
	}
	shape := func(kind string, r Rect, col color.NRGBA, d document.ShapeDrawing) {
		st := s
		st.Color = col
		b.boxes = append(b.boxes, Box{Kind: Shape, Rect: r, Shape: kind, Style: st, Drawing: &d})
	}
	line := func(a, bx, cy, dy float64, col color.NRGBA, thick float64) {
		st := s
		st.Color = col
		st.BorderWidth = 0
		d := &document.ShapeDrawing{Fill: "none", StrokeWidth: style.Points(thick)}
		b.boxes = append(b.boxes, Box{Kind: Shape, Rect: Rect{}, Style: st, Shape: "path", Drawing: d, Path: []document.PathSegment{{Op: "M", Args: []float64{a, bx}}, {Op: "L", Args: []float64{cy, dy}}}})
	}
	var labelErr error
	label := func(value string, x, y, width, size float64, align string, bold bool) {
		if labelErr != nil || width < 1 || value == "" {
			return
		}
		st := s
		st.Typography = style.Default().Typography
		st.Opacity, st.HasOpacity = s.Opacity, s.HasOpacity
		st.FontSize, st.LineHeight = size, size*1.2
		st.Color = ink
		st.Background = color.NRGBA{}
		st.MaxLines = 1
		st.TextOverflow = "ellipsis"
		st.TextAlign = align
		if bold {
			st.FontWeight = "bold"
		} else {
			st.FontWeight = "normal"
		}
		lines, err := e.Text.Wrap([]text.Span{{Text: value, Style: st}}, width, st)
		if err != nil {
			labelErr = err
			return
		}
		if len(lines) == 0 {
			return
		}
		l := lines[0]
		base := y + l.Ascent + math.Max(0, (l.Height-l.Ascent-l.Descent)/2)
		for _, run := range l.Runs {
			r := run
			b.boxes = append(b.boxes, Box{Kind: GlyphRun, Rect: Rect{X: x + lineOffset(st, l, width) + r.X, Y: base, W: math.Abs(text.Points(r.Output.Advance)), H: l.Height}, Style: r.Style, Run: &r})
		}
	}
	top, bottom := pad, h-pad
	if c.Title != "" {
		size := math.Min(14, math.Max(10, s.FontSize+1))
		label(c.Title, pad, top, w-2*pad, size, "center", true)
		top += size*1.5 + pad
	}
	// Lay out a compact, wrapping legend in the chart's reserved bottom area.
	if showLegend {
		n := len(c.Series)
		if pie {
			n = len(c.Labels)
		}
		cols := max(1, min(n, int((w-2*pad)/90)))
		rows := (n + cols - 1) / cols
		rowH := fs*1.4 + 3
		bottom -= float64(rows)*rowH + pad
		if bottom-top < 35 {
			return b, fmt.Errorf("Chart legend exceeds available height; increase height or disable show_legend")
		}
		cellW := (w - 2*pad) / float64(cols)
		total := 0.0
		if pie {
			for _, v := range c.Series[0].Values {
				total += v
			}
		}
		for i := 0; i < n; i++ {
			x, y := pad+float64(i%cols)*cellW, bottom+pad+float64(i/cols)*rowH
			name := ""
			if pie {
				name = c.Labels[i]
				if showValues {
					name += " (" + chartNumber(c.Series[0].Values[i]/total*100) + "%)"
				}
			} else {
				name = c.Series[i].Name
				if name == "" {
					name = fmt.Sprintf("Series %d", i+1)
				}
			}
			rect(x, y+2, fs*.8, fs*.8, chartColor(c, i, !pie))
			label(name, x+fs+3, y, cellW-fs-7, fs, "left", false)
		}
	}
	if pie {
		size := math.Min(w-2*pad, bottom-top)
		if size < 30 {
			return b, fmt.Errorf("Chart plot area too small")
		}
		r := Rect{(w - size) / 2, top + (bottom-top-size)/2, size, size}
		total := 0.0
		for _, v := range c.Series[0].Values {
			total += v
		}
		start := -90.0
		for i, v := range c.Series[0].Values {
			if v == 0 {
				continue
			}
			sweep := math.Min(360, v/total*360)
			kind := "sector"
			if c.Type == "donut" {
				kind = "ring"
			}
			a, z := start, sweep
			shape(kind, r, chartColor(c, i, false), document.ShapeDrawing{StartAngle: &a, SweepAngle: &z})
			start += sweep
		}
		if showValues && !showLegend {
			label(chartNumber(total), r.X, r.Y+r.H/2-fs*.6, r.W, fs, "center", true)
		}
		return b, labelErr
	}
	left, right := math.Min(w*.3, 52), w-pad
	plotTop, plotBottom := top+fs, bottom-fs*1.7
	pw, ph := right-left, plotBottom-plotTop
	if pw < 25 || ph < 25 {
		return b, fmt.Errorf("Chart plot area too small")
	}
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, ser := range c.Series {
		for _, v := range ser.Values {
			lo = math.Min(lo, v)
			hi = math.Max(hi, v)
		}
	}
	if c.Type == "bar" {
		lo = math.Min(0, lo)
		hi = math.Max(0, hi)
	}
	if hi == lo {
		if hi == 0 {
			hi = 1
		} else {
			delta := math.Max(math.Abs(hi)*.1, math.SmallestNonzeroFloat64)
			lo -= delta
			hi += delta
		}
	}
	// Avoid fragile arithmetic for almost equal values and signed ranges.
	y := func(v float64) float64 { return plotBottom - (v-lo)/(hi-lo)*ph }
	for i := 0; i <= 4; i++ {
		frac := float64(i) / 4
		v := lo + (hi-lo)*frac
		yy := y(v)
		line(left, yy, right, yy, grid, .55)
		label(chartNumber(v), 0, yy-fs*.6, left-4, fs, "right", false)
	}
	line(left, plotTop, left, plotBottom, ink, .7)
	line(left, plotBottom, right, plotBottom, ink, .7)
	zero := y(math.Max(lo, math.Min(hi, 0)))
	if lo < 0 && hi > 0 {
		line(left, zero, right, zero, ink, .7)
	}
	n := len(c.Labels)
	slot := pw / float64(n)
	xAt := func(i int) float64 { return left + (float64(i)+.5)*slot }
	stride := max(1, int(math.Ceil(32/slot)))
	for i, name := range c.Labels {
		if i%stride != 0 {
			continue
		}
		lw := math.Min(slot*float64(stride), 2*math.Min(xAt(i)-left, right-xAt(i)))
		label(name, xAt(i)-lw/2, plotBottom+3, lw, fs, "center", false)
	}
	for j, ser := range c.Series {
		col := chartColor(c, j, true)
		if c.Type == "bar" {
			group := slot * .78
			bw := group / float64(len(c.Series))
			for i, v := range ser.Values {
				yy := y(v)
				x := xAt(i) - group/2 + float64(j)*bw
				rect(x+bw*.05, math.Min(yy, zero), bw*.9, math.Abs(yy-zero), col)
				if showValues && bw > 12 {
					ly := yy - fs*1.2
					if v < 0 {
						ly = yy + 2
					}
					ly = math.Max(top, math.Min(plotBottom-fs*1.2, ly))
					label(chartNumber(v), x, ly, bw, fs*.9, "center", false)
				}
			}
		} else {
			for i, v := range ser.Values {
				x, yy := xAt(i), y(v)
				if i > 0 {
					line(xAt(i-1), y(ser.Values[i-1]), x, yy, col, 1.8)
				}
				shape("ellipse", Rect{x - 2.2, yy - 2.2, 4.4, 4.4}, col, document.ShapeDrawing{})
				if showValues && slot > 25 {
					label(chartNumber(v), x-slot/2, math.Max(top, yy-fs*1.4), slot, fs*.9, "center", false)
				}
			}
		}
	}
	return b, labelErr
}
