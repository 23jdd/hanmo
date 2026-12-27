package pdf

import (
	"bytes"
	"compress/zlib"
	"io"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/23jdd/Hanmo/paint"
)

func pdfStreams(t *testing.T, data []byte) []string {
	t.Helper()
	var out []string
	for {
		i := bytes.Index(data, []byte("\nstream\n"))
		if i < 0 {
			return out
		}
		dict := data[bytes.LastIndex(data[:i], []byte("<<")):i]
		match := regexp.MustCompile(`/Length (\d+)`).FindSubmatch(dict)
		if len(match) != 2 {
			t.Fatal("missing stream length")
		}
		n, err := strconv.Atoi(string(match[1]))
		if err != nil {
			t.Fatal(err)
		}
		start := i + len("\nstream\n")
		zr, err := zlib.NewReader(bytes.NewReader(data[start : start+n]))
		if err != nil {
			t.Fatal(err)
		}
		content, err := io.ReadAll(zr)
		zr.Close()
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, string(content))
		data = data[start+n:]
	}
}

func TestUnicodeLayer(t *testing.T) {
	list := paint.DisplayList{Pages: []paint.Page{{Width: 120, Height: 80, Text: []paint.TextCluster{
		{Text: "ffi", Origin: paint.Point{X: 10, Y: 25}, Size: 12, Advance: 10},
		{Text: "汉", Origin: paint.Point{X: 20, Y: 25}, Size: 12, Advance: 12},
		{Text: "😀", Origin: paint.Point{X: 32, Y: 25}, Size: 12, Advance: 12},
	}}}}
	var b bytes.Buffer
	if err := WriteSearchable(&b, list); err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"/Subtype /CIDFontType2", "/FontFile2", "/ToUnicode", "/Encoding /Identity-H"} {
		if !bytes.Contains(b.Bytes(), []byte(s)) {
			t.Errorf("missing %s", s)
		}
	}
	streams := strings.Join(pdfStreams(t, b.Bytes()), "\n")
	for _, s := range []string{"<0001> <006600660069>", "<0002> <6C49>", "<0003> <D83DDE00>", "3 Tr", "<0001> Tj", "<0002> Tj", "<0003> Tj"} {
		if !strings.Contains(streams, s) {
			t.Errorf("missing %q", s)
		}
	}
}
