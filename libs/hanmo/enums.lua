-- Hanmo API: enum tables. Embedded unchanged by the Go runtime.
--- # TextAlign
--- 段落文字沿行内方向的对齐。LEFT/RIGHT 为物理方向；START/END 随 direction 改变；JUSTIFY 两端对齐。
--- 默认 LEFT（继承）。适用于 Paragraph、Heading 或提供默认文本样式的容器。
--- ## Example
--- ```lua
--- Paragraph { text_align = TextAlign.CENTER, Text("Centered") }
--- ```
TextAlign = {
    LEFT = "left", CENTER = "center", RIGHT = "right",
    START = "start", END = "end", JUSTIFY = "justify",
}

--- # AlignItems
--- Row/Column 直接子元素的交叉轴对齐：Row 垂直，Column 水平。
--- STRETCH 仅拉伸自动尺寸；默认 START，不继承。
--- ## Example
--- ```lua
--- Row { align_items = AlignItems.STRETCH, Block { height = pt(40) }, Block {} }
--- ```
AlignItems = { START = "start", CENTER = "center", END = "end", STRETCH = "stretch" }

--- # AlignSelf
--- 单个 Row/Column 子元素覆盖父容器 align_items；AUTO（默认）使用父设置。
--- ## Example
--- ```lua
--- Row { align_items = AlignItems.CENTER, Block { align_self = AlignSelf.END, height = 20 } }
--- ```
AlignSelf = { AUTO = "auto", START = "start", CENTER = "center", END = "end", STRETCH = "stretch" }

--- # VerticalAlign
--- 行内文字或图片相对当前行的位置。BASELINE（默认）、TOP、MIDDLE、BOTTOM。
--- 与容器 align_items 不同；baseline_shift 可进一步升降基线。
--- ## Example
--- ```lua
--- Paragraph { Text("Hello "), Span { vertical_align = VerticalAlign.TOP, Text("top") } }
--- ```
VerticalAlign = { BASELINE = "baseline", TOP = "top", MIDDLE = "middle", BOTTOM = "bottom" }

--- # Direction
--- 文字基础方向：LTR（从左到右，默认）、RTL（从右到左）。影响 START/END 对齐。
--- ## Example
--- ```lua
--- Paragraph { direction = Direction.RTL, text_align = TextAlign.START, Text("مرحبا") }
--- ```
Direction = { LTR = "ltr", RTL = "rtl" }

--- # WritingMode
--- HORIZONTAL_TB（默认）水平排版，VERTICAL_RL / VERTICAL_LR 垂直排版。
--- 垂直段落作为不可拆分的分页片段；可用 height 指定列长度。
--- ## Example
--- ```lua
--- Paragraph { writing_mode = WritingMode.VERTICAL_RL, height = pt(100), Text("垂直排版") }
--- ```
WritingMode = { HORIZONTAL_TB = "horizontal-tb", VERTICAL_RL = "vertical-rl", VERTICAL_LR = "vertical-lr" }

--- # WhiteSpace
--- 空白和换行处理：NORMAL 折叠空白并换行，NOWRAP 不自动换行，PRE 保留空白和换行，
--- PRE_WRAP 保留空白并自动换行（默认），PRE_LINE 保留换行但折叠连续空白。
--- ## Example
--- ```lua
--- Paragraph { white_space = WhiteSpace.PRE_WRAP, Text("A  B\nC") }
--- ```
WhiteSpace = { NORMAL = "normal", NOWRAP = "nowrap", PRE = "pre", PRE_WRAP = "pre-wrap", PRE_LINE = "pre-line" }

--- # WordBreak
--- 单词断行规则。NORMAL（默认）、BREAK_ALL 允许字符间断行、KEEP_ALL 尽量保留词组。
--- ## Example
--- ```lua
--- Paragraph { width = pt(80), word_break = WordBreak.BREAK_ALL, Text("longwordexample") }
--- ```
WordBreak = { NORMAL = "normal", BREAK_ALL = "break-all", KEEP_ALL = "keep-all" }

--- # Hyphenation
--- 连字符断词：NONE 禁用、MANUAL 使用软连字符（默认）、AUTO 启发式拉丁词断词。
--- ## Example
--- ```lua
--- Paragraph { width = pt(80), hyphenation = Hyphenation.AUTO, Text("typography") }
--- ```
Hyphenation = { NONE = "none", MANUAL = "manual", AUTO = "auto" }

