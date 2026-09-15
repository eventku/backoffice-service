package rest

import (
	"go-projects/backoffice-service/internal/adapter/inbound/rest/middleware"
	"go-projects/backoffice-service/pkg/token"

	"github.com/gofiber/fiber/v2"
)

func (i Inbound) ApiRoutes(app *fiber.App) {
	app.Get("/health-check", func(ctx *fiber.Ctx) error {
		return ctx.SendString("OK LURD")
	})

	v1Api := app.Group("v1/api")

	// author area
	author := v1Api.Group("authors")

	// --- auth publik (tanpa token) ---
	author.Post("/register", i.Author.Register)
	author.Post("/login", i.Author.Login)
	author.Post("/refresh", i.Author.Refresh)

	// --- mulai di sini wajib access token role author/admin ---
	author.Use(middleware.Auth(token.RoleAuthor, token.RoleAdmin))

	authorEvent := author.Group("events")
	authorEvent.Get("/", i.Event.GetListEvent)
	authorEvent.Get("/:id", i.Event.GetOneEvent)
	authorEvent.Post("/", i.Event.CreateEvent)
	authorEvent.Get("/:id/form", i.Event.GetEventForm)
}
