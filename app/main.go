package main

import (
	"go-projects/backoffice-service/internal/adapter/inbound/rest"
	"go-projects/backoffice-service/pkg"
	"go-projects/backoffice-service/pkg/di"

	"github.com/gofiber/fiber/v2"
)

func main() {
	var app = fiber.New()

	container, err := di.Container()
	if err != nil {
		panic(err)
	}

	err = container.Invoke(func(pkg pkg.Package, inbound rest.Inbound) error {
		inbound.ApiRoutes(app)

		app.Listen(":8081")

		return nil
	})
	if err != nil {
		panic(err)
	}

}
