local h = require("hanmo")

return Document {
    page = { size = PageSize.A4, margin = mm(20) },
    Heading { Text("Links and images") },
    Paragraph {
        Text("Explore "),
        h.Link { href = "https://github.com/23jdd/Hanmo", Strong("Hanmo") },
        Text(" or click the icon: "),
        Link { href = "https://github.com/23jdd/Hanmo", Image { src = "../logo.svg", width = pt(20) } },
    },
    Row {
        gap = pt(8),
        Column {
            width = fr(1),
            Paragraph { Text("Contain") },
            Image { src = "../logo.svg", width = pt(140), height = pt(80),
                background = Color.LIGHT_GRAY, object_fit = ObjectFit.CONTAIN },
        },
        Column {
            width = fr(1),
            Paragraph { Text("Cover") },
            Image { src = "../logo.svg", width = pt(140), height = pt(80),
                object_fit = ObjectFit.COVER },
        },
    },
    Paragraph { Text("Source crop, then fit") },
    Image { src = "../logo.svg", crop = { x = 32, y = 24, width = 192, height = 100 },
        width = pt(180), height = pt(85), object_fit = ObjectFit.CONTAIN },
}
