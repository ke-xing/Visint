package api

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"path"
	"path/filepath"
	"strings"
)

// Parse only the document body and its referenced local raster media. Do not resolve
// external relationships, execute Office macros, or extract arbitrary ZIP paths.
func docxBody(filename string) (string, error) {
	z, err := zip.OpenReader(filename)
	if err != nil {
		return "", err
	}
	defer z.Close()
	parts := map[string]*zip.File{}
	for _, f := range z.File {
		parts[f.Name] = f
	}
	read := func(name string, limit uint64) ([]byte, error) {
		f := parts[name]
		if f == nil || f.UncompressedSize64 > limit {
			return nil, errors.New("缺少或过大的文档组件")
		}
		r, e := f.Open()
		if e != nil {
			return nil, e
		}
		defer r.Close()
		return io.ReadAll(io.LimitReader(r, int64(limit)+1))
	}
	type rel struct {
		ID     string `xml:"Id,attr"`
		Target string `xml:"Target,attr"`
		Mode   string `xml:"TargetMode,attr"`
	}
	var rels struct {
		Items []rel `xml:"Relationship"`
	}
	mapping := map[string]rel{}
	if parts["word/_rels/document.xml.rels"] != nil {
		data, e := read("word/_rels/document.xml.rels", 2*MiB)
		if e != nil {
			return "", e
		}
		if e = xml.Unmarshal(data, &rels); e != nil {
			return "", e
		}
		for _, r := range rels.Items {
			mapping[r.ID] = r
		}
	}
	doc, e := read("word/document.xml", 16*MiB)
	if e != nil {
		return "", e
	}
	dec := xml.NewDecoder(bytes.NewReader(doc))
	var out bytes.Buffer
	var stack []string
	body, text, bold, italic := false, false, false, false
	attr := func(t xml.StartElement, key string) string {
		for _, a := range t.Attr {
			if a.Name.Local == key {
				return a.Value
			}
		}
		return ""
	}
	for {
		token, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", err
		}
		switch t := token.(type) {
		case xml.StartElement:
			tag := ""
			if t.Name.Local == "body" {
				body = true
			}
			if body {
				switch t.Name.Local {
				case "p":
					tag = "p"
				case "tbl":
					tag = "table"
				case "tr":
					tag = "tr"
				case "tc":
					tag = "td"
				case "t":
					text = true
				case "r":
					bold = false
					italic = false
				case "b":
					bold = attr(t, "val") != "0"
				case "i":
					italic = attr(t, "val") != "0"
				case "br":
					out.WriteString("<br>")
				case "tab":
					out.WriteString(" ")
				case "hyperlink":
					if r := mapping[attr(t, "id")]; r.Mode == "External" {
						out.WriteString(`<a href="` + html.EscapeString(r.Target) + `">`)
						tag = "/a"
					}
				case "pStyle":
					style := strings.ToLower(attr(t, "val"))
					for level := 1; level <= 6; level++ {
						if style == fmt.Sprintf("heading%d", level) && bytes.HasSuffix(out.Bytes(), []byte("<p>")) {
							out.Truncate(out.Len() - 3)
							out.WriteString(fmt.Sprintf("<h%d>", level))
							for i := len(stack) - 1; i >= 0; i-- {
								if stack[i] == "p" {
									stack[i] = fmt.Sprintf("h%d", level)
									break
								}
							}
							break
						}
					}
				case "blip":
					r := mapping[attr(t, "embed")]
					part := path.Clean(path.Join("word", r.Target))
					if r.Mode == "External" || !strings.HasPrefix(part, "word/media/") {
						return "", errors.New("图片不是内嵌媒体")
					}
					data, e := read(part, 64*MiB)
					if e != nil {
						return "", e
					}
					ext := map[string]string{"image/png": ".png", "image/jpeg": ".jpg", "image/gif": ".gif", "image/webp": ".webp"}[http.DetectContentType(data)]
					if ext == "" {
						return "", errors.New("内嵌图片格式不受支持")
					}
					name := fmt.Sprintf("%x%s", sha256.Sum256(data), ext)
					if e = atomicSave(filepath.Join("public", "img", "published", name), bytes.NewReader(data)); e != nil {
						return "", e
					}
					out.WriteString(`<img alt="" src="/backend/public/img/published/` + name + `">`)
				}
			}
			if tag != "" && tag[0] != '/' {
				out.WriteString("<" + tag + ">")
			}
			stack = append(stack, tag)
		case xml.EndElement:
			tag := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if tag != "" {
				out.WriteString("</" + strings.TrimPrefix(tag, "/") + ">")
			}
			if t.Name.Local == "t" {
				text = false
			}
			if t.Name.Local == "body" {
				body = false
			}
		case xml.CharData:
			if text {
				s := html.EscapeString(string(t))
				if bold {
					s = "<strong>" + s + "</strong>"
				}
				if italic {
					s = "<em>" + s + "</em>"
				}
				out.WriteString(s)
			}
		}
	}
	return sanitizeBody(out.String()), nil
}
