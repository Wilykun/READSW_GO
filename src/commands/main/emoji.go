package commands

import (
	"fmt"
	"hisoka/src/helpers"
	"hisoka/src/libs"
	"regexp"
	"strconv"
	"strings"
)

// emoji — port dari ReadSwEsm_V1 (SEMUA_FITUR/info/emoji-cmd.js):
// .emoji / .emojilist / .emojidefault / .emojicustom / .emojiclear /
// .emojiadd / .emojidel. Owner-only (seperti Node di bot utama).
//
// Beda dengan Node: Node kirim Button single_select; fork Go ini tidak
// punya helper Button, jadi semua balasan berupa teks — perintah,
// parsing, dan isi pesannya persis sama.

// renderEmojiList — pisah Single (1 grapheme) vs Gabung (>1), seperti Node.
func renderEmojiList(emojis []string) string {
	if len(emojis) == 0 {
		return "_❌ Belum ada emoji tersimpan_"
	}
	var single, gabung []string
	for _, e := range emojis {
		if helpers.CountEmojiGraphemes(e) > 1 {
			gabung = append(gabung, e)
		} else {
			single = append(single, e)
		}
	}
	var parts []string
	if len(single) > 0 {
		parts = append(parts, fmt.Sprintf("📌 *Single (%d):* %s", len(single), strings.Join(single, " ")))
	}
	if len(gabung) > 0 {
		// Daftar bernomor (satu per baris) — nomornya dipakai `.emojidel N`.
		var numbered []string
		for i, g := range gabung {
			numbered = append(numbered, fmt.Sprintf("%d. [%s]", i+1, g))
		}
		parts = append(parts, fmt.Sprintf("🔗 *Gabung (%d):*\n%s", len(gabung), strings.Join(numbered, "\n")))
	}
	if len(parts) == 0 {
		return "_❌ Belum ada emoji tersimpan_"
	}
	return strings.Join(parts, "\n")
}

// emojiStatusLine — 🎨 Custom / 🌐 Default + total (seperti Node).
func emojiStatusLine(mode string, count int) string {
	if mode == "custom" {
		return fmt.Sprintf("🎨 *Mode:* Custom — emoji kustom\n📊 *Total:* %d emoji aktif", count)
	}
	return fmt.Sprintf("🌐 *Mode:* Default — pool 1900 emoji\n📊 *Total:* %d emoji aktif", count)
}

// emojiPanduanBody — panduan lengkap (persis Node).
func emojiPanduanBody() string {
	_, count, mode := helpers.ListEmojis()
	return emojiStatusLine(mode, count) + "\n\n" +
		"📋 *Panduan Emoji Reaksi*\n" +
		"\n" +
		"*➕ Tambah Emoji*\n" +
		"- `.emojiadd 😊` — tambah 1 emoji\n" +
		"- `.emojiadd 😊,😄,😁` — banyak _(pakai koma)_\n" +
		"- `.emojiadd 😊😄😁` — _gabung jadi 1 reaksi_\n" +
		"\n" +
		"*➖ Hapus Emoji*\n" +
		"- `.emojidel 😊` — hapus single\n" +
		"- `.emojidel 😊,😄` — hapus banyak _(pakai koma)_\n" +
		"- `.emojidel 1` — hapus gabung nomor 1\n" +
		"- `.emojidel 1,2` — hapus gabung nomor 1 & 2\n" +
		"\n" +
		"> Gunakan _.emojilist_ untuk lihat nomor urut emoji gabung"
}

// emojiListBody — daftar emoji aktif (persis Node).
func emojiListBody() string {
	emojis, count, mode := helpers.ListEmojis()
	return emojiStatusLine(mode, count) + "\n\n" +
		"📋 *Daftar Emoji Aktif*\n" +
		"\n" +
		renderEmojiList(emojis) + "\n" +
		"\n" +
		"> Nomor _[1], [2], ..._ dipakai untuk `.emojidel 1`"
}

