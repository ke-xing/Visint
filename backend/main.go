package main

import (
	"backend/api"
	"backend/config"
	"backend/model"
	"crypto/tls"
	"net"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func main() {
	config.Connect()
	config.DB.AutoMigrate(&model.Teacher{}, &model.News{}, &model.Student{}, &model.Award{}, &model.Composition{}, &model.Gradua{}, &model.TeachAward{}, &model.Project{})
	app := fiber.New(fiber.Config{
		ProxyHeader:             fiber.HeaderXForwardedFor,
		EnableTrustedProxyCheck: true,
		TrustedProxies:          []string{"127.0.0.1", "::1"},
		EnableIPValidation:      true,
	})

	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins:     "https://59.64.5.189,http://localhost:3000,https://icit.bjtu.edu.cn", // 允许来自这个源的请求
		AllowMethods:     "GET, POST, PUT, DELETE",                                             // 允许的HTTP方法
		AllowHeaders:     "Origin, Content-Type, Content-Length, Accept, Authorization",
		ExposeHeaders:    "Content-Length",
		AllowCredentials: true,
	}))

	api.SetupRoutes(app)

	const (
		certFile = "/etc/letsencrypt/live/icit.bjtu.edu.cn/fullchain.pem"
		keyFile  = "/etc/letsencrypt/live/icit.bjtu.edu.cn/privkey.pem"
	)

	// 证书热重载：Let's Encrypt 自动续期替换文件后，无需重启即可生效
	reloader, err := newCertReloader(certFile, keyFile)
	if err != nil {
		panic(err)
	}

	ln, err := net.Listen("tcp", ":3001")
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
