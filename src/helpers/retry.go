package helpers

import (
	"strings"
	"time"
)

// IsDBLockedError — error karena SQLite kekunci tulis ("database is
// locked"). Store whatsmeow pakai journal mode delete (bukan WAL):
// satu transaksi tulis (mis. sinkronisasi awal perangkat baru —
// ribuan kontak + app state) mengunci seluruh DB, dan baca lain
// (GetAllContacts / LID map di jalur react) gagal seketika.
func IsDBLockedError(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(strings.ToLower(err.Error()), "database is locked")
}

// RetryOnDBLocked — ulangi fn bila gagal karena DB kekunci, sampai
// attempts kali, jeda membesar (baseDelay, 2x, 4x, ...). Error lain
// langsung dikembalikan tanpa ulangi. Tiap ulangan dicatat supaya
// kelihatan di log kalau react sempat gagal lalu berhasil.
// Dipakai jalur react status: tulis sync cuma sepersekian detik,
// jadi ulangan hampir selalu berhasil sebelum status keburu basi.
func RetryOnDBLocked(fn func() error, attempts int, baseDelay time.Duration) error {
	if attempts < 1 {
		attempts = 1
	}
	if baseDelay < 0 {
		baseDelay = 0
	}
	var err error
	delay := baseDelay
	for i := 0; i < attempts; i++ {
		if err = fn(); err == nil {
			return nil
		}
		if !IsDBLockedError(err) || i == attempts-1 {
			return err
		}
		WarningLogger.Printf("DB kekunci, coba lagi %d/%d sesudah %v: %v", i+2, attempts, delay, err)
		time.Sleep(delay)
		delay *= 2
	}
	return err
}
