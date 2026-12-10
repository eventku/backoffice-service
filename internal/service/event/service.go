package event

import (
	"go-projects/backoffice-service/internal/adapter/outbound"
	"go-projects/backoffice-service/pkg"
)

type EventService interface {
	ICreateEvent
	IGetListEvent
	IGetEventForm
	IGetOneEvent
	IGetOwnEvent
	IGetEventInternal
	IDecrementQuota
	IIncrementQuota
}

type service struct {
	outbound.Outbound
	cache      *pkg.Redis
	repository *pkg.SQL
	log        *pkg.Logger
}

func New(
	outbound outbound.Outbound,
	pkg pkg.Package,
) EventService {
	return &service{
		Outbound:   outbound,
		cache:      pkg.Cache,
		repository: pkg.DB,
		log:        pkg.Log,
	}
}
