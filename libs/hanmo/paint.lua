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
--- 使用局部坐标布置 Shape 或 Image 的自定义绘制容器。
--- 原点位于左上角，X 向右，Y 向下。Canvas 子元素可设置
--- left、top、width 和 height。
---
--- 当前 Canvas 作为不可拆分的分页片段，不支持任意绘制回调。
---
--- **Returns:** Canvas node。
---
--- **定位规则**
--- - 子元素可以是 Shape、Image、Divider。left 和 top 表示相对 Canvas 内容区域左上角的偏移。
--- - width 默认填满可用宽度；height 为最小高度，内容超出可将 Canvas 撑高。
--- - 后定义的子元素绘制在前定义元素之上；各子元素独立绝对定位，不自动排布。
--- - 支持背景、边框、margin、padding；Canvas 整体不可拆分分页。
---
--- ## Example
---
--- ```lua
--- Canvas {
---     height = pt(60),
---     Shape { width = pt(40), height = pt(40), color = "#2563eb" },
---     Shape {
---         type = "ellipse",
---         left = pt(50),
---         top = pt(10),
---         width = pt(30),
---         height = pt(30),
---         color = "#16a34a"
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