// emojiResultBody — status + hasil aksi + daftar terkini (persis Node).
func emojiResultBody(resultLines []string) string {
	emojis, count, mode := helpers.ListEmojis()
	body := emojiStatusLine(mode, count) + "\n\n"
	for _, l := range resultLines {
		body += l + "\n"
	}
	body += "\n📋 *Daftar Emoji Terkini*\n\n" + renderEmojiList(emojis) + "\n\n" +
		"> Gunakan _.emojilist_ untuk lihat nomor urut emoji gabung"
	return body
}

// parseEmojiInput — cerminan _parseEmojiInput Node: pisah koma/titik,
// token berisi spasi dipecah bila semua token single-grapheme.
func parseEmojiInput(input string) []string {
	if strings.TrimSpace(input) == "" {
		return nil
	}
	segs := strings.FieldsFunc(input, func(r rune) bool { return r == ',' || r == '.' })
	var result []string
	for _, seg := range segs {
		seg = strings.TrimSpace(seg)
		if seg == "" {
			continue
		}
		if strings.ContainsAny(seg, " \t\n\r") {
			tokens := strings.Fields(seg)
			allSingle := true
			for _, t := range tokens {
				if helpers.CountEmojiGraphemes(t) != 1 {
					allSingle = false
					break
				}
			}
			if allSingle {
				result = append(result, tokens...)
			} else {
				result = append(result, seg)
			}
		} else {
			result = append(result, seg)
		}
	}
	return result
}

// strikeJoin — gabung item dengan ~coret~ tiap item (mis. emoji yang
// baru dihapus: ~😊~).
func strikeJoin(items []string) string {
	struck := make([]string, len(items))
	for i, e := range items {
		struck[i] = "~" + e + "~"
	}
	return strings.Join(struck, " ")
}

func joinInts(nums []int, sep string) string {
	var parts []string
	for _, n := range nums {
		parts = append(parts, strconv.Itoa(n))
	}
	return strings.Join(parts, sep)
}

func emojiCmd(conn *libs.IClient, m *libs.IMessage) bool {
	m.Reply(emojiPanduanBody())
	return true
}

func emojiListCmd(conn *libs.IClient, m *libs.IMessage) bool {
	m.Reply(emojiListBody())
	return true
}

func emojiDefaultCmd(conn *libs.IClient, m *libs.IMessage) bool {
	_, _, mode := helpers.ListEmojis()
	wasAlready := mode != "custom"
	helpers.SetDefaultEmojiMode()
	infoLine := "✅ *Mode Default berhasil diaktifkan*"
	if wasAlready {
		infoLine = "_ℹ️ Mode Default memang sudah aktif sebelumnya, tidak ada perubahan_"
	}
	m.Reply(infoLine + "\n\n" + emojiPanduanBody())
	return true
}

func emojiCustomCmd(conn *libs.IClient, m *libs.IMessage) bool {
	_, _, mode := helpers.ListEmojis()
	wasAlready := mode == "custom"
	helpers.SetCustomEmojiMode()
	infoLine := "✅ *Mode Custom berhasil diaktifkan*"
	if wasAlready {
		infoLine = "_ℹ️ Mode Custom memang sudah aktif sebelumnya, tidak ada perubahan_"
	}
	m.Reply(infoLine + "\n\n" + emojiPanduanBody())
	return true
}

func emojiClearCmd(conn *libs.IClient, m *libs.IMessage) bool {
	helpers.ResetCustomEmojis()
	m.Reply(emojiPanduanBody())
	return true
}

func emojiAddCmd(conn *libs.IClient, m *libs.IMessage) bool {
	query := strings.TrimSpace(m.Text)
	if query == "" {
		m.Reply(emojiPanduanBody())
		return true
	}
	toAdd := parseEmojiInput(query)
	if len(toAdd) == 0 {
		m.Reply("❌ Tidak ada emoji yang valid untuk ditambahkan")
		return true
	}
	added, already := helpers.AddEmojis(toAdd)
	var lines []string
	if len(added) > 0 {
		lines = append(lines, fmt.Sprintf("✅ *Ditambah (%d):* %s", len(added), strings.Join(added, " ")))
	}
	if len(already) > 0 {
		lines = append(lines, fmt.Sprintf("⚠️ *Sudah ada (%d):* %s", len(already), strings.Join(already, " ")))
	}
	m.Reply(emojiResultBody(lines))
	return true
}

