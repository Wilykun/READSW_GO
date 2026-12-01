package helpers

import (
	"fmt"
	"os"
	"runtime/debug"
	"time"
)

// ANTICRASH — satu status/handler yang panic TIDAK BOLEH membunuh bot.
// Panic di goroutine Go itu fatal (seluruh proses mati); penangkap di sini
// mengubahnya jadi error/log, lalu bot tetap jalan. Watchdog (hook 1 menit)
// jadi lapisan kedua bila proses benar-benar mati.

// Recover — pakai sebagai `defer Recover("nama")` di awal fungsi: panic
// ditangkap + dicatat (dengan stack), proses TIDAK mati.
func Recover(name string) {
	if r := recover(); r != nil {
		ErrorLogger.Printf("panic di %s: %v\n%s", name, r, debug.Stack())
	}
}

// RunSafe — jalankan fn yang mengembalikan error; bila fn panic, kembalikan
// panic itu sebagai error (bukan crash). Dipakai runParallel supaya satu
// tugas yang panic (mis. react) tidak membunuh tugas lain + proses.
func RunSafe(fn func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
			ErrorLogger.Printf("panic ditangkap: %v\n%s", r, debug.Stack())
		}
	}()
	return fn()
}

// SafeGo — jalankan fn di goroutine sendiri dengan penangkap panic. Bila
// fn panic, dicatat + goroutine mati diam-diam, proses tetap jalan.
func SafeGo(name string, fn func()) {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				ErrorLogger.Printf("panic di goroutine %s: %v\n%s", name, r, debug.Stack())
			}
		}()
		fn()
	}()
}

// WriteHeartbeat — tulis waktu sekarang ke file heartbeat (dipakai watchdog
// untuk bedakan bot sehat vs zombie). Tulis atomik (temp + rename) supaya
// watchdog tidak pernah baca file setengah tertulis.
func WriteHeartbeat(path string) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(time.Now().Format(time.RFC3339)), 0644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// StartHeartbeat — goroutine: tulis heartbeat sekali saat mulai, lalu tiap
// interval selama connected() true. Berhenti sendiri bila proses mati.
// Watchdog restart bot bila file ini basi >10 menit (zombie) atau proses mati.
func StartHeartbeat(connected func() bool, path string, interval time.Duration) {
	SafeGo("heartbeat", func() {
		if connected() {
			_ = WriteHeartbeat(path)
		}
		for {
			time.Sleep(interval)
			if connected() {
				_ = WriteHeartbeat(path)
			}
		}
	})
}
