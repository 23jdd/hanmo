-- Absolute positioning is independent of the children's own layout.
-- hanmo -t svg examples/canvas.lua

return Document {
    page = { size = "A4", margin = mm(20) },
    font_family = "sans-serif", font_size = pt(11),
    Heading { Text("Canvas / Absolute layout") },
    Paragraph { Text("Place regular document elements in local coordinates. Later children paint above earlier ones.") },

    Canvas {
        width = pt(420), height = pt(230), padding = pt(12),
        background = "#F4EFE3", border_width = pt(1), border_color = "#D6CFC0",

        Shape { width = pt(394), height = pt(62), color = "#263330" },
        Heading {
            left = pt(12), top = pt(8), width = pt(360), margin = pt(0),
            font_size = pt(20), color = "#FFFFFF", Text("Absolute positioning")
        },
        Paragraph {
            left = pt(12), top = pt(36), width = pt(360), margin = pt(0),
            color = "#F4EFE3", Text("A heading over a vector shape.")
        },

        Column {
            left = pt(12), top = pt(78), width = pt(170), gap = pt(6),
            Paragraph { margin = pt(0), Strong("Nested column") },
            Row {
                gap = pt(6),
                Block { width = fr(1), height = pt(14), background = "#BD4938" },
                Block { width = fr(2), height = pt(14), background = "#263330" }
            },
            Paragraph { margin = pt(0), Text("Normal fractional layout still works inside Canvas.") }
        },

        Table {
            left = pt(200), top = pt(78), width = pt(182),
            TableRow {
                TableCell { colspan = 2, background = "#E9E4D8", Paragraph { margin = 0, Strong("Positioned table") } }
            },
            TableRow {
                TableCell { Paragraph { margin = 0, Text("X") } },
                TableCell { Paragraph { margin = 0, Text("200 pt") } }
            },
            TableRow {
                TableCell { Paragraph { margin = 0, Text("Y") } },
                TableCell { Paragraph { margin = 0, Text("78 pt") } }
            }
        },

        Canvas {
            left = pt(12), top = pt(162), width = pt(170), height = pt(34),
            background = "#E9E4D8",
            Shape { left = pt(5), top = pt(5), width = pt(24), height = pt(24), color = "#BD4938" },
            Paragraph { left = pt(38), top = pt(8), width = pt(125), margin = 0, Text("Nested canvas") }
        },
        Divider { left = pt(200), top = pt(172), width = pt(182), color = "#BD4938" }
    },
    Paragraph { Text("The Canvas occupies one indivisible block in the surrounding document flow.") }
}
