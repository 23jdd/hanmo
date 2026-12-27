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

func TestFractionUnits(t *testing.T) {
	l, err := ParseLength("2.5fr")
	if err != nil || l != Fraction(2.5) {
		t.Fatalf("got %v, %v", l, err)
	}
	if _, err := l.ResolveWith(12, 12, 100); err == nil {
		t.Fatal("fr must be allocated by layout")
	}
	for _, input := range []string{"0fr", "-1fr", "NaNfr", "Inffr"} {
		if _, err := ParseLength(input); err == nil {
			t.Errorf("accepted %q", input)
		}
	}
}
