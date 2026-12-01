package commands

import (
	"fmt"
	"hisoka/src/helpers"
	"hisoka/src/libs"
	"strconv"
	"strings"
)

// readsw — port dari ReadSwEsm_V1 (SEMUA_FITUR/readsw/readsw.js):
// .readsw [true/false/off/delay ...] — kelola ReadSW + ReactionSW.
// Owner-only (seperti Node di bot utama).
//
// Beda dengan Node: Node kirim Button single_select (Mode + Delay
// preset 1–5/1–10/1–15/1–20 + Delay Tetap 1–20); fork Go ini tidak
// punya helper Button, jadi balasan berupa teks — perintah, validasi,
// dan isi pesannya persis sama. Data tersimpan di data/readsw.json
// (JSON, realtime — dibaca ulang tiap status, seperti emoji).

// readswTitle — judul box pakai font Bold Sans (seperti Node via FONTS).
const readswTitle = "𝗔𝗨𝗧𝗢 𝗥𝗘𝗔𝗗 𝗦𝗧𝗢𝗥𝗬"

// readswBody — kotak status (persis Node _buildBody, tanpa TeleBackup
// karena bot Go tidak punya backup Telegram).
func readswBody() string {
	cfg := helpers.LoadReadswConfig()
	var statusIcon, statusText, modeText string
	if !cfg.Enabled {
		statusIcon, statusText, modeText = "❌", "Nonaktif", "-"
	} else if cfg.AutoReaction {
		statusIcon, statusText, modeText = "✅", "Aktif", "Read + Reaksi 💬"
	} else {
		statusIcon, statusText, modeText = "✅", "Aktif", "Read Only 📖"
	}
	delayInfo := "-"
	if cfg.Enabled {
		if cfg.RandomDelay {
			delayInfo = fmt.Sprintf("%d-%ds (acak)", cfg.DelayMinMs/1000, cfg.DelayMaxMs/1000)
		} else {
			delayInfo = fmt.Sprintf("%ds (tetap)", cfg.FixedDelayMs/1000)
		}
	}
	reactionOn := cfg.Enabled && cfg.AutoReaction
	reaction := "❌ Nonaktif"
	if reactionOn {
		reaction = "✅ Aktif"
	}
	modeReaksi := "-"
	if reactionOn {
		if helpers.GetEmojiMode() == "custom" {
			modeReaksi = "Custom 🟢"
		} else {
			modeReaksi = "Default 🔵"
		}
	}
	return fmt.Sprintf("╭═══『 📖 %s 』═══╮\n│\n│ %s *Status    :* %s\n│ 🎭 *Mode      :* %s\n│ ⏱️ *Delay     :* %s\n│ 💬 *Reaksi    :* %s\n│ 🎨 *ModeReaksi:* %s\n│\n╰═════════════════════════╯",
		readswTitle, statusIcon, statusText, modeText, delayInfo, reaction, modeReaksi)
}

// readswUsage — daftar perintah (daftar bernomor + kode) + kutipan.
func readswUsage(pref string) string {
	return "*Penggunaan:*\n" +
		fmt.Sprintf("1. `%sreadsw true` — Read + Reaksi\n", pref) +
		fmt.Sprintf("2. `%sreadsw false` — Read Only\n", pref) +
		fmt.Sprintf("3. `%sreadsw off` — Nonaktifkan\n", pref) +
		fmt.Sprintf("4. `%sreadsw delay <1-20>` — Delay tetap\n", pref) +
		fmt.Sprintf("5. `%sreadsw delay <min> <max>` — Delay acak\n", pref) +
		"\n> _Delay dibaca ulang tiap status — ganti langsung berlaku tanpa restart_"
}

// delayString — delay saat ini sebagai teks singkat ("1-20 dtk (acak)",
// "3 dtk (tetap)", "-" bila nonaktif). Dipakai baris "Delay lama".
func delayString(cfg helpers.ReadswConfig) string {
	if !cfg.Enabled {
		return "-"
	}
	if cfg.RandomDelay {
		return fmt.Sprintf("%d-%d dtk (acak)", cfg.DelayMinMs/1000, cfg.DelayMaxMs/1000)
	}
	return fmt.Sprintf("%d dtk (tetap)", cfg.FixedDelayMs/1000)
}

// parseDelayArgs — validasi argumen .readsw delay (persis Node):
// [n] → delay tetap n detik; [min max] → delay acak min–max detik.
// Batas: 1–60 detik, min < max.
func parseDelayArgs(rest []string, pref string) (random bool, minMs, maxMs, fixedMs int, errMsg string) {
	if len(rest) >= 2 {
		min, err1 := strconv.Atoi(rest[0])
		max, err2 := strconv.Atoi(rest[1])
		if err1 != nil || err2 != nil {
			return false, 0, 0, 0, fmt.Sprintf("❌ Delay harus angka. Contoh: `%sreadsw delay 1 20`", pref)
		}
		if min < 1 || max > 60 {
			return false, 0, 0, 0, "❌ Delay min ≥ `1` detik dan max ≤ `60` detik"
		}
		if min >= max {
			return false, 0, 0, 0, "❌ Delay min harus lebih kecil dari delay max"
		}
		return true, min * 1000, max * 1000, 0, ""
	}
	n, err := strconv.Atoi(rest[0])
	if err != nil || n < 1 || n > 60 {
		return false, 0, 0, 0, "❌ Delay harus antara `1-60` detik"
	}
	return false, 0, 0, n * 1000, ""
}

