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

return {
    Document = document.Document,
    Heading = document.Heading,
    Paragraph = document.Paragraph,
    Text = inline.Text,
    Span = inline.Span,
    Image = inline.Image,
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
    Canvas = paint.Canvas,
    PageBreak = page.PageBreak,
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
}
