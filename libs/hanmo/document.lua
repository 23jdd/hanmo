-- Hanmo API: document
-- Editor declarations; the Go runtime provides the actual implementation.



local function unavailable()
    error("Hanmo API is provided by the Go runtime; this file is an editor stub.", 2)
end

--- # Document
---
--- 文档根节点。脚本必须返回通过此函数创建的文档。
---
--- **Options**
---
--- - `page.size`: `"A4"`（默认）或 `"Letter"`。
--- - `page.width`、`page.height`: 自定义页宽、页高，覆盖预设尺寸。
--- - `page.margin`: 页面边距，可使用统一长度或
---   `{ top = ..., right = ..., bottom = ..., left = ... }`。
--- - 数组部分：块级元素、PageBreak，以及最多一个 Header 和 Footer。
--- - 支持通用样式；根节点的文本属性可被子元素继承。
---
--- **Returns:** Document node。
---
--- ## Example
---
--- ```lua
--- return Document {
---     page = { size = "A4", margin = mm(20) },
---     font_family = "sans-serif",
---     Paragraph { Text("Hello Hanmo") }
--- }
--- ```
function Document(options)
    return unavailable()
end

--- # Heading
---
--- 标题元素，使用与 Paragraph 相同的行内排版能力，并根据标题级别
--- 应用默认字号和粗体样式。
---
--- **Options**
---
--- - `level`: 1 到 6 的整数，默认为 1。
--- - 数组部分：Text、Span、Image 或 LineBreak。
--- - 可用 `font_size` 等通用属性覆盖默认标题样式。
---
--- **Returns:** Heading node。
---
--- ## Example
---
--- ```lua
--- Heading {
---     level = 2,
---     color = "#183153",
---     Text("第二章")
--- }
--- ```
function Heading(options)
    return unavailable()
end

--- # Paragraph
---
--- 文字段落。包含 Text、Span、Image 和 LineBreak 等行内元素。
--- 自动塑形、断行、基线对齐和按行分页。
---
--- **Options**
---
--- - `font_size`、`font_family`、`font_weight` 等文字样式。
--- - `text_align`: 左对齐、居中或右对齐。
--- - `line_height`: 最小行高，不会压缩实际字形需要的高度。
---
--- **Returns:** Paragraph node。
---
--- ## Example
---
--- ```lua
--- Paragraph {
---     font_size = pt(12),
---     line_height = pt(18),
---     Text("普通文字 "),
---     Span { color = "#2563eb", Text("彩色文字") }
--- }
--- ```
function Paragraph(options)
    return unavailable()
end

return {
    Document = Document,
    Heading = Heading,
    Paragraph = Paragraph,
}
