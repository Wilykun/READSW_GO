// Package settings holds all user-facing configuration for the bot.
//
// This file replaces the old `.env` file. Edit the values below to
// reconfigure the bot — no environment variables are read anymore.
package settings

var (
	// PairingNumber: phone number used for pairing-code login.
	// Leave as "" to use QR-code login instead.
	PairingNumber = "6289688206739"

	// LoginMethod: cara login saat belum ada sesi.
	//   "pairing" → kode pairing 8 karakter ke PairingNumber.
	//   "qr"      → QR code di terminal, scan pakai HP.
	// Nilai lain, atau PairingNumber kosong → otomatis pakai QR.
	LoginMethod = "pairing"

	// Owner: nomor owner (WA) — dipakai .menu/.ping + kartu link.
	// Kalau kosong → pakai nomor pertama dari data/wilykun.json.
	Owner = "6289688206739"

	// ThumbnailURL: link yang dibuka saat kartu thumbnail diketuk
	// (wa.me owner). URL ini TIDAK ditulis di caption (tersembunyi) —
	// hanya di kartu preview. Kosong → dibuat dari Owner
	// ("https://wa.me/" + Owner).
	// (URL GAMBAR thumbnail beda: MenuImageURL di bawah / foto profil owner.)
	ThumbnailURL = "https://wa.me/6289688206739"

	// ReadSW + ReactionSW TIDAK diatur di sini lagi — sumber kebenarannya
	// data/readsw.json (port config.json autoReadStory Node: enabled,
	// autoReaction, randomDelay, delayMinMs, delayMaxMs, fixedDelayMs).
	// Diatur via command .readsw, dibaca ulang tiap status (realtime).

	// MenuImageURL: URL gambar thumbnail .menu. Kosong → pakai foto profil
	// owner (nomor pertama di Owner); kalau gagal → menu teks biasa.
	MenuImageURL = ""

	// Prefix: regex of accepted command prefixes
	// (e.g. "[?!.#]" allows ?, !, ., #).
	Prefix = "[?!.#]"
)
