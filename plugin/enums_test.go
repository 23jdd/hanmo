package plugin

import (
	"testing"

	"github.com/23jdd/Hanmo/document"
)

func TestLuaEnums(t *testing.T) {
	r := New()
	defer r.Close()
	// Every enum associated with a style property must be accepted by
	// both the Lua parser and the style resolver, not merely documented.
	doc, err := r.LoadString(`
		local h = require("hanmo")
		local enums = require("hanmo.enums")
		assert(enums.TextAlign == h.TextAlign and h.Color == Color)
		assert(h.TextAlign.CENTER == "center" and FontWeight.BOLD == 700 and Color.RED == "#FF0000")
		local doc = { page = { size = PageSize.A4 } }
		local styles = {
			text_align = TextAlign, align_items = AlignItems, align_self = AlignSelf, object_fit = ObjectFit,
			vertical_align = VerticalAlign, direction = Direction, writing_mode = WritingMode,
			white_space = WhiteSpace, word_break = WordBreak, hyphenation = Hyphenation,
			overflow_wrap = OverflowWrap, text_overflow = TextOverflow, text_transform = TextTransform,
			font_family = FontFamily, font_weight = FontWeight, font_style = FontStyle,
			font_stretch = FontStretch, font_variant = FontVariant, font_kerning = FontKerning,
			text_decoration = TextDecoration, decoration_style = DecorationStyle, color = Color,
		}
		for prop, values in pairs(styles) do
			for _, value in pairs(values) do
				doc[#doc+1] = Paragraph { style = { [prop] = value }, Text("enum") }
			end
		end
		for _, value in pairs(GradientDirection) do
			doc[#doc+1] = Paragraph { Text { value = "fill", text_fill = { from = Color.BLUE, to = Color.PURPLE, direction = value } } }
		end
		local features, axes = {}, {}
		for _, tag in pairs(FontFeature) do features[tag] = true end
		for _, tag in pairs(FontVariation) do axes[tag] = 100 end
		doc[#doc+1] = Paragraph { font_features = features, font_variations = axes, Text("font tags") }
		for _, shape in pairs(ShapeType) do
			doc[#doc+1] = Shape { type = shape, width = 30, height = 30,
				path = { {PathCommand.MOVE_TO, 0,0}, {PathCommand.LINE_TO, 10,0}, {PathCommand.QUAD_TO, 20,10, 20,20}, {PathCommand.CUBIC_TO, 20,30, 10,30, 0,20}, {PathCommand.CLOSE} } }
		end
		for _, size in pairs(PageSize) do assert(Document { page = { size = size } }) end
		return Document(doc)
	`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := document.Resolve(doc); err != nil {
		t.Fatal(err)
	}
	if r.state.GetTop() != 0 {
		t.Fatal("Lua stack leaked")
	}
}
