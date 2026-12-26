package text

import (
	"math"
	"strings"
	"testing"

	"github.com/23jdd/Hanmo/style"
)

func withStyle(t *testing.T, s style.Style) style.Computed {
	t.Helper()
	c, e := style.Resolve(style.Default(), style.Style{}, s)
	if e != nil {
		t.Fatal(e)
	}
	return c
}
func TestAdvancedText(t *testing.T) {
	e, err := New(false)
	if err != nil {
		t.Fatal(err)
	}
	wrap := func(value string, c style.Computed, w float64) []Line {
		t.Helper()
		ls, err := e.Wrap([]Span{{Text: value, Style: c}}, w, c)
		if err != nil {
			t.Fatal(err)
		}
		return ls
	}
	plain := withStyle(t, style.Style{FontFamily: "Go"})
	spaced := withStyle(t, style.Style{FontFamily: "Go", LetterSpacing: style.Points(1), WordSpacing: style.Points(4)})
	a, b := wrap("A B C", plain, 200), wrap("A B C", spaced, 200)
	if b[0].Width <= a[0].Width+7 {
		t.Fatalf("spacing: %v versus %v", a[0].Width, b[0].Width)
	}
	transformed := withStyle(t, style.Style{TextTransform: "uppercase", WhiteSpace: "normal"})
	ls := wrap("one   two\nthree", transformed, 300)
	if len(ls) != 1 || string(ls[0].Runs[0].Source) != "ONE TWO THREE" {
		t.Fatalf("transform/whitespace: %+v", ls)
	}
	justified := withStyle(t, style.Style{TextAlign: "justify", TextIndent: style.Points(10)})
	ls = wrap(strings.Repeat("one two three ", 8), justified, 100)
	if len(ls) < 2 || ls[0].Indent != 10 || math.Abs(ls[0].Width-90) > 0.15 {
		t.Fatalf("first line: %+v", ls[0])
	}
	max := 2
	ellipsis := withStyle(t, style.Style{TextOverflow: "ellipsis", MaxLines: &max})
	ls = wrap(strings.Repeat("one two three ", 9), ellipsis, 90)
	if len(ls) != 2 {
		t.Fatalf("max lines %d", len(ls))
	}
	last := ls[1].Runs[len(ls[1].Runs)-1]
	if string(last.Source) != "\u2026" {
		t.Fatalf("ellipsis missing: %q", last.Source)
	}
	nowrap := withStyle(t, style.Style{WhiteSpace: "nowrap", TextOverflow: "ellipsis"})
	if ls = wrap(strings.Repeat("words ", 20), nowrap, 90); len(ls) != 1 || ls[0].Width > 90.05 {
		t.Fatalf("nowrap: %+v", ls)
	}
	vertical := withStyle(t, style.Style{WritingMode: "vertical-rl"})
	ls = wrap("Vertical Latin text", vertical, 60)
	if len(ls) < 2 || !ls[0].Runs[0].Output.Direction.IsVertical() {
		t.Fatalf("vertical: %+v", ls)
	}
	ls = wrap("Latin \u4e2d\u6587 Latin", vertical, 300)
	lastOffset := -1
	for _, run := range ls[0].Runs {
		if run.Output.Runes.Offset < lastOffset {
			t.Fatal("vertical run order reversed")
		}
		lastOffset = run.Output.Runes.Offset
	}
}
