package event

import "context"

// DecrementQuota diekspos lewat internal API untuk dipakai order-service.
// Tidak ada endpoint publik untuk ini.
func (s *service) DecrementQuota(ctx context.Context, eventID, quantity int64, reference string) error {
	return s.Repository.Event.DecrementQuota(ctx, s.repository.DB, eventID, quantity, reference)
}

type IDecrementQuota interface {
	DecrementQuota(ctx context.Context, eventID, quantity int64, reference string) error
}
