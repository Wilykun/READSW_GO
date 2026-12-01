package helpers

import (
	"encoding/json"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/rivo/uniseg"
)

// EmojiData — cerminan emoji.json di ReadSwEsm_V1 (src/helper/emoji.js).
type EmojiData struct {
	Mode         string   `json:"mode"`
	Emojis       []string `json:"emojis"`
	CustomEmojis []string `json:"customEmojis"`
}

// emojiSeed — seed bila customEmojis kosong (Node: DEFAULT_SEED).
var emojiSeed = []string{"❤️"}

// emojiJSONPath — data/emoji.json di root repo (cwd saat bot jalan).
func emojiJSONPath() string {
	return filepath.Join("data", "emoji.json")
}

// emojiMu — lindungi baca-tulis JSON (Node single-thread, Go tidak;
// Add/Delete harus atomik load-ubah-save).
var emojiMu sync.Mutex

// loadEmojiData baca file tiap panggilan (seperti Node) → perubahan via
// command langsung realtime tanpa restart. File hilang/rusak →
// default kosong (mode default, tanpa emoji).
func loadEmojiData() EmojiData {
	data := EmojiData{Mode: "default", Emojis: []string{}, CustomEmojis: []string{}}
	b, err := os.ReadFile(emojiJSONPath())
	if err != nil {
		return data
	}
	var raw EmojiData
	if err := json.Unmarshal(b, &raw); err != nil {
		return data
	}
	if raw.Mode == "" {
		raw.Mode = "default"
	}
	if raw.Emojis == nil {
		raw.Emojis = []string{}
	}
	if raw.CustomEmojis == nil {
		raw.CustomEmojis = []string{}
	}
	return raw
}

// saveEmojiData tulis atomik (tmp + rename) + indent 2, seperti Node.
func saveEmojiData(data EmojiData) bool {
	if err := os.MkdirAll(filepath.Dir(emojiJSONPath()), 0o755); err != nil {
		return false
	}
	b, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return false
	}
	tmp := emojiJSONPath() + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return false
	}
	if err := os.Rename(tmp, emojiJSONPath()); err != nil {
		return false
	}
	return true
}

// CountEmojiGraphemes — jumlah grapheme cluster (Intl.Segmenter Node).
func CountEmojiGraphemes(s string) int {
	return uniseg.GraphemeClusterCount(s)
}

// GetEmojiMode — mode aktif ('default' bila kosong).
func GetEmojiMode() string {
	emojiMu.Lock()
	defer emojiMu.Unlock()
	return loadEmojiData().Mode
}

// SetCustomEmojiMode — ganti ke Custom; custom kosong → isi seed.
// Return: jumlah, daftar, isNew (apakah baru diisi seed).
func SetCustomEmojiMode() (int, []string, bool) {
	emojiMu.Lock()
	defer emojiMu.Unlock()
	data := loadEmojiData()
	wasEmpty := len(data.CustomEmojis) == 0
	if wasEmpty {
		data.CustomEmojis = append([]string{}, emojiSeed...)
	}
	data.Mode = "custom"
	saveEmojiData(data)
	return len(data.CustomEmojis), data.CustomEmojis, wasEmpty
}

// ResetCustomEmojis — customEmojis = seed, paksa mode Custom.
func ResetCustomEmojis() (int, []string) {
	emojiMu.Lock()
	defer emojiMu.Unlock()
	data := loadEmojiData()
	data.CustomEmojis = append([]string{}, emojiSeed...)
	data.Mode = "custom"
	saveEmojiData(data)
	return len(data.CustomEmojis), data.CustomEmojis
}

// SetDefaultEmojiMode — ganti ke Default (pool 1900). customEmojis TIDAK
// dihapus — bisa kembali ke custom kapan saja. Return: jumlah pool.
func SetDefaultEmojiMode() int {
	emojiMu.Lock()
	defer emojiMu.Unlock()
	data := loadEmojiData()
	data.Mode = "default"
	saveEmojiData(data)
	return len(data.Emojis)
}

// GetStatusEmojis — emoji aktif sesuai mode (custom → customEmojis,
// default → pool). Custom kosong → seed.
func GetStatusEmojis() []string {
	emojiMu.Lock()
	defer emojiMu.Unlock()
	data := loadEmojiData()
	if data.Mode == "custom" {
		if len(data.CustomEmojis) > 0 {
			return data.CustomEmojis
		}
		return append([]string{}, emojiSeed...)
	}
	return data.Emojis
}

// GetRandomEmoji — 1 emoji acak dari pool aktif, fallback ❤️.
func GetRandomEmoji() string {
	emojis := GetStatusEmojis()
	if len(emojis) == 0 {
		return "❤️"
	}
	return emojis[rand.Intn(len(emojis))]
}

// AddEmojis tambah ke daftar aktif sesuai mode; duplikat dilaporkan.
// Simpan hanya bila ada yang baru ditambah.
func AddEmojis(toAdd []string) (added, already []string) {
	emojiMu.Lock()
	defer emojiMu.Unlock()
	data := loadEmojiData()
	isCustom := data.Mode == "custom"
	current := data.Emojis
	if isCustom {
		current = data.CustomEmojis
	}
	for _, e := range toAdd {
		e = strings.TrimSpace(e)
		if e == "" {
			continue
		}
		if slices.Contains(current, e) {
			already = append(already, e)
		} else {
			current = append(current, e)
			added = append(added, e)
		}
	}
	if len(added) > 0 {
		if isCustom {
			data.CustomEmojis = current
		} else {
			data.Emojis = current
		}
		saveEmojiData(data)
	}
	return added, already
}

// DeleteEmojis hapus dari daftar aktif sesuai mode; yang tidak ada
// dilaporkan. Simpan hanya bila ada yang terhapus.
func DeleteEmojis(toDelete []string) (deleted, notFound []string) {
	emojiMu.Lock()
	defer emojiMu.Unlock()
	data := loadEmojiData()
	isCustom := data.Mode == "custom"
	current := data.Emojis
	if isCustom {
		current = data.CustomEmojis
	}
	for _, e := range toDelete {
		e = strings.TrimSpace(e)
		if e == "" {
			continue
		}
		idx := slices.Index(current, e)
		if idx > -1 {
			current = slices.Delete(current, idx, idx+1)
			deleted = append(deleted, e)
		} else {
			notFound = append(notFound, e)
		}
	}
	if len(deleted) > 0 {
		if isCustom {
			data.CustomEmojis = current
		} else {
			data.Emojis = current
		}
		saveEmojiData(data)
	}
	return deleted, notFound
}

// ListEmojis — daftar emoji aktif + jumlah + mode (seperti Node).
func ListEmojis() (emojis []string, count int, mode string) {
	emojiMu.Lock()
	defer emojiMu.Unlock()
	data := loadEmojiData()
	if data.Mode == "custom" {
		return data.CustomEmojis, len(data.CustomEmojis), data.Mode
	}
	return data.Emojis, len(data.Emojis), data.Mode
}
