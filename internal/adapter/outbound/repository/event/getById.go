package event

import (
	"context"
	"go-projects/backoffice-service/internal/adapter/outbound/entity"

	"gorm.io/gorm"
)

// GetByID mengambil event berdasarkan id tanpa validasi tanggal. Dipakai oleh
// internal API (dikonsumsi order-service lewat externals/event client-nya).
func (r event) GetByID(ctx context.Context, orm *gorm.DB, id int64) (entity.Event, error) {
	var ev entity.Event
	err := orm.WithContext(ctx).Where("id = ?", id).First(&ev).Error
	if err != nil {
		return ev, err
	}
	return ev, nil
}

type IGetByID interface {
	GetByID(ctx context.Context, orm *gorm.DB, id int64) (entity.Event, error)
}
