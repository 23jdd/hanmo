-- hanmo -t tpdf -o examples/output/charts.pdf examples/charts.lua
return Document {
    page = { size = PageSize.A4, margin = mm(18) },
    font_family = "Go",
    gap = pt(6),
    Heading { Text("Project metrics") },
    Paragraph { Text("Illustrative data for the native vector chart API.") },
    Chart {
        type = ChartType.BAR, title = "Monthly delivery", height = mm(70),
        labels = {"Jan", "Feb", "Mar", "Apr"},
        series = {
            { name = "Planned", values = {18, 21, 22, 24}, color = "#3267A0" },
            { name = "Actual", values = {16, 23, 20, 27}, color = "#16877E" }
        },
        show_values = true
    },
    Chart {
        type = ChartType.LINE, title = "Monthly change", height = mm(68),
        labels = {"Jan", "Feb", "Mar", "Apr", "May", "Jun"},
        series = {
            { name = "Output", values = {-2, 7, 4, 14, 12, 20}, color = "#3267A0" },
            { name = "Target", values = {0, 3, 6, 9, 12, 15}, color = "#E7A243" }
        }
    },
    Row {
        gap = pt(12),
        Chart {
            type = ChartType.PIE, title = "Work allocation",
            width = fr(1), height = mm(65),
            labels = {"Design", "Development", "Testing"},
            values = {20, 55, 25}, show_values = true
        },
        Chart {
            type = ChartType.DONUT, title = "Document output",
            width = fr(1), height = mm(65),
            labels = {"PDF", "SVG", "PNG"},
            values = {50, 20, 30}, show_values = true
        }
    }
}
