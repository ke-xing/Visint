package api

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
)

const (
	adminSessionCookie = "visint_admin_session"
	adminSessionTTL    = 12 * time.Hour
	adminSessionSecret = "ADMIN_SESSION_SECRET"
)

type adminClaims struct {
	Subject   string `json:"sub"`
	IssuedAt  int64  `json:"iat"`
	ExpiresAt int64  `json:"exp"`
}

var (
	sessionSecretOnce    sync.Once
	sessionSecretKey     []byte
	sessionSecretErr     error
	adminCredentialsOnce sync.Once
	adminUsername        string
	adminPassword        string
	adminCredentialsErr  error
)

type adminCredentialsFile struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func configuredAdminCredentials() (string, string, error) {
	adminCredentialsOnce.Do(func() {
		username := os.Getenv("ADMIN_USERNAME")
		password := os.Getenv("ADMIN_PASSWORD")
		if username != "" || password != "" {
			if username == "" || len(password) < 12 {
				adminCredentialsErr = errors.New("ADMIN_USERNAME must be set and ADMIN_PASSWORD must contain at least 12 characters")
				return
			}
			adminUsername = username
			adminPassword = password
			return
		}

		credentialsPath := os.Getenv("ADMIN_CREDENTIALS_FILE")
		if credentialsPath == "" {
			credentialsPath = ".admin-credentials.json"
		}

		data, err := os.ReadFile(credentialsPath)
		if err == nil {
			var credentials adminCredentialsFile
			if json.Unmarshal(data, &credentials) != nil || credentials.Username == "" || len(credentials.Password) < 12 {
				adminCredentialsErr = errors.New("admin credentials file is invalid")
				return
			}
			adminUsername = credentials.Username
			adminPassword = credentials.Password
			return
		}
		if !errors.Is(err, os.ErrNotExist) {
			adminCredentialsErr = err
			return
		}

		passwordBytes := make([]byte, 24)
		if _, err := rand.Read(passwordBytes); err != nil {
			adminCredentialsErr = err
			return
		}
		credentials := adminCredentialsFile{
			Username: "admin",
			Password: base64.RawURLEncoding.EncodeToString(passwordBytes),
		}
		encoded, err := json.MarshalIndent(credentials, "", "  ")
		if err != nil {
			adminCredentialsErr = err
			return
		}
		if err := os.WriteFile(credentialsPath, append(encoded, '\n'), 0600); err != nil {
			adminCredentialsErr = err
			return
		}
		if err := os.Chmod(credentialsPath, 0600); err != nil {
			adminCredentialsErr = err
			return
		}
		adminUsername = credentials.Username
		adminPassword = credentials.Password
	})
	return adminUsername, adminPassword, adminCredentialsErr
}

func authorizedSubject(subject string) bool {
	expectedUsername, _, err := configuredAdminCredentials()
	if err != nil {
		return false
	}
	return constantTimeEqual(subject, expectedUsername)
}

func constantTimeEqual(left, right string) bool {
	leftHash := sha256.Sum256([]byte(left))
	rightHash := sha256.Sum256([]byte(right))
	return subtle.ConstantTimeCompare(leftHash[:], rightHash[:]) == 1
}

func loadSessionSecret() ([]byte, error) {
	sessionSecretOnce.Do(func() {
		if value := os.Getenv(adminSessionSecret); value != "" {
			if len(value) < 32 {
				sessionSecretErr = errors.New("ADMIN_SESSION_SECRET must contain at least 32 characters")
				return
			}
			sessionSecretKey = []byte(value)
			return
		}

		secretPath := os.Getenv("ADMIN_SESSION_SECRET_FILE")
		if secretPath == "" {
			secretPath = ".admin-session-secret"
		}

		encoded, err := os.ReadFile(secretPath)
		if err == nil {
			key, decodeErr := hex.DecodeString(strings.TrimSpace(string(encoded)))
			if decodeErr != nil || len(key) < 32 {
				sessionSecretErr = errors.New("admin session secret file is invalid")
				return
			}
			sessionSecretKey = key
			return
		}
		if !errors.Is(err, os.ErrNotExist) {
			sessionSecretErr = err
			return
		}

		key := make([]byte, 32)
		if _, err := rand.Read(key); err != nil {
			sessionSecretErr = err
			return
		}
		if err := os.WriteFile(secretPath, []byte(hex.EncodeToString(key)+"\n"), 0600); err != nil {
			sessionSecretErr = err
			return
		}
		if err := os.Chmod(secretPath, 0600); err != nil {
			sessionSecretErr = err
			return
		}
		sessionSecretKey = key
	})
	return sessionSecretKey, sessionSecretErr
}

func signAdminToken(subject string) (string, time.Time, error) {
	key, err := loadSessionSecret()
	if err != nil {
		return "", time.Time{}, err
	}

	now := time.Now()
	expiresAt := now.Add(adminSessionTTL)
	payload, err := json.Marshal(adminClaims{
		Subject:   subject,
		IssuedAt:  now.Unix(),
		ExpiresAt: expiresAt.Unix(),
	})
	if err != nil {
		return "", time.Time{}, err
	}

	encodedPayload := base64.RawURLEncoding.EncodeToString(payload)
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte(encodedPayload))
	signature := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return encodedPayload + "." + signature, expiresAt, nil
}

func verifyAdminToken(token string) bool {
	key, err := loadSessionSecret()
	if err != nil {
		return false
	}
	parts := strings.Split(token, ".")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return false
	}

	signature, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte(parts[0]))
	if !hmac.Equal(signature, mac.Sum(nil)) {
		return false
	}

	payload, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return false
	}
	var claims adminClaims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return false
	}

	now := time.Now().Unix()
	if claims.Subject == "" || claims.ExpiresAt <= now || claims.IssuedAt > now+300 {
		return false
	}
	return authorizedSubject(claims.Subject)
}

func requestAdminToken(c *fiber.Ctx) string {
	authorization := strings.TrimSpace(c.Get(fiber.HeaderAuthorization))
	if len(authorization) > 7 && strings.EqualFold(authorization[:7], "Bearer ") {
		return strings.TrimSpace(authorization[7:])
	}
	return c.Cookies(adminSessionCookie)
}

// RequireAdmin rejects anonymous requests before they reach any mutating handler.
func RequireAdmin(c *fiber.Ctx) error {
	if verifyAdminToken(requestAdminToken(c)) {
		return c.Next()
	}
	return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
		"error": "authentication required",
	})
}
