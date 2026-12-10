package event

import (
	"context"
	ucEntity "go-projects/backoffice-service/internal/service/entity/event"
)

// GetEventInternal mengambil event tanpa validasi tanggal, dipakai lewat
// internal API oleh order-service (init-order/purchase/redeem).
func (s *service) GetEventInternal(ctx context.Context, id int64) (ucEntity.InternalEventResponse, error) {
	ev, err := s.Repository.Event.GetByID(ctx, s.repository.DB, id)
	if err != nil {
		return ucEntity.InternalEventResponse{}, err
	}
	return ucEntity.ToInternalEventResponse(ev), nil
}

type IGetEventInternal interface {
	GetEventInternal(ctx context.Context, id int64) (ucEntity.InternalEventResponse, error)
}
