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
