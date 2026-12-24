package api

import (
	"errors"
	"net/url"
	"path"
	"path/filepath"
	"strings"
)

var errInvalidPublicPath = errors.New("invalid public path")

// resolvePublicPath turns either a public-relative path or an ICIT asset URL
// into a filesystem path while guaranteeing that it stays below ./public.
func resolvePublicPath(raw string) (string, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return "", errInvalidPublicPath
	}

	if parsed, err := url.Parse(value); err == nil && parsed.Scheme != "" {
		value = parsed.Path
	} else if index := strings.IndexAny(value, "?#"); index >= 0 {
		value = value[:index]
	}

	value = strings.ReplaceAll(value, "\\", "/")
	for _, segment := range strings.Split(value, "/") {
		if segment == ".." {
			return "", errInvalidPublicPath
		}
	}
	if index := strings.Index(value, "public/"); index >= 0 {
		value = value[index+len("public/"):]
	}
	if value == "" || strings.HasPrefix(value, "/") {
		return "", errInvalidPublicPath
	}

	clean := strings.TrimPrefix(path.Clean("/"+value), "/")
	if clean == "" || clean == "." {
		return "", errInvalidPublicPath
	}

	root, err := filepath.Abs("public")
	if err != nil {
		return "", err
	}
	target := filepath.Join(root, filepath.FromSlash(clean))
	relative, err := filepath.Rel(root, target)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", errInvalidPublicPath
	}
	return target, nil
}
