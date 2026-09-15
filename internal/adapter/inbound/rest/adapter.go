package rest

import (
	"go-projects/backoffice-service/internal/adapter/inbound/rest/author"
	"go-projects/backoffice-service/internal/adapter/inbound/rest/event"

	"go.uber.org/dig"
)

type Inbound struct {
	dig.In

	Event  event.Handler
	Author author.Handler
}