--- # OverflowWrap
--- 长文本溢出换行策略。NORMAL、BREAK_WORD（默认）、ANYWHERE。
--- ## Example
--- ```lua
--- Paragraph { width = pt(80), overflow_wrap = OverflowWrap.ANYWHERE, Text("abcdefghijklmnop") }
--- ```
OverflowWrap = { NORMAL = "normal", BREAK_WORD = "break-word", ANYWHERE = "anywhere" }

--- # TextOverflow
--- 文本超出有效行数或宽度时的呈现：CLIP（默认）或 ELLIPSIS（省略号）。
--- ## Example
--- ```lua
--- Paragraph { max_lines = 1, width = pt(100), text_overflow = TextOverflow.ELLIPSIS, Text("Long title") }
--- ```
TextOverflow = { CLIP = "clip", ELLIPSIS = "ellipsis" }

--- # TextTransform
--- 显示文字大小写转换，NONE（默认）、UPPERCASE、LOWERCASE、CAPITALIZE。
--- ## Example
--- ```lua
--- Paragraph { text_transform = TextTransform.UPPERCASE, Text("Hanmo") }
--- ```
TextTransform = { NONE = "none", UPPERCASE = "uppercase", LOWERCASE = "lowercase", CAPITALIZE = "capitalize" }

--- # FontFamily
--- 通用字体族名称；也可以直接使用已安装字体名称或逗号分隔的回退列表。默认 SANS_SERIF。
--- ## Example
--- ```lua
--- Paragraph { font_family = FontFamily.MONOSPACE, Text("123456") }
--- ```
FontFamily = { SANS_SERIF = "sans-serif", SERIF = "serif", MONOSPACE = "monospace" }

--- # FontWeight
--- 字重常量（100 到 900）；NORMAL 为 400，BOLD 为 700。实际字面取决于字体是否提供对应权重。
--- 仍接受 "normal"、"bold" 和 100–900 间的整数。
--- ## Example
--- ```lua
--- Text { value = "Title", font_weight = FontWeight.SEMI_BOLD }
--- ```
FontWeight = {
    THIN = 100, EXTRA_LIGHT = 200, LIGHT = 300, NORMAL = 400,
    MEDIUM = 500, SEMI_BOLD = 600, BOLD = 700, EXTRA_BOLD = 800, BLACK = 900,
}

--- # FontStyle
--- NORMAL（默认）、ITALIC（斜体）、OBLIQUE（倾斜字面）。
--- ## Example
--- ```lua
--- Text { value = "Italic", font_style = FontStyle.ITALIC }
--- ```
FontStyle = { NORMAL = "normal", ITALIC = "italic", OBLIQUE = "oblique" }

--- # FontStretch
--- 字体宽度选择，NORMAL（100%，默认），从 ULTRA_CONDENSED（50%）到 ULTRA_EXPANDED（200%）。
--- 也接受百分数字符串或 50–200 的数字；实际效果取决于可用字面。
--- ## Example
--- ```lua
--- Text { value = "Condensed", font_stretch = FontStretch.CONDENSED }
--- ```
FontStretch = {
    ULTRA_CONDENSED = "ultra-condensed", EXTRA_CONDENSED = "extra-condensed",
    CONDENSED = "condensed", SEMI_CONDENSED = "semi-condensed", NORMAL = "normal",
    SEMI_EXPANDED = "semi-expanded", EXPANDED = "expanded",
    EXTRA_EXPANDED = "extra-expanded", ULTRA_EXPANDED = "ultra-expanded",
}

--- # FontVariant
--- OpenType 小型大写选择：NORMAL（默认）、SMALL_CAPS、ALL_SMALL_CAPS。
--- ## Example
--- ```lua
--- Text { value = "Small caps", font_variant = FontVariant.SMALL_CAPS }
--- ```
FontVariant = { NORMAL = "normal", SMALL_CAPS = "small-caps", ALL_SMALL_CAPS = "all-small-caps" }

--- # FontKerning
--- 字偶距策略：AUTO（默认）、NORMAL、NONE。仍接受 true/false。
--- ## Example
--- ```lua
--- Text { value = "AV", font_kerning = FontKerning.NORMAL }
--- ```
FontKerning = { AUTO = "auto", NORMAL = "normal", NONE = "none" }

--- # TextDecoration
--- 文字装饰：NONE（默认）、UNDERLINE、OVERLINE、LINE_THROUGH、HIGHLIGHT；可使用列表组合。
--- ## Example
--- ```lua
--- Text { value = "Decorated", text_decoration = { TextDecoration.UNDERLINE, TextDecoration.OVERLINE } }
--- ```
TextDecoration = {
    NONE = "none", UNDERLINE = "underline", OVERLINE = "overline",
    LINE_THROUGH = "line-through", HIGHLIGHT = "highlight",
}

