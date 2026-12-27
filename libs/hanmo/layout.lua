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
--- 水平布局。固定 width 优先，剩余宽度按 fr 权重分配。
--- 未指定 width 的子元素相当于 fr(1)。
--- align_items 控制垂直对齐（start、center、end、stretch），默认 start。
--- 子元素的 align_self 可以覆盖 align_items，默认 auto。
--- stretch 仅影响未指定 height 的子元素。Row 是不可拆分的分页片段。
---
--- **Returns:** Row node。
---
--- ## Example
---
--- ```lua
--- Row {
---     width = pt(300), height = pt(80), gap = pt(10),
---     align_items = "center",
---     Block { width = pt(80), height = pt(20), background = "#ff0000" },
---     Block { width = fr(1), height = pt(30), align_self = "end" },
---     Block { width = fr(2), align_self = "stretch", background = "#0000ff" }
--- }
--- ```
function Row(options)
    return unavailable()
end

--- # Column
---
--- 垂直布局。子元素默认按内容高度排列；使用 height = fr(n) 时，
--- Column 必须具有确定的 height，扣除固定高度、外边距和 gap 后按权重分配。
--- align_items 控制水平对齐（start、center、end、stretch），默认 start。
--- align_self 覆盖父容器对齐，默认 auto。自动宽度填满容器。
--- 分配的高度是最小高度，内容可以撑高。普通 Column 支持分页。
---
--- **Returns:** Column node。
---
--- ## Example
---
--- ```lua
--- Column {
---     width = pt(250), height = pt(300), gap = pt(10),
---     align_items = "center",
---     Block { width = pt(80), height = pt(50), background = "#ff0000" },
---     Block { height = fr(1), width = pt(100), align_self = "end" },
---     Block { height = fr(2), background = "#0000ff" }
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

--- # Divider
---
--- 水平分隔线，默认填满可用宽度，线宽为 1pt，颜色继承 color。
---
--- **Options**
---
--- - `width`：分隔线的整体宽度，默认填满可用宽度。
--- - `thickness`：实际线宽，必须为正长度（百分比相对于内部宽度）。
--- - `color`：线条颜色。
--- - `height`：最小占用高度；线条在内部区域垂直居中。
--- - `margin`、`padding`：外边距和内边距。
---
--- **Returns:** Divider node。
---
--- ## Example
---
--- ```lua
--- Divider {
---     width = percent(100),
---     thickness = pt(1.5),
---     color = "#94a3b8",
---     margin = { top = pt(8), bottom = pt(8) }
--- }
--- ```
function Divider(options)
    return unavailable()
end
return {
    Block = Block,
    Divider = Divider,
    Row = Row,
    Column = Column,
    Grid = Grid,
}
