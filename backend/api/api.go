package api

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
)

func SetupRoutes(app *fiber.App) {
	// Public frontend reads and assets.
	app.Static("/backend/public", "./public")
	app.Get("/backend/teachers", GetTeachers)
	app.Get("/backend/students", GetStudents)
	app.Get("/backend/news", GetNews)
	app.Get("/backend/awards", GetAwards)
	app.Get("/backend/teachawards", GetTeachAwards)
	// app.Get("/appheader", AppHeader)
	app.Get("/backend/index", Index)
	app.Get("/backend/profile", Profile)
	app.Get("/backend/team", Team)
	app.Get("/backend/getnewsbyid", GetNewsById)
	app.Get("/backend/gradua", GetGraduas)
	app.Get("/backend/composition", GetComposition)
	app.Get("/backend/project", GetProject)
	app.Get("/backend/cultivate/situations/imgs1", Situations1)
	app.Get("/backend/cultivate/situations/imgs2", Situations2)
	app.Get("/backend/cultivate/situations/imgs3", Situations3)

	// Login must remain public, but is rate-limited to slow credential attacks.
	app.Post("/backend/admin/login", limiter.New(limiter.Config{
		Max:                    5,
		Expiration:             time.Minute,
		SkipSuccessfulRequests: true,
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error": "too many login attempts; try again later",
			})
		},
	}), Login)

	// Every route registered below requires a valid admin session. This includes
	// legacy add-* endpoints because the old admin UI calls them directly.
	app.Use("/backend", RequireAdmin)

	// Authenticated writes are limited independently from login attempts. This
	// prevents an administrator credential or session from being used for bulk
	// content flooding without imposing a process-wide lockout.
	adminWrites := app.Group("/backend", newWriteLimiter())
	adminWrites.Post("/admin/index/upimg", UploadIndex)
	adminWrites.Post("/admin/profile/edit", EditProfile)
	adminWrites.Post("/admin/index/changeavatar", ChangeAvatar)
	adminWrites.Post("/admin/editteacher", EditTeacher)
	adminWrites.Post("/admin/editstudent", EditStudent)
	adminWrites.Post("/admin/editgradua", EditGradua)
	adminWrites.Post("/admin/editaward", EditAward)
	adminWrites.Post("/admin/editproject", EditProject)
	adminWrites.Post("/admin/editcomposition", EditComposition)
	adminWrites.Post("/admin/editteachaward", EditTeachAward)
	adminWrites.Post("/admin/editnews", EditNews)
	adminWrites.Post("/admin/docx", Docx)

	// Legacy create endpoints used by the existing admin UI.
	adminWrites.Post("/addteacher", CreateTeacher)
	adminWrites.Post("/addstudent", CreateStudent)
	adminWrites.Post("/addaward", CreateAward)
	adminWrites.Post("/addteachaward", CreateTeachAward)
	adminWrites.Post("/addnews", CreateNews)
	adminWrites.Post("/addgraduas", CreateGradua)
	adminWrites.Post("/addcomposition", CreateComposition)
	adminWrites.Post("/addproject", CreateProject)

	// Legacy admin reads and deletes.
	app.Get("/backend/admin/index/getimg", IndexImgs)
	adminWrites.Get("/admin/index/delimg", DelImg)
	adminWrites.Get("/admin/delteacher", DeleTeacher)
	adminWrites.Get("/admin/delstudent", DeleStudent)
	adminWrites.Get("/admin/delgradua", DeleGradua)
	adminWrites.Get("/admin/delaward", DeleAward)
	adminWrites.Get("/admin/delproject", DeleProject)
	adminWrites.Get("/admin/delcomposition", DeleComposition)
	adminWrites.Get("/admin/delteachaward", DeleTeachAward)
	adminWrites.Get("/admin/delnews", DeleNews)
	adminWrites.Get("/admin/mkdir", Mkdir)
}
