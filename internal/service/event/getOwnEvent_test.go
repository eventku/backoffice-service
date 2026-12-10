package event

import (
	"context"
	"errors"
	"testing"

	"go-projects/backoffice-service/internal/adapter/outbound"
	"go-projects/backoffice-service/internal/adapter/outbound/entity"
	"go-projects/backoffice-service/internal/adapter/outbound/repository"
	eventRepo "go-projects/backoffice-service/internal/adapter/outbound/repository/event"
	ucEntity "go-projects/backoffice-service/internal/service/entity/event"
	"go-projects/backoffice-service/pkg"

	"gorm.io/gorm"
)

// fakeEvents hanya mengimplementasikan method yang dipakai cek kepemilikan.
type fakeEvents struct {
	eventRepo.Repository
	events map[int64]entity.Event
}

func (f fakeEvents) GetByID(_ context.Context, _ *gorm.DB, id int64) (entity.Event, error) {
	ev, ok := f.events[id]
	if !ok {
		return entity.Event{}, gorm.ErrRecordNotFound
	}
	return ev, nil
}

func (f fakeEvents) GetFormFieldsByEvent(context.Context, *gorm.DB, int64) ([]entity.EventFormField, error) {
	return nil, nil
}

func TestGetOwnEvent_Ownership(t *testing.T) {
	owner := int64(7)
	s := &service{
		Outbound: outbound.Outbound{Repository: repository.Repository{Event: fakeEvents{events: map[int64]entity.Event{
			1: {ID: 1, AuthorID: &owner},
			2: {ID: 2}, // tanpa pemilik
		}}}},
		repository: &pkg.SQL{},
	}

	cases := []struct {
		name   string
		id     int64
		viewer ucEntity.Viewer
		found  bool
	}{
		{"pemilik", 1, ucEntity.Viewer{UserID: 7}, true},
		{"organizer lain", 1, ucEntity.Viewer{UserID: 8}, false},
		{"tanpa identitas", 1, ucEntity.Viewer{}, false},
		{"admin", 1, ucEntity.Viewer{UserID: 1, IsAdmin: true}, true},
		{"event tanpa pemilik, author", 2, ucEntity.Viewer{UserID: 7}, false},
		{"event tanpa pemilik, admin", 2, ucEntity.Viewer{UserID: 1, IsAdmin: true}, true},
		{"tidak ada", 3, ucEntity.Viewer{UserID: 7}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, errEvent := s.GetOwnEvent(context.Background(), tc.id, tc.viewer)
			_, errForm := s.GetOwnEventForm(context.Background(), tc.id, tc.viewer)
			for _, err := range []error{errEvent, errForm} {
				if tc.found && err != nil {
					t.Fatalf("err = %v, want nil", err)
				}
				if !tc.found && !errors.Is(err, ErrEventNotFound) {
					t.Fatalf("err = %v, want ErrEventNotFound", err)
				}
			}
		})
	}
}
