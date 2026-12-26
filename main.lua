-- A short winter journal, typeset as a single editorial page.
-- Preview: hanmo preview -dir .

local INK = "#1C1917"
local BODY = "#44403C"
local MUTED = "#78716C"
local RULE = "#E7E1D8"
local PAPER = "#FBF9F4"
local ACCENT = "#C2410C"

local function caption(text, color)
    return Paragraph {
        margin = { bottom = pt(0) },
        font_size = pt(8),
        font_weight = 700,
        line_height = em(1.2),
        letter_spacing = pt(1.5),
        color = color or ACCENT,
        Text(text)
    }
end

local function rule(width, color)
    return Shape {
        type = "line", width = width or percent(100), height = pt(0),
        color = color or RULE, border_width = pt(0.5)
    }
end

local function fact(name, value)
    local padding = { top = pt(4), bottom = pt(4), left = pt(0), right = pt(0) }
    return TableRow {
        TableCell {
            padding = padding, border_width = pt(0),
            Paragraph { margin = { bottom = pt(0) }, font_size = pt(8), font_weight = 700,
                line_height = em(1.25), letter_spacing = pt(1.2), color = MUTED, Text(name) }
        },
        TableCell {
            padding = padding, border_width = pt(0),
            Paragraph { margin = { bottom = pt(0) }, font_size = pt(9.5),
                line_height = em(1.35), color = INK, Text(value) }
        }
    }
end

local function lesson(index, title, body)
    return Column {
        gap = pt(4),
        caption(index),
        Heading {
            level = 3, font_family = "serif", font_size = pt(16), font_weight = "normal",
            color = INK, line_height = em(1.2), margin = { top = pt(0), bottom = pt(0) }, Text(title)
        },
        Paragraph {
            margin = { bottom = pt(0) }, font_size = pt(9.5), color = MUTED,
            line_height = em(1.65), Text(body)
        }
    }
end

