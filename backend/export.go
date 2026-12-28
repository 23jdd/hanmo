// Package backend selects an output encoder for a paint display list.
package backend

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/23jdd/Hanmo/gg"
	"github.com/23jdd/Hanmo/paint"
	"github.com/23jdd/Hanmo/pdf"
	"github.com/23jdd/Hanmo/svg"
)

type Options struct {
	DPI float64
	// Format selects the encoder explicitly: PDF, searchable EPDF and
	// native-text TPDF all normally use a .pdf extension.
	Format string
	// EmbedFonts embeds native text fonts only for TPDF.
	EmbedFonts bool
}

const Formats = "pdf, epdf, tpdf, svg, png, jpg, jpeg, gif, bmp, tif, tiff"

func NormalizeFormat(format string) string {
	return strings.ToLower(strings.TrimPrefix(strings.TrimSpace(format), "."))
}

func SupportsFormat(format string) bool {
	switch NormalizeFormat(format) {
	case "pdf", "epdf", "tpdf", "svg":
		return true
	default:
		return gg.SupportsFormat(NormalizeFormat(format))
	}
}

func Extension(format string) string {
	format = NormalizeFormat(format)
	if format == "epdf" || format == "tpdf" {
		return ".pdf"
	}
	return "." + format
}

func MatchesExtension(format, ext string) bool {
	f, x := NormalizeFormat(format), NormalizeFormat(ext)
	if f == x {
		return true
	}
	switch f {
	case "epdf", "tpdf":
		return x == "pdf"
	case "jpg", "jpeg":
		return x == "jpg" || x == "jpeg"
	case "tif", "tiff":
		return x == "tif" || x == "tiff"
	default:
		return false
	}
}

// Export writes PDF as a single multipage file. SVG and raster formats write one file
// per page, with "-001", "-002", ... suffixes for a multipage document.
func Export(list paint.DisplayList, target string, options Options) ([]string, error) {
	if len(list.Pages) == 0 {
		return nil, fmt.Errorf("no pages to export")
	}
	ext := strings.ToLower(filepath.Ext(target))
	if options.DPI == 0 {
		options.DPI = 144
	}
	format := NormalizeFormat(options.Format)
	if format == "" {
		format = NormalizeFormat(ext)
	}
	if !SupportsFormat(format) {
		return nil, fmt.Errorf("unsupported output format %q (use %s)", format, Formats)
	}
	if options.EmbedFonts && format != "tpdf" {
		return nil, fmt.Errorf("font embedding (-e) is only supported with tpdf")
	}
	if !MatchesExtension(format, ext) {
		return nil, fmt.Errorf("output extension %q does not match %s", ext, format)
	}
	if format == "pdf" || format == "epdf" || format == "tpdf" {
		encode := pdf.Write
		if format == "epdf" {
			encode = pdf.WriteSearchable
		} else if format == "tpdf" {
			encode = pdf.WriteNative
			if options.EmbedFonts {
				encode = pdf.WriteNativeEmbedded
			}
		}
		if err := writeFile(target, func(w io.Writer) error { return encode(w, list) }); err != nil {
			return nil, err
		}
		return []string{target}, nil
	}
	var files []string
	for i, page := range list.Pages {
		path := target
		if len(list.Pages) > 1 {
			path = fmt.Sprintf("%s-%03d%s", strings.TrimSuffix(target, filepath.Ext(target)), i+1, filepath.Ext(target))
		}
		err := writeFile(path, func(w io.Writer) error {
			if format == "svg" {
				return svg.Write(w, page)
			}
			return gg.WriteFormat(w, page, options.DPI, format)
		})
		if err != nil {
			return files, err
		}
		files = append(files, path)
	}
	return files, nil
}

func writeFile(target string, encode func(io.Writer) error) error {
	dir := filepath.Dir(target)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".hanmo-*")
	if err != nil {
		return err
	}
	name := f.Name()
	defer os.Remove(name)
	if err = encode(f); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(name, target)
}
