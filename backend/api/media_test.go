package api

import (
	"bytes"
	"errors"
	"github.com/gofiber/fiber/v2"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"testing/iotest"
)

func TestAtomicSavePreservesExistingFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "notes.md")
	if err := atomicSave(p, bytes.NewBufferString("之前")); err != nil {
		t.Fatal(err)
	}
	if err := atomicSave(p, iotest.ErrReader(errors.New("interrupted"))); err == nil {
		t.Fatal("expected failed replacement")
	}
	got, err := os.ReadFile(p)
	if err != nil || string(got) != "之前" {
		t.Fatal("lost original", err)
	}
}
func TestUploadPolicyAndMultipart(t *testing.T) {
	dir := t.TempDir()
	app := fiber.New(fiber.Config{BodyLimit: BodyLimit()})
	app.Post("/upload", func(c *fiber.Ctx) error {
		f, e := c.FormFile("file")
		if e != nil {
			return e
		}
		return saveMedia(c, f, filepath.Join(dir, "公开资料.pdf"), maxDocxBytes)
	})
	for _, sample := range []struct {
		content []byte
		status  int
	}{
		{append([]byte("%PDF-1.4\n"), bytes.Repeat([]byte(" "), 5*MiB)...), 200},
		{[]byte("not a PDF file"), 400},
	} {
		var buf bytes.Buffer
		w := multipart.NewWriter(&buf)
		part, err := w.CreateFormFile("file", "公开资料.pdf")
		if err != nil {
			t.Fatal(err)
		}
		part.Write(sample.content)
		w.Close()
		req := httptest.NewRequest("POST", "/upload", &buf)
		req.Header.Set("Content-Type", w.FormDataContentType())
		res, err := app.Test(req, -1)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != sample.status {
			t.Fatalf("expected %d got %d", sample.status, res.StatusCode)
		}
	}
}
