package api

import (
	"github.com/gofiber/fiber/v2"
	"path"
	"strings"
)

// Preserve the public response contract for all six legacy gallery routes.
func gallery(c *fiber.Ctx, folder string, names bool) error {
	urls, err := GetNewsImages("public/img/" + folder)
	if err != nil {
		return c.Status(500).SendString("无法读取图片目录")
	}
	if !names {
		return c.JSON(fiber.Map{"img_urls": urls})
	}
	rows := make([]fiber.Map, 0, len(urls))
	for _, url := range urls {
		name := path.Base(url)
		rows = append(rows, fiber.Map{"url": url, "des": strings.TrimSuffix(name, path.Ext(name))})
	}
	return c.JSON(rows)
}
func Index(c *fiber.Ctx) error       { return gallery(c, "index", false) }
func Profile(c *fiber.Ctx) error     { return gallery(c, "profile", false) }
func Team(c *fiber.Ctx) error        { return gallery(c, "team", true) }
func Situations1(c *fiber.Ctx) error { return gallery(c, "situations/imgs1", true) }
func Situations2(c *fiber.Ctx) error { return gallery(c, "situations/imgs2", true) }
func Situations3(c *fiber.Ctx) error { return gallery(c, "situations/imgs3", true) }
