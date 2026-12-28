-- hanmo -t tpdf -o examples/output/native.pdf examples/tpdf.lua
return Document {
    page = { size = "A4", margin = mm(20) },
    metadata = {
        title = "Hanmo Native PDF",
        author = "Hanmo",
        subject = "Text and document navigation",
        keywords = { "Hanmo", "Lua", "PDF" },
        creator = "Hanmo",
        language = "en"
    },
    font_family = "Go",
    Heading { level = 1, Text("Native PDF") },
    Paragraph {
        Text("This text is painted using PDF text objects."),
        Text(" Open the "),
        Link { href = "https://github.com/23jdd/Hanmo", Text("Hanmo repository") },
        Text(" to learn more.")
    },
    Heading { level = 2, bookmark = "Typography", Text("Text and fonts") },
    Paragraph { Text("Select, copy and search this text in a PDF reader.") },
    PageBreak {},
    Heading { level = 1, Text("Navigation") },
    Paragraph { Text("Open the bookmarks panel to jump between headings.") },
    Footer {
        Paragraph {
            text_align = TextAlign.CENTER,
            PageNumber(), Text(" / "), PageCount()
        }
    }
}
