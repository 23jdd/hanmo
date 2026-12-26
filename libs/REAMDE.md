# Lua Api Libs

`hanmo.lua` 是统一入口，详细 API 声明按照职责拆分到 `hanmo/` 目录，
供 IDE 索引、补全和查看 Markdown 接口文档。

| 文件 | API |
| --- | --- |
| `hanmo.lua` | 统一模块入口 |
| `hanmo/document.lua` | Document、Heading、Paragraph |
| `hanmo/inline.lua` | Text、Span、Image、LineBreak |
| `hanmo/layout.lua` | Block、Row、Column、Grid |
| `hanmo/table.lua` | Table、TableRow、TableCell |
| `hanmo/paint.lua` | Shape、Canvas |
| `hanmo/page.lua` | PageBreak、Header、Footer |
| `hanmo/units.lua` | pt、mm、cm、inches、px |
| `hanmo/style.md` | 通用样式属性、继承与取值说明 |



在 Hanmo 文档中，可以直接使用全局构造器，也可以：

```lua
local h = require("hanmo")

return h.Document {
    page = { size = "A4", margin = h.mm(20) },
    h.Paragraph { h.Text("Hello Hanmo") }
}
```

将 `libs` 添加到 Lua IDE 的库路径或项目索引（模块搜索路径
`libs/?.lua`）即可查看函数签名及注释示例。

