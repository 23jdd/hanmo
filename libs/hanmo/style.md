# Hanmo Style

## 通用样式属性

| 属性 | 类型 / 示例 | 说明 |
| --- | --- | --- |
| font_family | "Microsoft YaHei, sans-serif" | 字体候选列表 |
| font_size | pt(12) | 字号 |
| font_weight | "normal", "bold", "600" | 字重 |
| font_style | "normal", "italic", "oblique" | 字体样式 |
| color | "#2563eb" | 文字或图形颜色 |
| background | "#f1f5f9" | 背景颜色 |
| text_align | "left", "center", "right" | 文字对齐 |
| width | mm(80) | 包含内边距和边框的宽度 |
| height | mm(20) | 最小高度 |
| margin | mm(5) | 外边距 |
| padding | pt(8) | 内边距 |
| gap | pt(6) | 子元素间距 |
| line_height | pt(18) | 最小行高 |
| border_width | pt(1) | 边框宽度 |
| border_color | "#94a3b8" | 边框颜色 |
| left | pt(10), percent(10) | Canvas 子元素相对内容区的水平偏移；百分比基于内容宽度 |
| top | pt(10), percent(10) | Canvas 子元素相对内容区的垂直偏移；百分比基于声明的内容高度（自动高度时使用页面正文高度） |

字体相关属性、文字颜色、对齐和行高继承自父元素。
样式可以直接写在元素属性中，也可以放进 `style = { ... }`；
同名的直接属性优先于 style 表中的属性。

## Linear layout: Row and Column

| Property | Values | Behavior |
| --- | --- | --- |
| align_items | "start", "center", "end", "stretch" | Cross-axis alignment of children; default "start". |
| align_self | "auto", "start", "center", "end", "stretch" | Overrides the parent alignment; default "auto". |
| width | fr(1), "2fr" | Fractional width of a direct Row child. |
| height | fr(1), "2fr" | Fractional minimum height of a direct Column child. |

- Row distributes remaining width after fixed widths, gaps and margins.
  Unspecified child width counts as one share. Row aligns children vertically.
- Column normally uses natural child heights. Fractional heights require a
  definite container height; leftover height after non-fractional children,
  gaps and margins is allocated by weight. Column aligns children horizontally.
- Stretch expands auto cross-axis dimensions; explicit dimensions take priority.
  Column auto widths fill the available width even with start/center/end.
- Height is a minimum: content can grow. Row remains indivisible; Column
  can paginate normally, but explicit PageBreak is not allowed inside a
  Column that distributes fractional heights.

```lua
Row {
    width = pt(300), height = pt(100), gap = pt(10),
    align_items = "center",
    Block { width = pt(80), height = pt(40), background = "#ff0000" },
    Block { width = fr(1), height = pt(20), align_self = "end", background = "#008000" },
    Block { width = fr(2), align_self = "stretch", background = "#0000ff" }
}
```

## Enum tables

All enum values are ordinary strings or numbers and can replace the original
literal attributes. The constructor functions and enum tables are available
globally and through `local h = require("hanmo")`. Constants live in
[`enums.lua`](enums.lua), which is embedded by the Go runtime.

| Property | Enum table | Default |
| --- | --- | --- |
| text_align | TextAlign | LEFT |
| object_fit | ObjectFit | FILL |
| align_items | AlignItems | START |
| align_self | AlignSelf | AUTO |
| vertical_align | VerticalAlign | BASELINE |
| direction | Direction | LTR |
| writing_mode | WritingMode | HORIZONTAL_TB |
| white_space | WhiteSpace | PRE_WRAP |
| word_break | WordBreak | NORMAL |
| hyphenation | Hyphenation | MANUAL |
| overflow_wrap | OverflowWrap | BREAK_WORD |
| text_overflow | TextOverflow | CLIP |
| text_transform | TextTransform | NONE |
| font_family | FontFamily | SANS_SERIF |
| font_weight | FontWeight | NORMAL |
| font_style | FontStyle | NORMAL |
| font_stretch | FontStretch | NORMAL |
| font_variant | FontVariant | NORMAL |
| font_kerning | FontKerning | AUTO |
| text_decoration | TextDecoration | NONE |
| decoration_style | DecorationStyle | SOLID |
| text_fill.direction | GradientDirection | HORIZONTAL |
| font_features keys | FontFeature | Font-dependent |
| font_variations keys | FontVariation | Font-dependent |
| page.size | PageSize | A4 |
| Shape.type | ShapeType | RECT |
| Shape.path commands | PathCommand | Required for PATH |
| color / background / border_color / decoration_color | Color | Property-specific |

TextAlign aligns content inside a paragraph; VerticalAlign aligns inline
runs inside a line; AlignItems/AlignSelf align child boxes on a Row or
Column's cross axis. These are different coordinate systems.

```lua
local h = require("hanmo")
return h.Document {
    page = { size = h.PageSize.A4, margin = mm(20) },
    font_family = h.FontFamily.SANS_SERIF,
    Paragraph {
        text_align = TextAlign.CENTER,
        text_decoration = { TextDecoration.UNDERLINE, TextDecoration.OVERLINE },
        Text {
            value = "Enum constants",
            font_weight = FontWeight.SEMI_BOLD,
            color = Color.NAVY,
            font_features = { [FontFeature.KERN] = true }
        }
    },
    Divider { thickness = pt(1), color = Color.SLATE }
}
```

