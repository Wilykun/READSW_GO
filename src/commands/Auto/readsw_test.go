package commands

import (
	"errors"
	"strings"
	"testing"
)

// TestRunParallelPanic — satu fn yang panic harus jadi error di slot-nya,
// fn lain tetap jalan, proses TIDAK crash (anticrash).
func TestRunParallelPanic(t *testing.T) {
	errs := runParallel(
		func() error { panic("boom-paralel") },
		func() error { return nil },
		func() error { return errors.New("gagal") },
	)
	if len(errs) != 3 {
		t.Fatalf("jumlah error = %d, mau 3", len(errs))
	}
	if errs[0] == nil || !strings.Contains(errs[0].Error(), "panic") {
		t.Fatalf("slot panic = %v, mau error berisi 'panic'", errs[0])
	}
	if errs[1] != nil {
		t.Fatalf("slot ok = %v, mau nil", errs[1])
	}
	if errs[2] == nil || errs[2].Error() != "gagal" {
		t.Fatalf("slot gagal = %v, mau 'gagal'", errs[2])
	}
}
