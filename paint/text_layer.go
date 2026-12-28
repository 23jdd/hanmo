package paint

import (
	"math"
	"strings"

	"github.com/23jdd/Hanmo/layout"
	"github.com/23jdd/Hanmo/text"
)

// Record whole shaped clusters rather than glyph IDs: a ligature can cover
// several Unicode runes, and several glyphs can represent one cluster.
// Iterate only the retained glyphs so clipped text is not exported invisibly.
func recordText(r *Recorder, b layout.Box) {
	run := b.Run
	o := run.Output
	vertical := o.Direction.IsVertical()
	x, y := b.Rect.X, b.Rect.Y
	size := text.Points(o.Size)
	if size <= 0 {
		return
	}
	for i := 0; i < len(o.Glyphs); {
		index := o.Glyphs[i].TextIndex()
		count := 0
		advance := 0.0
		j := i
		for j < len(o.Glyphs) && o.Glyphs[j].TextIndex() == index {
			g := o.Glyphs[j]
			count = max(count, g.RuneCount)
			a := text.Points(g.Advance)
			if vertical {
				a = math.Abs(a)
			}
			advance += a
			j++
		}
		if index >= 0 && index < len(run.Source) && count > 0 {
			end := min(index+count, len(run.Source))
			// Ignore discretionary break controls added by the text wrapper.
			value := strings.Map(func(c rune) rune {
				if c == '\u00ad' || c == '\u2060' {
					return -1
				}
				return c
			}, string(run.Source[index:end]))
			if value != "" {
				origin := Point{X: x, Y: y}
				if !vertical && advance < 0 {
					origin.X += advance
				}
				r.Page.Text = append(r.Page.Text, TextCluster{Text: value, Origin: origin, Advance: math.Abs(advance), Size: size, Vertical: vertical})
			}
		}
		if vertical {
			y += advance
		} else {
			x += advance
		}
		i = j
	}
}

func clusterValue(source []rune, index, count int) string {
	if index < 0 || index >= len(source) || count <= 0 {
		return ""
	}
	return strings.Map(func(c rune) rune {
		if c == '\u00ad' || c == '\u2060' {
			return -1
		}
		return c
	}, string(source[index:min(index+count, len(source))]))
}
