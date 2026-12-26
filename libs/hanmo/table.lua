-- Hanmo API: table
-- Editor declarations; the Go runtime provides the actual implementation.



local function unavailable()
    error("Hanmo API is provided by the Go runtime; this file is an editor stub.", 2)
end

--- # Table
---
--- 表格容器。只接受 TableRow 作为子元素，所有行共享等宽列，
--- 表格可按行跨页。当前不支持合并单元格。
---
--- **Returns:** Table node。
---
--- ## Example
---
--- ```lua
--- Table {
---     TableRow {
---         TableCell { Paragraph { Text("名称") } },
---         TableCell { Paragraph { Text("数值") } }
---     },
---     TableRow {
---         TableCell { Paragraph { Text("Hanmo") } },
---         TableCell { Paragraph { Text("1") } }
---     }
--- }
--- ```
function Table(options)
    return unavailable()
end

--- # TableRow
---
--- 表格的一行，只接受 TableCell 子元素。必须包含至少一个单元格。
---
--- **Returns:** TableRow node。
---
--- ## Example
---
--- ```lua
--- Table {
---     TableRow {
---         TableCell { Paragraph { Text("A") } },
---         TableCell { Paragraph { Text("B") } }
---     }
--- }
--- ```
function TableRow(options)
    return unavailable()
end

--- # TableCell
---
--- 表格单元格，内部使用块级布局。默认具有 4pt 内边距和 0.5pt
--- 边框，同一表格行内的单元格根据最高单元格调整高度。
---
--- **Returns:** TableCell node。
---
--- ## Example
---
--- ```lua
--- TableCell {
---     background = "#eaf0fb",
---     padding = pt(8),
---     Paragraph { Text("单元格") }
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
