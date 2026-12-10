package event

import (
	"context"
	"errors"
	"go-projects/backoffice-service/internal/adapter/outbound/entity"
	ucEntity "go-projects/backoffice-service/internal/service/entity/event"

	"gorm.io/gorm"
)

// ErrEventNotFound juga dipakai untuk event milik orang lain, supaya
// penyelenggara tidak bisa memetakan id event penyelenggara lain.
var ErrEventNotFound = errors.New("event tidak ditemukan")

func (s *service) ownedEvent(ctx context.Context, id int64, viewer ucEntity.Viewer) (entity.Event, error) {
	ev, err := s.Repository.Event.GetByID(ctx, s.repository.DB, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ev, ErrEventNotFound
		}
		return ev, err
	}
	if !viewer.Owns(ev.AuthorID) {
		return entity.Event{}, ErrEventNotFound
	}
	return ev, nil
}

// GetOwnEvent mengambil satu event milik viewer, tanpa batasan tanggal.
func (s *service) GetOwnEvent(ctx context.Context, id int64, viewer ucEntity.Viewer) (ucEntity.GetOneEventResponse, error) {
	ev, err := s.ownedEvent(ctx, id, viewer)
	if err != nil {
		return ucEntity.GetOneEventResponse{}, err
	}
	return ucEntity.GetOneEventResponse{Event: ucEntity.Event{
		ID:          ev.ID,
		Name:        ev.Name,
		Description: ev.Description,
		StartDate:   ev.StartDate,
		EndDate:     ev.EndDate,
		Price:       ev.Price,
		Quota:       ev.Quota,
		ImageFile:   ev.ImageFile,
	}}, nil
}

// GetOwnEventForm adalah GetEventForm dengan cek kepemilikan.
func (s *service) GetOwnEventForm(ctx context.Context, id int64, viewer ucEntity.Viewer) (ucEntity.GetEventFormResponse, error) {
	if _, err := s.ownedEvent(ctx, id, viewer); err != nil {
		return ucEntity.GetEventFormResponse{}, err
	}
	return s.GetEventForm(ctx, id)
}

type IGetOwnEvent interface {
	GetOwnEvent(ctx context.Context, id int64, viewer ucEntity.Viewer) (ucEntity.GetOneEventResponse, error)
	GetOwnEventForm(ctx context.Context, id int64, viewer ucEntity.Viewer) (ucEntity.GetEventFormResponse, error)
}
