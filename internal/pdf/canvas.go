// Package pdf renders a resume document into a PDF. It draws the JIS-style
// 履歴書 and a flowing 職務経歴書 with millimetre coordinates on A4 pages using
// the embedded IPAex fonts.
package pdf

import (
	"bytes"
	"fmt"
	"io"
	"strings"

	"github.com/nao1215/career/internal/font"
	"github.com/signintech/gopdf"
)

// solid resets dashed line drawing back to a continuous stroke. gopdf treats an
// empty line type as solid.
const solid = ""

// drawingDocument is the part of gopdf used by the canvas and renderers.
type drawingDocument interface {
	io.WriterTo
	AddPage()
	GetNumberOfPages() int
	SetFont(family, style string, size any) error
	MeasureTextWidth(string) (float64, error)
	SetXY(x, y float64)
	Cell(*gopdf.Rect, string) error
	SetTextColor(r, g, b uint8)
	SetFillColor(r, g, b uint8)
	SetStrokeColor(r, g, b uint8)
	SetLineType(string)
	Line(x1, y1, x2, y2 float64)
	RectFromUpperLeftWithStyle(x, y, w, h float64, style string)
	Image(path string, x, y float64, rect *gopdf.Rect) error
}

// canvas wraps a gopdf document with millimetre-oriented helpers. The origin is
// the upper-left corner of the page and y grows downward.
type canvas struct {
	pdf      drawingDocument
	curFont  string
	curSize  float64
	curColor rgb
}

// newCanvas starts an A4 document in millimetre units with the embedded fonts
// registered.
func newCanvas() (*canvas, error) {
	pdf := &gopdf.GoPdf{}
	pdf.Start(gopdf.Config{Unit: gopdf.UnitMM, PageSize: *gopdf.PageSizeA4})
	if err := font.Register(pdf); err != nil {
		return nil, err
	}
	return &canvas{pdf: pdf}, nil
}

// bytes renders the document to a byte slice.
func (c *canvas) bytes() ([]byte, error) {
	var buf bytes.Buffer
	if _, err := c.pdf.WriteTo(&buf); err != nil {
		return nil, fmt.Errorf("render pdf: %w", err)
	}
	return buf.Bytes(), nil
}

// setFont selects a font family and size, skipping the call when nothing
// changed so repeated text draws stay cheap.
func (c *canvas) setFont(family string, size float64) {
	if c.curFont == family && c.curSize == size {
		return
	}
	// SetFont only fails when the family was never registered, which is a
	// programming error given the fixed set of embedded fonts.
	if err := c.pdf.SetFont(family, "", size); err != nil {
		panic(fmt.Sprintf("career: set font %q: %v", family, err))
	}
	c.curFont = family
	c.curSize = size
}

// text draws s with its left edge at x and its top at y.
func (c *canvas) text(x, y float64, s string) {
	if s == "" {
		return
	}
	c.pdf.SetXY(x, y)
	_ = c.pdf.Cell(nil, s)
}

// setColor selects the text color, skipping the call when nothing changed.
func (c *canvas) setColor(color rgb) {
	if c.curColor == color {
		return
	}
	c.pdf.SetTextColor(color.r, color.g, color.b)
	c.curColor = color
}

// fillRect draws a filled rectangle in the given color, then restores black as
// the fill color so later strokes are unaffected.
func (c *canvas) fillRect(x, y, w, h float64, color rgb) {
	c.pdf.SetFillColor(color.r, color.g, color.b)
	c.pdf.RectFromUpperLeftWithStyle(x, y, w, h, "F")
	c.pdf.SetFillColor(black.r, black.g, black.b)
}

// textWidth measures the rendered width of s at the current font.
func (c *canvas) textWidth(s string) float64 {
	w, err := c.pdf.MeasureTextWidth(s)
	if err != nil {
		return 0
	}
	return w
}

// textFit draws s at (x, y) in the Mincho font, shrinking from size toward
// minSize until it fits within maxWidth; if it still does not fit at minSize the
// text is truncated with an ellipsis so it never crosses the cell border. The
// font in effect before the call is restored, so a shrink does not leak into
// later draws.
func (c *canvas) textFit(x, y, maxWidth float64, s string, size, minSize float64) {
	if s == "" {
		return
	}
	prevFont, prevSize := c.curFont, c.curSize

	sz := size
	for sz > minSize {
		c.setFont(font.Mincho, sz)
		if c.textWidth(s) <= maxWidth {
			break
		}
		sz -= 0.5
	}
	c.setFont(font.Mincho, sz)
	c.text(x, y, c.truncateToWidth(s, maxWidth))

	if prevFont != "" {
		c.setFont(prevFont, prevSize)
	}
}

