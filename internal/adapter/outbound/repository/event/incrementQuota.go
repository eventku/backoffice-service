package event

import (
	"context"
	"go-projects/backoffice-service/internal/adapter/outbound/entity"

	"gorm.io/gorm"
)

// IncrementQuota mengembalikan quota_remaining, dibatasi supaya tidak melebihi
// quota awal. Dipakai sebagai kompensasi saga lewat internal API saat
// order-service berhasil DecrementQuota tapi penerbitan tiketnya gagal
// sesudahnya (decrement tidak lagi ikut satu DB transaction dengan tiket,
// karena order-service & backoffice-service kini dua service terpisah).
func (r event) IncrementQuota(ctx context.Context, orm *gorm.DB, eventID, qty int64) error {
	res := orm.WithContext(ctx).
		Model(&entity.Event{}).
		Where("id = ?", eventID).
		Update("quota_remaining", gorm.Expr("LEAST(quota_remaining + ?, quota)", qty))
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

type IIncrementQuota interface {
	IncrementQuota(ctx context.Context, orm *gorm.DB, eventID, qty int64) error
}
