package api

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"html"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"backend/config"
	"github.com/gofiber/fiber/v2"
	"github.com/microcosm-cc/bluemonday"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	gmhtml "github.com/yuin/goldmark/renderer/html"
	"gorm.io/gorm"
)

var sectionSources = map[string]string{
	"profile": "md/profile/profile.md", "about": "md/joinus.md", "course": "md/course.md", "teach": "md/revolution.md", "team": "md/team.md",
	"directions": "md/directions.md", "output": "md/results/output.md", "paper": "md/results/papers.md", "patent": "md/results/patents.md",
	"support-1": "md/situations/0.md", "support-2": "md/situations/1.md",
}
var publicationKey = regexp.MustCompile(`^(section/[a-z0-9-]+|(news|teacher|student|award)/[1-9][0-9]{0,18})$`)
var markdownImport = goldmark.New(goldmark.WithExtensions(extension.GFM), goldmark.WithRendererOptions(gmhtml.WithUnsafe()))
var cleanPolicy = func() *bluemonday.Policy {
	p := bluemonday.NewPolicy()
	p.AllowElements("p", "div", "span", "br", "hr", "h1", "h2", "h3", "h4", "h5", "h6", "strong", "em", "b", "i", "u", "s", "sup", "sub", "ul", "ol", "li", "blockquote", "pre", "code", "figure", "figcaption", "table", "thead", "tbody", "tr", "td", "th", "a", "img")
	p.AllowAttrs("href", "title").OnElements("a")
	p.AllowAttrs("src", "alt", "title").OnElements("img")
	p.AllowAttrs("id").Matching(regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)).OnElements("h1", "h2", "h3", "h4", "div", "span")
	p.AllowRelativeURLs(true)
	p.AllowURLSchemes("http", "https", "mailto")
	p.RequireParseableURLs(true)
	return p
}()

func sanitizeBody(s string) string {
	return cleanPolicy.Sanitize(strings.ReplaceAll(s, "https://icit.bjtu.edu.cn/backend/public/", "/backend/public/"))
}
func markdownBody(data []byte) (string, error) {
	var out bytes.Buffer
	if err := markdownImport.Convert(data, &out); err != nil {
		return "", err
	}
	return sanitizeBody(out.String()), nil
}

type publication struct {
	ContentKey string `json:"key"`
	BodyHTML   string `gorm:"column:body_html" json:"html"`
	Revision   int64  `json:"revision"`
}

