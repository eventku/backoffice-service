package author

import (
	"go-projects/backoffice-service/internal/service"

	"go.uber.org/dig"
)

type Handler struct {
	dig.In

	Service service.Service
}
