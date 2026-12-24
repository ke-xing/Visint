package main

import (
	"backend/api"
	"backend/config"
	"backend/migrations"
	"crypto/tls"
	"net"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func main() {
	config.Connect()
	if len(os.Args) > 1 {
		if len(os.Args) == 2 && os.Args[1] == "import-content" {
			if err := api.ImportPublications(); err != nil {
				panic(err)
			}
			return
		}
		if len(os.Args) != 2 || os.Args[1] != "migrate" {
			panic("usage: backend [migrate]")
		}
		if err := migrations.Apply(config.DB); err != nil {
			panic(err)
		}
		return
	}
	if err := migrations.Check(config.DB); err != nil {
		panic(err)
	}
	app := fiber.New(fiber.Config{
		BodyLimit:   api.BodyLimit(),
		ReadTimeout: 10 * time.Minute, WriteTimeout: 2 * time.Minute, IdleTimeout: 60 * time.Second,
		ProxyHeader:             fiber.HeaderXForwardedFor,
		EnableTrustedProxyCheck: true,
		TrustedProxies:          []string{"127.0.0.1", "::1"},
		EnableIPValidation:      true,
	})

	app.Use(logger.New(logger.Config{Format: "${time} ${method} ${path} ${status} ${latency}\n"}))

	api.SetupRoutes(app)

	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = "127.0.0.1:3001"
	}
	certFile, keyFile := os.Getenv("TLS_CERT_FILE"), os.Getenv("TLS_KEY_FILE")
	if certFile == "" && keyFile == "" {
		host, _, err := net.SplitHostPort(addr)
		if err != nil || !net.ParseIP(host).IsLoopback() {
			panic("HTTP listener must be loopback; configure TLS otherwise")
		}
		if err := app.Listen(addr); err != nil {
			panic(err)
		}
		return
	}

	// 证书热重载：Let's Encrypt 自动续期替换文件后，无需重启即可生效
	reloader, err := newCertReloader(certFile, keyFile)
	if err != nil {
		panic(err)
	}

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		panic(err)
	}

	tlsLn := tls.NewListener(ln, &tls.Config{
		GetCertificate: reloader.GetCertificate,
		MinVersion:     tls.VersionTLS12,
	})

	if err := app.Listener(tlsLn); err != nil {
		panic(err)
	}
}
