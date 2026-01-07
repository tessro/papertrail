// Package escpos provides ESC/POS command sequences for thermal printers.
// Specifically designed for Epson TM-T88V but compatible with most ESC/POS printers.
package escpos

import (
	"io"
)

// Control characters
const (
	NUL = 0x00 // Null
	LF  = 0x0A // Line feed
	CR  = 0x0D // Carriage return
	ESC = 0x1B // Escape
	FS  = 0x1C // File separator
	GS  = 0x1D // Group separator
)

// Printer represents an ESC/POS printer connection.
type Printer struct {
	w io.Writer
}

// New creates a new Printer that writes to the given io.Writer.
func New(w io.Writer) *Printer {
	return &Printer{w: w}
}

// Write writes raw bytes to the printer.
func (p *Printer) Write(data []byte) (int, error) {
	return p.w.Write(data)
}

// WriteString writes a string to the printer.
func (p *Printer) WriteString(s string) (int, error) {
	return p.w.Write([]byte(s))
}

// Init initializes the printer (ESC @).
func (p *Printer) Init() error {
	_, err := p.Write([]byte{ESC, '@'})
	return err
}

// LineFeed sends a line feed command.
func (p *Printer) LineFeed() error {
	_, err := p.Write([]byte{LF})
	return err
}

// Feed advances the paper by n lines.
func (p *Printer) Feed(n int) error {
	for i := 0; i < n; i++ {
		if err := p.LineFeed(); err != nil {
			return err
		}
	}
	return nil
}

// Bold enables or disables bold text (ESC E n).
func (p *Printer) Bold(on bool) error {
	n := byte(0)
	if on {
		n = 1
	}
	_, err := p.Write([]byte{ESC, 'E', n})
	return err
}

// Underline sets underline mode (ESC - n).
// 0 = off, 1 = 1-dot, 2 = 2-dot
func (p *Printer) Underline(mode byte) error {
	_, err := p.Write([]byte{ESC, '-', mode})
	return err
}

// UnderlineOn enables 1-dot underline.
func (p *Printer) UnderlineOn() error {
	return p.Underline(1)
}

// UnderlineOff disables underline.
func (p *Printer) UnderlineOff() error {
	return p.Underline(0)
}

// Alignment constants for SetAlign.
const (
	AlignLeft   = 0
	AlignCenter = 1
	AlignRight  = 2
)

// SetAlign sets text alignment (ESC a n).
func (p *Printer) SetAlign(align byte) error {
	_, err := p.Write([]byte{ESC, 'a', align})
	return err
}

// CharSize sets character size using GS ! n.
// Width and height multipliers (1-8).
func (p *Printer) CharSize(width, height byte) error {
	if width < 1 {
		width = 1
	}
	if width > 8 {
		width = 8
	}
	if height < 1 {
		height = 1
	}
	if height > 8 {
		height = 8
	}
	n := ((width - 1) << 4) | (height - 1)
	_, err := p.Write([]byte{GS, '!', n})
	return err
}

// ResetCharSize resets character size to normal (1x1).
func (p *Printer) ResetCharSize() error {
	return p.CharSize(1, 1)
}

// Inverse enables or disables white/black reverse printing (GS B n).
func (p *Printer) Inverse(on bool) error {
	n := byte(0)
	if on {
		n = 1
	}
	_, err := p.Write([]byte{GS, 'B', n})
	return err
}

// Cut performs a paper cut (GS V m).
// mode: 0 = full cut, 1 = partial cut
func (p *Printer) Cut(mode byte) error {
	_, err := p.Write([]byte{GS, 'V', mode})
	return err
}

// FullCut performs a full paper cut.
func (p *Printer) FullCut() error {
	return p.Cut(0)
}

// PartialCut performs a partial paper cut.
func (p *Printer) PartialCut() error {
	return p.Cut(1)
}

// HorizontalLine prints a horizontal line across the paper width.
// The TM-T88V has a 80mm paper width, approximately 48 characters at standard font.
func (p *Printer) HorizontalLine(char byte, width int) error {
	line := make([]byte, width)
	for i := range line {
		line[i] = char
	}
	_, err := p.Write(line)
	if err != nil {
		return err
	}
	return p.LineFeed()
}

// DefaultLineWidth is the default character width for 80mm paper.
const DefaultLineWidth = 48
