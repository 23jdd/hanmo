package backend

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"testing"

	"github.com/23jdd/Hanmo/paint"
)

func TestRasterFormats(t *testing.T) {
	list := paint.DisplayList{Pages: []paint.Page{{Width: 32, Height: 24}, {Width: 16, Height: 12}}}
	for _, format := range []string{"png", "jpg", "jpeg", "gif", "bmp", "tif", "tiff"} {
		t.Run(format, func(t *testing.T) {
			dir := t.TempDir()
			files, err := Export(list, filepath.Join(dir, "page."+format), Options{DPI: 144, Format: format})
			if err != nil || len(files) != 2 {
				t.Fatalf("export: %v, %v", files, err)
			}
			want := format
			if format == "jpg" {
				want = "jpeg"
			}
			if format == "tif" {
				want = "tiff"
			}
			for i, path := range files {
				if filepath.Base(path) != fmt.Sprintf("page-%03d.%s", i+1, format) {
					t.Fatalf("unexpected filename %s", path)
				}
				f, err := os.Open(path)
				if err != nil {
					t.Fatal(err)
				}
				img, kind, err := image.Decode(f)
				f.Close()
				if err != nil || kind != want {
					t.Fatalf("decode: %s, %v", kind, err)
				}
				if size := img.Bounds().Size(); size.X != int(list.Pages[i].Width*2) || size.Y != int(list.Pages[i].Height*2) {
					t.Fatalf("dimensions: %v", size)
				}
			}
		})
	}
}
