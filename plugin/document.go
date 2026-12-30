package plugin

import (
	"fmt"
	"math"
	"strings"

	"github.com/23jdd/Hanmo/document"
	"github.com/23jdd/Hanmo/libs"
	"github.com/23jdd/Hanmo/style"
	lua "github.com/yuin/gopher-lua"
)

func (r *Runtime) registerDocumentAPI() {
	L := r.state
	module := L.NewTable()
	for _, kind := range []document.Kind{
		document.KindDocument, document.KindBlock, document.KindParagraph,
		document.KindText, document.KindSpan, document.KindImage, document.KindLink,
		document.KindHeading, document.KindLineBreak, document.KindPageNumber, document.KindPageCount,
		document.KindRow, document.KindColumn, document.KindPageBreak, document.KindShape, document.KindChart, document.KindDivider,
		document.KindTable, document.KindTableRow, document.KindTableCell, document.KindGrid,
		document.KindCanvas, document.KindHeader, document.KindFooter,
		document.KindIns, document.KindDel, document.KindEm, document.KindStrong, document.KindMark, document.KindSub, document.KindSup, document.KindCode,
	} {
		fn := L.NewFunction(elementConstructor(kind))
		module.RawSetString(string(kind), fn)
		L.SetGlobal(string(kind), fn)
	}
	for name, unit := range map[string]style.Unit{
		"pt": style.Pt, "mm": style.Mm, "cm": style.Cm,
		"inches": style.In, "px": style.Px,
		"em": style.Em, "rem": style.Rem, "percent": style.Percent, "fr": style.Fr,
	} {
		u := unit
		fn := L.NewFunction(func(L *lua.LState) int {
			length := style.Length{Value: float64(L.CheckNumber(1)), Unit: u}
			if err := length.Validate(); err != nil {
				L.RaiseError("%s", err)
			}
			ud := L.NewUserData()
			ud.Value = length
			L.Push(ud)
			return 1
		})
		module.RawSetString(name, fn)
		L.SetGlobal(name, fn)
	}
	// The editor enum tables are also the runtime definition. Loading the
	// embedded source avoids separate lists of constants drifting apart.
	fn, err := L.LoadString(libs.EnumSource())
	if err != nil {
		panic(fmt.Errorf("load embedded Hanmo enums: %w", err))
	}
	if err := L.CallByParam(lua.P{Fn: fn, NRet: 1, Protect: true}); err != nil {
		panic(fmt.Errorf("initialize Hanmo enums: %w", err))
	}
	enums, ok := L.Get(-1).(*lua.LTable)
	L.Pop(1)
	if !ok {
		panic("embedded Hanmo enums must return a table")
	}
	enums.ForEach(func(key, value lua.LValue) {
		module.RawSetString(key.String(), value)
		L.SetGlobal(key.String(), value)
	})
	L.PreloadModule("hanmo.enums", func(L *lua.LState) int { L.Push(enums); return 1 })
	L.PreloadModule("hanmo", func(L *lua.LState) int {
		L.Push(module)
		return 1
	})
}

func asNode(value lua.LValue) (document.Node, bool) {
	ud, ok := value.(*lua.LUserData)
	if !ok {
		return nil, false
	}
	node, ok := ud.Value.(document.Node)
	return node, ok
}

func pushNode(L *lua.LState, node document.Node) int {
	ud := L.NewUserData()
	ud.Value = node
	L.Push(ud)
	return 1
}

func elementConstructor(kind document.Kind) lua.LGFunction {
	return func(L *lua.LState) int {
		if kind == document.KindText && L.GetTop() == 1 {
			if value, ok := L.Get(1).(lua.LString); ok {
				return pushNode(L, &document.Text{Value: string(value)})
			}
		}
		if document.IsSemanticInline(kind) && L.GetTop() == 1 {
			if value, ok := L.Get(1).(lua.LString); ok {
				return pushNode(L, &document.SemanticInline{Type: kind, Content: []document.Node{&document.Text{Value: string(value)}}})
			}
		}
		if kind == document.KindLineBreak && L.GetTop() == 0 {
			return pushNode(L, &document.LineBreak{})
		}
		if L.GetTop() == 0 {
			switch kind {
			case document.KindPageNumber:
				return pushNode(L, &document.PageNumber{})
			case document.KindPageCount:
				return pushNode(L, &document.PageCount{})
			}
		}
		if kind == document.KindDivider && L.GetTop() == 0 {
			return pushNode(L, &document.Divider{})
		}
		if L.GetTop() != 1 {
			L.RaiseError("%s expects one table argument", kind)
		}
		table := L.CheckTable(1)
		node, err := parseElement(kind, table)
		if err != nil {
			L.RaiseError("%s: %s", kind, err)
			return 0
		}
		return pushNode(L, node)
	}
}

