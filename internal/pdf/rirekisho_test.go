package pdf

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nao1215/career/internal/resume"
)

func TestRirekishoDrawing(t *testing.T) {
	t.Parallel()
	t.Run("empty sections and placeholder", func(t *testing.T) {
		t.Parallel()
		res := &resume.Resume{Profile: resume.Profile{Name: resume.Plain("山田 花子")}}
		checkDrawing(t, "rirekisho-empty", func(c *canvas) {
			(&rirekishoRenderer{c: c, res: res, lang: resume.LangJA}).render()
		})
	})
	t.Run("filled sections and continuation pages", func(t *testing.T) {
		t.Parallel()
		photo := filepath.Join(t.TempDir(), "portrait.png")
		writePNG(t, photo, 24, 16)
		res := sampleResume()
		res.Profile.Age = "満36歳"
		res.Profile.Address.Kana = "とうきょうと"
		res.Profile.Contact = resume.Address{Zip: "300-0001", Kana: "いばらきけん", Text: resume.Plain("茨城県土浦市")}
		res.Rireki.CommutingTime = "45分"
		res.Rireki.Dependents = "2人"
		res.Rireki.Spouse = "有"
		res.Rireki.SupportingSpouse = "無"
		res.Rireki.Request = "貴社の規定に従います。"
		res.Work[0].Value = resume.Plain(strings.Repeat("システム開発部", 14))
		for i := 1; i <= 18; i++ {
			res.Work = append(res.Work, resume.HistoryItem{Year: "2020", Month: "4", Value: resume.Plain(fmt.Sprintf("第%d事業部", i))})
		}
		// Distinct list items make a skipped or repeated line at a page break visible.
		var body strings.Builder
		for i := 1; i <= 34; i++ {
			fmt.Fprintf(&body, "・活動 %d\n", i)
		}
		res.Rireki.Motivation = body.String()
		checkDrawing(t, "rirekisho-filled", func(c *canvas) {
			(&rirekishoRenderer{c: c, res: res, lang: resume.LangJA, photo: photo}).render()
		})
	})
}
