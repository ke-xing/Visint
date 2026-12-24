package api

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestMain(m *testing.M) {
	_ = os.Setenv(adminSessionSecret, strings.Repeat("test-session-secret-", 3))
	_ = os.Setenv("ADMIN_USERNAME", "admin")
	_ = os.Setenv("ADMIN_PASSWORD", "test-admin-password")
	os.Exit(m.Run())
}

func TestLoginIssuesSignedSession(t *testing.T) {
	app := fiber.New()
	app.Post("/backend/admin/login", Login)

	request := httptest.NewRequest(
		"POST",
		"/backend/admin/login",
		bytes.NewBufferString(`{"username":"admin","password":"test-admin-password"}`),
	)
	request.Header.Set("Content-Type", "application/json")
	response, err := app.Test(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()

	if response.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200, got %d", response.StatusCode)
	}
	cookies := response.Cookies()
	if len(cookies) != 1 || cookies[0].Name != adminSessionCookie || !cookies[0].HttpOnly {
		t.Fatalf("expected one HttpOnly admin cookie, got %#v", cookies)
	}

	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	var result struct {
		AccessToken string `json:"accessToken"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		t.Fatal(err)
	}
	if !verifyAdminToken(result.AccessToken) {
		t.Fatal("login returned an invalid access token")
	}
}

func TestLoginRejectsInvalidCredentials(t *testing.T) {
	app := fiber.New()
	app.Post("/backend/admin/login", Login)

	request := httptest.NewRequest(
		"POST",
		"/backend/admin/login",
		bytes.NewBufferString(`{"username":"admin","password":"wrong"}`),
	)
	request.Header.Set("Content-Type", "application/json")
	response, err := app.Test(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()

	if response.StatusCode != fiber.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", response.StatusCode)
	}
}

func TestAnonymousWriteRequestsAreRejected(t *testing.T) {
	app := fiber.New()
	SetupRoutes(app)

	tests := []struct {
		method string
		path   string
	}{
		{"POST", "/backend/addnews"},
		{"POST", "/backend/addaward"},
		{"POST", "/backend/addteacher"},
		{"POST", "/backend/addstudent"},
		{"POST", "/backend/addteachaward"},
		{"POST", "/backend/addgraduas"},
		{"POST", "/backend/addcomposition"},
		{"POST", "/backend/addproject"},
		{"POST", "/backend/admin/editnews"},
		{"POST", "/backend/admin/editteacher"},
		{"POST", "/backend/admin/editstudent"},
		{"POST", "/backend/admin/editaward"},
		{"POST", "/backend/admin/editproject"},
		{"POST", "/backend/admin/editcomposition"},
		{"POST", "/backend/admin/editteachaward"},
		{"POST", "/backend/admin/editgradua"},
		{"POST", "/backend/admin/profile/edit"},
		{"POST", "/backend/admin/index/upimg"},
		{"POST", "/backend/admin/index/changeavatar"},
		{"POST", "/backend/admin/docx"},
		{"GET", "/backend/admin/delnews"},
		{"GET", "/backend/admin/delteacher"},
		{"GET", "/backend/admin/delstudent"},
		{"GET", "/backend/admin/delaward"},
		{"GET", "/backend/admin/delproject"},
		{"GET", "/backend/admin/delcomposition"},
		{"GET", "/backend/admin/delteachaward"},
		{"GET", "/backend/admin/delgradua"},
		{"GET", "/backend/admin/index/delimg"},
		{"GET", "/backend/admin/mkdir"},
	}

	for _, test := range tests {
		t.Run(test.method+" "+test.path, func(t *testing.T) {
			request := httptest.NewRequest(test.method, test.path, nil)
			response, err := app.Test(request)
			if err != nil {
				t.Fatal(err)
			}
			defer response.Body.Close()
			if response.StatusCode != fiber.StatusUnauthorized {
				t.Fatalf("expected 401, got %d", response.StatusCode)
			}
		})
	}
}

func TestSignedSessionAuthorizesProtectedRoute(t *testing.T) {
	token, _, err := signAdminToken("admin")
	if err != nil {
		t.Fatal(err)
	}

	app := fiber.New()
	app.Use("/backend", RequireAdmin)
	app.Post("/backend/protected", func(c *fiber.Ctx) error {
		return c.SendStatus(fiber.StatusNoContent)
	})

	request := httptest.NewRequest("POST", "/backend/protected", nil)
	request.Header.Set(fiber.HeaderAuthorization, "Bearer "+token)
	response, err := app.Test(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()

	if response.StatusCode != fiber.StatusNoContent {
		t.Fatalf("expected 204, got %d", response.StatusCode)
	}
}

func TestResolvePublicPathRejectsTraversal(t *testing.T) {
	valid, err := resolvePublicPath("https://icit.bjtu.edu.cn/backend/public/md/teachers/example.md")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(valid) != "example.md" {
		t.Fatalf("unexpected resolved path: %s", valid)
	}

	for _, value := range []string{"", "../../etc/passwd", "/etc/passwd", "public/../../etc/passwd"} {
		if _, err := resolvePublicPath(value); err == nil {
			t.Fatalf("expected path %q to be rejected", value)
		}
	}
}
