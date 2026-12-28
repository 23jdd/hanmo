package layout

import (
	"fmt"
	"math"
	"strconv"

	"github.com/23jdd/Hanmo/document"
	"github.com/23jdd/Hanmo/style"
	"github.com/23jdd/Hanmo/text"
)

type pageFieldShape struct {
	line    text.Line
	metrics text.AttachmentMetrics
}

// A slot belongs to one styled occurrence. The same slot may appear on many
// physical pages, for example when its paragraph belongs to a repeated footer.
type pageFieldSlot struct {
	kind      document.Kind
	style     style.Computed
	paragraph style.Computed
	metrics   text.AttachmentMetrics
	shapes    map[int]pageFieldShape
}

func (e *Engine) pageField(node *document.Styled, st, paragraph style.Computed) (*pageFieldSlot, error) {
	if slot := e.pageFields[node]; slot != nil {
		return slot, nil
	}
	slot := &pageFieldSlot{kind: node.Node.Kind(), style: st, paragraph: paragraph, shapes: make(map[int]pageFieldShape)}
	shape, err := e.shapePageField(slot, 1)
	if err != nil {
		return nil, err
	}
	slot.metrics = shape.metrics
	e.pageFields[node] = slot
	return slot, nil
}

// Shape actual decimal text with the ordinary typography engine (including
// font fallback, font variations, kerning and vertical writing). The number
// is atomic in its parent paragraph, so it must not independently wrap.
func (e *Engine) shapePageField(slot *pageFieldSlot, number int) (pageFieldShape, error) {
	if shape, ok := slot.shapes[number]; ok {
		return shape, nil
	}
	base := slot.paragraph
	base.TextIndent, base.MaxLines = 0, 0
	base.WhiteSpace, base.TextAlign, base.TextOverflow = "nowrap", "left", "clip"
	value := strconv.Itoa(number)
	lines, err := e.Text.Wrap([]text.Span{{Text: value, Style: slot.style}}, 1e6, base)
	if err != nil {
		return pageFieldShape{}, err
	}
	if len(lines) != 1 || len(lines[0].Runs) == 0 {
		return pageFieldShape{}, fmt.Errorf("unable to shape %s", slot.kind)
	}
	shape := pageFieldShape{line: lines[0], metrics: text.AttachmentMetrics{Advance: lines[0].Width}}
	// The outer paragraph applies BaselineShift; reserve unshifted metrics.
	for _, r := range shape.line.Runs {
		m := &shape.metrics
		m.Ascent = math.Max(m.Ascent, text.Points(max(r.Output.LineBounds.Ascent, r.Output.GlyphBounds.Ascent)))
		m.Descent = math.Max(m.Descent, -text.Points(min(r.Output.LineBounds.Descent, r.Output.GlyphBounds.Descent)))
		m.Gap = math.Max(m.Gap, text.Points(r.Output.LineBounds.Gap))
	}
	slot.shapes[number] = shape
	return shape, nil
}

func growPageField(a *text.AttachmentMetrics, b text.AttachmentMetrics) bool {
	next := text.AttachmentMetrics{
		Advance: math.Max(a.Advance, b.Advance),
		Ascent:  math.Max(a.Ascent, b.Ascent),
		Descent: math.Max(a.Descent, b.Descent),
		Gap:     math.Max(a.Gap, b.Gap),
	}
	changed := next != *a
	*a = next
	return changed
}

// Replace the deferred layout boxes with real shaped glyph runs after every
// physical page has been assigned. If a real value needs more space, grow its
// reservation and ask Layout to repeat pagination. All backends then receive
// ordinary glyphs, including searchable text in EPDF.
func (e *Engine) resolvePageFields(result *Result) (bool, error) {
	changed := false
	for i := range result.Pages {
		page := &result.Pages[i]
		var boxes []Box
		for _, box := range page.Boxes {
			if box.Kind != PageField {
				boxes = append(boxes, box)
				continue
			}
			slot := box.field
			if slot == nil {
				return false, fmt.Errorf("missing page field slot")
			}
			number := i + 1
			if slot.kind == document.KindPageCount {
				number = len(result.Pages)
			}
			shape, err := e.shapePageField(slot, number)
			if err != nil {
				return false, err
			}
			if growPageField(&slot.metrics, shape.metrics) {
				changed = true
			}
			vertical := slot.paragraph.WritingMode != "horizontal-tb"
			available := box.Rect.W
			if vertical {
				available = box.Rect.H
			}
			// Shorter values are aligned at the end of the reserved slot,
			// preventing adjacent text from moving between repeated pages.
			offset := math.Max(0, available-shape.line.Width)
			for _, r := range shape.line.Runs {
				run := r
				actual := box
				actual.Kind, actual.Run, actual.field = GlyphRun, &run, nil
				actual.Style = run.Style
				advance := math.Abs(text.Points(run.Output.Advance))
				if vertical {
					actual.Rect.Y += offset + run.X
					actual.Rect.H = advance
				} else {
					actual.Rect.X += offset + run.X
					actual.Rect.W = advance
				}
				boxes = append(boxes, actual)
			}
		}
		page.Boxes = boxes
	}
	return changed, nil
}
