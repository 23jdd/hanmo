-- Hanmo / Rain on Paper
-- A literary supplement, typeset as a single A4 page.
-- Preview: hanmo preview -dir .

local INK   = "#263330"
local PAPER = "#F4EFE3"
local RED   = "#BD4938"
local MUTED = "#59645D"
local RULE  = "#D6CFC0"

local function p(value, options)
    options = options or {}
    options.margin = options.margin or pt(0)
    options[1] = Text(value)
    return Paragraph(options)
end

local function label(value, color)
    return p(value, {
        font_family = "sans-serif", font_size = pt(8.5), font_weight = 700,
        color = color or RED, letter_spacing = pt(1.35), line_height = em(1.2)
    })
end

local function body(options)
    options.margin = options.margin or pt(0)
    options.font_size = options.font_size or pt(11.5)
    options.line_height = options.line_height or em(1.85)
    options.text_align = options.text_align or "justify"
    options.text_indent = options.text_indent or em(2)
    return Paragraph(options)
end

return Document {
    page = {
        size = "A4",
        margin = { top = mm(22), right = mm(24), bottom = mm(22), left = mm(24) }
    },
    background = PAPER,
    font_family = "serif", font_size = pt(11.5),
    line_height = em(1.85), color = INK, gap = pt(10),

    Header {
        Row {
            align_items = "center",
            p("LITERARY SUPPLEMENT", {
                font_family = "sans-serif", font_size = pt(8.5), font_weight = 700,
                letter_spacing = pt(1.2), line_height = em(1.2)
            }),
            p("VOL. 01", {
                font_family = "sans-serif", text_align = "right", font_size = pt(8.5),
                color = MUTED, letter_spacing = pt(0.8), line_height = em(1.2)
            })
        },
        Divider { thickness = pt(0.65), color = RULE, margin = { top = pt(6) } }
    },

    Column {
        gap = pt(3),
        label("随笔  /  ESSAY"),
        Heading {
            level = 1, margin = pt(0), font_family = "serif", font_weight = "normal",
            font_size = pt(46), line_height = em(1.12), Text("纸上的雨")
        },
        p("Rain on Paper", {
            font_family = "serif", font_style = "italic", font_size = pt(12),
            color = MUTED, line_height = em(1.3), letter_spacing = pt(0.4)
        }),
        p("文 / 佚名", {
            font_size = pt(9), color = MUTED, line_height = em(1.4),
            letter_spacing = pt(0.8)
        })
    },

    Column {
        align_items = "center", gap = pt(5),
        margin = { top = pt(2), bottom = pt(2) },
        Divider { width = pt(24), thickness = pt(0.9), color = RED },
        Paragraph {
            margin = pt(0), text_align = "center", font_family = "serif",
            font_size = pt(11.5), line_height = em(1.65), color = MUTED,
            Text("有些雨并不落到地上，它落在纸上，也落在一个人没有说出的句子里。")
        }
    },

    Divider { thickness = pt(0.65), color = RULE },

    Block {
        gap = pt(9),
        -- The red initial shares the baseline with the prose it opens; the
        -- baseline lets it sit inside the first line rather than above it.
        body {
            text_indent = pt(0),
            Span { font_family = "serif", font_size = pt(30), color = RED, Text("雨") },
            Text("是傍晚六点开始落的。旧城的屋檐先湿，石板路随后亮起来，像一张刚铺开的宣纸，被灯光洇出深深浅浅的墨。我躲进街角的一家旧书店，门楣上的木牌被水汽泡得发软，只剩最后两个字还认得出：读书。")
        },
        body {
            Text("店里没有别的客人。老板坐在柜台后面，低头修补一本脱线的《诗经》，针线穿过纸页，发出很轻的沙沙声。我忽然觉得，那是另一种雨。")
        },
        body {
            Text("书架上的书大多旧了。书脊被阳光晒得发白，翻开时，纸页先轻轻一响，像一个人从很远的梦里醒来。有人在页边写下日期，有人画了一道线，还有人只留下一个问号。那些字迹都已经淡了，可它们仍停在那里，等一个陌生人把它重新看见。")
        },
        body {
            Text("我从架上抽出一本薄薄的诗集，封皮已经磨白。书页间夹着一片干枯的银杏叶，叶脉像一张被折起来的旧地图。有人把它留在这里，替自己记住某个秋天。")
        },

        Column {
            align_items = "center", gap = pt(4),
            margin = { top = pt(3), bottom = pt(3) },
            Divider { width = pt(32), thickness = pt(1.2), color = RED },
            Paragraph {
                margin = pt(0), text_align = "center", font_family = "serif",
                font_size = pt(17.5), line_height = em(1.5), color = INK,
                Span { color = RED, Text("“") },
                Text("文字并不着急，它们像一封还没有寄到的信。"),
                Span { color = RED, Text("”") }
            }
        },

        body {
            Text("我想起很多年前，祖母也曾这样翻书。她戴着老花镜，手指在字行间慢慢移动，像沿着一条很长的路走。那时我不明白，一本书有什么好舍不得合上的。")
        },
        body {
            Text("雨小下去的时候，我把那本诗集拿到柜台。老板用牛皮纸把它包好，又用细麻绳系了一个结。他说，书怕潮，回去别放在窗边。我点点头，推门出去。")
        },
        body {
            Text("街上的灯已经亮了。雨水沿着伞骨滑下来，滴滴答答。我把书贴近胸口，听见纸页在衣襟里轻轻响。那一刻我才明白，阅读不过是把自己借给另一个人一段时间，等合上书，再带着他的雨回到自己的生活里。")
        },
        body {
            Text("雨一直没有停。它只是从窗外，落到了"),
            Span { color = RED, Text("纸上") },
            Text("。")
        }
    },

    Footer {
        margin = { top = pt(6) },
        gap = pt(6),
        Divider { thickness = pt(0.65), color = RULE },
        Row {
            align_items = "center",
            p("纸上的雨  /  RAIN ON PAPER", {
                font_family = "sans-serif", font_size = pt(8.5), color = MUTED,
                letter_spacing = pt(0.6), line_height = em(1.2)
            }),
            p("01", {
                font_family = "sans-serif", text_align = "right", font_size = pt(8.5),
                color = MUTED, letter_spacing = pt(0.6), line_height = em(1.2)
            })
        }
    }
}
