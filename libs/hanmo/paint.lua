-- Hanmo API: paint
-- Editor declarations; the Go runtime provides the actual implementation.



local function unavailable()
    error("Hanmo API is provided by the Go runtime; this file is an editor stub.", 2)
end

--- # Shape
---
--- 矢量图形叶节点。可作为块级图形使用，或放进 Canvas 并通过
--- `left`、`top` 指定局部位置。
---
--- **Options**
---
--- - `type`: `"rect"`（默认）、`"ellipse"`、`"line"`、`"path"`。
--- - `width`、`height`: 图形尺寸。
--- - `color`: 填充色；line 使用此颜色描边。
--- - `path`: type 为 path 时的局部坐标命令数组，以 M 开始。
---
--- | 命令 | 坐标 |
--- | --- | --- |
--- | M | x, y |
--- | L | x, y |
--- | Q | cx, cy, x, y |
--- | C | c1x, c1y, c2x, c2y, x, y |
--- | Z | 无 |
---
--- **Returns:** Shape node。
---
--- **尺寸、颜色和路径**
--- - type 也可写 ShapeType.RECT、ELLIPSE、LINE、PATH。默认宽度至多 72pt，默认高度 48pt。
--- - 除 LINE 外，使用 color 填充路径；LINE 使用 color 和 border_width 绘制斜线，方向从左上至右下。
--- - path 坐标为 pt 或绝对单位 userdata/字符串；不接受 fr 和相对字体单位。PathCommand 提供 MOVE_TO、LINE_TO、QUAD_TO、CUBIC_TO、CLOSE 常量。
--- - `width`/`height` 是图形盒子，path 中的坐标为局部点坐标，不会自动缩放至盒子大小。
--- - Shape 不是可编程画布，不接收子元素。
---
--- ## Example
---
--- ```lua
--- Shape { type = "ellipse", width = pt(40), height = pt(40), color = "#16a34a" }
---
--- Shape {
---     type = "path",
---     width = pt(80),
---     height = pt(40),
---     color = "#2563eb",
---     path = {
---         { "M", 0, 40 },
---         { "Q", 40, -20, 80, 40 },
---         { "L", 0, 40 },
---         { "Z" }
---     }
--- }
--- ```
function Shape(options)
    return unavailable()
end

--- # Canvas
---
--- 使用局部坐标自由定位块级元素的绝对布局容器。
--- 原点位于左上角，X 向右，Y 向下。Canvas 子元素可设置
--- left、top、width 和 height。
---
--- 当前 Canvas 作为不可拆分的分页片段，不支持任意绘制回调。
---
--- **Returns:** Canvas node。
---
--- **定位规则**
--- - 子元素支持 Block、Paragraph、Heading、Row、Column、Grid、Table、Canvas、Image、Shape 和 Divider。
--- - `left` 和 `top` 表示相对 Canvas 内容区域（扣除 padding 和边框）左上角的非负偏移，默认均为 0。
--- - 子元素保留自身的块级布局与 margin 规则；未设置 width 时使用 left 之后的剩余宽度。
--- - 百分比 left 相对内容宽度；子元素的百分比 width 相对剩余宽度。若 Canvas 设置了 height，百分比 top 和 height 基于其声明的内容高度，否则以页面正文高度为参照。
--- - width 默认填满可用宽度；height 为最小高度，内容超出可将 Canvas 撑高。
--- - 后定义的子元素绘制在前定义元素之上；各子元素独立绝对定位，不自动排布。
--- - 支持背景、边框、margin、padding；Canvas 整体不可拆分分页，不允许内部 PageBreak。
--- - Text、Span 等行内元素需要放在 Paragraph 或 Heading 中；TableRow 和 TableCell 仍需位于 Table 内部。
---
--- ## Example
---
--- ```lua
--- Canvas {
---     width = pt(300), height = pt(140),
---     Shape { width = pt(300), height = pt(80), color = "#e2e8f0" },
---     Heading { left = pt(16), top = pt(12), width = pt(200), Text("Canvas") },
---     Block {
---         left = pt(16), top = pt(84), width = pt(268),
---         Row {
---             gap = pt(8),
---             Paragraph { width = fr(1), Text("Left") },
---             Paragraph { width = fr(2), Text("Right") }
---         }
---     }
--- }
--- ```
function Canvas(options)
    return unavailable()
end

return {
    Shape = Shape,
    Canvas = Canvas,
}
