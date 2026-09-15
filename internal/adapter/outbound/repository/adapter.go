package repository

import (
	"go-projects/backoffice-service/internal/adapter/outbound/repository/event"
	"go-projects/backoffice-service/internal/adapter/outbound/repository/userAuthor"

	"go.uber.org/dig"
)

type Repository struct {
	dig.In

	Event      event.Repository
	UserAuthor userAuthor.Repository
}

func Register(container *dig.Container) error {
	if err := container.Provide(event.New); err != nil {
		return err
	}
	if err := container.Provide(userAuthor.New); err != nil {
		return err
	}

	return nil
}