Color entries are hexadecimal strings, including transparent #00000000.
Any valid custom #RGB, #RGBA, #RRGGBB, or #RRGGBBAA color is still accepted.
Enum tables are ordinary mutable Lua tables; treat them as constants.

## Extended typography

All style properties can be placed directly on a node or in its
`style = { ... }` table. Lengths accept numbers (points), unit strings
(`"1.2em"`, `"50%"`) or unit helpers.

### Fonts

| Property | Values / examples |
| --- | --- |
| font_stretch | `"condensed"`, `"normal"`, `"expanded"`, `"125%"`, 125; selects available font face |
| font_variant | `"normal"`, `"small-caps"`, `"all-small-caps"` |
| font_kerning | `"auto"`, `"normal"`, `"none"`, true, false |
| font_features | `{ kern = true, liga = 0, smcp = 1 }` |
| font_variations | `{ wght = 650, wdth = 85 }` |

OpenType feature and variation tags must contain four ASCII characters;
their effects depend on the selected font.

### Decoration and effects

| Property | Values / examples |
| --- | --- |
| text_decoration | `"none"`, `"underline"`, `"overline"`, `"line-through"`, `"highlight"`, or a list of these |
| decoration_style | `"solid"`, `"double"`, `"dotted"`, `"dashed"`, `"wavy"` |
| decoration_color | `"#ef4444"` |
| decoration_thickness | `pt(1)` |
| decoration_offset | `pt(2)` (additional offset) |
| text_shadow | `{ x=pt(1), y=pt(2), blur=pt(2), color="#00000055" }` |
| text_stroke | `{ width=pt(0.5), color="#334155" }` |
| text_fill | `"#2563eb"` or `{ from="#2563eb", to="#9333ea", direction="horizontal" }` |
| opacity | Number from 0 to 1 |

Gradient direction may be horizontal or vertical. Both stops must have
the same alpha; opacity multiplies the stop alpha. Shadow blur uses a
vector approximation shared by the three backends.

### Spacing and layout

| Property | Values / examples |
| --- | --- |
| letter_spacing | `pt(1)` |
| word_spacing | `pt(3)` |
| line_height | `em(1.5)` |
| text_indent | `em(2)` (first line only) |
| paragraph_spacing | `pt(8)` (additional bottom spacing) |
| baseline_shift | `pt(3)` (positive is raised, negative lowered) |
| tab_size | Integer 1–64; expanded at character-column tab stops |
| text_align | `"left"`, `"right"`, `"center"`, `"start"`, `"end"`, `"justify"` |
| vertical_align | `"baseline"`, `"top"`, `"middle"`, `"bottom"` |
| direction | `"ltr"`, `"rtl"` |
| writing_mode | `"horizontal-tb"`, `"vertical-rl"`, `"vertical-lr"` |
| white_space | `"normal"`, `"nowrap"`, `"pre"`, `"pre-wrap"` (default), `"pre-line"` |
| word_break | `"normal"`, `"break-all"`, `"keep-all"` |
| hyphenation | `"none"`, `"manual"` (soft hyphens), `"auto"` (heuristic for Latin words) |
| overflow_wrap | `"normal"`, `"break-word"` (default), `"anywhere"` |
| text_overflow | `"clip"`, `"ellipsis"` |
| max_lines | Integer; 0 means unlimited |
| text_transform | `"none"`, `"uppercase"`, `"lowercase"`, `"capitalize"` |

Paragraph-level properties control the paragraph; font and decoration
properties can vary between inline spans. Clipping happens at glyph-cluster
boundaries. Vertical paragraphs are indivisible blocks; use an explicit
height to set the column length.

### Relative units

- `em(n)`: current font size times n, or parent font size for font_size.
- `rem(n)`: document root font size times n.
- `percent(n)`: percentage of the containing width for width, padding,
  margin, and indent; height/top use available page body height. For
  font_size it uses the inherited font size; other text lengths use the
  computed font size.

### Example

```lua
return Document {
    font_size = pt(12),
    Paragraph {
        text_align = "justify", text_indent = em(2),
        line_height = em(1.5), letter_spacing = pt(0.2),
        Ins("inserted"), Text(" "), Del("removed"), Text(" "),
        Em("emphasis"), Text(" "), Strong("important"), Text(" "),
        Mark("highlight"), Text(" H"), Sub("2"), Text("O / x"), Sup("2"),
        Text(" "), Code("main()")
    },
    Paragraph {
        Text {
            value = "Gradient",
            font_size = rem(2),
            text_fill = { from = "#2563eb", to = "#9333ea" },
            text_decoration = {"underline", "overline"},
            decoration_style = "wavy",
            text_shadow = { x = 1, y = 2, blur = 2 }
        }
    }
}
```

## Images and links

- Image accepts local SVG and WebP in addition to PNG, JPEG, GIF, BMP and TIFF.
- SVG is rasterized; its supported static drawing features are those of oksvg.
- Crop is a source-pixel rectangle applied before fitting.
- ObjectFit controls the drawing within the image viewport: FILL, CONTAIN,
  COVER, NONE and SCALE_DOWN. All modes are centered; only FILL distorts aspect ratio.
- Link is an inline container with an absolute URL; PDF, EPDF and SVG preserve
  clickable regions across line breaks and pages. Raster output is not interactive.

```lua
Paragraph { Link { href = "https://example.com", Text("Website") } }
Image { src = "photo.webp", crop = { x = 0, y = 0, width = 120, height = 80 },
        width = pt(80), height = pt(80), object_fit = ObjectFit.COVER }
```
