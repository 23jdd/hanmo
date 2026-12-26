-- Hanmo API: layout
-- Editor declarations; the Go runtime provides the actual implementation.



local function unavailable()
    error("Hanmo API is provided by the Go runtime; this file is an editor stub.", 2)
end

--- # Block
---
--- 垂直排列子元素的块级容器，支持宽度、内外边距、背景和边框。
--- `gap` 控制相邻子元素的垂直间距。不能直接包含 Text 或 Span，
--- 文字应放进 Paragraph 或 Heading。
---
--- **Returns:** Block node。
---
--- ## Example
---
--- ```lua
--- Block {
---     padding = pt(12),
---     background = "#f1f5f9",
---     gap = pt(8),
---     Paragraph { Text("第一段") },
---     Paragraph { Text("第二段") }
--- }
--- ```
function Block(options)
    return unavailable()
end

--- # Row
---
--- 水平布局容器。带 width 的子元素使用指定宽度，
--- 其余子元素等分剩余空间；gap 为元素之间的水平间距。
--- 当前 Row 作为不可拆分的分页片段。
---
--- **Returns:** Row node。
---
--- ## Example
---
--- ```lua
--- Row {
---     gap = pt(10),
---     Block { width = mm(50), Paragraph { Text("固定宽度") } },
---     Block { Paragraph { Text("剩余空间") } }
--- }
--- ```
function Row(options)
    return unavailable()
end

--- # Column
---
--- 垂直布局容器。子块从上到下排列，适合组织多段文字或嵌入 Row。
---
--- **Returns:** Column node。
---
--- ## Example
---
--- ```lua
--- Column {
---     gap = pt(6),
---     Heading { level = 2, Text("标题") },
---     Paragraph { Text("正文") }
--- }
--- ```
function Column(options)
    return unavailable()
end

--- # Grid
---
--- 等宽列网格。根据 columns 将子块依次放入每行，支持按行分页。
---
--- **Options**
---
--- - `columns`: 1 到 100 的整数，默认为 2。
--- - `gap`: 水平、垂直间距。
---
--- **Returns:** Grid node。
---
--- ## Example
---
--- ```lua
--- Grid {
---     columns = 2,
---     gap = pt(8),
---     Block { Paragraph { Text("A") } },
---     Block { Paragraph { Text("B") } },
---     Block { Paragraph { Text("C") } }
--- }
--- ```
function Grid(options)
    return unavailable()
end

return {
    Block = Block,
    Row = Row,
    Column = Column,
    Grid = Grid,
}
