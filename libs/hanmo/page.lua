-- Hanmo API: page
-- Editor declarations; the Go runtime provides the actual implementation.



local function unavailable()
    error("Hanmo API is provided by the Go runtime; this file is an editor stub.", 2)
end

--- # PageBreak
---
--- 主动开始新页面。可放在 Document、Block 或 Column 中，
--- 不能放在 Row、TableCell 等不可拆分的布局内。
---
--- **Returns:** PageBreak node。
---
--- **分页规则**
--- - 在正文插入显式分页标记，后面的元素从下一页正文区域开始，不占据普通盒子高度。
--- - 必须使用 `PageBreak {}`，无子元素；可连续分页产生空白页。
--- - 不可位于 Row、Header、Footer、带合并单元格的表格等不可拆分片段，含 fr 高度的 Column 也禁止显式分页。
---
--- ## Example
---
--- ```lua
--- return Document {
---     Paragraph { Text("第一页") },
---     PageBreak {},
---     Paragraph { Text("第二页") }
--- }
--- ```
function PageBreak(options)
    return unavailable()
end

--- # Header
---
--- 页眉区域。必须是 Document 的直接子元素，每份文档最多一个。
--- 内容会在每一页的顶部重复排版并预留正文空间。
---
--- **Returns:** Header node。
---
--- **选项与限制**
--- - 直接写在 Document 中，每份文档最多一个；不能嵌套在普通 Block 里。
--- - 支持 Paragraph、Row、Column、Divider、Table、Image 等块级内容及盒子/文字样式。
--- - 按页面正文宽度测量，预留实际高度；整体不可拆分且不能包含 PageBreak。
--- - 静态内容逐页重复；在 Paragraph 中使用 PageNumber()、PageCount() 可显示动态页码和总页数。
---
--- ## Example
---
--- ```lua
--- return Document {
---     Header { Paragraph { font_size = pt(9), Text("Hanmo") } },
---     Paragraph { Text("正文") }
--- }
--- ```
function Header(options)
    return unavailable()
end

--- # Footer
---
--- 页脚区域。必须是 Document 的直接子元素，每份文档最多一个。
--- 内容会在每一页底部重复排版并预留正文空间。
---
--- **Returns:** Footer node。
---
--- **选项与限制**
--- - 直接写在 Document 中，每份文档最多一个；重复在每页底部、位于正文下方。
--- - 格式同 Header：支持盒子尺寸、gap、margin、padding、字体及块级内容。
--- - 高度会从正文可用高度中扣除，整体不能跨页或包含 PageBreak。
--- - 可用 Paragraph {text_align = TextAlign.CENTER, PageNumber(), Text(" / "), PageCount()} 设置居中页码。
---
--- ## Example
---
--- ```lua
--- return Document {
---     Paragraph { Text("正文") },
---     Footer {
---         Paragraph { text_align = "center", Text("Hanmo") }
---     }
--- }
--- ```
function Footer(options)
    return unavailable()
end

--- # PageNumber
---
--- 动态行内叶节点，显示当前物理页的页码，从 1 开始。
--- - 支持 PageNumber() 和 PageNumber { ... }。
--- - 可放在 Paragraph、Heading、Span、Link 及其他行内语义容器中。
--- - 可以在 Header / Footer 中重复使用，每一页显示自己的页码。
--- - 支持继承文本样式，也可指定 font_size、font_weight、color 等文本样式。
--- - 页码在自动和显式分页完成后计算，并支持 PDF、EPDF、SVG、PNG 等后端。
--- - 多页共用的数字区域会保留足够宽度，较短数字靠末端对齐。
---
--- ## Example
---
--- ```lua
--- Footer {
---     Paragraph { text_align = TextAlign.CENTER, Text("Page "), PageNumber() }
--- }
--- ```
function PageNumber(options)
    return unavailable()
end

--- # PageCount
---
--- 动态行内叶节点，显示整个文档最终生成的总页数。
--- - 支持 PageCount() 和 PageCount { ... }。
--- - 可与 PageNumber 组合，自动计算显式和自动分页产生的总页数。
--- - 支持相同的行内容器和文本样式；不能包含子元素。
--- - 页数以十进制整数显示，在分页完成后解析。
---
--- ## Example
---
--- ```lua
--- Footer {
---     Paragraph {
---         text_align = TextAlign.RIGHT,
---         PageNumber { color = Color.SLATE },
---         Text(" / "), PageCount()
---     }
--- }
--- ```
function PageCount(options)
    return unavailable()
end

return {
    PageBreak = PageBreak,
    PageNumber = PageNumber,
    PageCount = PageCount,
    Header = Header,
    Footer = Footer,
}
