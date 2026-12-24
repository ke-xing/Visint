package api

import (
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
)

const (
	maxURLLength = 255
)

func newWriteLimiter() fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        30,
		Expiration: time.Minute,
		KeyGenerator: func(c *fiber.Ctx) string {
			return "authenticated-admin-writes"
		},
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error": "too many write requests; try again later",
			})
		},
	})
}

func validationError(message string) error {
	return errors.New(message)
}

func requiredText(value, field string, maxRunes int) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", validationError(field + "不能为空")
	}
	if utf8.RuneCountInString(value) > maxRunes {
		return "", validationError(fmt.Sprintf("%s不能超过%d个字符", field, maxRunes))
	}
	for _, r := range value {
		if unicode.IsControl(r) && r != '\n' && r != '\r' && r != '\t' {
			return "", validationError(field + "包含非法控制字符")
		}
	}
	return value, nil
}

func optionalText(value, field string, maxRunes int) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", nil
	}
	return requiredText(value, field, maxRunes)
}

func requiredContent(value, field string, maxBytes int) (string, error) {
	if !utf8.ValidString(value) {
		return "", validationError(field + "不是有效的UTF-8文本")
	}
	if strings.TrimSpace(value) == "" {
		return "", validationError(field + "不能为空")
	}
	if len(value) > maxBytes {
		return "", validationError(fmt.Sprintf("%s超过大小限制", field))
	}
	return value, nil
}

func validateHTTPURL(value, field string, required bool) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		if required {
			return "", validationError(field + "不能为空")
		}
		return "", nil
	}
	if len(value) > maxURLLength {
		return "", validationError(field + "过长")
	}
	parsed, err := url.ParseRequestURI(value)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.User != nil {
		return "", validationError(field + "必须是有效的HTTP或HTTPS地址")
	}
	return value, nil
}

func validateBJTUURL(value, field string, required bool) (string, error) {
	value, err := validateHTTPURL(value, field, required)
	if err != nil || value == "" {
		return value, err
	}
	parsed, _ := url.Parse(value)
	host := strings.TrimSuffix(strings.ToLower(parsed.Hostname()), ".")
	if host != "bjtu.edu.cn" && !strings.HasSuffix(host, ".bjtu.edu.cn") {
		return "", validationError(field + "仅允许北京交通大学域名")
	}
	return value, nil
}

func validatePublicImageURL(value, field string, required bool) (string, error) {
	if strings.HasPrefix(value, "/backend/public/img/") {
		return validatePublicImagePath(value, field)
	}
	value, err := validateHTTPURL(value, field, required)
	if err != nil || value == "" {
		return value, err
	}
	parsed, _ := url.Parse(value)
	if !strings.EqualFold(parsed.Hostname(), "icit.bjtu.edu.cn") {
		return "", validationError(field + "必须使用站点图片域名")
	}
	extension := strings.ToLower(filepath.Ext(parsed.Path))
	switch extension {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp":
		return value, nil
	default:
		return "", validationError(field + "必须是PNG、JPEG、GIF或WebP图片")
	}
}

func validatePublicAssetPath(value, field string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", validationError(field + "不能为空")
	}
	if len(value) > 255 {
		return "", validationError(field + "过长")
	}
	if parsed, parseErr := url.Parse(value); parseErr == nil && parsed.Scheme != "" {
		if !strings.EqualFold(parsed.Hostname(), "icit.bjtu.edu.cn") {
			return "", validationError(field + "必须使用站点资源域名")
		}
	}
	if _, err := resolvePublicPath(value); err != nil {
		return "", validationError(field + "无效")
	}
	extension := strings.ToLower(filepath.Ext(strings.SplitN(value, "?", 2)[0]))
	if extension != ".md" && extension != ".docx" && extension != ".pdf" {
		return "", validationError(field + "必须指向Markdown、PDF或DOCX文件")
	}
	return value, nil
}

func validatePublicImagePath(value, field string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", validationError(field + "不能为空")
	}
	if len(value) > maxURLLength {
		return "", validationError(field + "过长")
	}
	if _, err := resolvePublicPath(value); err != nil {
		return "", validationError(field + "无效")
	}
	extension := strings.ToLower(filepath.Ext(strings.SplitN(value, "?", 2)[0]))
	switch extension {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp":
		return value, nil
	default:
		return "", validationError(field + "必须是PNG、JPEG、GIF或WebP图片")
	}
}

func validateImageFilename(filename string) error {
	if filename == "" || filename != filepath.Base(filename) || len(filename) > 255 {
		return validationError("图片文件名无效")
	}
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp":
		return nil
	default:
		return validationError("仅支持PNG、JPEG、GIF或WebP图片")
	}
}

func validateDocxFilename(filename string) error {
	if filename == "" || filename != filepath.Base(filename) || len(filename) > 255 ||
		(strings.ToLower(filepath.Ext(filename)) != ".docx" && strings.ToLower(filepath.Ext(filename)) != ".pdf") {
		return validationError("请上传 DOCX 或 PDF")
	}
	return nil
}

func queryRecordID(c *fiber.Ctx) (uint, error) {
	raw := strings.TrimSpace(c.Params("id"))
	if raw == "" {
		return 0, validationError("记录ID不能为空")
	}
	id, err := strconv.ParseUint(raw, 10, 32)
	if err != nil || id == 0 {
		return 0, validationError("记录ID无效")
	}
	return uint(id), nil
}

func validatePublicFolder(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", validationError("图片目录不能为空")
	}
	if len(value) > 255 || strings.HasPrefix(strings.ReplaceAll(value, "\\", "/"), "/") {
		return "", validationError("图片目录无效")
	}
	if _, err := resolvePublicPath(value); err != nil {
		return "", validationError("图片目录无效")
	}
	return value, nil
}

func validateRank(rank int) error {
	if rank < 0 || rank > 1000 {
		return validationError("排序值必须在0到1000之间")
	}
	return nil
}

func validateRecordID(id int64) error {
	if id <= 0 {
		return validationError("记录ID无效")
	}
	return nil
}

func validateStudentCategory(category string) (string, error) {
	switch category {
	case "phd", "master", "undergraduate":
		return category, nil
	default:
		return "", validationError("学生类别必须是phd、master或undergraduate")
	}
}

func validateGraduaCategory(category string) (string, error) {
	switch category {
	case "博士", "硕士":
		return category, nil
	default:
		return "", validationError("毕业生类别必须是博士或硕士")
	}
}

func validateYear(year int) error {
	if year < 1900 || year > 2100 {
		return validationError("年份必须在1900到2100之间")
	}
	return nil
}

func validatePublishedAt(value string) (time.Time, error) {
	publishedAt, err := time.Parse(time.RFC3339, strings.TrimSpace(value))
	if err != nil {
		return time.Time{}, validationError("发布时间必须是RFC3339格式")
	}
	if publishedAt.Year() < 1900 || publishedAt.Year() > 2100 {
		return time.Time{}, validationError("发布时间年份无效")
	}
	return publishedAt, nil
}

func badValidation(c *fiber.Ctx, err error) error {
	return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
		"error": err.Error(),
	})
}

func consistentRecordID(c *fiber.Ctx) error {
	id, err := queryRecordID(c)
	if err != nil {
		return badValidation(c, err)
	}
	var body struct {
		ID uint `json:"id"`
	}
	if err := c.BodyParser(&body); err != nil || id != body.ID {
		return c.Status(400).SendString("记录编号不一致")
	}
	return c.Next()
}
