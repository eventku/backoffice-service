package event

import "context"

// IncrementQuota diekspos lewat internal API untuk dipakai order-service
// sebagai kompensasi saga. Tidak ada endpoint publik untuk ini.
func (s *service) IncrementQuota(ctx context.Context, eventID, quantity int64) error {
	return s.Repository.Event.IncrementQuota(ctx, s.repository.DB, eventID, quantity)
}

type IIncrementQuota interface {
	IncrementQuota(ctx context.Context, eventID, quantity int64) error
}
