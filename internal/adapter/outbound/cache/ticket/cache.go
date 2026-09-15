package ticket

import "go-projects/backoffice-service/pkg"

var (
	// counter kuota tiket sebuah event; di-SET saat event dibuat/diperbarui.
	// Dipakai juga oleh order-service (DECR saat init order, INCR saat batal).
	keyDecrQuota = "tickets:event:%d"
)

type Cache interface {
	ISetTicketQuota
}

type ticketCache struct {
	Package pkg.Package
}

func New(pkg pkg.Package) Cache {
	return &ticketCache{
		Package: pkg,
	}
}
