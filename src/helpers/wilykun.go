package helpers

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// WilykunConfig — mode bot + daftar owner, tersimpan di data/wilykun.json.
//
// JSON (bukan DB): pola yang sama seperti data/emoji.json & data/readsw.json —
// dibaca ulang tiap pesan (realtime, tanpa restart), simpan atomik
// (tmp + rename). Untuk 2 field ini DB tidak ada manfaatnya, cuma nambah
// dependensi. Mode + owner sebelumnya disimpan di settings.go (konstanta
// compile-time) dan .mode lama menulis ulang SOURCE settings.go saat
// runtime — bug: edit source tidak berlaku sampai rebuild, jadi mode
// hilang tiap restart tanpa rebuild. JSON ini yang memperbaikinya.
type WilykunConfig struct {
	Mode   string   `json:"mode"`   // "self" | "public"
	Owners []string `json:"owners"` // nomor owner, digit saja (tanpa +/spasi)
}

// wilykunMu — lindungi baca-tulis JSON (Node single-thread, Go tidak).
var wilykunMu sync.Mutex

// wilykunJSONPath — data/wilykun.json di root repo (cwd saat bot jalan).
func wilykunJSONPath() string {
	return filepath.Join("data", "wilykun.json")
}

// DefaultWilykunConfig — mode public + owner Wily (nilai lama settings.go).
func DefaultWilykunConfig() WilykunConfig {
	return WilykunConfig{Mode: "public", Owners: []string{"6289688206739"}}
}

// NormalizeWilykunNumber — buang semua non-digit ("+62 896-..." → "62896...").
func NormalizeWilykunNumber(n string) string {
	var b strings.Builder
	for _, r := range n {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// normalizeWilykunConfig — mode hanya "self"/"public" (selain itu →
// "public"); owner dinormalisasi ke digit, didedup, yang kosong dibuang;
// daftar kosong → owner default (supaya tidak ada yang terkunci dari
// command owner karena file rusak/edit salah).
func normalizeWilykunConfig(cfg WilykunConfig) WilykunConfig {
	cfg.Mode = strings.ToLower(strings.TrimSpace(cfg.Mode))
	if cfg.Mode != "self" && cfg.Mode != "public" {
		cfg.Mode = "public"
	}
	seen := map[string]bool{}
	owners := []string{}
	for _, o := range cfg.Owners {
		d := NormalizeWilykunNumber(o)
		if d == "" || seen[d] {
			continue
		}
		seen[d] = true
		owners = append(owners, d)
	}
	if len(owners) == 0 {
		owners = DefaultWilykunConfig().Owners
	}
	cfg.Owners = owners
	return cfg
}

// loadWilykunConfig baca file tiap panggilan (realtime): perubahan via
// .mode langsung berlaku tanpa restart. File hilang/rusak → default.
// Field yang hilang di file tetap default (unmarshal di atas default).
func loadWilykunConfig() WilykunConfig {
	cfg := DefaultWilykunConfig()
	b, err := os.ReadFile(wilykunJSONPath())
	if err != nil {
		return cfg
	}
	if err := json.Unmarshal(b, &cfg); err != nil {
		return DefaultWilykunConfig()
	}
	return normalizeWilykunConfig(cfg)
}

// saveWilykunConfig tulis atomik (tmp + rename) + indent 2.
func saveWilykunConfig(cfg WilykunConfig) bool {
	if err := os.MkdirAll(filepath.Dir(wilykunJSONPath()), 0o755); err != nil {
		return false
	}
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return false
	}
	tmp := wilykunJSONPath() + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return false
	}
	if err := os.Rename(tmp, wilykunJSONPath()); err != nil {
		return false
	}
	return true
}

// LoadWilykunConfig — baca config saat ini (realtime, per pesan).
func LoadWilykunConfig() WilykunConfig {
	wilykunMu.Lock()
	defer wilykunMu.Unlock()
	return loadWilykunConfig()
}

// WilykunMode — mode saat ini: "self" atau "public".
func WilykunMode() string {
	return LoadWilykunConfig().Mode
}

// WilykunOwners — daftar owner saat ini (digit saja).
func WilykunOwners() []string {
	return LoadWilykunConfig().Owners
}

// IsWilykunOwner — nomor (digit) terdaftar sebagai owner? Cocok PERSIS
// (bukan substring seperti kode lama — "9688206739" bukan owner).
func IsWilykunOwner(number string) bool {
	d := NormalizeWilykunNumber(number)
	if d == "" {
		return false
	}
	for _, o := range WilykunOwners() {
		if o == d {
			return true
		}
	}
	return false
}

// UpdateWilykunConfig — ubah config via fungsi, simpan atomik,
// kembalikan config baru.
func UpdateWilykunConfig(fn func(*WilykunConfig)) WilykunConfig {
	wilykunMu.Lock()
	defer wilykunMu.Unlock()
	cfg := normalizeWilykunConfig(loadWilykunConfig())
	fn(&cfg)
	cfg = normalizeWilykunConfig(cfg)
	saveWilykunConfig(cfg)
	return cfg
}