func readBody(key string) (publication, error) {
	row := publication{ContentKey: key}
	err := config.DB.Table("visint_publications").Where("content_key=?", key).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		err = nil
	}
	return row, err
}
func ReadPublication(c *fiber.Ctx) error {
	key := c.Query("key")
	if !publicationKey.MatchString(key) {
		return c.SendStatus(400)
	}
	ok, err := publishedOwner(key)
	if err != nil {
		return c.SendStatus(500)
	}
	if !ok {
		return c.SendStatus(404)
	}
	row, err := readBody(key)
	if err != nil {
		return c.SendStatus(500)
	}
	return c.JSON(row)
}
func publishedOwner(key string) (bool, error) {
	kind, id, _ := strings.Cut(key, "/")
	if kind == "section" {
		_, ok := sectionSources[id]
		return ok, nil
	}
	table := map[string]string{"news": "news", "student": "students", "teacher": "teachers", "award": "awards"}[kind]
	if table == "" {
		return false, nil
	}
	var n int64
	err := config.DB.Table(table).Where("id=? AND deleted_at IS NULL", id).Count(&n).Error
	return n == 1, err
}
func storeBody(db *gorm.DB, key, body string) error {
	return db.Exec(`INSERT INTO visint_publications(content_key,body_html) VALUES(?,?) ON CONFLICT(content_key) DO UPDATE SET body_html=EXCLUDED.body_html WHERE visint_publications.body_html IS DISTINCT FROM EXCLUDED.body_html`, key, body).Error
}
func PublishBody(c *fiber.Ctx) error {
	var in publication
	if err := c.BodyParser(&in); err != nil || !publicationKey.MatchString(in.ContentKey) || len(in.BodyHTML) > maxMarkdownBytes {
		return c.SendStatus(400)
	}
	body := sanitizeBody(in.BodyHTML)
	ok, err := publishedOwner(in.ContentKey)
	if err != nil {
		return c.SendStatus(500)
	}
	if !ok {
		return c.SendStatus(404)
	}
	if strings.TrimSpace(body) == "" {
		return c.Status(400).SendString("正文不能为空")
	}
	var r *gorm.DB
	if in.Revision == 0 {
		r = config.DB.Exec("INSERT INTO visint_publications(content_key,body_html) VALUES(?,?) ON CONFLICT DO NOTHING", in.ContentKey, body)
	} else {
		r = config.DB.Exec("UPDATE visint_publications SET body_html=? WHERE content_key=? AND revision=?", body, in.ContentKey, in.Revision)
	}
	if r.Error != nil {
		return c.SendStatus(500)
	}
	if r.RowsAffected != 1 {
		return c.Status(409).SendString("正文已有更新，请保留本地内容并重新载入")
	}
	return c.JSON(fiber.Map{"revision": in.Revision + 1})
}
func convertFile(path string) (string, error) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".md", ".txt":
		b, e := os.ReadFile(path)
		if e != nil {
			return "", e
		}
		return markdownBody(b)
	case ".docx":
		return docxBody(path)
	case ".pdf":
		ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
		defer cancel()
		tmp, e := os.CreateTemp("", "visint-text-*")
		if e != nil {
			return "", e
		}
		name := tmp.Name()
		tmp.Close()
		defer os.Remove(name)
		if e = exec.CommandContext(ctx, "pdftotext", "-enc", "UTF-8", path, name).Run(); e != nil {
			return "", e
		}
		st, e := os.Stat(name)
		if e != nil || st.Size() > int64(maxMarkdownBytes) {
			return "", errors.New("PDF 提取正文过大")
		}
		b, e := os.ReadFile(name)
		if e != nil {
			return "", e
		}
		text := strings.TrimSpace(string(b))
		if text == "" {
			return "", errors.New("PDF 无可提取文本，请提供可复制的文本或 DOCX")
		}
		return sanitizeBody("<p>" + strings.ReplaceAll(html.EscapeString(text), "\n\n", "</p><p>") + "</p>"), nil
	}
	return "", errors.New("不支持的来源格式")
}

// Run only against a staged copy first. Never overwrite editor changes on re-run.
func ImportPublications() error {
	sources := map[string]string{}
	for k, v := range sectionSources {
		sources["section/"+k] = v
	}
	for kind, table := range map[string]string{"teacher": "teachers", "student": "students", "award": "awards", "news": "news"} {
		var rows []struct {
			ID    uint
			MdURL string `gorm:"column:md_url"`
		}
		if err := config.DB.Table(table).Select("id,md_url").Where("deleted_at IS NULL").Find(&rows).Error; err != nil {
			return err
		}
		for _, r := range rows {
			sources[fmt.Sprintf("%s/%d", kind, r.ID)] = r.MdURL
		}
	}
	n, empty := 0, 0
	for key, src := range sources {
		if src == "" {
			empty++
			continue
		}
		p, err := resolvePublicPath(src)
		if err != nil {
			return fmt.Errorf("%s: %w", key, err)
		}
		body, err := convertFile(p)
		if err != nil {
			return fmt.Errorf("%s: %w", key, err)
		}
		if err = config.DB.Exec("INSERT INTO visint_publications(content_key,body_html) VALUES(?,?) ON CONFLICT DO NOTHING", key, body).Error; err != nil {
			return err
		}
		n++
	}
	fmt.Printf("verified %d sources; %d records without source\n", n, empty)
	return nil
}
