local function P(value)
    return Paragraph { Text(value) }
end

return Document {
    page = { size = "A4", margin = mm(18) },
    font_family = "sans-serif",
    font_size = pt(12),
    gap = pt(6),
    Header { Paragraph { font_size = pt(9), color = "#667085", Text("HANMO / 文档排版引擎") } },
    Footer { Paragraph { text_align="center", font_size=pt(9), color="#667085", Text("Hanmo · 示例文档") } },
    Heading { level=1, color="#183153", Text("Hanmo 排版示例") },
    Paragraph {
        Text("同一行支持 "),
        Span { font_size=pt(24), color="#2563eb", Text("不同字号") },
        Text("，并通过统一基线对齐文字。")
    },
    Heading { level=2, Text("Row 与 Grid") },
    Row {
        gap=pt(12),
        Block { width=mm(60), padding=pt(10), background="#eaf0fb", P("固定宽度：60 mm") },
        Column { padding=pt(10), background="#eef6ed", P("剩余空间"), P("垂直排列") }
    },
    Grid {
        columns=3, gap=pt(8),
        Block { background="#f3f4f6", padding=pt(8), P("A") },
        Block { background="#f3f4f6", padding=pt(8), P("B") },
        Block { background="#f3f4f6", padding=pt(8), P("C") }
    },
    Heading { level=2, Text("Table") },
    Table {
        TableRow {
            TableCell { background="#eaf0fb", P("模块") },
            TableCell { background="#eaf0fb", P("功能") }
        },
        TableRow { TableCell { P("Typography") }, TableCell { P("字体回退、Shaping、断行") } },
        TableRow { TableCell { P("Backend") }, TableCell { P("PDF / SVG / PNG") } }
    },
    Heading { level=2, Text("Canvas") },
    Canvas {
        height=pt(60),
        Shape { type="rect", width=pt(72), height=pt(44), color="#2563eb" },
        Shape { type="ellipse", left=pt(90), width=pt(44), height=pt(44), color="#19966c" },
        Shape { type="line", left=pt(150), top=pt(16), width=pt(75), height=pt(20), color="#7c3aed" },
        Shape {
            type="path", left=pt(245), width=pt(80), height=pt(45), color="#e29a31",
            path = { {"M", 0, 40}, {"Q", 40, -18, 80, 40}, {"L", 0, 40}, {"Z"} }
        }
    },
    PageBreak {},
    Heading { level=1, Text("自动断行与分页") },
    Paragraph {
        Text(string.rep("Hanmo 支持混合语言与自动分页。A document is built from semantic elements, styled and laid out before painting. ", 45))
    }
}
