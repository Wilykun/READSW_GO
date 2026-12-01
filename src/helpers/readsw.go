package helpers

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

// ReadswConfig — cerminan config.json autoReadStory Node.
// SATU delay untuk read + react (nyatu barengan, bukan kepisah).
type ReadswConfig struct {
	Enabled      bool `json:"enabled"`
	AutoReaction bool `json:"autoReaction"`
	RandomDelay  bool `json:"randomDelay"`
	DelayMinMs   int  `json:"delayMinMs"`
	DelayMaxMs   int  `json:"delayMaxMs"`
	FixedDelayMs int  `json:"fixedDelayMs"`
}

// readswMu — lindungi baca-tulis JSON (Node single-thread, Go tidak).
var readswMu sync.Mutex

// readswJSONPath — data/readsw.json di root repo (cwd saat bot jalan).
func readswJSONPath() string {
	return filepath.Join("data", "readsw.json")
}

// DefaultReadswConfig — default Node: aktif, Read+Reaksi, delay acak 1–20 dtk.
func DefaultReadswConfig() ReadswConfig {
	return ReadswConfig{
		Enabled:      true,
		AutoReaction: true,
		RandomDelay:  true,
		DelayMinMs:   1000,
		DelayMaxMs:   20000,
		FixedDelayMs: 3000,
	}
}

// loadReadswConfig baca file tiap panggilan (realtime seperti Node +
// seperti helper emoji): perubahan via .readsw langsung berlaku tanpa
// restart. File hilang/rusak → default. Field yang hilang di file
// tetap default (unmarshal di atas struct default).
func loadReadswConfig() ReadswConfig {
	cfg := DefaultReadswConfig()
	b, err := os.ReadFile(readswJSONPath())
	if err != nil {
		return cfg
	}
	if err := json.Unmarshal(b, &cfg); err != nil {
		return DefaultReadswConfig()
	}
	if cfg.DelayMinMs < 1 {
		cfg.DelayMinMs = 1000
	}
	if cfg.DelayMaxMs < cfg.DelayMinMs {
		cfg.DelayMaxMs = 20000
	}
	if cfg.FixedDelayMs < 1 {
		cfg.FixedDelayMs = 3000
	}
	return cfg
}

// saveReadswConfig tulis atomik (tmp + rename) + indent 2, seperti Node.
func saveReadswConfig(cfg ReadswConfig) bool {
	if err := os.MkdirAll(filepath.Dir(readswJSONPath()), 0o755); err != nil {
		return false
	}
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return false
	}
	tmp := readswJSONPath() + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return false
	}
	if err := os.Rename(tmp, readswJSONPath()); err != nil {
		return false
	}
	return true
}

// LoadReadswConfig — baca config saat ini (realtime, per status).
func LoadReadswConfig() ReadswConfig {
	readswMu.Lock()
	defer readswMu.Unlock()
	return loadReadswConfig()
}

// UpdateReadswConfig — ubah config via fungsi, simpan atomik,
// kembalikan config baru.
func UpdateReadswConfig(fn func(*ReadswConfig)) ReadswConfig {
	readswMu.Lock()
	defer readswMu.Unlock()
	cfg := loadReadswConfig()
	fn(&cfg)
	saveReadswConfig(cfg)
	return cfg
}
