package event

import (
	"context"
	"go-projects/backoffice-service/internal/adapter/outbound/entity"

	"gorm.io/gorm"
)

// IncrementQuota mengembalikan quota_remaining, dibatasi supaya tidak melebihi
// quota awal. Dipakai sebagai kompensasi saga oleh order-service. Dengan
// reference, yang dikembalikan hanya potongan reference itu, sekali saja;
// tanpa potongan tidak terjadi apa-apa. released adalah jumlah yang dikembalikan.
func (r event) IncrementQuota(ctx context.Context, orm *gorm.DB, eventID, qty int64, reference string) (int64, error) {
	increment := func(db *gorm.DB, amount int64) error {
		res := db.Model(&entity.Event{}).
			Where("id = ?", eventID).
			Update("quota_remaining", gorm.Expr("LEAST(quota_remaining + ?, quota)", amount))
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return nil
	}
	// released = jumlah yang dikembalikan; tetap 0 kalau tidak ada potongan.
	var released int64
	run := func(db *gorm.DB) error {
		if reference == "" {
			if err := increment(db, qty); err != nil {
				return err
			}
			released = qty
			return nil
		}

		return db.Transaction(func(trx *gorm.DB) error {
			var held []int64
			if err := trx.Raw(`DELETE FROM quota_holds WHERE reference = ? AND event_id = ? RETURNING quantity`,
				reference, eventID).Scan(&held).Error; err != nil {
				return err
			}
			if len(held) == 0 {
				return nil
			}
			if err := increment(trx, held[0]); err != nil {
				return err
			}
			released = held[0]
			return nil
		})
	}

	err := run(orm.WithContext(ctx))
	if err != nil {
		return 0, err
	}
	return released, nil
}

type IIncrementQuota interface {
	IncrementQuota(ctx context.Context, orm *gorm.DB, eventID, qty int64, reference string) (released int64, err error)
}
