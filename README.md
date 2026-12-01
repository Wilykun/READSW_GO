# READSW_GO — Bot WhatsApp auto-read & auto-reaction status (Go + whatsmeow)

Fork dari [hitlabmodv2/Reactionsw2026_Go_V1](https://github.com/hitlabmodv2/Reactionsw2026_Go_V1),
dirapikan untuk [Wilykun](https://github.com/Wilykun).

## Fitur

- **Auto-read status**: tiap status yang masuk langsung ditandai dibaca.
- **Auto-reaction status**: tiap status dibalas reaksi emoji acak (bisa dimatikan).
  Port dari ReadSwEsm_V1 (`config.json autoReadStory` + `SEMUA_FITUR/event/event.js`):
  ReadSW + ReactionSW itu SATU fitur dengan SATU delay — SATU delay acak
  1–20 detik dulu, baru read + react barengan dalam satu alur (read dulu,
  react langsung sesudahnya, tanpa jeda tambahan); emoji dari
  `data/emoji.json` (mode default/custom, realtime); skip status sendiri +
  reaksi/pesan sistem; dedup msgId; LID-only → read saja (coba resolve
  LID→PN dulu via store); receipt dikirim ke semua varian key
  (participant asli, LID, PN) seperti Node; log kartu tampilkan delay.
  Delay & mode diatur via `.readsw` (lihat bawah) — tersimpan di
  `data/readsw.json`, realtime tanpa restart.
- **Kelola emoji**: `.emoji` (panduan + status), `.emojilist`,
  `.emojiadd 😊` / `.emojiadd 😊,😄` / `.emojiadd 😊😄😁` (gabung),
  `.emojidel 😊` / `.emojidel 1,2` (by nomor gabung),
  `.emojidefault` / `.emojicustom` / `.emojiclear` — persis
  `emoji-cmd.js` Node (owner-only; balasan teks, tanpa Button).
- **Kelola readsw**: `.readsw` (status + panduan), `.readsw true`
  (Read + Reaksi), `.readsw false` (Read Only), `.readsw off`
  (Nonaktifkan), `.readsw delay 5` (tetap 5 detik),
  `.readsw delay 1 20` (acak 1–20 detik, default) — persis
  `readsw.js` Node (owner-only; balasan teks, tanpa Button).
- **Kelola mode**: `.mode` (status + panduan), `.mode self` (hanya
  nomor bot + owner yang direspon), `.mode public` (semua orang bisa
  pakai command non-owner) — tersimpan di `data/wilykun.json`, realtime
  tanpa restart, tahan restart (owner-only).
- **Commands**: `menu`, `ping` (prefix `? ! . #`), owner: `mode`, `c` (eval JS),
  `$` (exec shell — owner saja).
- **Menu berthumbnail**: `.menu` dikirim sebagai caption gambar — foto
  profil owner (atau URL di `MenuImageURL`) — plus footer versi live
  (Go, whatsmeow, WA Web) dan link `https://wa.me/<owner>`. Gagal ambil
  gambar → fallback ke menu teks biasa.
- **Pairing code**: login pakai kode pairing 8 karakter, tanpa QR. Kode
  diperbarui otomatis bila putus sebelum pairing selesai.
- **Anti-405**: versi WA Web diambil live dari `web.whatsapp.com` tiap start,
  dengan `wa-version.json` sebagai versi terakhir yang terbukti jalan.

## Syarat

- [Go](https://go.dev/doc/install) 1.25+
- gcc (dibutuhkan CGO untuk `go-sqlite3`)

## Pengaturan

Semua pengaturan di `src/settings/settings.go` — tidak ada `.env` — kecuali
yang disimpan di JSON `data/` (realtime, tahan restart):

| Setting | Arti |
|---|---|
| `data/wilykun.json` | Mode bot (`self`/`public`) + daftar owner. Diatur via `.mode` (`.mode self`, `.mode public`) — dibaca ulang tiap pesan, realtime tanpa restart. Default: `public`, owner `6289688206739`. Mode `self` = bot hanya merespon nomor bot sendiri + owner terdaftar. |
| `PairingNumber` | Nomor yang ditautkan sebagai akun bot. Kosongkan (`""`) untuk login pakai QR. |
| `LoginMethod` | `"pairing"` = kode pairing ke PairingNumber, `"qr"` = QR di terminal. Nilai lain / PairingNumber kosong → otomatis QR. |
| `data/readsw.json` | Setting ReadSW + ReactionSW (port `autoReadStory` config.json ReadSwEsm_V1: `enabled`, `autoReaction`, `randomDelay`, `delayMinMs`, `delayMaxMs`, `fixedDelayMs`). Diatur via `.readsw` (`.readsw true/false/off`, `.readsw delay <1-20>`, `.readsw delay <min> <max>`) — dibaca ulang tiap status, realtime tanpa restart. Default: aktif, Read+Reaksi, delay acak 1–20 detik. |
| `data/emoji.json` | Pool emoji reaksi status (port `emoji.json` ReadSwEsm_V1: mode `default` = pool 1900 emoji, `custom` = emoji kustom). Dikelola via `.emoji` / `.emojiadd` / `.emojidel` / `.emojilist` / `.emojidefault` / `.emojicustom` / `.emojiclear` — dibaca ulang tiap status, realtime tanpa restart. Kosong → fallback ❤️. |
| `MenuImageURL` | URL gambar thumbnail `.menu`. Kosong → foto profil owner; gagal → menu teks biasa. |
| `Prefix` | Regex prefix command, default `[?!.#]`. |

## Jalankan

```sh
go mod download
go run main.go
```

Atau build dulu:

```sh
go build -o hisoka .
./hisoka
```

Sesi tersimpan di `session.db` (jangan di-push). Masukkan kode pairing di
WhatsApp HP: titik 3 → Perangkat Tertaut → Tautkan Perangkat →
Tautkan dgn nomor telepon.

## Catatan

- Binary `hisoka` (~30MB) dan instalasi Go **tidak** ikut ke repo ini.
- `wa-version.json` berisi versi WA terakhir yang terbukti jalan dan dipakai
  dulu sebelum fetch live — jangan dihapus bila bot sudah jalan.

## Thanks To

- [tulir](https://github.com/tulir) (whatsmeow)
- [vnia](https://github.com/fckvania)
- [DikaArdnt](https://github.com/DikaArdnt) (go-readsw, asal fork ini)
