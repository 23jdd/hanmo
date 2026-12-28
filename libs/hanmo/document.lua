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
--- - `metadata`: TPDF 文档元数据，可设置 `title`（标题）、`author`（作者）、
---   `subject`（主题）、`keywords`（字符串或字符串数组）、`creator`（创建应用）、
---   `language`（例如 "zh-CN"）。使用 `hanmo -t tpdf` 导出。
--- - `page.size`: `"A4"`（默认）或 `"Letter"`。
--- - `page.width`、`page.height`: 自定义页宽、页高，覆盖预设尺寸。
--- - `page.margin`: 页面边距，可使用统一长度或
---   `{ top = ..., right = ..., bottom = ..., left = ... }`。
--- - 数组部分：块级元素、PageBreak，以及最多一个 Header 和 Footer。
--- - 支持通用样式；根节点的文本属性可被子元素继承。
---
--- **Returns:** Document node。
---
--- **页面与继承**
--- - `page` 默认 A4 (210 × 297 mm)，默认无页边距。使用 `PageSize.A4` 或 `PageSize.LETTER`；自定义尺寸必须为正的绝对长度。
--- - `font_family` 默认 `FontFamily.SANS_SERIF`，`font_size` 默认 12pt，`font_weight` 默认 normal，`color` 默认黑色。
--- - `background` 绘制整页背景；`gap` 为正文块间距，默认 0。页面边距请通过 `page.margin` 设置，不是根节点的 margin。
--- - 可以在根节点设置字体、字距、断行等继承样式。盒子尺寸、对齐、背景等不向子节点自动继承。
--- - Header/Footer 占用页面正文空间，并在每页重复。返回值是不可直接修改的 Document userdata。
---
--- ## Example
---
--- ```lua
--- return Document {
---     page = { size = "A4", margin = mm(20) },
---     metadata = { title = "Hanmo", author = "Author", keywords = { "Lua", "PDF" }, language = "zh-CN" },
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
--- - `bookmark`: TPDF 默认使用标题文字生成书签，`false` 禁止生成，
---   字符串指定自定义书签标题。书签按 level 分级并定位到实际分页位置。
--- - `level`: 1 到 6 的整数，默认为 1。
--- - 数组部分：Text、Span、Image、Link、LineBreak、PageNumber、PageCount 或语义文字。
--- - 可用 `font_size` 等通用属性覆盖默认标题样式。
---
--- **Returns:** Heading node。
---
--- **默认样式与布局**
--- | level | 1 | 2 | 3 | 4 | 5 | 6 |
--- | --- | --- | --- | --- | --- | --- | --- |
--- | font_size | 26pt | 21pt | 17pt | 15pt | 13pt | 12pt |
--- 默认粗体，顶部 margin 8pt、底部 6pt；显式 font_size、font_weight、margin 可覆盖默认值。
--- 与 Paragraph 使用相同的行内布局及换行机制，支持 `text_align = TextAlign.CENTER`、line_height、writing_mode、max_lines。
--- 标题不是目录或自动章节编号指令；章节编号应在文本中明确提供，页码可使用 PageNumber()。
---
--- ## Example
---
--- ```lua
--- Heading {
---     level = 2,
---     bookmark = "Section 2",
---     color = "#183153",
---     Text("第二章")
--- }
--- ```
function Heading(options)
    return unavailable()
end

--- # Paragraph
---
--- 文字段落。包含 Text、Span、Image、Link、LineBreak、PageNumber、PageCount 等行内元素。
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
--- **常用属性与作用范围**
--- | 属性 | 默认 / 行为 |
--- | --- | --- |
--- | `width`, `height` | 自动填满宽度；高度随内容增长，height 是最小高度 |
--- | `margin`, `padding`, `background`, `border_width`, `border_color` | 段落盒子；默认底部 margin 5pt |
--- | `text_align` | TextAlign.LEFT；START/END 随 Direction 改变 |
--- | `line_height`, `text_indent`, `paragraph_spacing` | 最小行高、首行缩进、额外段后间距 |
--- | `direction`, `writing_mode` | Direction.LTR、WritingMode.HORIZONTAL_TB |
--- | `white_space`, `word_break`, `overflow_wrap`, `hyphenation` | 空白处理与断行策略，见对应枚举 |
--- | `max_lines`, `text_overflow` | 默认不限行数；TextOverflow.CLIP / ELLIPSIS |
--- | `font_family`, `font_size`, `font_weight`, `color` | 继承；可在文字运行内覆盖 |
--- | `letter_spacing`, `word_spacing`, `text_transform` | 字距、词距和大小写变换 |
--- Paragraph 只接收行内元素，包括语义文字 Ins、Del、Em、Strong、Mark、Sub、Sup、Code。
--- 水平段落可按行分页；垂直段落不可拆分，显式 height 控制竖排的列长度。
--- 更多文字效果见 Text 和 Span 注释，以及 style.md。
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
