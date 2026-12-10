package event

import (
	"context"
	"errors"
	"go-projects/backoffice-service/internal/adapter/outbound/entity"

	"gorm.io/gorm"
)

var ErrInsufficientQuota = errors.New("insufficient event quota")

// DecrementQuota dipakai lewat internal API oleh order-service saat purchase
// (event gratis) atau nanti saat callback pembayaran sukses.
func (r event) DecrementQuota(ctx context.Context, orm *gorm.DB, eventID, qty int64) error {
	res := orm.WithContext(ctx).
		Model(&entity.Event{}).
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

type IDecrementQuota interface {
	DecrementQuota(ctx context.Context, orm *gorm.DB, eventID, qty int64) error
}
