--- # Hanmo Lua API
---
--- 编辑器使用的 API 声明文件。真正的实现由 Hanmo 的 Go 运行时提供。
--- 所有元素构造函数和长度函数既可以直接调用，也可以通过
--- `require("hanmo")` 得到的模块访问。
---
--- ## 通用规则
---
--- - 元素构造器返回不可直接修改的文档节点 userdata。
--- - 容器的数组部分用于指定子元素，字符串键用于设置属性。
--- - 长度接受数字（默认 pt）、带单位的字符串或单位函数返回的 userdata。
--- - 文档脚本最后需要返回一个 Document。
---
--- ## 通用样式
---
--- 参阅 [style.md](hanmo/style.md) 查看通用样式属性和取值。
---
--- ## 属性作用域
--- - 元素选项表中的数字索引是子节点，字符串键是属性；子节点必须是连续的 Lua 数组。
--- - 通用样式可写在 style = { ... } 中，也可直接放在元素属性表，直接属性优先。
--- - 普通数字表示 pt；支持 1.5em、50% 等带单位的字符串，以及 pt()/mm()/fr() 等函数。
--- - width 包含内边距和边框，不含 margin；height 通常是最小高度。对齐和分页以容器类型为准。
---
--- ## 枚举和颜色
--- - 使用 TextAlign.CENTER、AlignItems.STRETCH、FontWeight.BOLD、Color.NAVY 等枚举常量，等价于原字符串或数字。
--- - 既可直接调用全局常量，也可通过 local h = require("hanmo") 然后使用 h.TextAlign.CENTER。
--- - 详细枚举及示例见 hanmo/enums.lua；常量是普通 Lua table，建议不要修改。
--- - 实际文档应由 Hanmo 执行；本文件为编辑器声明，不提供独立 Lua 排版运行时。
---
--- ## Example
---
--- ```lua
--- return Document {
---     page = { size = "A4", margin = mm(20) },
---     Heading { level = 1, Text("Hanmo") },
---     Paragraph {
---         style = { font_size = pt(12), color = "#334155" },
---         Text("Hello "),
---         Span { font_size = pt(20), Text("世界") }
---     }
--- }
--- ```
--[[
if package.preload and package.preload["hanmo"] then
    return require("hanmo")
end
]]--
local document = require("hanmo.document")

local inline = require("hanmo.inline")
local layout = require("hanmo.layout")
local table = require("hanmo.table")
local paint = require("hanmo.paint")
local page = require("hanmo.page")
local units = require("hanmo.units")
local enums = require("hanmo.enums")

return {
    Document = document.Document,
    Heading = document.Heading,
    Paragraph = document.Paragraph,
    Text = inline.Text,
    Span = inline.Span,
    Image = inline.Image,
    Link = inline.Link,
    LineBreak = inline.LineBreak,
    Ins = inline.Ins,
    Del = inline.Del,
    Em = inline.Em,
    Strong = inline.Strong,
    Mark = inline.Mark,
    Sub = inline.Sub,
    Sup = inline.Sup,
    Code = inline.Code,
    Block = layout.Block,
    Divider = layout.Divider,
    Row = layout.Row,
    Column = layout.Column,
    Grid = layout.Grid,
    Table = table.Table,
    TableRow = table.TableRow,
    TableCell = table.TableCell,
    Shape = paint.Shape,
    Chart = paint.Chart,
    Canvas = paint.Canvas,
    PageBreak = page.PageBreak,
    PageNumber = page.PageNumber,
    PageCount = page.PageCount,
    Header = page.Header,
    Footer = page.Footer,
    pt = units.pt,
    mm = units.mm,
    cm = units.cm,
    inches = units.inches,
    px = units.px,
    em = units.em,
    rem = units.rem,
    percent = units.percent,
    fr = units.fr,
    TextAlign = enums.TextAlign,
    AlignItems = enums.AlignItems,
    AlignSelf = enums.AlignSelf,
    ObjectFit = enums.ObjectFit,
    VerticalAlign = enums.VerticalAlign,
    Direction = enums.Direction,
    WritingMode = enums.WritingMode,
    WhiteSpace = enums.WhiteSpace,
    WordBreak = enums.WordBreak,
    Hyphenation = enums.Hyphenation,
    OverflowWrap = enums.OverflowWrap,
    TextOverflow = enums.TextOverflow,
    TextTransform = enums.TextTransform,
    FontFamily = enums.FontFamily,
    FontWeight = enums.FontWeight,
    FontStyle = enums.FontStyle,
    FontStretch = enums.FontStretch,
    FontVariant = enums.FontVariant,
    FontKerning = enums.FontKerning,
    TextDecoration = enums.TextDecoration,
    DecorationStyle = enums.DecorationStyle,
    GradientDirection = enums.GradientDirection,
    FontFeature = enums.FontFeature,
    FontVariation = enums.FontVariation,
    PageSize = enums.PageSize,
    ShapeType = enums.ShapeType,
    ChartType = enums.ChartType,
    LineCap = enums.LineCap,
    LineJoin = enums.LineJoin,
    ShapeGradientType = enums.ShapeGradientType,
    ShapeGradientDirection = enums.ShapeGradientDirection,
    PathCommand = enums.PathCommand,
    Color = enums.Color,
}
