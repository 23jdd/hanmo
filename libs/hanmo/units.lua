-- Hanmo API: units
-- Editor declarations; the Go runtime provides the actual implementation.


local function unavailable()
    error("Hanmo API is provided by the Go runtime; this file is an editor stub.", 2)
end

--- # pt
---
--- 创建 point 长度，1 pt = 1/72 inch。
--- 参数 value 为数字，返回长度 userdata。
---
--- **范围**：有限数字；大部分尺寸需非负，字号与实际线宽需为正。
--- pt 是内部排版单位；直接写数字 12 相当于 pt(12)。
---
--- ## Example
---
--- ```lua
--- Paragraph { font_size = pt(12), Text("12 pt") }
--- ```
function pt(value)
    return unavailable()
end

--- # mm
---
--- 创建毫米长度，1 mm = 72/25.4 pt。
--- 参数 value 为数字，返回长度 userdata。
---
--- **换算**：mm(25.4) = pt(72)。适合页面和印刷边距，不随输出 DPI 改变。
---
--- ## Example
---
--- ```lua
--- return Document { page = { size = "A4", margin = mm(20) } }
--- ```
function mm(value)
    return unavailable()
end

--- # cm
---
--- 创建厘米长度，1 cm = 10 mm。
--- 参数 value 为数字，返回长度 userdata。
---
--- **换算**：cm(1) = mm(10)，即 72/2.54 pt。适合文档布局的物理尺寸。
---
--- ## Example
---
--- ```lua
--- Block { width = cm(10), Paragraph { Text("10 cm") } }
--- ```
function cm(value)
    return unavailable()
end

--- # inches
---
--- 创建英寸长度，1 inch = 72 pt。
--- 参数 value 为数字，返回长度 userdata。
---
--- **换算**：inches(1) = pt(72) = mm(25.4)。常用于 Letter 页面尺寸。
---
--- ## Example
---
--- ```lua
--- return Document {
---     page = { width = inches(8.5), height = inches(11) }
--- }
--- ```
function inches(value)
    return unavailable()
end

--- # px
---
--- 创建 CSS 像素长度，按 96 px/inch 转换为文档中的 pt。
--- 此单位不会随 PNG 输出 DPI 改变。
--- 参数 value 为数字，返回长度 userdata。
---
--- **换算**：px(1) = pt(0.75)，固定采用 96 CSS px/in。PNG 的 DPI 只改变光栅化采样分辨率。
---
--- ## Example
---
--- ```lua
--- Image { src = "logo.png", width = px(96) }
--- ```
function px(value)
    return unavailable()
end

--- # em
---
--- 相对于当前字号；设置 font_size 时相对于父字号。
---
--- 返回长度 userdata。
---
--- **参考值**：普通样式基于本元素计算后的 font_size；font_size=em(n) 基于继承的字号。
--- 例如父字号 12pt，font_size=em(2) 得到 24pt，本元素 padding=em(1) 得到 24pt。
---
--- ## Example
---
--- ```lua
--- Text { font_size = em(1.2), value = "Large" }
--- ```
function em(value)
    return unavailable()
end

--- # rem
---
--- 相对于文档根字号。
---
--- 返回长度 userdata。
---
--- **参考值**：Document 根节点计算后的字号，不随嵌套字号变化。默认 12pt。
--- 例如根字号 12pt，rem(2) 得到 24pt，即使当前元素字号为 18pt。
---
--- ## Example
---
--- ```lua
--- Text { font_size = rem(1.5), value = "Root size" }
--- ```
function rem(value)
    return unavailable()
end

--- # percent
---
--- 百分比长度，100 表示 100%；参考尺寸由属性决定。
---
--- 返回长度 userdata。
---
--- **参考尺寸**：width、margin、padding、gap、left 通常按包含宽度；height/top 按页面可用正文高度；
--- font_size 按继承字号，text_indent 按段落宽度，其他文字长度按计算后的字号。
--- page.margin 的百分比基于页面宽度。不能用于 page.width/page.height。
---
--- ## Example
---
--- ```lua
--- Block { width = percent(50), Paragraph { Text("Half width") } }
--- ```
function percent(value)
    return unavailable()
end

--- # fr
---
--- Fraction of remaining main-axis space. The weight must be positive.
--- Use width in Row children or height in Column children.
--- A Column using fr requires a definite height.
---
--- **分配说明**：权重取大于 0 且不超过 1e6 的有限数字。
--- Row 子元素的 width 使用 fr；Column 子元素的 height 使用 fr，且 Column 必须有确定高度。
--- 扣除固定尺寸、间距及外边距后按权重分配，fr(2) 分到 fr(1) 的两倍。高度仍是最小高度。
--- 也可写字符串 "2fr"。不可用于颜色、字号、页边距、padding 等非主轴尺寸。
---
--- ## Example
---
--- ```lua
--- Row { Block { width = fr(1) }, Block { width = fr(2) } }
--- ```
function fr(value)
    return unavailable()
end
return {
    pt = pt,
    mm = mm,
    cm = cm,
    inches = inches,
    px = px,
    em = em,
    rem = rem,
    percent = percent,
    fr = fr,
}
