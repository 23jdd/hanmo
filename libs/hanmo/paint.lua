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
--- - 新增 `rounded_rect`、`circle`、`polygon`、`arc`、`sector`、
---   `arrow`、`star`、`ring`，统一使用 ShapeType 枚举。
--- - `fill` 为颜色、"none" 或渐变表
---   `{ type = "linear" / "radial", from = Color.WHITE, to = Color.BLUE, direction = "horizontal" / "vertical" / "diagonal" }`。
--- - `stroke`（颜色或 "none"）、`stroke_width`（长度）、`stroke_dash`（正绝对长度数组）、
---   `line_cap`（butt/round/square）、`line_join`（miter/round/bevel）。默认沿用 color。
--- - `border_radius` 或 `radius`：圆角半径；rounded_rect 默认 8pt。
--- - `points`：polygon 的局部坐标数组，例如 {{0, 0}, {80, 0}, {40, 60}}；
---   未设置时使用 `sides`（默认 5）生成正多边形。star 使用 sides 和 inner_radius。
--- - `start_angle`（0° 指向右）、`sweep_angle`（顺时针，负值逆时针），
---   arc/sector 默认 90°，ring 默认 360°；`inner_radius` 为 0..1 的内半径比例（不含 1）。
--- - `rotate`：角度；`scale`：数值或 {x,y}；`transform_origin`：{0..1,0..1}，默认中心。
---   变换只影响绘制，不改变布局尺寸和描边宽度。
--- - `clip = true`：裁剪超出原图形内容盒的绘制；`z_index`：Canvas 子元素绘制顺序。
--- - PDF/SVG 支持 miter，光栅使用 bevel 近似；径向渐变为圆形，PDF 渐变使用首个色标透明度。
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

--- # Chart
---
--- 块级矢量图表，标签和图例通过文本排版引擎绘制，支持 PDF、SVG、PNG 及 Preview。
---
--- **Options**
---
--- - `type`: ChartType.BAR（默认）、LINE、PIE、DONUT。
--- - `title`: 可选标题；`labels`: 1..100 个分类名称。
--- - `values`: 单数据系列数值数组；长度必须等于 labels。
--- - `series`: 多系列数组，每项为 { name = "Series", values = {...}, color = Color.BLUE }。
---   values 与 series 互斥；饼图和环形图只接受一个系列，值非负且总和为正。
--- - `colors`: 调色板，颜色会循环使用；series.color 可覆盖系列颜色。
--- - `show_legend`: 是否显示图例；默认饼图/环形图、多系列及命名系列显示。
--- - `show_values`: 是否显示数值或饼图图例百分比，默认 false。
--- - `width` 默认填满可用宽度，`height` 默认 180pt；整体不可跨页拆分。
---   分类较多时自动减少横轴标签或截断文本；图例过多时需增高或关闭图例。
---
--- **Returns:** Chart node.
---
--- ## Example
---
--- ```lua
--- Chart {
---     type = ChartType.BAR, title = "Monthly output",
---     height = mm(65), labels = {"Jan", "Feb", "Mar"},
---     series = {
---         { name = "2025", values = {12, 18, 16}, color = Color.BLUE },
---         { name = "2026", values = {15, 20, 24}, color = Color.TEAL }
---     },
---     show_values = true
--- }
--- ```
function Chart(options)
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
    Chart = Chart,
    Canvas = Canvas,
}
