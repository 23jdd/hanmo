package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/23jdd/Hanmo/backend"
	"github.com/23jdd/Hanmo/ebiten"
	"github.com/23jdd/Hanmo/engine"
	"github.com/23jdd/Hanmo/paint"
	"github.com/23jdd/Hanmo/plugin"
)

type options struct {
	mode, dir, entry, format, output, font string
	dpi                                    float64
	embedFonts                             bool
}

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintln(os.Stderr, "hanmo:", err)
		os.Exit(1)
	}
}

func parse(args []string, stderr io.Writer) (options, error) {
	o := options{mode: "export"}
	if len(args) > 0 {
		switch args[0] {
		case "preview", "validate", "render":
			o.mode = args[0]
			args = args[1:]
		}
	}
	f := flag.NewFlagSet("hanmo", flag.ContinueOnError)
	f.SetOutput(stderr)
	f.StringVar(&o.dir, "dir", ".", "project directory (default entry: main.lua)")
	if o.mode != "validate" {
		f.StringVar(&o.font, "font", "", "additional TTF, OTF or TTC font")
	}
	if o.mode == "export" || o.mode == "render" {
		f.Float64Var(&o.dpi, "dpi", 144, "raster resolution")
		f.StringVar(&o.format, "t", "", "output type: "+backend.Formats+" (pdf is default; epdf is searchable; tpdf uses native text)")
		f.StringVar(&o.output, "o", "", "output file (default: entry filename with the chosen extension)")
		f.BoolVar(&o.embedFonts, "e", false, "embed fonts in tpdf (default: reference fonts only)")
	}
	if o.mode == "preview" {
		f.Float64Var(&o.dpi, "dpi", 0, "preview resolution (0 matches the display)")
	}
	f.Usage = func() {
		fmt.Fprintln(stderr, "Usage:\n  hanmo [-dir .] [-dpi 144] [-t format] [-e] [-o file] [entry.lua]\n  hanmo preview [-dir .] [entry.lua]\n  hanmo validate [-dir .] [entry.lua]\n\nOptions:")
		f.PrintDefaults()
	}
	if err := f.Parse(args); err != nil {
		return o, err
	}
	if f.NArg() > 1 {
		return o, fmt.Errorf("expected at most one Lua entry file")
	}
	if o.mode != "validate" && (o.dpi < 0 || math.IsNaN(o.dpi) || math.IsInf(o.dpi, 0)) {
		return o, fmt.Errorf("dpi must be non-negative and finite")
	}
	if (o.mode == "export" || o.mode == "render") && o.dpi == 0 {
		return o, fmt.Errorf("dpi must be positive and finite")
	}
	var err error
	o.dir, err = filepath.Abs(o.dir)
	if err != nil {
		return o, err
	}
	info, err := os.Stat(o.dir)
	if err != nil {
		return o, err
	}
	if !info.IsDir() {
		return o, fmt.Errorf("%s is not a directory", o.dir)
	}
	entry := "main.lua"
	if f.NArg() == 1 {
		entry = f.Arg(0)
	}
	o.entry = resolve(o.dir, entry)
	// Preview watches the directory tree that contains the entry. An explicit
	// entry outside -dir is ambiguous, so ask the caller to choose its directory.
	if o.mode == "preview" {
		rel, err := filepath.Rel(o.dir, o.entry)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return o, fmt.Errorf("preview entry must be inside -dir")
		}
	}
	if o.font != "" {
		o.font = resolve(o.dir, o.font)
	}
	if o.mode == "export" || o.mode == "render" {
		o.format = backend.NormalizeFormat(o.format)
		if o.format == "" && o.output != "" {
			o.format = backend.NormalizeFormat(filepath.Ext(o.output))
		}
		if o.format == "" {
			o.format = "pdf"
		}
		if !backend.SupportsFormat(o.format) {
			return o, fmt.Errorf("unsupported output type %q (use %s)", o.format, backend.Formats)
		}
		if o.embedFonts && o.format != "tpdf" {
			return o, fmt.Errorf("-e requires -t tpdf")
		}
		if o.output == "" {
			o.output = strings.TrimSuffix(o.entry, filepath.Ext(o.entry)) + backend.Extension(o.format)
		} else {
			o.output = resolve(o.dir, o.output)
			ext := filepath.Ext(o.output)
			if ext == "" {
				o.output += backend.Extension(o.format)
			} else if !backend.MatchesExtension(o.format, ext) {
				return o, fmt.Errorf("output extension %q does not match -t %s", ext, o.format)
			}
		}
		if strings.EqualFold(o.output, o.entry) {
			return o, fmt.Errorf("output must not overwrite the Lua entry file")
		}
	}
	return o, nil
}

func resolve(dir, path string) string {
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	return filepath.Join(dir, path)
}

func run(args []string, stdout, stderr io.Writer) error {
	o, err := parse(args, stderr)
	if err != nil {
		return err
	}
	previous, err := os.Getwd()
	if err != nil {
		return err
	}
	if err = os.Chdir(o.dir); err != nil {
		return err
	}
	defer os.Chdir(previous)
	if o.mode == "validate" {
		r := plugin.New()
		defer r.Close()
		doc, err := r.LoadFile(o.entry)
		if err != nil {
			return err
		}
		fmt.Fprintf(stdout, "Valid document: %d top-level elements\n", len(doc.Children()))
		return nil
	}
	compile := func() (paint.DisplayList, error) {
		e, err := engine.New(false)
		if err != nil {
			return paint.DisplayList{}, err
		}
		for _, warning := range e.Typography.Warnings {
			fmt.Fprintln(stderr, "Warning:", warning)
		}
		if o.font != "" {
			if err = e.Typography.AddFont(o.font, ""); err != nil {
				return paint.DisplayList{}, err
			}
		}
		result, err := e.CompileFile(o.entry)
		if err != nil {
			return paint.DisplayList{}, err
		}
		return result.Display, nil
	}
	if o.mode == "preview" {
		fmt.Fprintf(stdout, "Watching %s\nEntry: %s\n", o.dir, o.entry)
		return ebiten.RunWatched(o.dir, compile, o.dpi)
	}
	list, err := compile()
	if err != nil {
		return err
	}
	files, err := backend.Export(list, o.output, backend.Options{DPI: o.dpi, Format: o.format, EmbedFonts: o.embedFonts})
	for _, file := range files {
		fmt.Fprintln(stdout, file)
	}
	if err != nil {
		return err
	}
	fmt.Fprintf(stdout, "Rendered %d page(s)\n", len(list.Pages))
	return nil
}
