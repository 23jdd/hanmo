-- Hanmo API: inline
-- Editor declarations; the Go runtime provides the actual implementation.



local function unavailable()
    error("Hanmo API is provided by the Go runtime; this file is an editor stub.", 2)
end

--- # Text
---
--- 行内文字叶节点。支持直接传入字符串或包含 `value` 的属性表，
--- 属性表可以为这一段文字单独设置样式。
---
--- **Usage**
---
--- - `Text("hello")`
--- - `Text { value = "hello", color = "#2563eb" }`
---
--- **Returns:** Text node。
---
--- ## Example
---
--- ```lua
--- Paragraph {
---     Text("Hello "),
---     Text { value = "Hanmo", font_weight = "bold" }
--- }
--- ```
function Text(valueOrOptions)
    return unavailable()
end

--- # Span
---
--- 行内样式容器，让多个 Text 共享字号、字体、字重或颜色。
--- 可嵌套 Span，并支持 Image 和 LineBreak。
---
--- **Returns:** Span node。
---
--- ## Example
---
--- ```lua
--- Paragraph {
---     Text("Hello "),
---     Span {
---         font_size = pt(24),
---         font_weight = "bold",
---         color = "#2563eb",
---         Text("World")
---     }
--- }
--- ```
function Span(options)
    return unavailable()
end

--- # Image
---
--- 图片叶节点，可作为块级元素或段落中的行内图片使用。
---
--- **Options**
---
--- - `src`: 必填，本地 PNG/JPEG/GIF 图片路径，相对于文档解析。
--- - `alt`: 可选的替代文本，目前只作为节点数据保存。
--- - `width`、`height`: 目标尺寸；只指定一个维度时保留宽高比。
---   图片超过可用宽度时会缩小。
---
--- **Returns:** Image node。
---
--- ## Example
---
--- ```lua
--- Image { src = "logo.png", width = mm(30), alt = "Logo" }
---
--- Paragraph {
---     Text("图标 "),
---     Image { src = "logo.png", width = pt(12) },
---     Text(" 行内显示")
--- }
--- ```
function Image(options)
    return unavailable()
end

--- # LineBreak
---
--- 主动结束当前行。只能放在 Paragraph、Heading 或 Span 中。
--- 支持 `LineBreak()` 或 `LineBreak {}`，不接收子元素。
---
--- **Returns:** LineBreak node。
---
--- ## Example
---
--- ```lua
--- Paragraph {
---     Text("第一行"),
---     LineBreak {},
---     Text("第二行")
--- }
--- ```
function LineBreak(options)
    return unavailable()
end

--- # Ins
---
--- 插入文本（默认下划线）。
---
--- 支持字符串或包含子节点、样式属性的表。
---
--- ## Example
---
--- ```lua
--- Paragraph { Ins("example") }
--- ```
function Ins(valueOrOptions)
    return unavailable()
end

--- # Del
---
--- 删除文本（默认删除线）。
---
--- 支持字符串或包含子节点、样式属性的表。
---
--- ## Example
---
--- ```lua
--- Paragraph { Del("example") }
--- ```
function Del(valueOrOptions)
    return unavailable()
end

--- # Em
---
--- 强调文本（默认斜体）。
---
--- 支持字符串或包含子节点、样式属性的表。
---
--- ## Example
---
--- ```lua
--- Paragraph { Em("example") }
--- ```
function Em(valueOrOptions)
    return unavailable()
end

--- # Strong
---
--- 重要文本（默认粗体）。
---
--- 支持字符串或包含子节点、样式属性的表。
---
--- ## Example
---
--- ```lua
--- Paragraph { Strong("example") }
--- ```
function Strong(valueOrOptions)
    return unavailable()
end

--- # Mark
---
--- 标记文本（默认黄色背景）。
---
--- 支持字符串或包含子节点、样式属性的表。
---
--- ## Example
---
--- ```lua
--- Paragraph { Mark("example") }
--- ```
function Mark(valueOrOptions)
    return unavailable()
end

--- # Sub
---
--- 下标（相对字号和负基线偏移）。
---
--- 支持字符串或包含子节点、样式属性的表。
---
--- ## Example
---
--- ```lua
--- Paragraph { Sub("example") }
--- ```
function Sub(valueOrOptions)
    return unavailable()
end

--- # Sup
---
--- 上标（相对字号和正基线偏移）。
---
--- 支持字符串或包含子节点、样式属性的表。
---
--- ## Example
---
--- ```lua
--- Paragraph { Sup("example") }
--- ```
function Sup(valueOrOptions)
    return unavailable()
end

--- # Code
---
--- 行内代码（默认等宽字体与浅灰背景）。
---
--- 支持字符串或包含子节点、样式属性的表。
---
--- ## Example
---
--- ```lua
--- Paragraph { Code("example") }
--- ```
function Code(valueOrOptions)
    return unavailable()
end

return {
    Text = Text,
    Span = Span,
    Image = Image,
    LineBreak = LineBreak,
    Ins = Ins,
    Del = Del,
    Em = Em,
    Strong = Strong,
    Mark = Mark,
    Sub = Sub,
    Sup = Sup,
    Code = Code,
}
