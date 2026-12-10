package rest

import (
	"go-projects/backoffice-service/internal/adapter/inbound/rest/event"
	"go-projects/backoffice-service/pkg"

	"go.uber.org/dig"
)

type Inbound struct {
	dig.In

	Event   event.Handler
	Package pkg.Package
}
