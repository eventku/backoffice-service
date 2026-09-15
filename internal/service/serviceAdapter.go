package service

import (
	"go-projects/backoffice-service/internal/service/author"
	"go-projects/backoffice-service/internal/service/event"

	"go.uber.org/dig"
)

type Service struct {
	dig.In

	Event  event.EventService
	Author author.AuthorService
}

func Register(container *dig.Container) error {
	if err := container.Provide(event.New); err != nil {
		return err
	}

	if err := container.Provide(author.New); err != nil {
		return err
	}

	return nil
}
