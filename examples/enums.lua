local h = require("hanmo")

return Document {
    page = { size = PageSize.A4, margin = mm(20) },
    font_family = FontFamily.SANS_SERIF,
    Heading { font_weight = FontWeight.BOLD, color = Color.NAVY, Text("Hanmo enums") },
    Divider { color = h.Color.SLATE, thickness = pt(1) },
    Paragraph {
        text_align = TextAlign.CENTER,
        Text { value = "Centered with enum constants", font_style = FontStyle.ITALIC, color = Color.ROYAL_BLUE }
    },
    Row {
        height = pt(50), gap = pt(8), align_items = AlignItems.STRETCH,
        Block { width = fr(1), background = Color.LIGHT_GRAY, Paragraph { Text("1fr") } },
        Block {
            width = fr(2), align_self = AlignSelf.CENTER,
            background = Color.IVORY,
            Paragraph {
                text_align = TextAlign.CENTER,
                Ins { decoration_style = DecorationStyle.WAVY, decoration_color = Color.RED, Text("2fr") }
            }
        }
    },
    Paragraph {
        text_decoration = { TextDecoration.UNDERLINE, TextDecoration.OVERLINE },
        Text { value = "Gradient", text_fill = { from = Color.BLUE, to = Color.PURPLE, direction = GradientDirection.HORIZONTAL } }
    },
    Shape { type = ShapeType.ELLIPSE, width = 40, height = 20, color = Color.TEAL }
}
