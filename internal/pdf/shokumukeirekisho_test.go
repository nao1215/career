package pdf

import (
	"testing"

	"github.com/nao1215/career/internal/resume"
)

func TestShokumukeirekishoDrawing(t *testing.T) {
	t.Parallel()
	t.Run("bilingual career", func(t *testing.T) {
		t.Parallel()
		res := bilingualResume(t)
		checkDrawing(t, "shokumukeirekisho-filled", func(c *canvas) {
			(&shokumuRenderer{c: c, res: res, opts: options{lang: resume.LangJA, accent: defaultAccent, accentOn: true}}).render()
		})
	})
	t.Run("empty sections and monochrome", func(t *testing.T) {
		t.Parallel()
		res := &resume.Resume{Profile: resume.Profile{Name: resume.Plain("山田 花子")}, Career: resume.Career{Histories: []resume.CareerHistory{{Company: resume.Plain("見本株式会社")}}}}
		checkDrawing(t, "shokumukeirekisho-minimal", func(c *canvas) {
			(&shokumuRenderer{c: c, res: res, opts: options{lang: resume.LangJA}}).render()
		})
	})
}
