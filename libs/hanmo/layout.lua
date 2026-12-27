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
--- **盒子布局**
--- - width 默认填满可用宽度；height 默认为内容高度，显式 height 表示最小高度。
--- - margin 为外边距，padding 为内边距；两者接受单值或 {top, right, bottom, left}。
--- - background、border_width、border_color 绘制盒子；gap 为垂直子元素间距。
--- - 支持普通块和 PageBreak，按内部片段自动分页。align_items 不控制普通 Block 的子元素，横向对齐请用 Column。
--- - 若作为 Row/Column 的直接子元素，可使用 width=fr(n) 或 height=fr(n) 及 align_self。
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
--- **尺寸与对齐**
--- | 属性 | 默认 / 行为 |
--- | --- | --- |
--- | width | 父容器可用宽度 |
--- | height | 最高子元素的内容高度（显式值为最小高度） |
--- | gap | 0，子元素水平间距 |
--- | align_items | AlignItems.START；CENTER / END / STRETCH |
--- | 子元素 width | 显式长度、fr(n)，或默认 fr(1) |
--- | 子元素 align_self | AlignSelf.AUTO；覆盖父级对齐 |
--- 先扣除固定宽度、边距和间距，再按分数权重分配余宽。若空间不足则报错。
--- 子元素显式 height 优先于 stretch；Row 整行不可分页，高于一页时报错。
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
--- **尺寸与对齐**
--- | 属性 | 默认 / 行为 |
--- | --- | --- |
--- | width | 填满可用宽度 |
--- | height | 由内容决定；fr 子元素要求确定的容器高度 |
--- | gap | 0，垂直间距 |
--- | align_items | AlignItems.START；CENTER / END / STRETCH |
--- | 子元素 height | 自动、显式长度或 fr(n) |
--- | 子元素 width | 自动填满列宽；显式宽度可水平对齐 |
--- 先测量普通子元素，剩余高度扣除间距及外边距后按 fr 权重分配。
--- 高度为最小高度，内容可将其撑高；含 fr 的 Column 不接受显式 PageBreak。
--- 在普通 Column 中可按内容分页。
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
--- **尺寸与分页**
--- - `columns` 取 1–100，默认 2；根据子元素顺序依次填充行。
--- - 所有列等宽，先扣除横向 gap 后计算列宽；gap 同时作为垂直行间距。
--- - width 默认填满可用空间，height 为最小高度。每行按最高子元素计算行高。
--- - 支持自动按行分页，但单行不能拆分；暂不支持 Grid 单元格跨行跨列或自定义列轨道。需要合并请使用 Table。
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
--- **布局细节**
--- - `Divider()` 与 `Divider {}` 等价；不接收子元素，只绘制水平实线。
--- - thickness 为实际绘制厚度，默认 1pt；height 为最小占用空间，不改变 thickness。
--- - color 默认继承。background、border_width、margin、padding 可描述外层盒子。
--- - 支持在 Row 中使用 width=fr(n)、align_self；在 Canvas 中设置 left/top。分隔线不可拆分分页。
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
