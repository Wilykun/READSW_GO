package commands

import (
	"fmt"
	"hisoka/src/helpers"
	"hisoka/src/libs"
	"strings"
)

// mode — .mode self/public. Mode + owner tersimpan di data/wilykun.json
// (JSON, realtime — dibaca ulang tiap pesan, tanpa restart).
//
// Perbaikan dari .mode lama (bug): dulu .mode men-toggle settings.Public
// di memori + menulis ulang SOURCE settings.go saat runtime — edit source
// tidak berlaku sampai rebuild, jadi mode HILANG tiap restart tanpa
// rebuild. Sekarang .mode tulis JSON, langsung berlaku + tahan restart.
//
// .mode self: bot hanya merespon nomor bot sendiri + owner terdaftar di
// wilykun.json. .mode public: semua orang boleh pakai command non-owner.
// Owner-only command (mode, emoji, readsw, $, c) tetap owner-only di
// kedua mode. Owner = nomor di wilykun.json + nomor bot sendiri.

// modeTitle — judul box pakai font Bold Sans (seperti .readsw).
const modeTitle = "𝗠𝗢𝗗𝗘 𝗕𝗢𝗧"

// modeBody — kotak status mode saat ini.
func modeBody(botNum string) string {
	cfg := helpers.LoadWilykunConfig()
	modeText := "Public — semua orang bisa pakai command"
	if cfg.Mode == "self" {
		modeText = "Self — hanya nomor bot + owner"
	}
	owners := "-"
	if len(cfg.Owners) > 0 {
		owners = strings.Join(cfg.Owners, ", ")
	}
	return fmt.Sprintf("╭═══『 🤖 %s 』═══╮\n│\n│ 🔘 *Mode  :* %s\n│ 👤 *Owner :* %s\n│ 🤖 *Bot   :* %s\n│\n╰═════════════════════════╯",
		modeTitle, modeText, owners, botNum)
}

// modeUsage — daftar perintah (daftar bernomor + kode) + kutipan.
func modeUsage(pref string) string {
	return "*Penggunaan:*\n" +
		fmt.Sprintf("1. `%smode self` — Hanya nomor bot + owner\n", pref) +
		fmt.Sprintf("2. `%smode public` — Semua orang bisa pakai command\n", pref) +
		"\n> _Command owner-only tetap owner-only di kedua mode_"
}

// modeBotNumber — nomor akun bot yang terhubung (atau "-" bila belum login).
func modeBotNumber(conn *libs.IClient) string {
	if conn != nil && conn.WA.Store != nil && conn.WA.Store.ID != nil {
		return conn.WA.Store.ID.ToNonAD().User
	}
	return "-"
}

func modeCmd(conn *libs.IClient, m *libs.IMessage) bool {
	pref := m.Command[:1]
	args := strings.Fields(strings.ToLower(m.Text))
	botNum := modeBotNumber(conn)

	// Tanpa argumen → tampil status + panduan.
	if len(args) == 0 {
		m.Reply(modeBody(botNum) + "\n\n" + modeUsage(pref))
		return true
	}

	switch args[0] {
	case "self":
		cfg := helpers.LoadWilykunConfig()
		if cfg.Mode == "self" {
			m.Reply("_ℹ️ Mode Self sudah aktif sebelumnya — tidak ada perubahan_\n\n" + modeBody(botNum))
		} else {
			oldMode := cfg.Mode
			helpers.UpdateWilykunConfig(func(c *helpers.WilykunConfig) { c.Mode = "self" })
			m.Reply("✅ *Mode Self diaktifkan!*\n" + fmt.Sprintf("_Mode lama: ~%s~_\n", oldMode) + "Bot hanya merespon nomor bot sendiri + owner terdaftar.\n\n" + modeBody(botNum))
		}
	case "public":
		cfg := helpers.LoadWilykunConfig()
		if cfg.Mode == "public" {
			m.Reply("_ℹ️ Mode Public sudah aktif sebelumnya — tidak ada perubahan_\n\n" + modeBody(botNum))
		} else {
			oldMode := cfg.Mode
			helpers.UpdateWilykunConfig(func(c *helpers.WilykunConfig) { c.Mode = "public" })
			m.Reply("✅ *Mode Public diaktifkan!*\n" + fmt.Sprintf("_Mode lama: ~%s~_\n", oldMode) + "Semua orang bisa pakai command non-owner.\n\n" + modeBody(botNum))
		}
	default:
		m.Reply(fmt.Sprintf("❌ Perintah tidak valid. Ketik %smode untuk bantuan.", pref))
	}
	return true
}

func init() {
	libs.NewCommands(&libs.ICommand{
		Name:     "mode",
		As:       []string{"mode"},
		Tags:     "owner",
		IsPrefix: true,
		IsOwner:  true,
		Execute:  modeCmd,
	})
}
