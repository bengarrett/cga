// Package main provides the cga command-line interface.
package main

import (
	"errors"
	"flag"
	"fmt"
	"image/color"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"
	"time"

	"github.com/bengarrett/cga"
	"golang.org/x/image/bmp"
)

const (
	bytesInKB = 1024
	bytesInMB = 1024 * 1024
	web       = "https://github.com/bengarrett/cga"
)

var (
	errOutput  = errors.New("output file already exists")
	errNoInput = errors.New("no input file specified")
	errPalette = errors.New("unknown palette")
)

//nolint:gochecknoglobals
var (
	version string // populated by GoReleaser ldflags
	date    string // populated by GoReleaser ldflags
)

type flags struct {
	output  string
	palette string
	scale   int
	noOW    bool
	quiet   bool
	ver     bool
}

func main() {
	err := run(os.Stdout, os.Args[1:]...)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Oops, %v\n", err)
		os.Exit(1)
	}
}

func run(w io.Writer, args ...string) error {
	fs := flag.NewFlagSet("cga", flag.ContinueOnError)
	fs.SetOutput(w)
	fs.Usage = func() {
		printUsage(w)
	}

	var fl flags
	setupFlags(fs, &fl)

	err := fs.Parse(args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}

		return fmt.Errorf("parse flags: %w", err)
	}

	if fl.ver {
		fmt.Fprintf(w, "cga %s\n© 2026 Ben Garrett. All rights reserved. MIT license.\n%s\n",
			buildVersion(), web)

		return nil
	}

	arg := fs.Args()
	if len(arg) == 0 {
		printUsage(w)

		return errNoInput
	}
	if help(arg) {
		printUsage(w)

		return nil
	}
	if fl.quiet {
		w = io.Discard
	}

	input := arg[0]
	output := determine(input, fl.output, arg...)

	return execute(w, input, output, &fl)
}

// Help allows for the use of non standard flags to bring up the usage information.
// Which is less obnoxious than returning an error for first time users.
func help(args []string) bool {
	return slices.ContainsFunc(args, func(s string) bool {
		switch s {
		case "-h", "-help", "--help", "-?", "/?":
			return true
		default:
			return false
		}
	})
}

func buildVersion() string {
	v := resolveVersion()
	if d := resolveDate(); d != "" {
		return fmt.Sprintf("%s (%s)", v, d)
	}

	return v
}

func resolveVersion() string {
	if version != "" {
		return version
	}

	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "devel"
	}
	if info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}

	const shortSHA = 7
	for _, s := range info.Settings {
		if s.Key == "vcs.revision" && s.Value != "" {
			if len(s.Value) > shortSHA {
				return s.Value[:shortSHA]
			}

			return s.Value
		}
	}

	return "devel"
}

func resolveDate() string {
	raw := date
	if raw == "" {
		raw = vcsTime()
	}
	if raw == "" {
		return ""
	}
	t, err := time.Parse(time.RFC3339, raw)
	if err == nil {
		return strings.ToUpper(t.UTC().Format("2006-Jan-02"))
	}

	return raw
}

func vcsTime() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	for _, s := range info.Settings {
		if s.Key == "vcs.time" {
			return s.Value
		}
	}

	return ""
}

func setupFlags(fs *flag.FlagSet, fl *flags) {
	const scale = 4
	fs.StringVar(&fl.output, "o", "",
		"Destination PNG or BMP filename (defaults to <input>.png)")
	fs.StringVar(&fl.output, "output", "",
		"Destination PNG or BMP filename (defaults to <input>.png)")
	fs.StringVar(&fl.palette, "p", "cyan",
		"Color palette: cyan, green, red (default \"cyan\")")
	fs.StringVar(&fl.palette, "palette", "cyan",
		"Color palette: cyan, green, red (default \"cyan\")")
	fs.IntVar(&fl.scale, "s", scale,
		"Scale output image by x amount (defaults to 4)")
	fs.IntVar(&fl.scale, "scale", scale,
		"Scale output image by x amount (defaults to 4)")
	fs.BoolVar(&fl.noOW, "n", false,
		"No overwriting existing outputs, instead abort")
	fs.BoolVar(&fl.noOW, "no-overwrite", false,
		"No overwriting existing outputs, instead abort")
	fs.BoolVar(&fl.quiet, "q", false,
		"Quiet output")
	fs.BoolVar(&fl.quiet, "quiet", false,
		"Quiet output")
	fs.BoolVar(&fl.ver, "v", false,
		"Display version")
	fs.BoolVar(&fl.ver, "version", false,
		"Display version")
}