func parseElement(kind document.Kind, table *lua.LTable) (document.Node, error) {
	var props style.Style
	if value := table.RawGetString("style"); value != lua.LNil {
		t, ok := value.(*lua.LTable)
		if !ok {
			return nil, fmt.Errorf("style must be a table")
		}
		var err error
		t.ForEach(func(key, value lua.LValue) {
			if err != nil {
				return
			}
			name, ok := key.(lua.LString)
			if !ok {
				err = fmt.Errorf("style property names must be strings")
				return
			}
			err = setStyle(&props, string(name), value)
		})
		if err != nil {
			return nil, err
		}
	}

	var page = document.A4()
	var metadata document.Metadata
	var bookmarkTitle string
	var noBookmark bool
	var text, src, alt, href string
	var crop *document.ImageCrop
	level := 1
	columns := 2
	rowSpan, colSpan := 1, 1
	shapeType := "rect"
	var shapePath []document.PathSegment
	var drawing document.ShapeDrawing
	chart := document.Chart{Type: "bar"}
	var chartValues []float64
	var thickness style.Length
	var parseErr error
	children := make(map[int]document.Node)
	arrayLen := table.Len()
	table.ForEach(func(key, value lua.LValue) {
		if parseErr != nil {
			return
		}
		switch k := key.(type) {
		case lua.LNumber:
			index := float64(k)
			// The array cannot contain holes. Bound indices by the
			// actual table length rather than allocating from arbitrary keys.
			if index < 1 || index > float64(arrayLen) || math.Trunc(index) != index {
				parseErr = fmt.Errorf("children must use consecutive positive integer indices")
				return
			}
			n, ok := asNode(value)
			if !ok {
				parseErr = fmt.Errorf("child %d must be a document element", int(index))
				return
			}
			children[int(index)] = n
		case lua.LString:
			name := string(k)
			if name == "style" {
				return
			}
			switch {
			case kind == document.KindDocument && name == "page":
				page, parseErr = parsePage(value)
			case kind == document.KindDocument && name == "metadata":
				metadata, parseErr = parseMetadata(value)
			case kind == document.KindHeading && name == "bookmark":
				switch v := value.(type) {
				case lua.LBool:
					noBookmark = !bool(v)
				case lua.LString:
					bookmarkTitle = string(v)
				default:
					parseErr = fmt.Errorf("bookmark must be a boolean or title string")
				}
			case kind == document.KindText && name == "value":
				text, parseErr = stringValue(value, name)
			case kind == document.KindImage && name == "src":
				src, parseErr = stringValue(value, name)
			case kind == document.KindLink && name == "href":
				href, parseErr = stringValue(value, name)
			case kind == document.KindImage && name == "crop":
				crop, parseErr = parseImageCrop(value)
			case kind == document.KindImage && name == "alt":
				alt, parseErr = stringValue(value, name)
			case kind == document.KindHeading && name == "level":
				number, ok := value.(lua.LNumber)
				if !ok || number < 1 || number > 6 || math.Trunc(float64(number)) != float64(number) {
					parseErr = fmt.Errorf("level must be an integer between 1 and 6")
				} else {
					level = int(number)
				}
			case kind == document.KindGrid && name == "columns":
				number, ok := value.(lua.LNumber)
				if !ok || number < 1 || number > 100 || math.Trunc(float64(number)) != float64(number) {
					parseErr = fmt.Errorf("columns must be an integer between 1 and 100")
				} else {
					columns = int(number)
				}
			case kind == document.KindTableCell && (name == "rowspan" || name == "colspan"):
				number, ok := value.(lua.LNumber)
				if !ok || number < 1 || number > document.MaxTableSpan || math.Trunc(float64(number)) != float64(number) {
					parseErr = fmt.Errorf("%s must be an integer between 1 and %d", name, document.MaxTableSpan)
				} else if name == "rowspan" {
					rowSpan = int(number)
				} else {
					colSpan = int(number)
				}
			case kind == document.KindShape && name == "type":
				shapeType, parseErr = stringValue(value, name)
			case kind == document.KindShape && name == "path":
				shapePath, parseErr = parsePath(value)
			case kind == document.KindShape && drawingProperty(name):
				parseErr = setDrawing(&drawing, name, value)
			case kind == document.KindChart && chartProperty(name):
				parseErr = setChart(&chart, &chartValues, name, value)
			case kind == document.KindDivider && name == "thickness":
				thickness, parseErr = lengthValue(value)
			default:
				parseErr = setStyle(&props, name, value)
			}
		default:
			parseErr = fmt.Errorf("invalid element property key")
		}
	})
	if parseErr != nil {
		return nil, parseErr
	}
	content := make([]document.Node, len(children))
	for i := range content {
		n, ok := children[i+1]
		if !ok {
			return nil, fmt.Errorf("missing child at index %d", i+1)
		}
		content[i] = n
	}
	base := document.Base{Properties: props}
	if document.IsSemanticInline(kind) {
		return &document.SemanticInline{Base: base, Type: kind, Content: content}, nil
	}
	switch kind {
	case document.KindDocument:
		return &document.Document{Base: base, Page: page, Metadata: metadata, Content: content}, nil
	case document.KindBlock:
		return &document.Block{Base: base, Content: content}, nil
	case document.KindParagraph:
		return &document.Paragraph{Base: base, Content: content}, nil
	case document.KindHeading:
		return &document.Heading{Base: base, Level: level, BookmarkTitle: bookmarkTitle, NoBookmark: noBookmark, Content: content}, nil
	case document.KindLink:
		if len(content) == 0 {
			content = []document.Node{&document.Text{Value: href}}
		}
		return &document.Link{Base: base, Href: href, Content: content}, nil
	case document.KindSpan:
		return &document.Span{Base: base, Content: content}, nil
	case document.KindRow:
		return &document.Row{Base: base, Content: content}, nil
	case document.KindColumn:
		return &document.Column{Base: base, Content: content}, nil
	case document.KindTable:
		return &document.Table{Base: base, Content: content}, nil
	case document.KindTableRow:
		return &document.TableRow{Base: base, Content: content}, nil
	case document.KindTableCell:
		return &document.TableCell{Base: base, Content: content, RowSpan: rowSpan, ColSpan: colSpan}, nil
	case document.KindGrid:
		return &document.Grid{Base: base, Content: content, Columns: columns}, nil
	case document.KindCanvas:
		return &document.Canvas{Base: base, Content: content}, nil
	case document.KindHeader:
		return &document.Header{Base: base, Content: content}, nil
	case document.KindFooter:
		return &document.Footer{Base: base, Content: content}, nil
	}
	if len(content) > 0 {
		return nil, fmt.Errorf("leaf elements cannot contain children")
	}
	switch kind {
	case document.KindText:
		return &document.Text{Base: base, Value: text}, nil
	case document.KindImage:
		return &document.Image{Base: base, Source: src, Alt: alt, Crop: crop}, nil
	case document.KindPageNumber:
		return &document.PageNumber{Base: base}, nil
	case document.KindPageCount:
		return &document.PageCount{Base: base}, nil
	case document.KindLineBreak:
		return &document.LineBreak{Base: base}, nil
	case document.KindPageBreak:
		return &document.PageBreak{Base: base}, nil
	case document.KindDivider:
		return &document.Divider{Base: base, Thickness: thickness}, nil
	case document.KindShape:
		return &document.Shape{Base: base, Type: shapeType, Path: shapePath, Drawing: drawing}, nil
	case document.KindChart:
		chart.Base = base
		if chartValues != nil {
			if len(chart.Series) > 0 {
				return nil, fmt.Errorf("Chart values and series are mutually exclusive")
			}
			chart.Series = []document.ChartSeries{{Values: chartValues}}
		}
		return &chart, nil
	default:
		return nil, fmt.Errorf("unknown element %q", kind)
	}
}

