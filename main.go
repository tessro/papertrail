// Papertrail - A CLI tool for printing markdown to Epson TM-T88V thermal printers.
//
// Usage:
//
//	cat document.md | papertrail > /dev/usb/lp0
//	echo "# Hello World" | papertrail | lp -d epson
//	papertrail < document.md > /dev/usb/lp0
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/papertrail/papertrail/renderer"
	"github.com/yuin/goldmark"
)

var (
	version   = "dev"
	lineWidth = flag.Int("width", 48, "character width for wrapping (48 for 80mm paper, 32 for 58mm)")
	noCut     = flag.Bool("no-cut", false, "disable automatic paper cut at end")
	showHelp  = flag.Bool("help", false, "show help message")
	showVer   = flag.Bool("version", false, "show version")
)

func main() {
	flag.Parse()

	if *showHelp {
		printUsage()
		os.Exit(0)
	}

	if *showVer {
		fmt.Printf("papertrail %s\n", version)
		os.Exit(0)
	}

	// Read all of stdin
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading stdin: %v\n", err)
		os.Exit(1)
	}

	if len(input) == 0 {
		fmt.Fprintln(os.Stderr, "error: no input provided")
		printUsage()
		os.Exit(1)
	}

	// Create goldmark with our custom ESC/POS renderer
	opts := renderer.Options{
		LineWidth: *lineWidth,
		NoCut:     *noCut,
	}
	md := goldmark.New(
		goldmark.WithRenderer(renderer.NewRendererWithOptions(opts)),
	)

	// Render markdown to ESC/POS and write to stdout
	if err := md.Convert(input, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "error rendering markdown: %v\n", err)
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Fprint(os.Stderr, "Papertrail - Print markdown to Epson TM-T88V thermal printers\n\n")
	fmt.Fprint(os.Stderr, "Usage:\n")
	fmt.Fprint(os.Stderr, "  cat document.md | papertrail > /dev/usb/lp0\n")
	fmt.Fprint(os.Stderr, "  echo \"# Hello\" | papertrail | lp -d epson\n")
	fmt.Fprint(os.Stderr, "  papertrail < document.md > /dev/usb/lp0\n\n")
	fmt.Fprint(os.Stderr, "Options:\n")
	fmt.Fprint(os.Stderr, "  -width int    Character width for wrapping (default 48 for 80mm paper)\n")
	fmt.Fprint(os.Stderr, "  -no-cut       Disable automatic paper cut at end\n")
	fmt.Fprint(os.Stderr, "  -help         Show this help message\n")
	fmt.Fprint(os.Stderr, "  -version      Show version\n\n")
	fmt.Fprint(os.Stderr, "Markdown Support:\n")
	fmt.Fprint(os.Stderr, "  # Heading 1     Large bold text with separator\n")
	fmt.Fprint(os.Stderr, "  ## Heading 2    Medium bold text with separator\n")
	fmt.Fprint(os.Stderr, "  ### Heading 3+  Bold text\n")
	fmt.Fprint(os.Stderr, "  **bold**        Bold text\n")
	fmt.Fprint(os.Stderr, "  *italic*        Underlined text (thermal printers can't do italic)\n")
	fmt.Fprint(os.Stderr, "  [link](url)     Underlined text followed by URL\n")
	fmt.Fprint(os.Stderr, "  - list item     Bulleted list\n")
	fmt.Fprint(os.Stderr, "  1. list item    Numbered list\n")
	fmt.Fprint(os.Stderr, "  > blockquote    Prefixed with |\n")
	fmt.Fprint(os.Stderr, "  `code`          Inverse (white on black) text\n")
	fmt.Fprint(os.Stderr, "  ```code```      Inverse block\n")
	fmt.Fprint(os.Stderr, "  ---             Horizontal line\n\n")
	fmt.Fprint(os.Stderr, "Examples:\n")
	fmt.Fprint(os.Stderr, "  # Print a markdown file\n")
	fmt.Fprint(os.Stderr, "  cat README.md | papertrail > /dev/usb/lp0\n\n")
	fmt.Fprint(os.Stderr, "  # Print directly to CUPS printer named \"receipt\"\n")
	fmt.Fprint(os.Stderr, "  echo \"**Order Complete**\" | papertrail | lp -d receipt\n\n")
	fmt.Fprint(os.Stderr, "  # Preview output (hex dump)\n")
	fmt.Fprint(os.Stderr, "  echo \"# Test\" | papertrail | xxd | head\n")
}
