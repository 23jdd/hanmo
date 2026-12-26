<p align="center">
  <img src="logo.svg" width="128" alt="Hanmo logo">
</p>

<h1 align="center">Hanmo</h1>

<p align="center">基于 Go 和 Lua 的文档排版引擎。</p>

## Features

- 使用 Lua 编写文档、模板和自定义组件。
- 中英文排版、字体回退、丰富的文字样式。
- Block、Row、Column、Grid、Table 布局及自动分页。
- 支持 PDF、SVG、PNG 导出。
- 实时预览与文件热重载。

## ShowCase
![](show.svg)
## Build

```sh
go build -o hanmo.exe .
```

## Usage

```sh
hanmo preview -dir .
hanmo -t pdf
hanmo -t svg
hanmo -t png
```

默认读取当前目录的 `main.lua`，保存文件后自动刷新预览。

## Example

```lua
return Document {
    page = { size = "A4", margin = mm(20) },

    Heading { Text("Hello, Hanmo") },

    Paragraph {
        Text("Write documents with "),
        Strong("Lua"),
        Text(".")
    }
}
```

更多示例见 [examples](examples/)，样式参考见 [Style API](libs/hanmo/style.md)。

PDF 目前使用矢量文字轮廓，不支持文字搜索与选择。