--- # DecorationStyle
--- 装饰线形式：SOLID（默认）、DOUBLE、DOTTED、DASHED、WAVY。
--- ## Example
--- ```lua
--- Ins { decoration_style = DecorationStyle.WAVY, decoration_color = Color.RED, Text("check") }
--- ```
DecorationStyle = { SOLID = "solid", DOUBLE = "double", DOTTED = "dotted", DASHED = "dashed", WAVY = "wavy" }

--- # GradientDirection
--- text_fill 渐变方向：HORIZONTAL（默认）、VERTICAL。
--- ## Example
--- ```lua
--- Text { value = "Gradient", text_fill = { from = Color.BLUE, to = Color.PURPLE, direction = GradientDirection.HORIZONTAL } }
--- ```
GradientDirection = { HORIZONTAL = "horizontal", VERTICAL = "vertical" }

--- # FontFeature
--- 常用四字符 OpenType 特性标签：以 [FontFeature.KERN] = true 作为 font_features 的键。
--- 具体支持取决于所用字体；可以使用任意有效的四字符标签。
--- ## Example
--- ```lua
--- Text { value = "office", font_features = { [FontFeature.KERN] = true, [FontFeature.LIGA] = false } }
--- ```
FontFeature = { KERN = "kern", LIGA = "liga", CLIG = "clig", DLIG = "dlig", SMCP = "smcp", C2SC = "c2sc", ONUM = "onum", LNUM = "lnum", TNUM = "tnum", PNUM = "pnum" }

--- # FontVariation
--- 常用可变字体轴标签：WGHT（字重）、WDTH（宽度）、ITAL、SLNT、OPSZ（光学尺寸）。范围由字体决定。
--- ## Example
--- ```lua
--- Text { value = "Variable", font_variations = { [FontVariation.WGHT] = 650, [FontVariation.WDTH] = 85 } }
--- ```
FontVariation = { WGHT = "wght", WDTH = "wdth", ITAL = "ital", SLNT = "slnt", OPSZ = "opsz" }

--- # PageSize
--- 支持的预定义页面尺寸：A4（默认）和 LETTER。自定义页面直接设置 page.width/page.height。
--- ## Example
--- ```lua
--- return Document { page = { size = PageSize.A4, margin = mm(20) } }
--- ```
PageSize = { A4 = "A4", LETTER = "Letter" }

--- # ShapeType
--- Shape 的图形类型：RECT（默认）、ELLIPSE、LINE、PATH。
--- ## Example
--- ```lua
--- Shape { type = ShapeType.ELLIPSE, width = pt(30), height = pt(20), color = Color.BLUE }
--- ```
ShapeType = {
    RECT = "rect", ROUNDED_RECT = "rounded_rect", ELLIPSE = "ellipse", CIRCLE = "circle",
    LINE = "line", PATH = "path", POLYGON = "polygon", ARC = "arc", SECTOR = "sector",
    ARROW = "arrow", STAR = "star", RING = "ring"
}

--- # ChartType
--- 原生矢量图表类型：柱状图、折线图、饼图、环形图。
--- ## Example
--- ```lua
--- Chart { type = ChartType.BAR, labels = {"A","B"}, values = {12,18} }
--- ```
ChartType = { BAR = "bar", LINE = "line", PIE = "pie", DONUT = "donut" }

--- # LineCap
--- 描边端点样式：平头、圆头、方头。
--- ## Example
--- ```lua
--- Shape { type = ShapeType.LINE, line_cap = LineCap.SQUARE, stroke_width = pt(3) }
--- ```
LineCap = { BUTT = "butt", ROUND = "round", SQUARE = "square" }

--- # LineJoin
--- 描边连接样式：尖角、圆角、斜角。光栅后端的尖角当前使用斜角近似。
--- ## Example
--- ```lua
--- Shape { type = ShapeType.POLYGON, stroke = Color.NAVY, line_join = LineJoin.ROUND }
--- ```
LineJoin = { MITER = "miter", ROUND = "round", BEVEL = "bevel" }

--- # ShapeGradientType
--- 图形填充渐变类型。
--- ## Example
--- ```lua
--- Shape { fill = { type = ShapeGradientType.RADIAL, from = Color.WHITE, to = Color.BLUE } }
--- ```
ShapeGradientType = { LINEAR = "linear", RADIAL = "radial" }

--- # ShapeGradientDirection
--- 线性渐变方向：水平、垂直、对角。
--- ## Example
--- ```lua
--- Shape { fill = { from = Color.BLUE, to = Color.TEAL, direction = ShapeGradientDirection.DIAGONAL } }
--- ```
ShapeGradientDirection = { HORIZONTAL = "horizontal", VERTICAL = "vertical", DIAGONAL = "diagonal" }

