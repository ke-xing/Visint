package api

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
)

const MiB = 1 << 20

func limitMiB(key string, fallback, ceiling int) int {
	s := os.Getenv(key)
	if s == "" {
		return fallback * MiB
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 1 || n > ceiling {
		panic(fmt.Sprintf("%s must be 1..%d MiB", key, ceiling))
	}
	return n * MiB
}

var (
	maxImageBytes       = limitMiB("IMAGE_LIMIT_MIB", 64, 256)
	maxDocxBytes        = limitMiB("DOCUMENT_LIMIT_MIB", 128, 512)
	maxMarkdownBytes    = limitMiB("TEXT_LIMIT_MIB", 8, 32)
	maxTextContentBytes = maxMarkdownBytes
)

func BodyLimit() int { return max(maxImageBytes, maxDocxBytes, 2*maxMarkdownBytes) + MiB }
func UploadPolicy(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"imageBytes": maxImageBytes, "documentBytes": maxDocxBytes, "textBytes": maxMarkdownBytes,
		"images": []string{".jpg", ".jpeg", ".png", ".gif", ".webp"}, "documents": []string{".docx", ".pdf"}})
}

// Stage and validate before replacement: interrupted or invalid edits keep the old file.
func atomicSave(path string, data io.Reader) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0750); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".visint-stage-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	if _, err = io.Copy(f, data); err != nil {
		return err
	}
	if err = f.Sync(); err != nil {
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

func saveMedia(c *fiber.Ctx, file *multipart.FileHeader, path string, limit int) error {
	if file.Size <= 0 || file.Size > int64(limit) {
		return c.Status(413).SendString(fmt.Sprintf("文件为空或超过 %d MiB", limit/MiB))
	}
	src, err := file.Open()
	if err != nil {
		return c.SendStatus(400)
	}
	defer src.Close()
	header := make([]byte, 512)
	n, err := io.ReadFull(src, header)
	if err != nil && err != io.ErrUnexpectedEOF {
		return c.SendStatus(400)
	}
	header = header[:n]
	ext := strings.ToLower(filepath.Ext(path))
	mime := http.DetectContentType(header)
	expect := map[string]string{".png": "image/png", ".jpeg": "image/jpeg", ".jpg": "image/jpeg", ".gif": "image/gif", ".webp": "image/webp", ".pdf": "application/pdf"}
	if ext == ".docx" {
		z, err := zip.NewReader(src, file.Size)
		ok := map[string]bool{}
		var total uint64
		if err != nil || len(z.File) > 10000 {
			return c.Status(400).SendString("不是有效的 DOCX 文档")
		}
		for _, v := range z.File {
			if v.UncompressedSize64 > 512*MiB-total {
				return c.Status(400).SendString("DOCX 解压后过大")
			}
			total += v.UncompressedSize64
			ok[v.Name] = true
		}
		if !ok["word/document.xml"] || !ok["[Content_Types].xml"] {
			return c.Status(400).SendString("DOCX 缺少文档内容")
		}
	} else if expect[ext] != mime || (ext == ".pdf" && !bytes.HasPrefix(header, []byte("%PDF-"))) {
		return c.Status(400).SendString("文件实际格式与目标扩展名不一致，请转换格式或更改目标路径")
	}
	if _, err = src.Seek(0, io.SeekStart); err != nil {
		return c.SendStatus(400)
	}
	if err = atomicSave(path, src); err != nil {
		return c.Status(500).SendString("未能保存文件，原文件未替换")
	}
	return c.SendString("保存成功")
}
