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
