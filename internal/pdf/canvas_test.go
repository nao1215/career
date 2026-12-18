package pdf

import (
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nao1215/career/internal/font"
	"github.com/signintech/gopdf"
)

// newTestCanvas returns a canvas with a page and the Mincho font selected.
func newTestCanvas(t *testing.T) *canvas {
	t.Helper()
	c, err := newCanvas()
	if err != nil {
		t.Fatalf("newCanvas() error = %v", err)
	}
	c.pdf.AddPage()
	c.setFont(font.Mincho, 11)
	return c
}

// TestTruncateToWidth guards the regression where an over-long table cell or
// personal-block value crossed its border. The result must fit the limit and be
// marked with an ellipsis.
func TestTruncateToWidth(t *testing.T) {
	t.Parallel()
	c := newTestCanvas(t)

	const maxWidth = 40.0
	long := strings.Repeat("あ", 200)
	got := c.truncateToWidth(long, maxWidth)

	if w := c.textWidth(got); w > maxWidth {
		t.Errorf("truncated width = %.2f, want <= %.2f", w, maxWidth)
	}
	if !strings.HasSuffix(got, "…") {
		t.Errorf("truncated text %q should end with an ellipsis", got)
	}

	// A short string that already fits is returned unchanged.
	if got := c.truncateToWidth("あ", maxWidth); got != "あ" {
		t.Errorf("short string changed: %q", got)
	}
}

// TestTextFitRestoresFont guards the regression where a shrink inside textFit
// leaked the smaller size into later draws.
func TestTextFitRestoresFont(t *testing.T) {
	t.Parallel()
	c := newTestCanvas(t)
	c.setFont(font.Mincho, 11)

	// A long string in a narrow cell forces textFit to shrink.
	c.textFit(10, 10, 5, strings.Repeat("職歴", 50), 11, 7)

	if c.curSize != 11 {
		t.Errorf("font size after textFit = %.1f, want 11 (must not leak)", c.curSize)
	}
}

var updateDrawings = flag.Bool("update", false, "regenerate the PDF drawing goldens in testdata")

// checkDrawing compares operations as they arrive, so a failure identifies
// the first misplaced or missing item, even on a long continuation page.
func checkDrawing(t *testing.T, name string, draw func(*canvas)) {
	t.Helper()
	const dir = "testdata"
	filename := name + ".golden"
	path := filepath.Join(dir, filename)
	var want string
	var output strings.Builder
	if !*updateDrawings {
		data, err := fs.ReadFile(os.DirFS(dir), filename)
		if err != nil {
			t.Fatal(err)
		}
		want = string(data)
	}
	c, err := newCanvas()
	if err != nil {
		t.Fatal(err)
	}
	line := 0
	c.pdf = &drawingRecorder{drawingDocument: c.pdf, record: func(format string, args ...any) {
		got := fmt.Sprintf(format, args...)
		if *updateDrawings {
			output.WriteString(got + "\n")
			return
		}
		line++
		expected, rest, ok := strings.Cut(want, "\n")
		if !ok || got != expected {
			t.Fatalf("%s:%d\n got: %s\nwant: %s", path, line, got, expected)
		}
		want = rest
	}}
	draw(c)
	if want != "" {
		next, _, _ := strings.Cut(want, "\n")
		t.Fatalf("%s:%d: drawing ended before %s", path, line+1, next)
	}
	if *updateDrawings {
		if err := os.WriteFile(path, []byte(output.String()), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// drawingRecorder keeps gopdf's actual font selection, measurements and image
// loading. %g emits the shortest round-trippable representation of a float64.
type drawingRecorder struct {
	drawingDocument
	record                            func(string, ...any)
	x, y                              float64
	font                              string
	size                              any
	textColor, strokeColor, fillColor rgb
	lineType                          string
}

func (d *drawingRecorder) AddPage() {
	d.drawingDocument.AddPage()
	d.record("page %d", d.GetNumberOfPages())
}

func (d *drawingRecorder) SetFont(family, style string, size any) error {
	d.font, d.size = family, size
	return d.drawingDocument.SetFont(family, style, size)
}

func (d *drawingRecorder) SetXY(x, y float64) { d.x, d.y = x, y }

func (d *drawingRecorder) SetTextColor(r, g, b uint8)   { d.textColor = rgb{r, g, b} }
func (d *drawingRecorder) SetFillColor(r, g, b uint8)   { d.fillColor = rgb{r, g, b} }
func (d *drawingRecorder) SetStrokeColor(r, g, b uint8) { d.strokeColor = rgb{r, g, b} }
func (d *drawingRecorder) SetLineType(style string)     { d.lineType = style }

func colorHex(c rgb) string { return fmt.Sprintf("#%02x%02x%02x", c.r, c.g, c.b) }

func (d *drawingRecorder) Cell(_ *gopdf.Rect, text string) error {
	d.record("text %g %g %s %g %s %q", d.x, d.y, d.font, d.size, colorHex(d.textColor), text)
	return nil
}

func (d *drawingRecorder) Line(x1, y1, x2, y2 float64) {
	d.record("line %g %g %g %g %s %q", x1, y1, x2, y2, colorHex(d.strokeColor), d.lineType)
}

func (d *drawingRecorder) RectFromUpperLeftWithStyle(x, y, w, h float64, style string) {
	color := d.strokeColor
	if style == "F" {
		color = d.fillColor
	}
	d.record("rect %g %g %g %g %s %s", x, y, w, h, style, colorHex(color))
}

func (d *drawingRecorder) Image(path string, x, y float64, rect *gopdf.Rect) error {
	if err := d.drawingDocument.Image(path, x, y, rect); err != nil {
		return err
	}
	d.record("image %g %g %g %g %q", x, y, rect.W, rect.H, filepath.Base(path))
	return nil
}

func TestCJKRangeBoundaries(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		r    rune
		want bool
	}{
		{0x2fff, false}, {0x3000, true}, {0x303f, true}, {0x3040, true}, {0x30ff, true}, {0x3100, false},
		{0x33ff, false}, {0x3400, true}, {0x9fff, true}, {0xa000, false},
		{0xfeff, false}, {0xff00, true}, {0xffef, true}, {0xfff0, false},
	} {
		if got := isCJK(tt.r); got != tt.want {
			t.Errorf("isCJK(%U) = %v, want %v", tt.r, got, tt.want)
		}
	}
}

func TestFoldListMarkers(t *testing.T) {
	t.Parallel()
	for _, marker := range []string{"・", "•", "－", "‐", "- ", "* "} {
		s := "intro\n" + marker + "item"
		if got := fold(s); got != s {
			t.Errorf("fold(%q) = %q", s, got)
		}
	}
	for _, word := range []string{"-", "*", "-word", "*word"} {
		want := "intro " + word
		if got := fold("intro\n" + word); got != want {
			t.Errorf("fold with %q = %q, want %q", word, got, want)
		}
	}
}
