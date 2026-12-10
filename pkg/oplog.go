package pkg

import (
	"errors"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

// Operation mencatat hasil satu operasi, tepat satu baris log saat selesai.
//
//	func (s *service) DoSomething(ctx context.Context, id int64) (err error) {
//		op := s.log.Start("do something", zap.Int64("id", id))
//		defer op.End(&err)
//		...
//	}
type Operation struct {
	log    *zap.Logger
	name   string
	skip   string
	fields []zap.Field
}

// Start memulai pencatatan operasi. fields ikut tercatat di hasil akhirnya.
func (l *Logger) Start(name string, fields ...zap.Field) *Operation {
	// skip 1 supaya field caller menunjuk pemanggil, bukan file ini.
	return &Operation{log: l.WithOptions(zap.AddCallerSkip(1)), name: name, fields: fields}
}

// Add menambahkan field yang baru diketahui di tengah operasi.
func (o *Operation) Add(fields ...zap.Field) {
	o.fields = append(o.fields, fields...)
}

// Skip menandai operasi selesai tanpa melakukan apa-apa.
func (o *Operation) Skip(reason string) {
	o.skip = reason
}

// End wajib dipanggil lewat defer. gorm.ErrRecordNotFound dan expected dicatat
// sebagai Warn (ditolak), error lain sebagai Error (gagal). Panic tetap
// diteruskan setelah dicatat.
func (o *Operation) End(errp *error, expected ...error) {
	if r := recover(); r != nil {
		o.log.Error(o.name+" panic", append(o.fields, zap.Any("panic", r))...)
		panic(r)
	}

	var err error
	if errp != nil {
		err = *errp
	}

	switch {
	case err != nil && isAny(err, append(expected, gorm.ErrRecordNotFound)):
		o.log.Warn(o.name+" ditolak", append(o.fields, zap.Error(err))...)
	case err != nil:
		o.log.Error(o.name+" gagal", append(o.fields, zap.Error(err))...)
	case o.skip != "":
		o.log.Info(o.name+" dilewati", append(o.fields, zap.String("reason", o.skip))...)
	default:
		o.log.Info(o.name+" berhasil", o.fields...)
	}
}

func isAny(err error, targets []error) bool {
	for _, target := range targets {
		if errors.Is(err, target) {
			return true
		}
	}
	return false
}
