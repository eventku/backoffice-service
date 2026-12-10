package event

import (
	"context"

	"go.uber.org/zap"
)

// IncrementQuota diekspos lewat internal API untuk dipakai order-service
// sebagai kompensasi saga. Tidak ada endpoint publik untuk ini.
func (s *service) IncrementQuota(ctx context.Context, eventID, quantity int64, reference string) (err error) {
	op := s.log.Start("increment quota",
		zap.Int64("event_id", eventID),
		zap.Int64("quantity", quantity),
		zap.String("reference", reference),
	)
	defer op.End(&err)

	released, err := s.Repository.Event.IncrementQuota(ctx, s.repository.DB, eventID, quantity, reference)
	if err != nil {
		return err
	}
	if released == 0 {
		op.Skip("tidak ada potongan untuk reference ini")
		return nil
	}
	op.Add(zap.Int64("released", released))
	return nil
}

type IIncrementQuota interface {
	IncrementQuota(ctx context.Context, eventID, quantity int64, reference string) error
}
