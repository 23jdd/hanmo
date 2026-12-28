return Document {
    page = { size = PageSize.A4, margin = mm(20) },
    Header {
        Paragraph { font_size = pt(9), Text("Hanmo  •  Document layout"), color = Color.SLATE },
        Divider { color = Color.SLATE, thickness = pt(0.5) },
    },
    Footer {
        Divider { color = Color.SLATE, thickness = pt(0.5) },
        Paragraph {
            font_size = pt(10),
            text_align = TextAlign.CENTER,
            Text("Page "), PageNumber { font_weight = FontWeight.BOLD },
            Text(" of "), PageCount(),
        },
    },
    Heading { Text("Dynamic page fields") },
    Paragraph { Text("This is page "), PageNumber(), Text(" of "), PageCount(), Text(".") },
    PageBreak {},
    Heading { Text("Automatically updated") },
    Paragraph { Text("This is page "), PageNumber(), Text(" of "), PageCount(), Text(".") },
}
