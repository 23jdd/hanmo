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
