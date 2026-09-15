package cache

import (
	"go-projects/backoffice-service/internal/adapter/outbound/cache/ticket"

	"go.uber.org/dig"
)

type Cache struct {
	dig.In

	Ticket ticket.Cache
}

func Register(container *dig.Container) error {
	if err := container.Provide(ticket.New); err != nil {
		return err
	}

	return nil
}
