// Command seed mengisi data awal (dev): beberapa event contoh (gratis +
// berbayar) sekaligus counter kuota di Redis. Akun dibuat di identity-service.
//
// Penggunaan:
//
//	go run ./cmd/seed
//
// Idempoten: dijalankan berkali-kali aman (event dilewati bila namanya sudah ada).
package main

import (
	"context"
	"log"
	"os"
	"strconv"
	"time"

	"go-projects/backoffice-service/internal/service"
	eventUc "go-projects/backoffice-service/internal/service/entity/event"
	"go-projects/backoffice-service/pkg"
	"go-projects/backoffice-service/pkg/di"
)

func main() {
	log.SetFlags(0)

	container, err := di.Container()
	if err != nil {
		log.Fatalf("build container: %v", err)
	}

	err = container.Invoke(func(p pkg.Package, svc service.Service) error {
		ctx := context.Background()

		seedEvents(ctx, p, svc)

		log.Println("\nseeder selesai.")
		return nil
	})
	if err != nil {
		log.Fatalf("seed: %v", err)
	}
}

// seedAuthorID: id akun (identity-service) yang menjadi pemilik event contoh.
func seedAuthorID() int64 {
	id, err := strconv.ParseInt(os.Getenv("SEED_AUTHOR_ID"), 10, 64)
	if err != nil || id <= 0 {
		log.Println("SEED_AUTHOR_ID kosong: event contoh dibuat tanpa pemilik (hanya admin yang melihatnya)")
		return 0
	}
	return id
}

// seedEvents membuat event contoh lewat service (sekalian set kuota Redis).
func seedEvents(ctx context.Context, p pkg.Package, svc service.Service) {
	start := time.Now().UTC().Add(7 * 24 * time.Hour)
	start = time.Date(start.Year(), start.Month(), start.Day(), 9, 0, 0, 0, time.UTC)
	end := start.Add(6 * time.Hour)

	events := []eventUc.CreateEventRequest{
		{
			Name:        "Konser Gratis WarTicket",
			Description: "Event gratis dengan formulir pendaftaran.",
			Price:       0,
			Quota:       100,
			StartDate:   start.Format(time.RFC3339),
			EndDate:     end.Format(time.RFC3339),
			FormFields: []eventUc.FormFieldInput{
				{Label: "Nama Lengkap", FieldType: "text", Required: true, Position: 1},
				{Label: "Domisili", FieldType: "select", Required: true, Options: []string{"Jakarta", "Bandung", "Surabaya"}, Position: 2},
			},
		},
		{
			Name:        "Konser Berbayar WarTicket",
			Description: "Event berbayar tanpa formulir.",
			Price:       150000,
			Quota:       50,
			StartDate:   start.Format(time.RFC3339),
			EndDate:     end.Format(time.RFC3339),
		},
	}

	authorID := seedAuthorID()
	for _, ev := range events {
		ev.AuthorID = authorID
		var count int64
		p.DB.Raw(`SELECT count(*) FROM events WHERE name = ?`, ev.Name).Scan(&count)
		if count > 0 {
			log.Printf("event ada      : %q (dilewati)", ev.Name)
			continue
		}
		if err := svc.Event.CreateEvent(ctx, ev); err != nil {
			log.Fatalf("seed event %q: %v", ev.Name, err)
		}

		var id int64
		p.DB.Raw(`SELECT id FROM events WHERE name = ?`, ev.Name).Scan(&id)
		log.Printf("event dibuat   : id=%d price=%.0f quota=%d %q", id, ev.Price, ev.Quota, ev.Name)
	}
}
