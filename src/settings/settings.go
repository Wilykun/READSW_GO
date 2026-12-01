// Package settings holds all user-facing configuration for the bot.
//
// This file replaces the old `.env` file. Edit the values below to
// reconfigure the bot — no environment variables are read anymore.
//
// NOTE: The `mode` owner-command rewrites the Public value of this file
// at runtime via helpers.UpdateSettingsBool, so keep the format
// `Public = true` / `Public = false` on its own line.
package settings

var (
	// Public: true → everyone can use commands.
	//         false → only OWNER numbers can use commands.
	Public = true

	// Owner phone numbers authorized for owner-only commands
	// (eval, exec, mode). No "+" or spaces.
	Owner = []string{"6289688206739"}

	// PairingNumber: phone number used for pairing-code login.
	// Leave as "" to use QR-code login instead.
	PairingNumber = "6289681008411"

	// LoginMethod: cara login saat belum ada sesi.
	//   "pairing" → kode pairing 8 karakter ke PairingNumber.
	//   "qr"      → QR code di terminal, scan pakai HP.
	// Nilai lain, atau PairingNumber kosong → otomatis pakai QR.
	LoginMethod = "pairing"

	// ReactStatus: true → automatically react to every WhatsApp status
	// with a random emoji. false → only auto-read, no reaction.
	ReactStatus = true

	// Emoji reaksi status TIDAK di sini lagi — sumber kebenarannya
	// data/emoji.json (port src/helper/emoji.js Node, mode
	// default/custom, dikelola via command .emoji/.emojiadd/del).
	// Dibaca ulang tiap status → perubahan langsung realtime.

	// ReactRandomDelay / ReactDelayMinMs / ReactDelayMaxMs / ReactFixedDelayMs:
	// cerminan config.json autoReadStory di ReadSwEsm_V1 — SATU delay acak
	// SEBELUM read+react barengan. Default acak 1–20 detik; kalau random
	// mati → delay tetap 3000 ms.
	ReactRandomDelay  = true
	ReactDelayMinMs   = 1000
	ReactDelayMaxMs   = 20000
	ReactFixedDelayMs = 3000

	// MenuImageURL: URL gambar thumbnail .menu. Kosong → pakai foto profil
	// owner (nomor pertama di Owner); kalau gagal → menu teks biasa.
	MenuImageURL = ""

	// Prefix: regex of accepted command prefixes
	// (e.g. "[?!.#]" allows ?, !, ., #).
	Prefix = "[?!.#]"
)
