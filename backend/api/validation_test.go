package api

import (
	"bytes"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestRequiredTextValidation(t *testing.T) {
	if _, err := requiredText("   ", "标题", 10); err == nil {
		t.Fatal("expected blank text to be rejected")
	}
	if _, err := requiredText(strings.Repeat("a", 11), "标题", 10); err == nil {
		t.Fatal("expected overlong text to be rejected")
	}
	if _, err := requiredText("abc\x00", "标题", 10); err == nil {
		t.Fatal("expected control characters to be rejected")
	}
	if value, err := requiredText("  正常标题  ", "标题", 10); err != nil || value != "正常标题" {
		t.Fatalf("unexpected normalized value %q: %v", value, err)
	}
}

func TestURLValidation(t *testing.T) {
	for _, value := range []string{
		"javascript:alert(1)",
		"https://user:password@example.com",
		"/relative/path",
		"ftp://example.com/file",
	} {
		if _, err := validateHTTPURL(value, "链接", true); err == nil {
			t.Fatalf("expected URL %q to be rejected", value)
		}
	}
	if _, err := validateHTTPURL("https://faculty.bjtu.edu.cn/7950/", "链接", true); err != nil {
		t.Fatal(err)
	}
	if _, err := validateBJTUURL("https://faculty.bjtu.edu.cn/7950/", "链接", true); err != nil {
		t.Fatal(err)
	}
	if _, err := validateBJTUURL("https://example.com/phishing", "链接", true); err == nil {
		t.Fatal("expected non-BJTU link to be rejected")
	}
	if _, err := validatePublicImageURL("https://icit.bjtu.edu.cn/backend/public/img/teachers/example.png", "图片", true); err != nil {
		t.Fatal(err)
	}
	if _, err := validatePublicImageURL("https://example.com/image.png", "图片", true); err == nil {
		t.Fatal("expected external image to be rejected")
	}
}

func TestAssetPathValidation(t *testing.T) {
	if _, err := validatePublicAssetPath("public/md/teachers/example.md", "文档"); err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{
		"../example.md",
		"public/md/teachers/example.html",
		"/etc/passwd",
	} {
		if _, err := validatePublicAssetPath(value, "文档"); err == nil {
			t.Fatalf("expected asset path %q to be rejected", value)
		}
	}
}

func TestCreateHandlersRejectMissingFieldsBeforeDatabaseAccess(t *testing.T) {
	app := fiber.New()
	app.Post("/addnews", CreateNews)
	app.Post("/addteacher", CreateTeacher)

	tests := []struct {
		path string
		body string
	}{
		{"/addnews", `{}`},
		{"/addteacher", `{}`},
	}
	for _, test := range tests {
		request := httptest.NewRequest("POST", test.path, bytes.NewBufferString(test.body))
		request.Header.Set("Content-Type", "application/json")
		response, err := app.Test(request)
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		if response.StatusCode != fiber.StatusBadRequest {
			t.Fatalf("%s: expected 400, got %d", test.path, response.StatusCode)
		}
	}
}

func TestAuthenticatedWritesAreRateLimited(t *testing.T) {
	token, _, err := signAdminToken("admin")
	if err != nil {
		t.Fatal(err)
	}

	app := fiber.New()
	app.Use("/backend", RequireAdmin)
	writes := app.Group("/backend", newWriteLimiter())
	writes.Post("/probe", func(c *fiber.Ctx) error {
		return c.SendStatus(fiber.StatusNoContent)
	})

	for index := 1; index <= 31; index++ {
		request := httptest.NewRequest("POST", "/backend/probe", nil)
		request.Header.Set(fiber.HeaderAuthorization, "Bearer "+token)
		response, err := app.Test(request)
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()

		expected := fiber.StatusNoContent
		if index == 31 {
			expected = fiber.StatusTooManyRequests
		}
		if response.StatusCode != expected {
			t.Fatalf("request %d: expected %d, got %d", index, expected, response.StatusCode)
		}
	}
}
