// Package renderer provides a goldmark renderer that outputs ESC/POS commands.
package renderer

import (
	"bytes"
	"strings"

	"github.com/papertrail/papertrail/escpos"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/util"
)

// Options configures the ESC/POS renderer.
type Options struct {
	LineWidth int  // Character width (48 for 80mm, 32 for 58mm paper)
	NoCut     bool // Disable automatic paper cut
}

// DefaultOptions returns default renderer options.
func DefaultOptions() Options {
	return Options{
		LineWidth: escpos.DefaultLineWidth,
		NoCut:     false,
	}
}

// ESCPOSRenderer renders markdown to ESC/POS commands.
type ESCPOSRenderer struct {
	printer   *escpos.Printer
	buf       *bytes.Buffer
	opts      Options
	listDepth int
	listIndex []int // Track ordered list indices at each depth
}

// NewESCPOSRenderer creates a new ESC/POS renderer with default options.
func NewESCPOSRenderer() *ESCPOSRenderer {
	return NewESCPOSRendererWithOptions(DefaultOptions())
}

// NewESCPOSRendererWithOptions creates a new ESC/POS renderer with custom options.
func NewESCPOSRendererWithOptions(opts Options) *ESCPOSRenderer {
	return &ESCPOSRenderer{
		opts:      opts,
		listIndex: make([]int, 0),
	}
}


// RegisterFuncs implements renderer.NodeRenderer.
func (r *ESCPOSRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	// Block elements
	reg.Register(ast.KindDocument, r.renderDocument)
	reg.Register(ast.KindHeading, r.renderHeading)
	reg.Register(ast.KindParagraph, r.renderParagraph)
	reg.Register(ast.KindTextBlock, r.renderTextBlock)
	reg.Register(ast.KindThematicBreak, r.renderThematicBreak)
	reg.Register(ast.KindCodeBlock, r.renderCodeBlock)
	reg.Register(ast.KindFencedCodeBlock, r.renderFencedCodeBlock)
	reg.Register(ast.KindBlockquote, r.renderBlockquote)
	reg.Register(ast.KindList, r.renderList)
	reg.Register(ast.KindListItem, r.renderListItem)

	// Inline elements
	reg.Register(ast.KindText, r.renderText)
	reg.Register(ast.KindString, r.renderString)
	reg.Register(ast.KindEmphasis, r.renderEmphasis)
	reg.Register(ast.KindCodeSpan, r.renderCodeSpan)
	reg.Register(ast.KindLink, r.renderLink)
	reg.Register(ast.KindAutoLink, r.renderAutoLink)
	reg.Register(ast.KindRawHTML, r.renderRawHTML)
	reg.Register(ast.KindHTMLBlock, r.renderHTMLBlock)
}

func (r *ESCPOSRenderer) renderDocument(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		r.buf = bytes.NewBuffer(nil)
		r.printer = escpos.New(r.buf)
		r.printer.Init()
	} else {
		// Final output
		r.printer.Feed(3)
		if !r.opts.NoCut {
			r.printer.PartialCut()
		}
		w.Write(r.buf.Bytes())
	}
	return ast.WalkContinue, nil
}

func (r *ESCPOSRenderer) renderHeading(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	n := node.(*ast.Heading)
	if entering {
		r.printer.LineFeed()
		r.printer.Bold(true)
		// Scale heading size based on level
		switch n.Level {
		case 1:
			r.printer.CharSize(2, 2)
		case 2:
			r.printer.CharSize(2, 1)
		case 3, 4, 5, 6:
			r.printer.CharSize(1, 1)
		}
	} else {
		r.printer.ResetCharSize()
		r.printer.Bold(false)
		r.printer.LineFeed()
		// Add a small separator after H1 and H2
		if n.Level <= 2 {
			r.printer.HorizontalLine('-', r.opts.LineWidth)
		}
	}
	return ast.WalkContinue, nil
}

func (r *ESCPOSRenderer) renderParagraph(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		r.printer.LineFeed()
		r.printer.LineFeed()
	}
	return ast.WalkContinue, nil
}

func (r *ESCPOSRenderer) renderTextBlock(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		r.printer.LineFeed()
	}
	return ast.WalkContinue, nil
}

func (r *ESCPOSRenderer) renderThematicBreak(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		r.printer.LineFeed()
		r.printer.HorizontalLine('=', r.opts.LineWidth)
		r.printer.LineFeed()
	}
	return ast.WalkContinue, nil
}

func (r *ESCPOSRenderer) renderCodeBlock(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		n := node.(*ast.CodeBlock)
		r.printer.LineFeed()
		// Print code with inverse (white on black) for visual distinction
		r.printer.Inverse(true)
		lines := n.Lines()
		for i := 0; i < lines.Len(); i++ {
			line := lines.At(i)
			text := string(line.Value(source))
			// Pad to full width for inverse effect
			text = strings.TrimRight(text, "\n\r")
			if len(text) < r.opts.LineWidth {
				text = text + strings.Repeat(" ", r.opts.LineWidth-len(text))
			}
			r.printer.WriteString(text)
			r.printer.LineFeed()
		}
		r.printer.Inverse(false)
		r.printer.LineFeed()
	}
	return ast.WalkContinue, nil
}

