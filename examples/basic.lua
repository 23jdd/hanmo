return Document {
    page = {
        size = "A4",
        margin = mm(20)
    },
    Heading {
        level = 1,
        Text("Hanmo")
    },
    Block {
        Paragraph {
            font_size = pt(12),
            Text("一个基于 "),
            Span {
                color = "#2563EB",
                font_weight = "bold",
                font_size = pt(18),
                Text("Go + Lua")
            },
            Text(" 的文档排版引擎。"),
            LineBreak {},
            Text("第二行")
        }
    }
}
