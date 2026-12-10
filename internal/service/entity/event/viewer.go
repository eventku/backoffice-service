package event

// Viewer adalah penyelenggara yang sedang mengakses, diisi dari klaim token
// (bukan dari header atau body kiriman klien).
type Viewer struct {
	UserID  int64
	IsAdmin bool
}

// Owns melaporkan apakah viewer boleh mengelola event milik authorID. Event
// tanpa pemilik (nil) hanya bisa dikelola admin.
func (v Viewer) Owns(authorID *int64) bool {
	return v.IsAdmin || (v.UserID > 0 && authorID != nil && *authorID == v.UserID)
}
