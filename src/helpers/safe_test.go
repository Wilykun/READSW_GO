package helpers

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestRunSafePanic — fn yang panic harus jadi error, BUKAN crash proses.
func TestRunSafePanic(t *testing.T) {
	err := RunSafe(func() error { panic("boom") })
	if err == nil || !strings.Contains(err.Error(), "panic") || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("RunSafe(panic) = %v, mau error berisi 'panic: boom'", err)
	}
	if err := RunSafe(func() error { return nil }); err != nil {
		t.Fatalf("RunSafe(ok) = %v, mau nil", err)
	}
	if err := RunSafe(func() error { return errors.New("gagal biasa") }); err == nil || err.Error() != "gagal biasa" {
		t.Fatalf("RunSafe(err) = %v, mau 'gagal biasa'", err)
	}
}

// TestSafeGoPanic — goroutine yang panic tidak boleh membunuh proses (test).
// Bila SafeGo tidak menangkap, panic ini membunuh test.
func TestSafeGoPanic(t *testing.T) {
	SafeGo("test-panic", func() { panic("boom-go") })
	time.Sleep(200 * time.Millisecond)
}

// TestWriteHeartbeat — file tertulis + isinya waktu valid.
func TestWriteHeartbeat(t *testing.T) {
	path := filepath.Join(t.TempDir(), "heartbeat.txt")
	if err := WriteHeartbeat(path); err != nil {
		t.Fatalf("WriteHeartbeat: %v", err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("baca heartbeat: %v", err)
	}
	if _, err := time.Parse(time.RFC3339, strings.TrimSpace(string(b))); err != nil {
		t.Fatalf("isi heartbeat %q bukan waktu RFC3339: %v", b, err)
	}
}
