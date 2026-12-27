return Document {
    page = { size = "A4", margin = mm(20) },
    Table {
        gap = pt(2),
        TableRow {
            TableCell {
                colspan = 3,
                background = "#e2e8f0",
                Paragraph { text_align = "center", Text("Merged heading") }
            }
        },
        TableRow {
            TableCell {
                rowspan = 2,
                background = "#dbeafe",
                Paragraph { Text("A: two rows") }
            },
            TableCell { Paragraph { Text("B") } },
            TableCell { Paragraph { Text("C") } }
        },
        TableRow {
            TableCell { Paragraph { Text("D") } },
            TableCell { Paragraph { Text("E") } }
        },
        TableRow {
            TableCell { rowspan = 2, colspan = 2, Paragraph { Text("F: two rows and two columns") } },
            TableCell { Paragraph { Text("G") } }
        },
        TableRow {
            TableCell { Paragraph { Text("H") } }
        }
    }
}
