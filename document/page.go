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
