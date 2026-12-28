package document

import "github.com/23jdd/Hanmo/style"

type PageConfig struct {
	Width  style.Length
	Height style.Length
	Margin style.Insets
}

func A4() PageConfig {
	return PageConfig{
		Width:  style.Millimeters(210),
		Height: style.Millimeters(297),
	}
}

func Letter() PageConfig {
	return PageConfig{
		Width:  style.Inches(8.5),
		Height: style.Inches(11),
	}
}

// PageNumber displays the 1-based number of its final physical page.
type PageNumber struct{ Base }

func (*PageNumber) Kind() Kind { return KindPageNumber }

// PageCount displays the total number of physical pages after pagination.
type PageCount struct{ Base }

func (*PageCount) Kind() Kind { return KindPageCount }
