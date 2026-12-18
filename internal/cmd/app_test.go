package cmd

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sampleYAML = `date: 2026年6月13日現在
profile:
  name: 履歴書 太郎
  birth_date: 1990年1月1日
  gender: 男
education:
  - { year: 2009, month: 4, value: 見本大学 入学 }
work:
  - { year: 2015, month: 4, value: 株式会社A 入社 }
licenses:
  - { year: 2010, month: 4, value: 普通自動車第一種運転免許 }
career:
  summary: バックエンドエンジニアとして従事。
  skills: [Go, AWS]
  self_pr: 学習を継続しています。
`

// newTestApp returns an App writing to in-memory buffers rooted at dir.
func newTestApp(dir string) (*App, *bytes.Buffer, *bytes.Buffer) {
	var stdout, stderr bytes.Buffer
	app := NewApp(&stdout, &stderr, strings.NewReader(""), dir)
	return app, &stdout, &stderr
}

func writeSample(t *testing.T, dir string) {
	t.Helper()
	path := filepath.Join(dir, "resume.yaml")
	if err := os.WriteFile(path, []byte(sampleYAML), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestRunNoArgs(t *testing.T) {
	t.Parallel()
	app, stdout, _ := newTestApp(t.TempDir())
	if code := app.Run(nil); code != 0 {
		t.Fatalf("Run(nil) = %d, want 0", code)
	}
	if !strings.Contains(stdout.String(), "Usage:") {
		t.Errorf("root help missing Usage, got %q", stdout.String())
	}
}

func TestRunVersion(t *testing.T) {
	t.Parallel()
	app, stdout, _ := newTestApp(t.TempDir())
	if code := app.Run([]string{"version"}); code != 0 {
		t.Fatalf("version exit = %d, want 0", code)
	}
	if !strings.HasPrefix(stdout.String(), "career ") {
		t.Errorf("version output = %q", stdout.String())
	}
}

func TestRunTemplates(t *testing.T) {
	t.Parallel()
	app, stdout, _ := newTestApp(t.TempDir())
	if code := app.Run([]string{"templates"}); code != 0 {
		t.Fatalf("templates exit = %d, want 0", code)
	}
	out := stdout.String()
	// Canonical names, the "aliases" label, and the documented aliases
	// (Japanese names plus the legacy career-history) must all be listed so the
	// command stays in sync with what generate accepts.
	for _, want := range []string{
		"cv", "japanese-resume", "work-history", "aliases",
		"履歴書", "職務経歴書", "career-history",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("templates output missing %q", want)
		}
	}
}

func TestRunUnknownCommand(t *testing.T) {
	t.Parallel()
	app, _, stderr := newTestApp(t.TempDir())
	if code := app.Run([]string{"frobnicate"}); code != 1 {
		t.Fatalf("unknown command exit = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "unknown command") {
		t.Errorf("stderr = %q", stderr.String())
	}
}

func TestGenerateRirekisho(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeSample(t, dir)

	app, stdout, stderr := newTestApp(dir)
	code := app.Run([]string{"generate", "resume.yaml", "-t", "japanese-resume", "-o", "out.pdf"})
	if code != 0 {
		t.Fatalf("generate exit = %d, want 0 (stderr=%q)", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "wrote out.pdf") {
		t.Errorf("stdout = %q", stdout.String())
	}
	assertPDFFile(t, filepath.Join(dir, "out.pdf"))
}

func TestGenerateWorkHistoryDefaultOutput(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeSample(t, dir)

	app, _, stderr := newTestApp(dir)
	// work-history is the canonical name; no --output uses its default file.
	code := app.Run([]string{"generate", "--input", "resume.yaml", "--template", "work-history"})
	if code != 0 {
		t.Fatalf("generate exit = %d, want 0 (stderr=%q)", code, stderr.String())
	}
	assertPDFFile(t, filepath.Join(dir, "work-history.pdf"))
}

// TestGenerateLegacyAliasCareerHistory verifies the old template name still
// produces a PDF end-to-end, not just via Lookup, so renaming stays backward
// compatible.
func TestGenerateLegacyAliasCareerHistory(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeSample(t, dir)

	app, stdout, stderr := newTestApp(dir)
	code := app.Run([]string{"generate", "resume.yaml", "-t", "career-history", "-o", "ch.pdf"})
	if code != 0 {
		t.Fatalf("generate -t career-history exit = %d (stderr=%q)", code, stderr.String())
	}
	// The alias resolves to the canonical template name in the output message.
	if !strings.Contains(stdout.String(), "work-history") {
		t.Errorf("expected the alias to resolve to work-history, got %q", stdout.String())
	}
	assertPDFFile(t, filepath.Join(dir, "ch.pdf"))
}

func TestGenerateCV(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeSample(t, dir)

	app, _, stderr := newTestApp(dir)
	// Default template is cv; also exercise the --accent flag.
	code := app.Run([]string{"generate", "resume.yaml", "--accent", "#2c6e6e", "-o", "cv.pdf"})
	if code != 0 {
		t.Fatalf("generate exit = %d, want 0 (stderr=%q)", code, stderr.String())
	}
	assertPDFFile(t, filepath.Join(dir, "cv.pdf"))
}

func TestGenerateAll(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeSample(t, dir)

	app, stdout, stderr := newTestApp(dir)
	if code := app.Run([]string{"generate", "resume.yaml", "-t", "all"}); code != 0 {
		t.Fatalf("generate -t all exit = %d (stderr=%q)", code, stderr.String())
	}
	for _, name := range []string{"cv.pdf", "japanese-resume.pdf", "work-history.pdf"} {
		assertPDFFile(t, filepath.Join(dir, name))
	}
	if n := strings.Count(stdout.String(), "wrote "); n != 3 {
		t.Errorf("wrote count = %d, want 3 (%q)", n, stdout.String())
	}
}

func TestGenerateMultiple(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeSample(t, dir)

	app, _, stderr := newTestApp(dir)
	// Repeated and comma-separated values combine; duplicates collapse.
	if code := app.Run([]string{"generate", "resume.yaml", "-t", "cv,work-history", "-t", "cv"}); code != 0 {
		t.Fatalf("generate exit = %d (stderr=%q)", code, stderr.String())
	}
	assertPDFFile(t, filepath.Join(dir, "cv.pdf"))
	assertPDFFile(t, filepath.Join(dir, "work-history.pdf"))
	if _, err := os.Stat(filepath.Join(dir, "japanese-resume.pdf")); err == nil {
		t.Error("japanese-resume.pdf was generated but not requested")
	}
}

func TestGenerateOutputWithMultipleFails(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeSample(t, dir)

	app, _, stderr := newTestApp(dir)
	if code := app.Run([]string{"generate", "resume.yaml", "-t", "all", "-o", "x.pdf"}); code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "--output cannot be used with multiple") {
		t.Errorf("stderr = %q", stderr.String())
	}
}

// writeTestPNG creates a w×h PNG for photo tests.
func writeTestPNG(t *testing.T, path string, w, h int) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	f, err := os.Create(path) //nolint:gosec // test path
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

func TestGeneratePhotoFlag(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeSample(t, dir)
	writeTestPNG(t, filepath.Join(dir, "face.png"), 300, 400)

	app, _, stderr := newTestApp(dir)
	code := app.Run([]string{"generate", "resume.yaml", "-t", "japanese-resume", "--photo", "face.png", "-o", "out.pdf"})
	if code != 0 {
		t.Fatalf("generate exit = %d (stderr=%q)", code, stderr.String())
	}
	assertPDFFile(t, filepath.Join(dir, "out.pdf"))
	if stderr.Len() != 0 {
		t.Errorf("unexpected stderr for a 3:4 photo: %q", stderr.String())
	}
}

func TestGeneratePhotoWrongAspectWarns(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeSample(t, dir)
	writeTestPNG(t, filepath.Join(dir, "wide.png"), 400, 300)

	app, _, stderr := newTestApp(dir)
	code := app.Run([]string{"generate", "resume.yaml", "-t", "japanese-resume", "--photo", "wide.png", "-o", "out.pdf"})
	if code != 0 {
		t.Fatalf("generate exit = %d (stderr=%q)", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "3:4") {
		t.Errorf("expected an aspect-ratio warning, got %q", stderr.String())
	}
	assertPDFFile(t, filepath.Join(dir, "out.pdf"))
}

func TestGeneratePhotoMissingWarns(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeSample(t, dir)

	app, _, stderr := newTestApp(dir)
	code := app.Run([]string{"generate", "resume.yaml", "-t", "japanese-resume", "--photo", "nope.png", "-o", "out.pdf"})
	if code != 0 {
		t.Fatalf("generate exit = %d (stderr=%q)", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "cannot read photo") {
		t.Errorf("expected a missing-photo warning, got %q", stderr.String())
	}
	// Still produces the PDF with a placeholder.
	assertPDFFile(t, filepath.Join(dir, "out.pdf"))
}

func TestGenerateCVIgnoresPhoto(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeSample(t, dir)
	writeTestPNG(t, filepath.Join(dir, "wide.png"), 400, 300)

	app, _, stderr := newTestApp(dir)
	// cv does not use a photo, so even a bad-aspect photo must not warn.
	code := app.Run([]string{"generate", "resume.yaml", "-t", "cv", "--photo", "wide.png", "-o", "cv.pdf"})
	if code != 0 {
		t.Fatalf("generate exit = %d (stderr=%q)", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Errorf("cv should ignore the photo, got stderr %q", stderr.String())
	}
}

func TestGenerateInvalidAccent(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeSample(t, dir)

	app, _, stderr := newTestApp(dir)
	if code := app.Run([]string{"generate", "resume.yaml", "-t", "cv", "--accent", "bogus"}); code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "hex color") {
		t.Errorf("stderr = %q", stderr.String())
	}
}

func TestGenerateMissingInput(t *testing.T) {
	t.Parallel()
	app, _, stderr := newTestApp(t.TempDir())
	if code := app.Run([]string{"generate", "-t", "japanese-resume"}); code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "no input file") {
		t.Errorf("stderr = %q", stderr.String())
	}
}

func TestGenerateUnknownTemplate(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeSample(t, dir)
	app, _, stderr := newTestApp(dir)
	if code := app.Run([]string{"generate", "resume.yaml", "-t", "bogus"}); code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "unknown template") {
		t.Errorf("stderr = %q", stderr.String())
	}
}

func TestGenerateFileNotFound(t *testing.T) {
	t.Parallel()
	app, _, stderr := newTestApp(t.TempDir())
	if code := app.Run([]string{"generate", "missing.yaml", "-t", "japanese-resume"}); code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
	if stderr.Len() == 0 {
		t.Error("expected an error message on stderr")
	}
}

func TestGenerateValidationError(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	// A document with no name fails validation for either template.
	path := filepath.Join(dir, "empty.yaml")
	if err := os.WriteFile(path, []byte("date: x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	app, _, stderr := newTestApp(dir)
	if code := app.Run([]string{"generate", "empty.yaml", "-t", "japanese-resume"}); code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "name is required") {
		t.Errorf("stderr = %q", stderr.String())
	}
}

func TestGenerateWhitespaceNameFails(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	// A name of only spaces must not pass validation.
	path := filepath.Join(dir, "blank.yaml")
	if err := os.WriteFile(path, []byte("profile:\n  name: \"   \"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	app, _, stderr := newTestApp(dir)
	if code := app.Run([]string{"generate", "blank.yaml", "-t", "japanese-resume"}); code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "name is required") {
		t.Errorf("stderr = %q", stderr.String())
	}
}

func TestHelpForGenerate(t *testing.T) {
	t.Parallel()
	app, stdout, _ := newTestApp(t.TempDir())
	if code := app.Run([]string{"help", "generate"}); code != 0 {
		t.Fatalf("help generate exit = %d, want 0", code)
	}
	out := stdout.String()
	// The help text must document the flag and the canonical template name.
	for _, want := range []string{"--template", "work-history"} {
		if !strings.Contains(out, want) {
			t.Errorf("help output missing %q: %q", want, out)
		}
	}
}

func assertPDFFile(t *testing.T, path string) {
	t.Helper()
	data, err := os.ReadFile(path) //nolint:gosec // test-controlled path
	if err != nil {
		t.Fatalf("read output: %v", err)
	}
	if !bytes.HasPrefix(data, []byte("%PDF-")) {
		t.Errorf("%s is not a PDF", path)
	}
}

func TestCommandTranscripts(t *testing.T) {
	t.Parallel()
	read := func(name string) string {
		t.Helper()
		b, err := fs.ReadFile(os.DirFS("testdata"), name+".txt")
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	root := read("root-help")
	generate := read("generate-help")
	for _, tt := range []struct {
		command  string
		code     int
		out, err string
	}{
		{"help", 0, root, ""},
		{"--help", 0, root, ""},
		{"-h", 0, root, ""},
		{"help help", 0, root, ""},
		{"help version", 0, root, ""},
		{"-h generate", 1, "", "\"-h\" takes no arguments; use \"career help <command>\"\n\n" + root},
		{"--version extra", 1, "", "\"--version\" takes no arguments\n\n" + root},
		{"help version extra", 1, "", "\"version\" takes no arguments\n\n" + root},
		{"help missing", 1, "", "unknown command: missing\n\n" + root},
		{"missing", 1, "", "unknown command: missing\n\n" + root},
		{"help gen", 0, generate, ""},
		{"generate resume.yaml -h", 0, generate, ""},
		{"help templates", 0, read("templates-help"), ""},
		{"help init", 0, read("init-help"), ""},
		{"templates", 0, read("templates"), ""},
		{"templates unexpected", 1, "", "templates takes no arguments\n"},
		{"generate one two", 1, "", "too many arguments\n" + generate},
		{"gen first -i second", 1, "", "too many arguments\n" + generate},
		{"gen -i", 1, "", "flag needs an argument: -i\n" + generate},
		{"gen --bogus", 1, "", "flag provided but not defined: -bogus\n" + generate},
		{"gen -t missing", 1, "", "unknown template: missing\nrun \"career templates\" to list the available templates\n"},
	} {
		t.Run(tt.command, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			app, out, errOut := newTestApp(dir)
			if got := app.Run(strings.Fields(tt.command)); got != tt.code || out.String() != tt.out || errOut.String() != tt.err {
				t.Errorf("exit %d, stdout %q, stderr %q\nwant %d, %q, %q", got, out, errOut, tt.code, tt.out, tt.err)
			}
			files, err := os.ReadDir(dir)
			if err != nil || len(files) != 0 {
				t.Errorf("files after command = %v, error %v", files, err)
			}
		})
	}
}

func TestVersionAliases(t *testing.T) { //nolint:paralleltest // Overrides the package-level Version.
	old := Version
	t.Cleanup(func() { Version = old })
	Version = "v1.2.3"
	for _, arg := range []string{"-v", "--version", "version"} {
		app, out, errOut := newTestApp(t.TempDir())
		if got := app.Run([]string{arg}); got != 0 || out.String() != "career v1.2.3\n" || errOut.Len() != 0 {
			t.Errorf("%s: exit %d, stdout %q, stderr %q", arg, got, out, errOut)
		}
	}
}

func TestGenerateDeduplicatesInRequestedOrder(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeSample(t, dir)
	app, out, errOut := newTestApp(dir)
	args := []string{"gen", "-i", filepath.Join(dir, "resume.yaml"), "-t", " 職務経歴書 , , cv ", "--template=all", "-t", "career-history"}
	if code := app.Run(args); code != 0 || errOut.Len() != 0 {
		t.Fatalf("exit %d, stderr %q", code, errOut)
	}
	var want strings.Builder
	for _, name := range []string{"work-history", "cv", "japanese-resume"} {
		file := name + ".pdf"
		path := filepath.Join(dir, file)
		assertPDFFile(t, path)
		stat, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&want, "wrote %s (%s, %d bytes)\n", file, name, stat.Size())
	}
	if out.String() != want.String() {
		t.Errorf("stdout = %q, want %q", out.String(), want.String())
	}
}

func TestGeneratePathsAndOverrides(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	docs := filepath.Join(dir, "docs")
	if err := os.Mkdir(docs, 0o700); err != nil {
		t.Fatal(err)
	}
	writeTestPNG(t, filepath.Join(docs, "face.png"), 12, 16)
	// A leading dash in the input name requires the end-of-options marker.
	input := filepath.Join(docs, "--help")
	yaml := strings.Replace(sampleYAML, "profile:\n", "theme: { accent: invalid }\nprofile:\n  photo: face.png\n", 1)
	if err := os.WriteFile(input, []byte(yaml), 0o600); err != nil {
		t.Fatal(err)
	}
	app, out, errOut := newTestApp(docs)
	if code := app.Run([]string{"gen", "--", "--help"}); code != 1 || !strings.Contains(errOut.String(), "invalid hex color") || out.Len() != 0 {
		t.Fatalf("invalid YAML accent: exit %d, stdout %q, stderr %q", code, out, errOut)
	}
	for _, tt := range []struct {
		name      string
		photo     []string
		wantImage bool
	}{
		{"relative to input file", nil, true},
		{"flag overrides YAML", []string{"--photo", "missing.png"}, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			app, out, errOut := newTestApp(dir)
			outputDir := t.TempDir()
			dest := filepath.Join(outputDir, "result.pdf")
			args := []string{"gen", "--template=履歴書", "--output", dest, "--accent", "none"}
			args = append(args, tt.photo...)
			args = append(args, "--", input)
			if code := app.Run(args); code != 0 {
				t.Fatalf("exit %d, stderr %q", code, errOut)
			}
			wantErr := ""
			if !tt.wantImage {
				wantErr = fmt.Sprintf("warning: cannot read photo %q; using a placeholder\n", filepath.Join(dir, "missing.png"))
			}
			if errOut.String() != wantErr {
				t.Errorf("stderr = %q, want %q", errOut, wantErr)
			}
			data, err := fs.ReadFile(os.DirFS(outputDir), "result.pdf")
			if err != nil {
				t.Fatal(err)
			}
			if got := bytes.Contains(data, []byte("/Subtype /Image")); got != tt.wantImage {
				t.Errorf("PDF contains image = %v, want %v", got, tt.wantImage)
			}
			want := fmt.Sprintf("wrote %s (japanese-resume, %d bytes)\n", dest, len(data))
			if out.String() != want {
				t.Errorf("stdout = %q, want %q", out, want)
			}
		})
	}
}

func TestGenerateWriteError(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	writeSample(t, dir)
	app, out, errOut := newTestApp(dir)
	if code := app.Run([]string{"generate", "resume.yaml", "--output", "."}); code != 1 || out.Len() != 0 || !strings.HasPrefix(errOut.String(), "write .: ") {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, out, errOut)
	}
}