return Document {
    page = { size = "A4", margin = { top = mm(20), right = mm(22), bottom = mm(18), left = mm(22) } },
    background = PAPER,
    font_family = "sans-serif",
    font_size = pt(10),
    color = BODY,
    line_height = em(1.65),
    gap = pt(8),

    Header {
        margin = { bottom = pt(18) },
        Row {
            gap = pt(8),
            Block { caption("COASTAL NOTES", INK) },
            Block {
                Paragraph {
                    margin = { bottom = pt(0) }, text_align = "right", font_size = pt(8),
                    line_height = em(1.2), letter_spacing = pt(1.4), color = MUTED,
                    Text("ISSUE 04 / WINTER 2026")
                }
            }
        }
    },

    Footer {
        margin = { top = pt(14) },
        Row {
            gap = pt(8),
            Block { caption("NORTHBOUND — FIELD JOURNAL", MUTED) },
            Block {
                Paragraph {
                    margin = { bottom = pt(0) }, text_align = "right", font_size = pt(8),
                    line_height = em(1.2), letter_spacing = pt(1.4), color = MUTED,
                    Text("WINTER 2026")
                }
            }
        }
    },

    -- Cover ------------------------------------------------------------------
    Row {
        gap = pt(22),
        Column {
            gap = pt(4),
            caption("A WINTER JOURNAL"),
            Heading {
                level = 1, font_family = "serif", font_size = pt(76), font_weight = "normal",
                color = INK, line_height = em(1.02), margin = { top = pt(0), bottom = pt(0) },
                Text("North"), Text { value = ".", color = ACCENT }
            },
            Paragraph {
                margin = { bottom = pt(0) }, font_size = pt(15.5), font_weight = 600,
                color = INK, line_height = em(1.5), Text("沿着海岸向北，风把日程表吹散。")
            },
            Row {
                gap = pt(18),
                Block { caption("TEXT & IMAGES — A. LIN", MUTED) },
                Block { caption("DECEMBER 2026", MUTED) }
            }
        },
        Canvas {
            width = mm(48),
            height = pt(144),
            padding = pt(12),
            background = "#F2ECE3",
            Shape { type = "ellipse", left = pt(16), top = pt(8),
                width = pt(80), height = pt(80), color = ACCENT },
            Shape { type = "rect", left = pt(0), top = pt(64),
                width = percent(100), height = pt(56), color = INK },
            Shape { type = "rect", left = pt(40), top = pt(72),
                width = pt(40), height = pt(2.4), color = ACCENT },
            Shape { type = "rect", left = pt(52), top = pt(80),
                width = pt(16), height = pt(2), color = "#C2410C99" }
        }
    },

    Shape { type = "line", width = pt(42), height = pt(0), color = ACCENT,
        border_width = pt(1.2), margin = { top = pt(2), bottom = pt(1) } },

    -- Article ----------------------------------------------------------------
    Row {
        gap = pt(20),
        Column {
            gap = pt(6),
            Paragraph {
                margin = { bottom = pt(0) }, font_size = pt(11), line_height = em(1.85),
                color = BODY, text_align = "justify",
                Text("十二月的海岸"), Strong("没有旺季"),
                Text("。天色在下午"), Span { color = ACCENT, Text("三点") },
                Text("就收拢，海面像一块被反复擦过的旧银。我们住在港口边一栋木房子里，楼下是一家只摆得下六张桌子的咖啡馆，老板娘每天早上九点开门，傍晚五点关灯。")
            },
            Paragraph {
                margin = { bottom = pt(0) }, font_size = pt(11), line_height = em(1.85),
                color = BODY, text_align = "justify",
                Text("白天我们沿着防波堤走很远。风把人的声音吹散，只剩下鞋底踩过碎石的声音。偶尔有渔船回港，船身漆黑，船头挂着一串冻结的灯。")
            },
            Paragraph {
                margin = { bottom = pt(0) }, font_size = pt(11), line_height = em(1.85),
                color = BODY, text_align = "justify",
                Text("夜里没有星星，只有海。窗外的灯塔每隔"),
                Span { color = ACCENT, font_weight = 700, Text("十二秒") },
                Text("扫过一次，房间就亮一下，又暗下去。")
            },
            Paragraph {
                margin = { bottom = pt(0) }, font_size = pt(11), line_height = em(1.85),
                color = BODY, text_align = "justify",
                Text("有一天风停了，海面平得像一张摊开的纸。我们坐在码头尽头，什么也没说，直到天色完全暗下来。")
            }
        },
        Column {
            width = mm(42),
            gap = pt(8),
            caption("FIELD NOTES"),
            rule(),
            Table {
                gap = pt(0),
                fact("PLACE", "63° N"),
                fact("SEASON", "December"),
                fact("DAYLIGHT", "4 h 12 min"),
                fact("LOW TIDE", "06:40")
            },
            Paragraph {
                margin = { bottom = pt(0) }, font_family = "serif", font_style = "italic",
                font_size = pt(9), color = MUTED, line_height = em(1.6),
                Text("From a notebook kept in pencil.")
            }
        }
    },

    Paragraph {
        margin = { top = pt(2), bottom = pt(0) }, font_family = "serif", font_size = pt(22),
        line_height = em(1.5), color = INK, text_align = "center",
        Text("有些地方不需要行程，"),
        Span { font_style = "italic", color = ACCENT, Text("只需要天气") },
        Text("。")
    },

    -- Field notes ------------------------------------------------------------
    Column {
        gap = pt(4),
        caption("THREE LESSONS"),
        Heading {
            level = 2, font_family = "serif", font_size = pt(26), font_weight = "normal",
            color = INK, line_height = em(1.2), margin = { top = pt(0), bottom = pt(0) },
            Text("What the sea teaches.")
        }
    },

    Grid {
        columns = 3,
        gap = pt(18),
        lesson("01", "Wind", "它不回答任何问题，只改变问题的方向。"),
        lesson("02", "Light", "冬天的光很短，于是每一分钟都变得有分量。"),
        lesson("03", "Silence", "当海浪声停下来，你才听见自己的呼吸。")
    },

    Paragraph {
        margin = { bottom = pt(0) }, text_align = "right", font_family = "serif",
        font_style = "italic", font_size = pt(10), color = MUTED, line_height = em(1.5),
        Text("Recorded in December, at sixty-three degrees north.")
    }
}