func readswCmd(conn *libs.IClient, m *libs.IMessage) bool {
	pref := m.Command[:1]
	args := strings.Fields(strings.ToLower(m.Text))

	// Tanpa argumen → tampil status + panduan.
	if len(args) == 0 {
		m.Reply(readswBody() + "\n\n" + readswUsage(pref))
		return true
	}

	switch args[0] {
	case "true", "on":
		cfg := helpers.LoadReadswConfig()
		if cfg.Enabled && cfg.AutoReaction {
			m.Reply("_ℹ️ Mode Read + Reaksi sudah aktif sebelumnya — tidak ada perubahan_\n\n" + readswBody())
		} else {
			helpers.UpdateReadswConfig(func(c *helpers.ReadswConfig) { c.Enabled = true; c.AutoReaction = true })
			m.Reply("✅ *Diaktifkan! Read + Reaksi*\n\n" + readswBody())
		}
	case "false":
		cfg := helpers.LoadReadswConfig()
		if cfg.Enabled && !cfg.AutoReaction {
			m.Reply("_ℹ️ Mode Read Only sudah aktif sebelumnya — tidak ada perubahan_\n\n" + readswBody())
		} else {
			helpers.UpdateReadswConfig(func(c *helpers.ReadswConfig) { c.Enabled = true; c.AutoReaction = false })
			m.Reply("✅ *Diaktifkan! Read Only*\n\n" + readswBody())
		}
	case "off":
		cfg := helpers.LoadReadswConfig()
		if !cfg.Enabled {
			m.Reply("_ℹ️ Sudah nonaktif sebelumnya — tidak ada perubahan_\n\n" + readswBody())
		} else {
			helpers.UpdateReadswConfig(func(c *helpers.ReadswConfig) { c.Enabled = false })
			m.Reply("❌ *Dinonaktifkan!*\n\n" + readswBody())
		}
	case "delay":
		if len(args) < 2 {
			m.Reply(fmt.Sprintf("❌ Perintah tidak valid. Ketik %sreadsw untuk bantuan.", pref))
			return true
		}
		random, minMs, maxMs, fixedMs, errMsg := parseDelayArgs(args[1:], pref)
		if errMsg != "" {
			m.Reply(errMsg)
			return true
		}
		cfg := helpers.LoadReadswConfig()
		if random {
			if cfg.RandomDelay && cfg.DelayMinMs == minMs && cfg.DelayMaxMs == maxMs {
				m.Reply(fmt.Sprintf("_ℹ️ Delay Acak `%d–%d detik` sudah aktif sebelumnya — tidak ada perubahan_\n\n", minMs/1000, maxMs/1000) + readswBody())
			} else {
				oldDelay := delayString(cfg)
				helpers.UpdateReadswConfig(func(c *helpers.ReadswConfig) { c.DelayMinMs = minMs; c.DelayMaxMs = maxMs; c.RandomDelay = true })
				note := fmt.Sprintf("✅ *Delay acak: `%d–%d detik`*\n", minMs/1000, maxMs/1000)
				if oldDelay != "-" {
					note += fmt.Sprintf("_Delay lama: ~%s~_\n", oldDelay)
				}
				m.Reply(note + "\n" + readswBody())
			}
		} else {
			if !cfg.RandomDelay && cfg.FixedDelayMs == fixedMs {
				m.Reply(fmt.Sprintf("_ℹ️ Delay Tetap `%d detik` sudah aktif sebelumnya — tidak ada perubahan_\n\n", fixedMs/1000) + readswBody())
			} else {
				oldDelay := delayString(cfg)
				helpers.UpdateReadswConfig(func(c *helpers.ReadswConfig) { c.FixedDelayMs = fixedMs; c.RandomDelay = false })
				note := fmt.Sprintf("✅ *Delay tetap: `%d detik`*\n", fixedMs/1000)
				if oldDelay != "-" {
					note += fmt.Sprintf("_Delay lama: ~%s~_\n", oldDelay)
				}
				m.Reply(note + "\n" + readswBody())
			}
		}
	default:
		m.Reply(fmt.Sprintf("❌ Perintah tidak valid. Ketik %sreadsw untuk bantuan.", pref))
	}
	return true
}

func init() {
	libs.NewCommands(&libs.ICommand{
		Name:     "readsw",
		As:       []string{"readsw"},
		Tags:     "readsw",
		IsPrefix: true,
		IsOwner:  true,
		Execute:  readswCmd,
	})
}
