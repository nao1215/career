package pdf

import (
	"testing"

	"github.com/nao1215/career/internal/resume"
)

// The published bilingual example includes wrapped project descriptions,
// multiple employers, metadata, bullet lists and enough entries for several pages.
func bilingualResume(t *testing.T) *resume.Resume {
	t.Helper()
	res, err := resume.Load("../../examples/resume.yaml")
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestCVDrawing(t *testing.T) {
	t.Parallel()
	t.Run("bilingual career", func(t *testing.T) {
		t.Parallel()
		res := bilingualResume(t)
		checkDrawing(t, "cv-filled", func(c *canvas) {
			(&cvRenderer{c: c, res: res, opts: options{lang: resume.LangEN, accent: defaultAccent, accentOn: true}}).render()
		})
	})
	t.Run("self PR fallback and empty sections", func(t *testing.T) {
		t.Parallel()
		res := &resume.Resume{Profile: resume.Profile{Name: resume.Plain("Hana Yamada")}, Career: resume.Career{SelfPR: resume.Plain("Team lead.")}}
		checkDrawing(t, "cv-minimal", func(c *canvas) {
			(&cvRenderer{c: c, res: res, opts: options{lang: resume.LangEN}}).render()
		})
	})
}
