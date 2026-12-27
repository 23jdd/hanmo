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
--- - 暂无自动页码变量；静态文字及节点在所有页重复。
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
--- - 可用 Paragraph {text_align = TextAlign.CENTER, ...} 设置居中页脚。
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

return {
    PageBreak = PageBreak,
    Header = Header,
    Footer = Footer,
}
