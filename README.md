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
hanmo -t svg
hanmo -t png
hanmo -t jpg -dpi 300
hanmo -t gif
hanmo -t bmp
hanmo -t tiff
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

## Links and images

```lua
Paragraph { Link { href = "https://github.com/23jdd/Hanmo", Text("Hanmo") } }
Image { src = "logo.svg", width = mm(35), height = mm(25), object_fit = ObjectFit.CONTAIN }
```

PDF、EPDF、SVG 支持可点击链接。Image 支持 SVG、WebP 输入、源像素裁剪和五种 `object_fit` 模式（SVG 图片会栅格化）。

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
| `svg` | `.svg` | 矢量图片 |
| `png` | `.png` | 无损光栅图片 |
| `jpg` / `jpeg` | `.jpg` / `.jpeg` | JPEG，质量 90 |
| `gif` | `.gif` | 静态 GIF |
| `bmp` | `.bmp` | 位图 |
| `tif` / `tiff` | `.tif` / `.tiff` | 无损 TIFF |

使用 `-o` 指定输出路径，`-dpi` 控制光栅图像分辨率（默认 144）。PDF 和 EPDF 支持多页；SVG 和光栅图片按页导出，多页时添加 `-001`、`-002` 等编号。EPDF 保留原始矢量绘制，并添加不可见文字层，并非原生可编辑字形。

## License

[MIT](LICENSE)
