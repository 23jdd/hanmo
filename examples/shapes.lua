-- hanmo -t tpdf -o examples/output/shapes.pdf examples/shapes.lua
local blue = "#3267A0"
local teal = "#16877E"
local function specimen(name, shape)
    return Block {
        gap = pt(6),
        Canvas {
            width = pt(104), height = pt(70),
            shape
        },
        Paragraph { font_size = pt(10), color = "#475569", Text(name) }
    }
end
return Document {
    page = { size = PageSize.A4, margin = mm(18) },
    font_family = "Go",
    Heading { Text("Shape drawing") },
    Grid {
        columns = 3, gap = pt(15),
        specimen("Rounded rectangle", Shape {
            width = pt(100), height = pt(62), type = ShapeType.ROUNDED_RECT,
            radius = pt(13), fill = { from = blue, to = teal, direction = "diagonal" }
        }),
        specimen("Circle", Shape {
            width = pt(72), height = pt(62), type = ShapeType.CIRCLE,
            fill = { type = ShapeGradientType.RADIAL, from = "#D1FAE5", to = teal }
        }),
        specimen("Polygon", Shape {
            width = pt(100), height = pt(62), type = ShapeType.POLYGON, sides = 6,
            fill = "#DCECFB", stroke = blue, stroke_width = pt(2), line_join = LineJoin.ROUND
        }),
        specimen("Arc", Shape {
            width = pt(100), height = pt(62), type = ShapeType.ARC,
            start_angle = 180, sweep_angle = 230,
            stroke = teal, stroke_width = pt(4), line_cap = LineCap.ROUND
        }),
        specimen("Sector", Shape {
            width = pt(100), height = pt(62), type = ShapeType.SECTOR,
            start_angle = -90, sweep_angle = 250, fill = blue
        }),
        specimen("Ring", Shape {
            width = pt(100), height = pt(62), type = ShapeType.RING,
            inner_radius = 0.58, start_angle = 20, sweep_angle = 290, color = teal
        }),
        specimen("Arrow", Shape {
            width = pt(100), height = pt(62), type = ShapeType.ARROW,
            fill = blue
        }),
        specimen("Star", Shape {
            width = pt(100), height = pt(62), type = ShapeType.STAR, sides = 5,
            inner_radius = 0.44, fill = "#E7A243"
        }),
        specimen("Dashed stroke", Shape {
            width = pt(100), height = pt(62), type = ShapeType.LINE,
            stroke = blue, stroke_width = pt(3), stroke_dash = { pt(8), pt(4) },
            line_cap = LineCap.BUTT
        })
    },
    Heading { level = 2, Text("Transform and z-index") },
    Canvas {
        height = pt(110),
        Shape {
            left = pt(32), top = pt(18), width = pt(82), height = pt(58),
            z_index = 2, rotate = 18, type = ShapeType.ROUNDED_RECT,
            fill = teal, stroke = "#FFFFFF", stroke_width = pt(2)
        },
        Shape {
            left = pt(8), top = pt(8), width = pt(82), height = pt(58),
            z_index = 1, rotate = -12, type = ShapeType.RECT, color = blue
        },
        Shape {
            left = pt(150), top = pt(8), width = pt(100), height = pt(62),
            type = ShapeType.STAR, fill = blue, scale = 1.7, rotate = 20, clip = true
        },
        Shape {
            left = pt(280), top = pt(8), width = pt(100), height = pt(62),
            type = ShapeType.PATH, fill = "none", stroke = teal, stroke_width = pt(3),
            path = { {"M", 0, 45}, {"Q", 25, 0, 50, 30}, {"C", 65, 60, 85, 5, 100, 20} }
        }
    }
}
