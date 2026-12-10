package middleware

import (
	baseEntity "go-projects/backoffice-service/internal/adapter/inbound/rest/entity"
	"os"

	"github.com/gofiber/fiber/v2"
)

// InternalOnly membatasi endpoint hanya untuk panggilan service-to-service
// (order-service), diverifikasi lewat shared secret di header
// X-Internal-Token (env INTERNAL_SERVICE_TOKEN). Endpoint ini tidak untuk
// diakses browser/frontend — lihat readme.md.
//
// Ini bukan pengganti autentikasi yang proper (mTLS/OAuth) — cukup untuk fase
// WIP saat ini selama kedua service masih dalam satu jaringan tepercaya.
func InternalOnly() fiber.Handler {
	secret := os.Getenv("INTERNAL_SERVICE_TOKEN")

	return func(c *fiber.Ctx) error {
		if secret == "" || c.Get("X-Internal-Token") != secret {
			return c.Status(fiber.StatusUnauthorized).JSON(
				baseEntity.BaseResponse{}.ToResponse("internal token tidak valid", fiber.StatusUnauthorized, nil, nil),
			)
		}
		return c.Next()
	}
}
