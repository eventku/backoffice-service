package di

import (
	"go-projects/backoffice-service/internal/adapter/outbound"
	"go-projects/backoffice-service/internal/service"
	"go-projects/backoffice-service/pkg"

	"go.uber.org/dig"
)

func Container() (*dig.Container, error) {
	container := dig.New()

	if err := outbound.Register(container); err != nil {
		return nil, err
	}

	if err := pkg.Register(container); err != nil {
		return nil, err
	}

	if err := service.Register(container); err != nil {
		return nil, err
	}

	return container, nil
}