func parsePalette(name string) (color.Palette, error) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "", "cyan":
		return cga.PaletteCyan, nil
	case "green":
		return cga.PaletteGreen, nil
	case "red":
		return cga.PaletteRed, nil
	default:
		return nil, fmt.Errorf("%w %q (expected cyan, green, or red)", errPalette, name)
	}
}

func determine(input, flagOut string, arg ...string) string {
	if len(arg) > 1 && arg[1] != "" {
		return arg[1]
	}

	if flagOut != "" {
		return flagOut
	}

	ext := filepath.Ext(input)
	if ext != "" {
		return strings.TrimSuffix(input, ext) + ".png"
	}

	return input + ".png"
}

func execute(w io.Writer, input, output string, fl *flags) error {
	pal, pErr := parsePalette(fl.palette)
	if pErr != nil {
		return pErr
	}

	if fl.noOW {
		_, err := os.Stat(filepath.Clean(output))
		if err == nil || !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("no overwrite: %w", errOutput)
		}
	}

	f, oErr := os.Open(filepath.Clean(input))
	if oErr != nil {
		return fmt.Errorf("open input: %w", oErr)
	}
	defer func() {
		_ = f.Close()
	}()

	fmt.Fprintf(w, "Converting %s -> %s...\n",
		filepath.Base(input), filepath.Base(output))

	start := time.Now()
	cfg := cga.CGA{
		Palette: pal,
		Scale:   fl.scale,
	}
	img, dErr := cfg.Decode(f)
	if dErr != nil {
		return fmt.Errorf("decode: %w", dErr)
	}

	const perm = 0o600
	wf, wErr := os.OpenFile(filepath.Clean(output),
		os.O_RDWR|os.O_CREATE|os.O_TRUNC, perm)
	if wErr != nil {
		return fmt.Errorf("open output: %w", wErr)
	}

	if strings.EqualFold(filepath.Ext(output), ".bmp") {
		if bErr := bmp.Encode(wf, img); bErr != nil {
			_ = wf.Close()
			return fmt.Errorf("bmp encode: %w", bErr)
		}
	} else {
		if pErr := png.Encode(wf, img); pErr != nil {
			_ = wf.Close()
			return fmt.Errorf("png encode: %w", pErr)
		}
	}
	if cErr := wf.Close(); cErr != nil {
		return fmt.Errorf("close writer: %w", cErr)
	}

	elapsed := time.Since(start)

	reportFinished(w, output, elapsed)

	return nil
}

func reportFinished(w io.Writer, output string, elapsed time.Duration) {
	st, err := os.Stat(filepath.Clean(output))
	if err == nil {
		fmt.Fprintf(w, "Done! Saved %s (%s) in %v\n",
			output, humanSize(st.Size()), elapsed.Round(time.Millisecond))

		return
	}

	fmt.Fprintf(w, "Done in %v\n", elapsed.Round(time.Millisecond))
}

func humanSize(b int64) string {
	switch {
	case b >= bytesInMB:
		return fmt.Sprintf("%.1f MB", float64(b)/float64(bytesInMB))
	case b >= bytesInKB:
		return fmt.Sprintf("%.1f KB", float64(b)/float64(bytesInKB))
	default:
		return fmt.Sprintf("%d B", b)
	}
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "cga: Exports the 4-color, IBM CGA computer game screens to PNG or BMP images.")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintln(w, "  cga [flags] <input.dat> [output.png]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Flags:")
	fmt.Fprintln(w, "  -o, -output <file>   Destination PNG or BMP filename (default \"<input>.png\")")
	fmt.Fprintln(w, "  -p, -palette <name>  Color palette: cyan, green, red (default \"cyan\")")
	fmt.Fprintln(w, "  -n, -no-overwrite    No overwriting existing outputs, instead abort")
	fmt.Fprintln(w, "  -q, -quiet           Silence output except for errors")
	fmt.Fprintln(w, "  -v, -version         Display version")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Output Tweaks:")
	fmt.Fprintln(w, "  -s, -scale <int>     Integer scale factor, 1 to 4 (default 4)")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Examples:")
	fmt.Fprintln(w, "  cga game.dat")
	fmt.Fprintln(w, "  cga game.dat output.png")
	fmt.Fprintln(w, "  cga -scale 1 game.dat output.bmp")
}
