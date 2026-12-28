package pdf

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math/bits"
	"os"
	"sort"

	"github.com/go-text/typesetting/font"
	ot "github.com/go-text/typesetting/font/opentype"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gobolditalic"
	"golang.org/x/image/font/gofont/goitalic"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/gomonobold"
	"golang.org/x/image/font/gofont/gomonobolditalic"
	"golang.org/x/image/font/gofont/gomonoitalic"
	"golang.org/x/image/font/gofont/goregular"
)

// openFont opens the selected face without loading the full font program.
func openFont(loc font.FontID) (*ot.Loader, func(), error) {
	closeFont := func() {}
	if loc.File == "" {
		return nil, closeFont, nil
	}
	bundled := map[string][]byte{
		"hanmo-go-0": goregular.TTF, "hanmo-go-1": gobold.TTF,
		"hanmo-go-2": goitalic.TTF, "hanmo-go-3": gobolditalic.TTF,
		"hanmo-mono-0": gomono.TTF, "hanmo-mono-1": gomonobold.TTF,
		"hanmo-mono-2": gomonoitalic.TTF, "hanmo-mono-3": gomonobolditalic.TTF,
	}
	var source ot.Resource
	if data, ok := bundled[loc.File]; ok {
		source = bytes.NewReader(data)
	} else {
		file, err := os.Open(loc.File)
		if err != nil {
			return nil, closeFont, fmt.Errorf("open PDF font %q: %w", loc.File, err)
		}
		closeFont = func() { _ = file.Close() }
		source = file
	}
	loaders, err := ot.NewLoaders(source)
	if err != nil {
		closeFont()
		return nil, func() {}, err
	}
	if int(loc.Index) >= len(loaders) {
		closeFont()
		return nil, func() {}, fmt.Errorf("invalid PDF font face index %d", loc.Index)
	}
	return loaders[loc.Index], closeFont, nil
}

// staticFont extracts one complete, embeddable TrueType face (including from
// TTCs). Other outline formats and variable faces use embedded Type 3 glyphs.
func staticFont(loc font.FontID) ([]byte, error) {
	l, closeFont, err := openFont(loc)
	if err != nil {
		return nil, err
	}
	defer closeFont()
	if l == nil {
		return nil, nil
	}
	os2 := ot.MustNewTag("OS/2")
	var flags uint16
	if l.HasTable(os2) {
		data, err := l.RawTable(os2)
		if err != nil {
			return nil, err
		}
		if len(data) < 10 {
			return nil, fmt.Errorf("invalid OS/2 font table")
		}
		flags = binary.BigEndian.Uint16(data[8:])
		if flags&0x202 != 0 {
			return nil, fmt.Errorf("font %q prohibits outline embedding; choose another font or use PDF/EPDF", loc.File)
		}
	}
	if !l.HasTable(ot.MustNewTag("glyf")) || l.HasTable(ot.MustNewTag("fvar")) {
		if flags&0x100 != 0 {
			return nil, fmt.Errorf("font %q prohibits subsetting and cannot be embedded in TPDF", loc.File)
		}
		return nil, nil
	}
	tags := l.Tables()
	sort.Slice(tags, func(i, j int) bool { return tags[i] < tags[j] })
	var tables []ot.Table
	for _, tag := range tags {
		if tag == ot.MustNewTag("DSIG") {
			continue // signature is invalid after repackaging
		}
		data, err := l.RawTable(tag)
		if err != nil {
			return nil, err
		}
		tables = append(tables, ot.Table{Tag: tag, Content: data})
	}
	return standaloneTTF(tables)
}

func checksum(data []byte) uint32 {
	var sum uint32
	for i := 0; i < len(data); i += 4 {
		var word [4]byte
		copy(word[:], data[i:])
		sum += binary.BigEndian.Uint32(word[:])
	}
	return sum
}

func standaloneTTF(tables []ot.Table) ([]byte, error) {
	n := len(tables)
	if n == 0 || n > 4095 {
		return nil, fmt.Errorf("invalid number of TrueType tables")
	}
	data := make([]byte, 12+16*n)
	binary.BigEndian.PutUint32(data, uint32(ot.TrueType))
	binary.BigEndian.PutUint16(data[4:], uint16(n))
	log := bits.Len(uint(n)) - 1
	search := 16 << log
	binary.BigEndian.PutUint16(data[6:], uint16(search))
	binary.BigEndian.PutUint16(data[8:], uint16(log))
	binary.BigEndian.PutUint16(data[10:], uint16(16*n-search))
	head := -1
	for i, table := range tables {
		offset := len(data)
		content := table.Content
		if table.Tag == ot.MustNewTag("head") {
			if len(content) < 12 {
				return nil, fmt.Errorf("invalid TrueType head")
			}
			content = bytes.Clone(content)
			clear(content[8:12])
			head = offset
		}
		row := data[12+16*i:]
		binary.BigEndian.PutUint32(row, uint32(table.Tag))
		binary.BigEndian.PutUint32(row[4:], checksum(content))
		binary.BigEndian.PutUint32(row[8:], uint32(offset))
		binary.BigEndian.PutUint32(row[12:], uint32(len(content)))
		data = append(data, content...)
		data = append(data, make([]byte, (4-len(data)%4)%4)...)
	}
	if head < 0 {
		return nil, fmt.Errorf("missing TrueType head")
	}
	binary.BigEndian.PutUint32(data[head+8:], 0xB1B0AFBA-checksum(data))
	return data, nil
}
