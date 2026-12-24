package api

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDOCXToNativeHTML(t *testing.T) {
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err = os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(old)
	var archive bytes.Buffer
	z := zip.NewWriter(&archive)
	parts := map[string]string{
		"word/document.xml":            `<document><body><p><pPr><pStyle val="Heading2"/></pPr><r><t>新闻标题</t></r></p><tbl><tr><tc><p><r><b/><t>测试表格</t></r></p></tc></tr></tbl><p><drawing><blip embed="r1"/></drawing></p></body></document>`,
		"word/_rels/document.xml.rels": `<Relationships><Relationship Id="r1" Target="media/photo.png"/></Relationships>`,
		"word/media/photo.png":         "\x89PNG\r\n\x1a\nfixture",
	}
	for k, v := range parts {
		w, e := z.Create(k)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = w.Write([]byte(v)); e != nil {
			t.Fatal(e)
		}
	}
	if err = z.Close(); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "sample.docx")
	if err = os.WriteFile(p, archive.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	body, err := docxBody(p)
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"<h2>新闻标题</h2>", "<table>", "<strong>测试表格</strong>", `src="/backend/public/img/published/`} {
		if !strings.Contains(body, part) {
			t.Fatalf("missing %s: %s", part, body)
		}
	}
	matches, _ := filepath.Glob("public/img/published/*.png")
	if len(matches) != 1 {
		t.Fatal("expected one extracted image")
	}
}
func TestEditorialAllowlist(t *testing.T) {
	body, e := markdownBody([]byte("## 小标题\n\n|阶段|状态|\n|---|---|\n|导入|已完成|\n\n**文字**"))
	if e != nil {
		t.Fatal(e)
	}
	for _, tag := range []string{"<h2>", "<table>", "<strong>"} {
		if !strings.Contains(body, tag) {
			t.Fatal(body)
		}
	}
	// Unrecognised application-specific tags must not become markup on public pages.
	if s := sanitizeBody("<p custom-state=\"private\">文本</p><widget>内容</widget>"); strings.Contains(s, "custom-state") || strings.Contains(s, "<widget") {
		t.Fatal(s)
	}
}
