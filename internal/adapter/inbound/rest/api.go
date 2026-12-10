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

	v1Api := app.Group("backoffice/v1")

	// buyer guest event (dipakai frontend untuk browsing sebelum beli tiket
	// lewat order-service).
	event := v1Api.Group("events")
	event.Get("/", i.Event.GetListEvent)
	event.Get("/:id", i.Event.GetOneEvent)

	// author area. Akun & login ada di identity-service; di sini token hanya
	// diverifikasi. Semua rute di bawah wajib access token role author/admin dan
	// dibatasi ke event milik pemanggil.
	author := v1Api.Group("authors")
	author.Use(middleware.Auth(i.Package.Token, token.RoleAuthor, token.RoleAdmin))

	authorEvent := author.Group("events")
	authorEvent.Get("/", i.Event.GetOwnListEvent)
	authorEvent.Get("/:id", i.Event.GetOwnEvent)
	authorEvent.Post("/", i.Event.CreateEvent)
	authorEvent.Get("/:id/form", i.Event.GetOwnEventForm)

	// service-to-service (order-service), dilindungi shared secret, bukan
	// JWT author. Lihat internal/adapter/outbound/externals/event di
	// order-service untuk konsumennya, dan readme.md untuk kontraknya.
	internalApi := v1Api.Group("internal")
	internalApi.Use(middleware.InternalOnly())

	internalEvent := internalApi.Group("events")
	internalEvent.Get("/:id", i.Event.GetEventInternal)
	internalEvent.Get("/:id/form", i.Event.GetEventFormInternal)
	internalEvent.Post("/:id/quota/decrement", i.Event.DecrementQuota)
	internalEvent.Post("/:id/quota/increment", i.Event.IncrementQuota)
}