func (r *ESCPOSRenderer) renderFencedCodeBlock(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		n := node.(*ast.FencedCodeBlock)
		r.printer.LineFeed()
		r.printer.Inverse(true)
		lines := n.Lines()
		for i := 0; i < lines.Len(); i++ {
			line := lines.At(i)
			text := string(line.Value(source))
			text = strings.TrimRight(text, "\n\r")
			if len(text) < r.opts.LineWidth {
				text = text + strings.Repeat(" ", r.opts.LineWidth-len(text))
			}
			r.printer.WriteString(text)
			r.printer.LineFeed()
		}
		r.printer.Inverse(false)
		r.printer.LineFeed()
	}
	return ast.WalkContinue, nil
}

func (r *ESCPOSRenderer) renderBlockquote(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		r.printer.WriteString("| ")
	}
	return ast.WalkContinue, nil
}

func (r *ESCPOSRenderer) renderList(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	n := node.(*ast.List)
	if entering {
		r.listDepth++
		if n.IsOrdered() {
			r.listIndex = append(r.listIndex, n.Start)
		} else {
			r.listIndex = append(r.listIndex, 0) // 0 indicates unordered
		}
	} else {
		r.listDepth--
		if len(r.listIndex) > 0 {
			r.listIndex = r.listIndex[:len(r.listIndex)-1]
		}
		if r.listDepth == 0 {
			r.printer.LineFeed()
		}
	}
	return ast.WalkContinue, nil
}

func (r *ESCPOSRenderer) renderListItem(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		indent := strings.Repeat("  ", r.listDepth-1)
		if len(r.listIndex) > 0 && r.listIndex[len(r.listIndex)-1] > 0 {
			// Ordered list
			idx := r.listIndex[len(r.listIndex)-1]
			r.printer.WriteString(indent)
			r.printer.WriteString(string(rune('0'+idx%10)) + ". ")
			r.listIndex[len(r.listIndex)-1]++
		} else {
			// Unordered list
			bullet := "*"
			if r.listDepth == 2 {
				bullet = "-"
			} else if r.listDepth >= 3 {
				bullet = "+"
			}
			r.printer.WriteString(indent + bullet + " ")
		}
	} else {
		r.printer.LineFeed()
	}
	return ast.WalkContinue, nil
}

func (r *ESCPOSRenderer) renderText(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		n := node.(*ast.Text)
		text := string(n.Segment.Value(source))
		r.printer.WriteString(text)
		if n.SoftLineBreak() {
			r.printer.WriteString(" ")
		}
		if n.HardLineBreak() {
			r.printer.LineFeed()
		}
	}
	return ast.WalkContinue, nil
}

func (r *ESCPOSRenderer) renderString(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		n := node.(*ast.String)
		r.printer.WriteString(string(n.Value))
	}
	return ast.WalkContinue, nil
}

func (r *ESCPOSRenderer) renderEmphasis(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	n := node.(*ast.Emphasis)
	if n.Level == 2 {
		// Bold: **text** or __text__
		r.printer.Bold(entering)
	} else {
		// Italic: *text* or _text_ - use underline since thermal printers can't do italic
		if entering {
			r.printer.UnderlineOn()
		} else {
			r.printer.UnderlineOff()
		}
	}
	return ast.WalkContinue, nil
}

func (r *ESCPOSRenderer) renderCodeSpan(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		r.printer.Inverse(true)
		r.printer.WriteString(" ")
	} else {
		r.printer.WriteString(" ")
		r.printer.Inverse(false)
	}
	return ast.WalkContinue, nil
}

func (r *ESCPOSRenderer) renderLink(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	n := node.(*ast.Link)
	if entering {
		r.printer.UnderlineOn()
	} else {
		r.printer.UnderlineOff()
		// Print URL in parentheses after link text
		r.printer.WriteString(" (")
		r.printer.WriteString(string(n.Destination))
		r.printer.WriteString(")")
	}
	return ast.WalkContinue, nil
}

func (r *ESCPOSRenderer) renderAutoLink(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	n := node.(*ast.AutoLink)
	if entering {
		r.printer.UnderlineOn()
		r.printer.WriteString(string(n.URL(source)))
		r.printer.UnderlineOff()
	}
	return ast.WalkContinue, nil
}

func (r *ESCPOSRenderer) renderRawHTML(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	// Skip raw HTML
	return ast.WalkContinue, nil
}

func (r *ESCPOSRenderer) renderHTMLBlock(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	// Skip HTML blocks
	return ast.WalkContinue, nil
}

// NewRenderer creates a goldmark renderer using ESC/POS output with default options.
func NewRenderer() renderer.Renderer {
	return NewRendererWithOptions(DefaultOptions())
}

// NewRendererWithOptions creates a goldmark renderer with custom options.
func NewRendererWithOptions(opts Options) renderer.Renderer {
	return renderer.NewRenderer(
		renderer.WithNodeRenderers(
			util.Prioritized(NewESCPOSRendererWithOptions(opts), 1000),
		),
	)
}
