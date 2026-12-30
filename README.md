<p align="center">
  <img src="logo.svg" width="128" alt="Hanmo logo">
</p>

<h1 align="center">Hanmo</h1>

<p align="center">基于 Go 和 Lua 的文档排版引擎。</p>

## Features

- 使用 Lua 编写文档、模板和自定义组件。
- 中英文排版、字体回退、丰富的文字样式。
- Block、Row、Column、Grid、Table、Canvas 布局及自动分页。
- 支持 PDF、可搜索 PDF (EPDF)、SVG、PNG、JPEG、GIF、BMP、TIFF 输出。
- 实时预览与文件热重载。

## ShowCase
![《纸上的雨》排版预览](show.svg)

## Install

从 [GitHub Releases](https://github.com/23jdd/hanmo/releases) 下载对应系统的压缩包，解压后将 `hanmo`（Windows 为 `hanmo.exe`）加入 PATH。发布包包含 Lua API (`libs/`)、示例和许可证。

## Build

```sh
go build -o hanmo.exe .
```

## Usage

```sh
hanmo preview -dir .
hanmo -t pdf
hanmo -t epdf -o searchable.pdf
hanmo -t tpdf -o native.pdf
hanmo -t tpdf -e -o embedded.pdf
hanmo -t svg
hanmo -t png
hanmo -t jpg -dpi 300
hanmo -t gif
hanmo -t bmp
hanmo -t tiff
```

默认读取当前目录的 `main.lua`，保存文件后自动刷新预览。

预览窗口底部显示当前页码，可点击 Prev / Next、滚动鼠标滚轮，或使用方向键、PageUp / PageDown 翻页；Home / End 跳转首页与末页。热重载后保留当前页，页数减少时自动回到有效页面。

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

## Links and images

```lua
Paragraph { Link { href = "https://github.com/23jdd/Hanmo", Text("Hanmo") } }
Image { src = "logo.svg", width = mm(35), height = mm(25), object_fit = ObjectFit.CONTAIN }
```

PDF、EPDF、SVG 支持可点击链接。Image 支持 SVG、WebP 输入、源像素裁剪和五种 `object_fit` 模式（SVG 图片会栅格化）。

## Shapes and charts

```lua
Shape {
    type = ShapeType.ROUNDED_RECT,
    width = mm(40), height = mm(20), border_radius = pt(8),
    fill = { type = ShapeGradientType.LINEAR, from = Color.BLUE, to = Color.TEAL },
    stroke = Color.NAVY, stroke_width = pt(1), rotate = 10
}
Chart {
    type = ChartType.BAR, title = "Monthly output",
    labels = {"Jan", "Feb", "Mar"}, values = {12, 18, 24},
    show_values = true
}
```

Shape 支持矩形、圆角矩形、椭圆、圆、直线、自定义路径、多边形、圆弧、扇形、箭头、星形和环形，以及渐变填充、独立描边、虚线、旋转、缩放和裁剪。Canvas 子节点可以设置 `z_index`。

Chart 支持柱状图、折线图、饼图和环形图，柱状图和折线图支持多系列；标签使用文档字体排版，图形保持矢量输出。参见 [shapes.lua](examples/shapes.lua) 和 [charts.lua](examples/charts.lua)。

## Page numbers

```lua
Footer {
    Paragraph {
        text_align = TextAlign.CENTER,
        PageNumber(), Text(" / "), PageCount()
    }
}
```

页码从 1 开始，自动根据最终分页更新，也可在正文或页眉中使用。

## Export formats

| Type | Extension | Description |
| --- | --- | --- |
| `pdf` | `.pdf` | 矢量路径 PDF |
| `epdf` | `.pdf` | 矢量 PDF + Unicode 文本层，支持文字选择、复制、搜索 |
| `tpdf` | `.pdf` | 原生 PDF 文本对象、书签、超链接、文档元数据；`-e` 嵌入字体 |
| `svg` | `.svg` | 矢量图片 |
| `png` | `.png` | 无损光栅图片 |
| `jpg` / `jpeg` | `.jpg` / `.jpeg` | JPEG，质量 90 |
| `gif` | `.gif` | 静态 GIF |
| `bmp` | `.bmp` | 位图 |
| `tif` / `tiff` | `.tif` / `.tiff` | 无损 TIFF |

使用 `-o` 指定输出路径，`-dpi` 控制光栅图像分辨率（默认 144）。PDF 和 EPDF 支持多页；SVG 和光栅图片按页导出，多页时添加 `-001`、`-002` 等编号。EPDF 保留原始矢量绘制，并添加不可见文字层，并非原生可编辑字形。

## Native PDF (TPDF)

```lua
return Document {
    metadata = {
        title = "Hanmo",
        author = "Author",
        subject = "Native PDF",
        keywords = { "Lua", "PDF" },
        creator = "Hanmo",
        language = "zh-CN"
    },
    Heading { level = 1, Text("Chapter 1") },
    Heading { level = 2, bookmark = "Custom title", Text("Section 1") },
    Heading { bookmark = false, Text("No bookmark") },
    Paragraph { Link { href = "https://github.com/23jdd/Hanmo", Text("Hanmo") } }
}
```

`hanmo -t tpdf` 输出多页 PDF。文字由 PDF 文本指令直接绘制，支持选择、复制和搜索，而不是叠加不可见文字层。默认只引用字体名称，不嵌入字体文件，可显著减小 PDF 大小；阅读器需要相应字体，或使用替代字体，外观可能不同。

使用 `hanmo -t tpdf -e` 嵌入字体，适合在不同设备上保持排版一致。静态 TrueType 字体整字体嵌入（包含 TTC 中选用的字体）；其他轮廓字体使用 Type 3 字体保留形状和文字映射。Type 3 渐变文字使用首个颜色，阴影、描边等仍为矢量效果。禁止嵌入的字体会报错，此时可省略 `-e`、换字体或选择 `pdf` / `epdf`。

Heading 默认生成分级书签，使用 `bookmark = false` 禁用，或指定自定义书签标题。完整示例见 [examples/tpdf.lua](examples/tpdf.lua)。

## License

[MIT](LICENSE)
~~A~~