// truncateToWidth shortens s with a trailing ellipsis until it fits maxWidth at
// the current font. It returns s unchanged when it already fits.
func (c *canvas) truncateToWidth(s string, maxWidth float64) string {
	if c.textWidth(s) <= maxWidth {
		return s
	}
	runes := []rune(s)
	for len(runes) > 0 {
		runes = runes[:len(runes)-1]
		if c.textWidth(string(runes)+"…") <= maxWidth {
			return string(runes) + "…"
		}
	}
	return "…"
}

// textRight draws s so its right edge sits at xRight.
func (c *canvas) textRight(xRight, y float64, s string) {
	c.text(xRight-c.textWidth(s), y, s)
}

// textCenter draws s centred horizontally between x and x+width.
func (c *canvas) textCenter(x, width, y float64, s string) {
	c.text(x+(width-c.textWidth(s))/2, y, s)
}

// line draws a solid line between two points.
func (c *canvas) line(x1, y1, x2, y2 float64) {
	c.pdf.SetLineType(solid)
	c.pdf.Line(x1, y1, x2, y2)
}

// centerRule draws a short horizontal rule of the given width centered in the
// text column, used as a subtle divider between entries. The stroke color is
// restored to black afterwards so later rules are unaffected.
func (c *canvas) centerRule(y, width float64, color rgb) {
	cx := (skLeft + skRight) / 2
	c.pdf.SetStrokeColor(color.r, color.g, color.b)
	c.pdf.SetLineType(solid)
	c.pdf.Line(cx-width/2, y, cx+width/2, y)
	c.pdf.SetStrokeColor(black.r, black.g, black.b)
}

// rect draws an unfilled rectangle with its upper-left corner at (x, y).
func (c *canvas) rect(x, y, w, h float64) {
	c.pdf.SetLineType(solid)
	c.pdf.RectFromUpperLeftWithStyle(x, y, w, h, "D")
}

// wrap breaks s into lines no wider than maxWidth at the current font. The text
// is first normalized by fold, so a blank line in the source is a paragraph
// break while single newlines are soft wraps the renderer re-flows. Latin text
// breaks at spaces; Japanese text, which has no spaces, may break between any two
// characters (subject to 禁則処理); an unbreakable run that is still too long is
// split per character.
func (c *canvas) wrap(s string, maxWidth float64) []string {
	var lines []string
	for _, paragraph := range strings.Split(fold(s), "\n") {
		if paragraph == "" {
			lines = append(lines, "")
			continue
		}
		lines = append(lines, c.wrapParagraph(paragraph, maxWidth)...)
	}
	return lines
}

// fold normalizes authored text for rendering. One or more blank lines separate
// paragraphs and are preserved as a single blank line in the output, so the
// paragraph gap the author wrote is visible; a single newline is treated as a
// soft wrap, so consecutive lines are joined — with no space between CJK
// characters and a single space between Latin words. This lets the source YAML
// wrap long lines for readability while an intentional gap is written as a blank
// line. wrap renders the empty line between paragraphs as vertical space.
func fold(s string) string {
	var paragraphs []string
	var cur []string
	flush := func() {
		if len(cur) > 0 {
			paragraphs = append(paragraphs, joinSoftLines(cur))
			cur = nil
		}
	}
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			flush()
			continue
		}
		cur = append(cur, line)
	}
	flush()
	// Join with a blank line so wrap emits one empty line — a paragraph gap —
	// between paragraphs. Consecutive source blank lines collapse to one gap.
	return strings.Join(paragraphs, "\n\n")
}

// joinSoftLines joins soft-wrapped lines of one paragraph: a line that begins a
// list item keeps its own line (a hard break), otherwise no space is inserted
// where either side of the join is a CJK character and a single space elsewhere.
// This lets a free-text field mix a wrapped sentence with a bullet list.
func joinSoftLines(lines []string) string {
	var b strings.Builder
	for i, line := range lines {
		if i > 0 {
			switch {
			case isListItem(line):
				b.WriteByte('\n')
			case !isCJK(lastRune(lines[i-1])) && !isCJK(firstRune(line)):
				b.WriteByte(' ')
			}
		}
		b.WriteString(line)
	}
	return b.String()
}