func parsePath(value lua.LValue) ([]document.PathSegment, error) {
	t, ok := value.(*lua.LTable)
	if !ok {
		return nil, fmt.Errorf("path must be an array of commands")
	}
	var result []document.PathSegment
	for i := 1; i <= t.Len(); i++ {
		row, ok := t.RawGetInt(i).(*lua.LTable)
		if !ok {
			return nil, fmt.Errorf("path command %d must be a table", i)
		}
		op, err := stringValue(row.RawGetInt(1), "path operation")
		if err != nil {
			return nil, err
		}
		segment := document.PathSegment{Op: strings.ToUpper(op)}
		for j := 2; j <= row.Len(); j++ {
			v, err := lengthValue(row.RawGetInt(j))
			if err != nil {
				return nil, err
			}
			p, err := v.ToPoints()
			if err != nil {
				return nil, err
			}
			segment.Args = append(segment.Args, p)
		}
		result = append(result, segment)
	}
	return result, nil
}

func stringValue(value lua.LValue, name string) (string, error) {
	s, ok := value.(lua.LString)
	if !ok {
		return "", fmt.Errorf("%s must be a string", name)
	}
	return string(s), nil
}

func lengthValue(value lua.LValue) (style.Length, error) {
	var length style.Length
	switch v := value.(type) {
	case lua.LNumber:
		length = style.Points(float64(v))
	case lua.LString:
		return style.ParseLength(string(v))
	case *lua.LUserData:
		var ok bool
		length, ok = v.Value.(style.Length)
		if !ok {
			return style.Length{}, fmt.Errorf("expected a length")
		}
	default:
		return style.Length{}, fmt.Errorf("expected a length")
	}
	if err := length.Validate(); err != nil {
		return style.Length{}, err
	}
	return length, nil
}

