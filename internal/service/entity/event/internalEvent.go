package event

import (
	"time"

	"go-projects/backoffice-service/internal/adapter/outbound/entity"
)

// InternalEventResponse adalah bentuk event yang dipakai order-service lewat
// internal API (subset dari data event; lihat GetOneEventResponse untuk
// bentuk publik).
type InternalEventResponse struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Price     float64   `json:"price"`
	StartDate time.Time `json:"start_date"`
	EndDate   time.Time `json:"end_date"`
	// AuthorID dipakai order-service untuk cek kepemilikan; 0 = tanpa pemilik.
	AuthorID int64 `json:"author_id"`
	// QuotaRemaining dipakai order-service untuk rekonsiliasi counter Redis.
	QuotaRemaining int64 `json:"quota_remaining"`
}

func ToInternalEventResponse(e entity.Event) InternalEventResponse {
	var authorID int64
	if e.AuthorID != nil {
		authorID = *e.AuthorID
	}
	return InternalEventResponse{
		AuthorID:       authorID,
		QuotaRemaining: e.QuotaRemaining,
		ID:             e.ID,
		Name:           e.Name,
		Price:          e.Price,
		StartDate:      e.StartDate,
		EndDate:        e.EndDate,
	}
}