func firstRune(s string) rune {
	for _, r := range s {
		return r
	}
	return 0
}

// isListItem reports whether a line begins a bullet list item. CJK and bullet
// glyphs count on their own; ASCII "-" and "*" must be followed by a space so an
// ordinary hyphenated word is not mistaken for a bullet.
func isListItem(s string) bool {
	rs := []rune(s)
	if len(rs) == 0 {
		return false
	}
	switch rs[0] {
	case '・', '•', '－', '‐':
		return true
	case '-', '*':
		return len(rs) >= 2 && rs[1] == ' '
	}
	return false
}

func lastRune(s string) rune {
	var last rune
	for _, r := range s {
		last = r
	}
	return last
}

func (c *canvas) wrapParagraph(paragraph string, maxWidth float64) []string {
	runes := []rune(paragraph)
	var lines []string
	start := 0
	lastBreak := -1 // rune index at which the current line may break

	for i := start; i < len(runes); i++ {
		if i > start && canBreakBefore(runes[i-1], runes[i]) {
			lastBreak = i
		}
		seg := strings.TrimRight(string(runes[start:i+1]), " ")
		if i > start && c.textWidth(seg) > maxWidth {
			brk := lastBreak
			if brk <= start {
				brk = i // no break opportunity: hard-split before the current rune
			}
			lines = append(lines, strings.TrimRight(string(runes[start:brk]), " "))
			start = brk
			for start < len(runes) && runes[start] == ' ' {
				start++
			}
			lastBreak = -1
			i = start - 1 // rescan from the new line start
		}
	}
	if start < len(runes) {
		lines = append(lines, strings.TrimRight(string(runes[start:]), " "))
	}
	if len(lines) == 0 {
		lines = append(lines, "")
	}
	return lines
}

// canBreakBefore reports whether a line may break between prev and next: after a
// space, or adjacent to a CJK character (which carries no spaces of its own).
//
// Japanese line-breaking rules (禁則処理) are applied so a line never ends or
// begins on a character that must stay attached to its neighbour: closing
// brackets, sentence punctuation, small kana and the prolonged sound mark may
// not start a line (行頭禁則), and opening brackets may not end one (行末禁則).
// Suppressing the break here pushes the offending character onto the next or
// previous line (追い出し).
func canBreakBefore(prev, next rune) bool {
	if isLineStartProhibited(next) || isLineEndProhibited(prev) {
		return false
	}
	return prev == ' ' || isCJK(prev) || isCJK(next)
}

// lineStartProhibited holds characters that may not begin a line (行頭禁則):
// closing brackets, sentence-ending and joining punctuation, small kana, and
// the prolonged sound mark.
const lineStartProhibited = "、。，．・：；！？）］｝」』】〕〉》〙〗〟ー゠–—%‰℃ヽヾゝゞ々" +
	"ぁぃぅぇぉっゃゅょゎゕゖ" +
	"ァィゥェォッャュョヮヵヶ" +
	"。．，、！？）」』】〕’”｠"

// lineEndProhibited holds characters that may not end a line (行末禁則): opening
// brackets and quotation marks.
const lineEndProhibited = "（［｛「『【〔〈《〘〖〝（［｛「『【〔‘“｟"

func isLineStartProhibited(r rune) bool { return strings.ContainsRune(lineStartProhibited, r) }

func isLineEndProhibited(r rune) bool { return strings.ContainsRune(lineEndProhibited, r) }

// isCJK reports whether r is a CJK ideograph, kana, or CJK punctuation that may
// start or end a line.
func isCJK(r rune) bool {
	switch {
	case r >= 0x3040 && r <= 0x30ff: // hiragana + katakana
		return true
	case r >= 0x3400 && r <= 0x9fff: // CJK unified ideographs (incl. ext A)
		return true
	case r >= 0xff00 && r <= 0xffef: // full-width forms
		return true
	case r >= 0x3000 && r <= 0x303f: // CJK symbols and punctuation
		return true
	}
	return false
}
