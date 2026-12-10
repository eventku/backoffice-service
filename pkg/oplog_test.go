package pkg

import (
	"errors"
	"path/filepath"
	"testing"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
	"gorm.io/gorm"
)

func TestOperationEnd(t *testing.T) {
	errExpected := errors.New("kuota habis")

	cases := []struct {
		name  string
		err   error
		skip  string
		level zapcore.Level
		msg   string
	}{
		{"berhasil", nil, "", zap.InfoLevel, "op berhasil"},
		{"dilewati", nil, "sudah diproses", zap.InfoLevel, "op dilewati"},
		{"tidak ditemukan", gorm.ErrRecordNotFound, "", zap.WarnLevel, "op ditolak"},
		{"expected", errExpected, "", zap.WarnLevel, "op ditolak"},
		{"gagal", errors.New("db mati"), "", zap.ErrorLevel, "op gagal"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			core, logs := observer.New(zap.DebugLevel)
			l := &Logger{Logger: zap.New(core, zap.AddCaller())}

			func() (err error) {
				op := l.Start("op", zap.Int64("id", 1))
				defer op.End(&err, errExpected)
				if tc.skip != "" {
					op.Skip(tc.skip)
				}
				return tc.err
			}()

			entries := logs.All()
			if len(entries) != 1 {
				t.Fatalf("jumlah log = %d, mau 1", len(entries))
			}
			got := entries[0]
			if got.Level != tc.level || got.Message != tc.msg {
				t.Errorf("log = %s %q, mau %s %q", got.Level, got.Message, tc.level, tc.msg)
			}
			if got.ContextMap()["id"] != int64(1) {
				t.Errorf("field id = %v", got.ContextMap()["id"])
			}
			if file := filepath.Base(got.Caller.File); file != "oplog_test.go" {
				t.Errorf("caller = %s, mau oplog_test.go", file)
			}
		})
	}
}

func TestOperationEndPanic(t *testing.T) {
	core, logs := observer.New(zap.DebugLevel)
	l := &Logger{Logger: zap.New(core)}

	defer func() {
		if recover() == nil {
			t.Fatal("panic tidak diteruskan")
		}
		if entries := logs.All(); len(entries) != 1 || entries[0].Message != "op panic" {
			t.Errorf("log = %v", entries)
		}
	}()

	func() (err error) {
		op := l.Start("op")
		defer op.End(&err)
		panic("boom")
	}()
}
