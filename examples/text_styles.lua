local function label(name)
    return Heading { level=3, color="#415369", Text(name) }
end
local function sample(style, value)
    return Paragraph { Text { style=style, value=value } }
end

return Document {
    page = { size = "A4", margin = mm(17) },
    font_size = pt(12),
    font_family = "sans-serif",
    gap = pt(3),
    Heading { level = 1, color = "#172554", Text("Hanmo / Typography") },
    label("Semantic inline elements"),
    Paragraph {
        Ins("Inserted"), Text("   "), Del("Deleted"), Text("   "),
        Em("Emphasis"), Text("   "), Strong("Strong"), Text("   "),
        Mark("Marked"), Text("   "), Code("main()")
    },
    Paragraph { font_size=pt(20), Text("H"), Sub("2"), Text("O     x"), Sup("2"),
        Text("    "), Span { font_size=em(1.3), Text("em") }, Text("  "),
        Span { font_size=rem(1.5), Text("rem") } },
    label("Text decorations"),
    Paragraph {
        Text { value="Solid", text_decoration="underline" }, Text("   "),
        Text { value="Double", text_decoration="underline", decoration_style="double" }, Text("   "),
        Text { value="Dotted", text_decoration="underline", decoration_style="dotted" }, Text("   "),
        Text { value="Dashed", text_decoration="overline", decoration_style="dashed" }, Text("   "),
        Text { value="Wavy", text_decoration="underline", decoration_style="wavy", decoration_color="#d34040" },
        Text("   "), Text { value="Both", text_decoration={"underline","overline"}, decoration_color="#2563eb" }
    },
    label("Font and spacing"),
    sample({font_weight=700, font_style="italic", letter_spacing=pt(1), word_spacing=pt(4)}, "Bold italic / tracking and word spacing"),
    sample({font_variant="small-caps", font_features={liga=true,kern=true},font_kerning=true,font_stretch="normal",font_variations={wght=500}}, "Small caps, ligatures and kerning: office AV"),
    Paragraph {
        text_align="justify", text_indent=em(2), line_height=em(1.5),
        width=percent(85), paragraph_spacing=pt(4),
        Text("Justified text with a first line indent and generous leading. The line wrapper distributes additional horizontal space between words.")
    },
    label("Transform, alignment and overflow"),
    Paragraph {
        Text { value="uppercase", text_transform="uppercase" }, Text(" / "),
        Text { value="LOWERCASE", text_transform="lowercase" }, Text(" / "),
        Text { value="capitalize each word", text_transform="capitalize" }
    },
    Paragraph { Text("baseline "), Span { font_size=pt(25), Text("Large") },
        Span { vertical_align="top", Text(" top ") },
        Span { vertical_align="middle", Text(" middle ") },
        Span { vertical_align="bottom", Text(" bottom ") } },
    Paragraph { width=pt(170), white_space="nowrap", text_overflow="ellipsis",
        Text("A long line that ends with an ellipsis when it overflows.") },
    Paragraph { width=pt(180), max_lines=2, text_overflow="ellipsis",
        Text("At most two lines will be displayed here, even when this paragraph contains more text than the allotted space.") },
    label("Paint effects"),
    Paragraph { font_size=pt(28),
        Text { value="Gradient", font_weight="bold", text_fill={from="#2563eb",to="#9333ea"}, text_shadow={x=1,y=2,blur=2,color="#17255455"} },
        Text("   "),
        Text { value="Outline",text_fill="#ffffff",text_stroke={width=0.65,color="#223b80"} },
        Text("   "), Text { value="Fade", color="#172554",opacity=0.35 }
    },
    PageBreak {},
    label("Direction and writing mode"),
    Row {
        gap=pt(14),
        Block { padding=pt(8),background="#f1f5f9",
            Paragraph { writing_mode="vertical-rl",height=pt(175),font_size=pt(17),Text("Vertical text / right to left"),LineBreak{},Text("Sideways Latin"),LineBreak{},Text("中文竖排示例") }
        },
        Block { padding=pt(8),background="#f1f5f9",
            Paragraph { writing_mode="vertical-lr",height=pt(175),font_size=pt(17),Text("Vertical text / left to right"),LineBreak{},Text("Sideways Latin"),LineBreak{},Text("中文竖排示例") }
        }
    },
    Paragraph { text_align="start",direction="rtl",Text("RTL: שלום עולם — العربية — 123") },
    label("Whitespace and word breaks"),
    Paragraph { white_space="pre",tab_size=4,font_family="monospace",Text("A\tB\tC\n1\t2\t3") },
    Paragraph { width=pt(125), word_break="break-all",Text("ABCDEFGHIJKLMNOPQRSTUVWXYZ") },
    Paragraph { width=pt(100), hyphenation="auto",Text("internationalization documentation typography") },
}
