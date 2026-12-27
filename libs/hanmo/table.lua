-- Hanmo API: table
-- Editor declarations; the Go runtime provides the actual implementation.



local function unavailable()
    error("Hanmo API is provided by the Go runtime; this file is an editor stub.", 2)
end

--- # Table
---
--- 表格容器，只接受 TableRow。逻辑列数由所有行的单元格占位共同确定，
--- 默认等宽列；`gap` 设置行间距和列间距。
--- 支持 colspan、rowspan，跨行连接的行作为整体分页。
---
--- **Returns:** Table node。
---
--- **布局规则**
--- - width 默认填满可用宽度，height 为最小高度；gap 同时控制横向和纵向间距。
--- - 列数由全表单元格占位（包括 colspan、rowspan）共同推导，列轨道等宽。
--- - 支持普通盒子样式；Table 只允许 TableRow，至少一行，不直接放 Paragraph。
--- - 普通行可单独分页，跨行合并所连接的行必须在同一页内放下。
---
--- ## Example
---
--- ```lua
--- Table {
---     TableRow {
---         TableCell { colspan = 2, Paragraph { Text("Title") } }
---     },
---     TableRow {
---         TableCell { Paragraph { Text("A") } },
---         TableCell { Paragraph { Text("B") } }
---     }
--- }
--- ```
function Table(options)
    return unavailable()
end

--- # TableRow
---
--- 表格的一行，只接受 TableCell。自动跳过前面 rowspan 已占用的列。
--- 若本行存在前面跨行单元格，可以使用空的 TableRow {}。
--- height 可指定最小行高。
---
--- **Returns:** TableRow node。
---
--- **行高与背景**
--- - `height` 为行最小高度，默认由所属单元格内容决定；所有单元格扩展到所分配的行/跨行区域。
--- - `background` 在该行全部宽度绘制，先绘制行背景再绘制各单元格。
--- - 只能包含 TableCell；前面 rowspan 覆盖的位置无需填写占位。
---
--- ## Example
---
--- ```lua
--- Table {
---     TableRow {
---         TableCell { rowspan = 2, Paragraph { Text("A") } },
---         TableCell { Paragraph { Text("B") } }
---     },
---     TableRow {
---         TableCell { Paragraph { Text("C") } }
---     }
--- }
--- ```
function TableRow(options)
    return unavailable()
end

--- # TableCell
---
--- 单元格内部使用块级布局，默认为 4pt 内边距、0.5pt 边框。
--- 单元格会拉伸到所属行或跨行区域的高度。
---
--- **Options**
---
--- - `rowspan`：跨越的行数，默认 1，不得超出表格总行数。
--- - `colspan`：跨越的列数，默认 1。
--- - 两者均为 1 到 10000 的整数，可同时使用。占位自动计算。
--- - 合并单元格覆盖所跨行列及其中的 gap，且边框仅绘制在外边缘。
--- - 跨行区域必须在同一页内放下，否则报告分页错误。
---
--- **Returns:** TableCell node。
---
--- **盒子与内容**
--- | 属性 | 默认 / 行为 |
--- | --- | --- |
--- | rowspan / colspan | 1 / 1，正整数；跨列或跨行可组合 |
--- | width | 占用列轨道的宽度（含跨列间距）；显式宽度不能超出轨道 |
--- | height | 最小高度；根据内容和所属行高扩展 |
--- | padding | 4pt |
--- | border_width / border_color | 0.5pt / #B6BDC6 |
--- | background、gap | 背景与内部垂直子元素间距 |
--- 内容可包含 Paragraph、Block、Row、Column、Image、Divider 等块级元素；Text 需放入 Paragraph。
--- 跨行单元格按测量需求撑高覆盖的行，内部没有额外的分隔边框。
---
--- ## Example
---
--- ```lua
--- Table {
---     TableRow {
---         TableCell {
---             rowspan = 2, colspan = 2,
---             background = "#eaf0fb",
---             padding = pt(8),
---             Paragraph { Text("Merged") }
---         },
---         TableCell { Paragraph { Text("B") } }
---     },
---     TableRow {
---         TableCell { Paragraph { Text("C") } }
---     }
--- }
--- ```
function TableCell(options)
    return unavailable()
end

return {
    Table = Table,
    TableRow = TableRow,
    TableCell = TableCell,
}
