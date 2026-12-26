package style

import (
	"math"
	"testing"
)

func TestAbsoluteUnits(t *testing.T) {
	for _, input := range []string{"72pt", "25.4mm", "2.54cm", "1in", "96px"} {
		l, err := ParseLength(input)
		if err != nil {
			t.Fatal(err)
		}
		got, err := l.ToPoints()
		if err != nil || math.Abs(got-72) > 0.000001 {
			t.Errorf("%s: got %v, %v; want 72pt", input, got, err)
		}
	}
}

func TestInvalidLengths(t *testing.T) {
	for _, input := range []string{"12", "3foo", "abcmm", "NaNpt", "Infpx"} {
		if _, err := ParseLength(input); err == nil {
			t.Errorf("accepted %q", input)
		}
	}
	if _, err := (Length{}).ToPoints(); err == nil {
		t.Error("accepted unset length")
	}
}
