package api

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
)

func SetupRoutes(app *fiber.App) {
	app.Use("/backend", func(c *fiber.Ctx) error {
		c.Set("X-Content-Type-Options", "nosniff")
		switch c.Method() {
		case "GET", "HEAD", "OPTIONS":
		default:
			// Same-origin admin fetch supplies a non-simple header. No cross-origin
			// CORS grants: browsers cannot submit it from another origin.
			if c.Get("X-Visint-Request") != "admin" {
				return c.SendStatus(fiber.StatusForbidden)
			}
		}
		return c.Next()
	})
	// Public frontend reads and assets.
	app.Static("/backend/public", "./public")
	app.Get("/backend/teachers", GetTeachers)
	app.Get("/backend/students", GetStudents)
	app.Get("/backend/news", GetNews)
	app.Get("/backend/content", ReadPublication)
	app.Get("/backend/awards", GetAwards)
	app.Get("/backend/teachawards", GetTeachAwards)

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

	// The API boundary is explicit: public reads above; authenticated commands below.
	app.Use("/backend/admin", RequireAdmin)
	admin := app.Group("/backend/admin")
	admin.Get("/upload-policy", UploadPolicy)
	admin.Get("/media/images", IndexImgs)
	writes := admin.Group("", newWriteLimiter())
	writes.Post("/content", PublishBody)
	writes.Post("/imports/text", EditProfile)
	writes.Post("/imports/document", Docx)
	writes.Post("/media/images", UploadIndex)
	writes.Put("/media/avatar", ChangeAvatar)
	writes.Delete("/media/images", DelImg)
	writes.Post("/media/folders", Mkdir)
	for _, res := range []struct {
		name                 string
		create, edit, remove fiber.Handler
	}{
		{"teacher", CreateTeacher, EditTeacher, DeleTeacher}, {"student", CreateStudent, EditStudent, DeleStudent}, {"gradua", CreateGradua, EditGradua, DeleGradua}, {"news", CreateNews, EditNews, DeleNews}, {"award", CreateAward, EditAward, DeleAward}, {"teachaward", CreateTeachAward, EditTeachAward, DeleTeachAward}, {"project", CreateProject, EditProject, DeleProject}, {"composition", CreateComposition, EditComposition, DeleComposition},
	} {
		path := "/records/" + res.name
		writes.Post(path, res.create)
		writes.Put(path+"/:id", consistentRecordID, res.edit)
		writes.Delete(path+"/:id", res.remove)
	}
}
