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
