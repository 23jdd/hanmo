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
--- **可用文字属性**
--- | 属性 | 示例 |
--- | --- | --- |
--- | font_family, font_size, font_weight, font_style | FontFamily.SERIF, pt(12), FontWeight.BOLD, FontStyle.ITALIC |
--- | font_stretch, font_variant, font_kerning | FontStretch.CONDENSED, FontVariant.SMALL_CAPS, FontKerning.NONE |
--- | font_features, font_variations | { [FontFeature.LIGA] = false }, { [FontVariation.WGHT] = 650 } |
--- | color, background, opacity | Color.NAVY, Color.LIGHT_GRAY, 0.8 |
--- | text_decoration, decoration_style | {TextDecoration.UNDERLINE, TextDecoration.OVERLINE}, DecorationStyle.DASHED |
--- | decoration_color, decoration_thickness, decoration_offset | Color.RED, pt(1), pt(2) |
--- | letter_spacing, word_spacing, baseline_shift, vertical_align | pt(0.2), pt(1), pt(3), VerticalAlign.TOP |
--- | text_shadow | { x = 1, y = 2, blur = 1, color = "#00000055" } |
--- | text_stroke | { width = pt(0.5), color = Color.BLUE } |
--- | text_fill | Color.TEAL 或 { from = Color.BLUE, to = Color.PURPLE, direction = GradientDirection.HORIZONTAL } |
--- | text_transform | TextTransform.UPPERCASE |
--- - Text 是叶节点，不允许嵌套其他元素。字体和字色等默认继承父样式。
--- - 行宽、段落边距、首行缩进和 text_align 由 Paragraph/Heading 管理；行内 Text 的位置由字形排版决定。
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
--- **继承与组合**
--- - Span 自身不创建独立块、也不产生硬换行。可以嵌套 Text、Span、Image、LineBreak 及所有语义行内元素。
--- - 支持 Text 的所有行内文字属性。嵌套字重、字号、颜色、装饰等优先覆盖父属性，baseline_shift 累加。
--- - `background` 是字形运行区域背景，不是独立盒子；宽度由文字/行内对象决定。
--- - 段落对齐、断行和行数限制放在 Paragraph/Heading 上，不在每个 Span 内单独设置。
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

--- # Link
---
--- 行内超链接。默认蓝色、下划线，可覆盖 color、text_decoration 等文本样式。
--- - href: 必填，绝对 http、https、mailto 或 tel 地址。
--- - 子节点：Text、Span、语义文本、Image、LineBreak；不允许嵌套 Link。
--- - 不指定子节点时，直接显示 href。支持换行与分页后的点击区域。
--- - PDF、EPDF、SVG 可点击；光栅图片和屏幕预览仅显示链接样式。
---
--- ## Example
---
--- ```lua
--- Paragraph {
---     Link { href = "https://example.com", Text("Visit website") },
---     Link { href = "mailto:hello@example.com", color = Color.TEAL, Text("Email") },
--- }
--- ```
function Link(options)
    return unavailable()
end

--- # Image
---
--- 图片叶节点，可作为块级元素或段落中的行内元素。
---
--- **Options**
---
--- - src: 必填，本地 PNG、JPEG、GIF、BMP、TIFF、WebP 或 SVG 路径。
---   相对路径以入口 Lua 文件目录为基准。SVG 会栅格化，支持常见矢量路径、
---   基本图形、填充与渐变，不支持完整浏览器 SVG 功能；WebP/GIF 只读取静态图像。
--- - alt: 可选替代文本，目前仅保留在文档树中。
--- - width / height: 目标尺寸；只指定一个时保持自然宽高比。
--- - crop: { x, y, width, height }，源图像像素矩形（SVG 使用自然逻辑像素）。
---   x、y 默认 0；宽高必填且大于 0，裁剪范围不可超出图片边界。
---   裁剪发生在 object_fit 之前。
--- - object_fit: ObjectFit.FILL（默认拉伸）、CONTAIN（完整显示）、
---   COVER（填满并居中裁剪）、NONE（原始大小，超出时裁剪）、
---   SCALE_DOWN（仅在过大时缩小）。非继承属性，可写入 style 表。
--- - 适配均居中；目标尺寸默认按 96px/inch 换算为 pt。
--- - 块级图片支持 margin、padding、border 和 background；
---   行内图片支持 vertical_align，Canvas 内支持 left/top。
---
--- ## Example
---
--- ```lua
--- Image { src = "logo.svg", width = mm(30), height = mm(20),
---         object_fit = ObjectFit.CONTAIN, alt = "Logo" }
--- Image { src = "photo.webp", crop = { x = 20, y = 10, width = 100, height = 80 },
---         width = pt(90), height = pt(90), object_fit = ObjectFit.COVER }
--- Paragraph { Text("Icon "), Image { src = "logo.svg", width = pt(12) } }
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
--- **注意**
--- - 仅在当前段落中产生硬换行，不新建段落，也不主动分页。
--- - 不接受子元素；`LineBreak()` 和 `LineBreak {}` 等价。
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
--- **默认样式**：TextDecoration.UNDERLINE。可以使用 decoration_color、decoration_style、decoration_thickness、decoration_offset 自定义插入线。
--- 例如 `Ins { decoration_style = DecorationStyle.DOUBLE, Text("new") }`。
--- 可包含任意行内节点，继承其他 Text 属性。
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
--- **默认样式**：TextDecoration.LINE_THROUGH；只渲染删除线，不移除文字内容。
--- 可使用 `decoration_style = DecorationStyle.DASHED` 或 decoration_color 改变删除线样式。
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
--- **默认样式**：FontStyle.ITALIC。字体的实际斜体字面取决于可用字体。
--- 用于语义强调；可显式设置 font_style、font_weight 或 color。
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
--- **默认样式**：粗体，等价于 font_weight = FontWeight.BOLD。
--- 与 Em 不同：Strong 默认改变字重，Em 默认改变字体样式。可嵌套 Span 和其他行内内容。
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
--- **默认样式**：背景色 #FFF1A8。使用 background = Color.YELLOW 可覆盖默认高亮色。
--- 与 TextDecoration.HIGHLIGHT 的装饰效果不同，Mark 通过行内背景表示高亮。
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
--- **默认样式**：font_size = em(0.7)，baseline_shift = em(-0.35)（基于该元素字号）。
--- 负基线偏移使文字下移。适合化学式 H₂O 或索引；不是数学公式布局。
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
--- **默认样式**：font_size = em(0.7)，baseline_shift = em(0.35)（基于该元素字号）。
--- 正基线偏移使文字上移。适合指数或脚注标记；不自动生成脚注。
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
--- **默认样式**：FontFamily.MONOSPACE，背景 #EDF0F3。仅表示行内代码，不进行语法高亮。
--- 支持显式 font_family、font_size、color、background 等文字属性。长代码块应使用 Paragraph 和 WhiteSpace.PRE_WRAP。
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
    Link = Link,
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
