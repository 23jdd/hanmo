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

type Options struct{ DPI float64 }

// Export writes PDF as a single multipage file. SVG and PNG write one file
// per page, with "-001", "-002", ... suffixes for a multipage document.
func Export(list paint.DisplayList, target string, options Options) ([]string, error) {
	if len(list.Pages) == 0 {
		return nil, fmt.Errorf("no pages to export")
	}
	ext := strings.ToLower(filepath.Ext(target))
	if options.DPI == 0 {
		options.DPI = 144
	}
	if ext == ".pdf" {
		if err := writeFile(target, func(w io.Writer) error { return pdf.Write(w, list) }); err != nil {
			return nil, err
		}
		return []string{target}, nil
	}
	if ext != ".svg" && ext != ".png" {
		return nil, fmt.Errorf("unsupported output format %q (use PDF, SVG or PNG)", ext)
	}
	var files []string
	for i, page := range list.Pages {
		path := target
		if len(list.Pages) > 1 {
			path = fmt.Sprintf("%s-%03d%s", strings.TrimSuffix(target, filepath.Ext(target)), i+1, filepath.Ext(target))
		}
		err := writeFile(path, func(w io.Writer) error {
			if ext == ".svg" {
				return svg.Write(w, page)
			}
			return gg.Write(w, page, options.DPI)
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
