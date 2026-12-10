package event

import (
	"context"
	"errors"
	"go-projects/backoffice-service/internal/adapter/outbound/entity"

	"gorm.io/gorm"
)

var ErrInsufficientQuota = errors.New("insufficient event quota")

// DecrementQuota dipakai lewat internal API oleh order-service saat purchase
// (event gratis) atau saat callback pembayaran sukses. Dengan reference, panggilan
// ulang untuk reference yang sama tidak memotong lagi.
func (r event) DecrementQuota(ctx context.Context, orm *gorm.DB, eventID, qty int64, reference string) error {
	decrement := func(db *gorm.DB) error {
		res := db.Model(&entity.Event{}).
			Where("id = ? AND quota_remaining >= ?", eventID, qty).
			Update("quota_remaining", gorm.Expr("quota_remaining - ?", qty))
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrInsufficientQuota
		}
		return nil
	}
	if reference == "" {
		return decrement(orm.WithContext(ctx))
	}

	return orm.WithContext(ctx).Transaction(func(trx *gorm.DB) error {
		var exists int64
		if err := trx.Model(&entity.Event{}).Where("id = ?", eventID).Count(&exists).Error; err != nil {
			return err
		}
		if exists == 0 {
			return gorm.ErrRecordNotFound
		}

		// PRIMARY KEY reference membuat panggilan paralel antre di sini.
		res := trx.Exec(`INSERT INTO quota_holds (reference, event_id, quantity) VALUES (?, ?, ?) ON CONFLICT (reference) DO NOTHING`,
			reference, eventID, qty)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return nil // sudah dipotong sebelumnya.
		}
		return decrement(trx)
	})
}

type IDecrementQuota interface {
	DecrementQuota(ctx context.Context, orm *gorm.DB, eventID, qty int64, reference string) error
}