--- # PathCommand
--- 矢量路径命令：MOVE_TO(M)、LINE_TO(L)、QUAD_TO(Q)、CUBIC_TO(C)、CLOSE(Z)。
--- 坐标为点或绝对长度，路径必须以 MOVE_TO 开始。
--- ## Example
--- ```lua
--- Shape { type = ShapeType.PATH, width = 40, height = 40, path = { {PathCommand.MOVE_TO, 0, 0}, {PathCommand.LINE_TO, 40, 40}, {PathCommand.LINE_TO, 0, 40}, {PathCommand.CLOSE} } }
--- ```
PathCommand = { MOVE_TO = "M", LINE_TO = "L", QUAD_TO = "Q", CUBIC_TO = "C", CLOSE = "Z" }

--- # ObjectFit
--- 图片适配目标尺寸。FILL 拉伸（默认），CONTAIN 等比完整显示，
--- COVER 等比填满并居中裁剪，NONE 原始大小，SCALE_DOWN 只缩小不放大。
--- ## Example
--- ```lua
--- Image { src = "photo.webp", width = pt(100), height = pt(60), object_fit = ObjectFit.COVER }
--- ```
ObjectFit = { FILL = "fill", CONTAIN = "contain", COVER = "cover", NONE = "none", SCALE_DOWN = "scale-down" }

--- # Color
--- 常用颜色常量，值为十六进制颜色字符串。适用于 color、background、border_color、
--- decoration_color、text_shadow、text_stroke 和 text_fill 等。透明使用 #RRGGBBAA。
--- 仍接受任意 #RGB、#RGBA、#RRGGBB 或 #RRGGBBAA 字符串。
--- ## Example
--- ```lua
--- Block { background = Color.LIGHT_GRAY, border_color = Color.SLATE, border_width = pt(1), Paragraph { color = Color.NAVY, Text("Hanmo") } }
--- ```
Color = {
    TRANSPARENT = "#00000000", BLACK = "#000000", WHITE = "#FFFFFF",
    GRAY = "#808080", LIGHT_GRAY = "#D3D3D3", DARK_GRAY = "#A9A9A9",
    SILVER = "#C0C0C0", SLATE = "#64748B", CHARCOAL = "#36454F",
    RED = "#FF0000", MAROON = "#800000", CRIMSON = "#DC143C", CORAL = "#FF7F50",
    ORANGE = "#FFA500", GOLD = "#FFD700", YELLOW = "#FFFF00", AMBER = "#F59E0B",
    GREEN = "#008000", LIME = "#00FF00", OLIVE = "#808000", FOREST_GREEN = "#228B22",
    MINT = "#98FF98", TEAL = "#008080", CYAN = "#00FFFF", TURQUOISE = "#40E0D0",
    BLUE = "#0000FF", NAVY = "#000080", ROYAL_BLUE = "#4169E1", SKY_BLUE = "#87CEEB",
    INDIGO = "#4B0082", PURPLE = "#800080", VIOLET = "#EE82EE", MAGENTA = "#FF00FF",
    PINK = "#FFC0CB", HOT_PINK = "#FF69B4", BROWN = "#A52A2A", TAN = "#D2B48C",
    BEIGE = "#F5F5DC", IVORY = "#FFFFF0", CREAM = "#FFFDD0",
}

return {
    TextAlign = TextAlign, AlignItems = AlignItems, AlignSelf = AlignSelf, VerticalAlign = VerticalAlign,
    Direction = Direction, WritingMode = WritingMode, WhiteSpace = WhiteSpace, WordBreak = WordBreak,
    Hyphenation = Hyphenation, OverflowWrap = OverflowWrap, TextOverflow = TextOverflow, TextTransform = TextTransform,
    FontFamily = FontFamily, FontWeight = FontWeight, FontStyle = FontStyle, FontStretch = FontStretch,
    FontVariant = FontVariant, FontKerning = FontKerning, TextDecoration = TextDecoration, DecorationStyle = DecorationStyle,
    GradientDirection = GradientDirection, FontFeature = FontFeature, FontVariation = FontVariation,
    PageSize = PageSize, ShapeType = ShapeType, PathCommand = PathCommand, Color = Color, ObjectFit = ObjectFit,
    ChartType = ChartType, LineCap = LineCap, LineJoin = LineJoin,
    ShapeGradientType = ShapeGradientType, ShapeGradientDirection = ShapeGradientDirection,
}