func insetsValue(value lua.LValue) (style.Insets, error) {
	t, ok := value.(*lua.LTable)
	if !ok {
		length, err := lengthValue(value)
		return style.UniformInsets(length), err
	}
	var insets style.Insets
	var err error
	t.ForEach(func(key, value lua.LValue) {
		if err != nil {
			return
		}
		var target *style.Length
		switch key {
		case lua.LString("top"):
			target = &insets.Top
		case lua.LString("right"):
			target = &insets.Right
		case lua.LString("bottom"):
			target = &insets.Bottom
		case lua.LString("left"):
			target = &insets.Left
		default:
			err = fmt.Errorf("unknown inset property %s", key)
			return
		}
		*target, err = lengthValue(value)
	})
	return insets, err
}

func setStyle(s *style.Style, name string, value lua.LValue) error {
	if name == "z_index" {
		n, ok := value.(lua.LNumber)
		if !ok || math.Trunc(float64(n)) != float64(n) || n < -1000000 || n > 1000000 {
			return fmt.Errorf("z_index must be an integer in -1000000..1000000")
		}
		s.ZIndex = int(n)
		return nil
	}
	var err error
	switch name {
	case "font_family":
		s.FontFamily, err = stringValue(value, name)
	case "font_size":
		s.FontSize, err = lengthValue(value)
	case "font_weight":
		if v, ok := value.(lua.LNumber); ok {
			n, e := intValue(v, name)
			if e != nil {
				return e
			}
			s.FontWeight = fmt.Sprint(*n)
		} else {
			s.FontWeight, err = stringValue(value, name)
		}
	case "font_style":
		s.FontStyle, err = stringValue(value, name)
	case "color":
		s.Color, err = stringValue(value, name)
	case "background":
		s.Background, err = stringValue(value, name)
	case "text_align":
		s.TextAlign, err = stringValue(value, name)
	case "align_items":
		s.AlignItems, err = stringValue(value, name)
	case "align_self":
		s.AlignSelf, err = stringValue(value, name)
	case "object_fit":
		s.ObjectFit, err = stringValue(value, name)
	case "width":
		s.Width, err = lengthValue(value)
	case "height":
		s.Height, err = lengthValue(value)
	case "margin":
		s.Margin, err = insetsValue(value)
	case "padding":
		s.Padding, err = insetsValue(value)
	case "gap":
		s.Gap, err = lengthValue(value)
	case "line_height":
		s.LineHeight, err = lengthValue(value)
	case "border_width":
		s.BorderWidth, err = lengthValue(value)
	case "border_color":
		s.BorderColor, err = stringValue(value, name)
	case "left":
		s.Left, err = lengthValue(value)
	case "top":
		s.Top, err = lengthValue(value)
	default:
		return setTextStyle(s, name, value)
	}
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

func parsePage(value lua.LValue) (document.PageConfig, error) {
	table, ok := value.(*lua.LTable)
	if !ok {
		return document.PageConfig{}, fmt.Errorf("page must be a table")
	}
	page := document.A4()
	switch size := table.RawGetString("size"); size {
	case lua.LNil:
	default:
		s, err := stringValue(size, "size")
		if err != nil {
			return page, err
		}
		switch strings.ToLower(s) {
		case "a4":
		case "letter":
			page = document.Letter()
		default:
			return page, fmt.Errorf("unknown page size %q", s)
		}
	}
	var err error
	table.ForEach(func(key, value lua.LValue) {
		if err != nil {
			return
		}
		switch key {
		case lua.LString("size"):
		case lua.LString("width"):
			page.Width, err = lengthValue(value)
		case lua.LString("height"):
			page.Height, err = lengthValue(value)
		case lua.LString("margin"):
			page.Margin, err = insetsValue(value)
		default:
			err = fmt.Errorf("unknown page property %s", key)
		}
	})
	return page, err
}

func parseImageCrop(value lua.LValue) (*document.ImageCrop, error) {
	table, ok := value.(*lua.LTable)
	if !ok {
		return nil, fmt.Errorf("crop must be a table")
	}
	crop := &document.ImageCrop{}
	fields := map[string]*float64{"x": &crop.X, "y": &crop.Y, "width": &crop.Width, "height": &crop.Height}
	var err error
	table.ForEach(func(k, v lua.LValue) {
		name, ok := k.(lua.LString)
		dst := fields[string(name)]
		n, numeric := v.(lua.LNumber)
		if !ok || dst == nil || !numeric {
			err = fmt.Errorf("crop accepts only numeric x, y, width and height")
			return
		}
		*dst = float64(n)
	})
	return crop, err
}

func parseMetadata(value lua.LValue) (document.Metadata, error) {
	var md document.Metadata
	tbl, ok := value.(*lua.LTable)
	if !ok {
		return md, fmt.Errorf("metadata must be a table")
	}
	fields := map[string]*string{"title": &md.Title, "author": &md.Author, "subject": &md.Subject, "keywords": &md.Keywords, "creator": &md.Creator, "language": &md.Language}
	var err error
	tbl.ForEach(func(k, v lua.LValue) {
		if err != nil {
			return
		}
		key, ok := k.(lua.LString)
		dst := fields[string(key)]
		if !ok || dst == nil {
			err = fmt.Errorf("unknown metadata property %s", k.String())
			return
		}
		if string(key) == "keywords" {
			if items, ok := v.(*lua.LTable); ok {
				keywords := make([]string, items.Len())
				count := 0
				items.ForEach(func(i, item lua.LValue) {
					idx, ok := i.(lua.LNumber)
					str, isString := item.(lua.LString)
					if !ok || !isString || idx < 1 || idx > lua.LNumber(len(keywords)) || math.Trunc(float64(idx)) != float64(idx) {
						err = fmt.Errorf("metadata keywords must be an array of strings")
						return
					}
					keywords[int(idx)-1] = string(str)
					count++
				})
				if count != len(keywords) {
					err = fmt.Errorf("metadata keywords must not contain holes")
				}
				*dst = strings.Join(keywords, ", ")
				return
			}
		}
		*dst, err = stringValue(v, "metadata."+string(key))
	})
	return md, err
}