func emojiDelCmd(conn *libs.IClient, m *libs.IMessage) bool {
	query := strings.TrimSpace(m.Text)
	if query == "" {
		m.Reply(emojiListBody())
		return true
	}

	// Mode nomor: query hanya angka, spasi, koma, titik → hapus emoji
	// gabung by nomor urut (persis Node).
	if matched, _ := regexp.MatchString(`^[\d\s,.]+$`, query); matched {
		emojis, _, _ := helpers.ListEmojis()
		var gabung []string
		for _, e := range emojis {
			if helpers.CountEmojiGraphemes(e) > 1 {
				gabung = append(gabung, e)
			}
		}
		if len(gabung) == 0 {
			m.Reply("❌ Tidak ada emoji gabungan\n\nGunakan *.emojidel 😊* untuk hapus emoji single")
			return true
		}
		seen := map[int]bool{}
		var nums []int
		for _, p := range strings.FieldsFunc(query, func(r rune) bool { return r == ',' || r == '.' || r == ' ' || r == '\t' }) {
			n, err := strconv.Atoi(strings.TrimSpace(p))
			if err != nil || n < 1 || seen[n] {
				continue
			}
			seen[n] = true
			nums = append(nums, n)
		}
		if len(nums) == 0 {
			m.Reply("❌ Nomor tidak valid\n\nContoh: *.emojidel 1* atau *.emojidel 1,2*")
			return true
		}
		var valid, out []int
		for _, n := range nums {
			if n > len(gabung) {
				out = append(out, n)
			} else {
				valid = append(valid, n)
			}
		}
		if len(valid) == 0 {
			m.Reply(fmt.Sprintf("❌ Nomor di luar jangkauan\n\nEmoji gabungan ada *%d* (nomor 1–%d)", len(gabung), len(gabung)))
			return true
		}
		if len(out) > 0 {
			// Node: peringatan dikirim, sisanya tetap diproses.
			m.Reply(fmt.Sprintf("⚠️ Nomor %s tidak ada (max %d), sisanya tetap diproses", joinInts(out, ", "), len(gabung)))
		}
		var toDelete []string
		for _, n := range valid {
			toDelete = append(toDelete, gabung[n-1])
		}
		deleted, notFound := helpers.DeleteEmojis(toDelete)
		var lines []string
		if len(deleted) > 0 {
			lines = append(lines, fmt.Sprintf("🗑️ *Dihapus (%d):* %s", len(deleted), strikeJoin(deleted)))
		}
		if len(notFound) > 0 {
			lines = append(lines, fmt.Sprintf("⚠️ *Tidak ditemukan (%d):* %s", len(notFound), strings.Join(notFound, " ")))
		}
		m.Reply(emojiResultBody(lines))
		return true
	}

	// Mode emoji: hapus by emoji (single / banyak / gabung).
	toDelete := parseEmojiInput(query)
	if len(toDelete) == 0 {
		m.Reply("❌ Tidak ada emoji yang valid untuk dihapus")
		return true
	}
	deleted, notFound := helpers.DeleteEmojis(toDelete)
	var lines []string
	if len(deleted) > 0 {
		lines = append(lines, fmt.Sprintf("🗑️ *Dihapus (%d):* %s", len(deleted), strikeJoin(deleted)))
	}
	if len(notFound) > 0 {
		lines = append(lines, fmt.Sprintf("⚠️ *Tidak ditemukan (%d):* %s", len(notFound), strings.Join(notFound, " ")))
	}
	m.Reply(emojiResultBody(lines))
	return true
}

func init() {
	reg := func(name string, exec func(*libs.IClient, *libs.IMessage) bool) {
		libs.NewCommands(&libs.ICommand{
			Name:     name,
			As:       []string{name},
			Tags:     "info",
			IsPrefix: true,
			IsOwner:  true,
			Execute:  exec,
		})
	}
	reg("emoji", emojiCmd)
	reg("emojiadd", emojiAddCmd)
	reg("emojidel", emojiDelCmd)
	reg("emojilist", emojiListCmd)
	reg("emojidefault", emojiDefaultCmd)
	reg("emojicustom", emojiCustomCmd)
	reg("emojiclear", emojiClearCmd)
}
