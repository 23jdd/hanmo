-- hanmo -t tpdf -o examples/output/report.pdf examples/report.lua

local function section(title)
    return Heading { level = 2, font_size = pt(15), color = "#23476B", Text(title) }
end

local function body(value)
    return Paragraph { text_indent = em(2), text_align = TextAlign.JUSTIFY, Text(value) }
end

local function cell(value, header)
    return TableCell {
        padding = pt(6),
        background = header and "#23476B" or "#F5F7FA",
        border_width = pt(0),
        Paragraph {
            margin = pt(0),
            color = header and "#FFFFFF" or "#253447",
            font_weight = header and FontWeight.BOLD or FontWeight.NORMAL,
            Text(value)
        }
    }
end

return Document {
    page = { size = PageSize.A4, margin = mm(23) },
    metadata = {
        title = "Hanmo 项目开发报告",
        subject = "文档排版引擎",
        language = "zh-CN"
    },
    font_family = "Microsoft YaHei, sans-serif",
    font_size = pt(11),
    line_height = em(1.6),
    color = "#253447",
    gap = pt(4),

    Header {
        Paragraph { font_size = pt(9), color = "#64748B", Text("HANMO / 项目报告") },
        Divider { color = "#23476B", thickness = pt(1) }
    },

    Heading {
        font_size = pt(24),
        text_align = TextAlign.CENTER,
        color = "#172B41",
        Text("Hanmo 项目开发报告")
    },
    Paragraph {
        text_align = TextAlign.CENTER,
        color = "#64748B",
        font_size = pt(10),
        Text("文档排版引擎 · v0.2.0")
    },

    section("一、项目概述"),
    body("Hanmo 是基于 Go 和 Lua 的文档排版引擎，旨在通过简单的脚本接口实现结构化文档的编写、自动排版与多格式导出。"),

    section("二、功能实现"),
    Table {
        gap = pt(2),
        TableRow { cell("模块", true), cell("主要功能", true), cell("状态", true) },
        TableRow { cell("排版"), cell("文本、表格、自动分页"), cell("已完成") },
        TableRow { cell("导出"), cell("PDF、SVG、PNG 等"), cell("已完成") },
        TableRow { cell("预览"), cell("热重载、多页切换"), cell("已完成") }
    },

    section("三、开发总结"),
    body("当前版本已打通从 Lua 文档树到排版和绘制的流程，并支持原生 PDF 文本对象、书签和文档元数据。"),

    section("四、后续计划"),
    body("进一步完善复杂文档的排版能力，优化字体处理和渲染性能，并丰富文档组件与使用示例。"),

    Footer {
        Divider { color = "#CBD5E1", thickness = pt(0.5) },
        Paragraph {
            font_size = pt(9),
            color = "#64748B",
            text_align = TextAlign.CENTER,
            Text("第 "), PageNumber(), Text(" / "), PageCount(), Text(" 页")
        }
    }
}
