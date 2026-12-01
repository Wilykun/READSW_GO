# Patch: reaksi status hanya ke pemilik status (targeted broadcast)

## Masalah (temuan 2 Des 2026 ~00:00 WIB, log live PID 7129)
- React status dikirim ke `status@broadcast` lewat `SendMessage` whatsmeow.
  `SendMessage` SELALU memanggil `getBroadcastListParticipants` -> `GetStatusPrivacy`
  (IQ round-trip) + `GetAllContacts` (DB) -> daftar = SEMUA kontak akun.
  Akun ini (nomor pribadi Wily 6289688206739) punya **4327 kontak** — jadi tiap
  react mengerjakan SKD (sender-key distribution) untuk ~4327 peserta, SEMUANYA
  di bawah `messageSendLock` global. Read (MarkRead/receipt) TIDAK lewat lock itu,
  jadi read melesat, react antre. Itu sebab read+react kepisah walau sudah paralel.
- Penguat: 1 pengirim (6281393564657, tanpa nama) membanjiri **1368 dari 1467**
  kartu (22:33-23:57 WIB, ~16/menit). Antrean react makin panjang -> "delay parah".
- Error di log (32x, naik dari 31): `Error decrypting ... no session found /
  no sender key / old counter` + `Failed to handle retry receipt ... couldn't
  find message`. Itu status yang GAGAL didekripsi (kunci Signal perangkat baru
  :33 belum sinkron dengan pengirim itu) -> tidak ada read/react sama sekali.
  Bukan bug react; mereda sendiri seiring kunci sinkron. Bukan bagian patch ini.

## Perilaku yang diinginkan (samakan dengan Node / Baileys)
Node: `sendMessage('status@broadcast', {react}, {statusJidList: [botJID, senderJID]})`
— react hanya dienkripsi untuk 2 penerima (bot + pemilik status), bukan 4327.
Go harus sama: react murah seperti read -> keduanya mendarat bareng.

## Patch (library whatsmeow v0.0.0-20261130232652-189ca997a8a8)
File: `send.go`
1. Tambah field di `SendRequestExtra` (struct di ~baris 146):
```go
// BroadcastRecipients, when set, overrides the participant list used when
// sending to status@broadcast, instead of resolving the full broadcast list
// (all contacts). Mirrors Baileys' statusJidList: the message is encrypted
// only for these recipients. Use for status reactions, which only the status
// owner needs to receive.
BroadcastRecipients []types.JID
```
2. Di `SendMessage`, cabang broadcast (~baris 326), ganti:
```go
groupParticipants, err = cli.getBroadcastListParticipants(ctx, to)
```
menjadi:
```go
if len(req.BroadcastRecipients) > 0 {
    groupParticipants = req.BroadcastRecipients
} else {
    groupParticipants, err = cli.getBroadcastListParticipants(ctx, to)
    if err != nil {
        err = fmt.Errorf("failed to get broadcast list members: %w", err)
        return
    }
}
```
Ini melewati IQ GetStatusPrivacy + GetAllContacts + SKD 4327 peserta sekaligus.

## Cara pakai (kode repo ini, `src/commands/Auto/readsw.go`)
Di pemanggilan react, teruskan extra:
```go
_, err := m.React(randomEmoji, whatsmeow.SendRequestExtra{
    BroadcastRecipients: []types.JID{ownJID, resolvedPN},
})
```
- `ownJID` = `conn.WA.Store.ID.ToNonAD()` (bot sendiri, utk sinkron multi-device)
- `resolvedPN` = PN pengirim yang sudah dihitung hook (hook sudah skip LID tanpa PN)
- `m.React` sudah menerima `opts ...whatsmeow.SendRequestExtra` (libs/message.go:118)
  jadi tidak ada perubahan signature.

## Cara pasang (BUTUH PERSETUJUAN WILY — lihat bawah)
1. Salin modul whatsmeow dari module cache ke `third_party/whatsmeow/`
   (6.2 MB) + terapkan patch di atas + simpan LICENSE-nya.
2. `go.mod`: tambah `replace go.mau.fi/whatsmeow => ./third_party/whatsmeow`.
3. `go vet ./...` + `go build -o hisoka .` + sim (helper penerima 2 JID) +
   restart bot pola sesi-utama + verifikasi live (laju kartu/menit naik,
   tidak ada lagi antre panjang, HP: centang + emoji bareng).
4. Catatan perawatan: fork ini TIDAK ikut `go get -u` — update whatsmeow ke
   depan harus sinkron manual (salin ulang + terapkan patch ini lagi).
   JANGAN push fork ini tanpa perintah Wily (aturan push berlaku).

## Status
- 2 Des 2026 ~00:05 WIB: penyalinan modul ke `third_party/` DIBLOKIR safety
  check runtime (execution-risk) — penyalinan file library ke repo + build
  fork butuh persetujuan eksplisit Wily.
- 2 Des 2026 00:06 WIB: Wily setuju ("Gas, pasang fork + balikin file").
- 2 Des 2026 00:09 WIB: fork TERPASANG. `git restore third_party/` berhasil
  (go.sum terlacak kembali — lalu isinya diganti go.sum modul upstream,
  30+/34-, karena versi yang kelacak ternyata go.sum lama). Salin modul
  6.2 MB ke `third_party/whatsmeow/` + patch di atas + `replace` di go.mod +
  react targeted di `src/commands/Auto/readsw.go` + helper/test
  `src/helpers/reaction.go` (+`reaction_test.go`, 1/1 lolos) + log timing
  (INFO, 5 sampel pertama + Queue>1 dtk). Vet + build OK (32.842.584 B).
  Perbaikan kecil: timing sempat lewat ErrorLogger (prefix ERROR) — dipindah
  ke InfoLogger, rebuild + restart ulang.
- 2 Des 2026 00:11 WIB: LIVE, PID 16365, konek tanpa pairing. BUKTI:
  5 sampel react timing queue=130–241ns, participants=531–791ns,
  encrypt=610µs–2,1ms, send=145–193µs (total ~1–3ms; dulu antre
  bermenit-menit); 10 kartu/60 dtk, 0 React gagal, 0 React status err,
  0 database locked. Retry-receipt/decrypt error LID masih ada (key sync,
  terpisah, bukan bug react).
- Semua live-only, BELUM push — push butuh perintah baru. Staged lama
  (5 file 22:24) + fork (third_party/, go.mod, readsw.go, reaction.go)
  belum di-stage/commit.

## Watchdog + anticrash (2 Des 2026, 05:22–05:35)

Perintah Wily: bot harus nyala lagi sendiri bila crash/mati, dan script
punya anticrash supaya error tidak membunuh bot.

### Anticrash (kode, live di binary sejak PID 5351)
- `src/helpers/safe.go`: `Recover` (defer di awal fungsi), `RunSafe`
  (panic -> error), `SafeGo` (goroutine + penangkap panic).
- Dipakai: `defer helpers.Recover("readsw-before")` di handler readsw,
  goroutine status lewat `SafeGo("readsw-status", ...)`, tiap tugas di
  `runParallel` lewat `RunSafe` (panic di read/react jadi error di slot-nya,
  tugas lain tetap jalan, proses tidak mati).
- Heartbeat: `StartHeartbeat(conn.IsConnected, "data/heartbeat.txt", 5m)`
  di `StartClient` — ditulis saat konek + tiap 5 menit (atomik temp+rename).
  `data/heartbeat.txt` di-.gitignore (runtime state, bukan config).
- Panic di `StartClient` (mis. Connect gagal) SENGAJA tidak ditangkap —
  proses mati supaya watchdog me-restart-nya (retry bersih).
- Tes: 5/5 PASS (`TestRunSafePanic`, `TestSafeGoPanic`,
  `TestRunParallelPanic`, `TestWriteHeartbeat`, `TestReactionRecipients`)
  + `go vet` bersih. Binary 32.853.496 B.

### Watchdog (hook `go-bot-watchdog`, cek tiap 60 detik, enabled)
- Script: `~/hooks/scripts/go-bot-watchdog.sh`. Diam bila sehat.
- Restart bila: proses `hisoka` mati, ATAU heartbeat basi >10 menit
  (zombie — proses hidup tapi tidak konek/memproses). Proses baru (<3 menit)
  diberi waktu start.
- Restart LANGSUNG oleh script (`setsid nohup`, lepas dari sesi script) —
  restart lewat worker/agent terbukti tidak bertahan (AGENTS.md).
- Agent hanya dibangunkan bila restart gagal 3x berturut-turut.
- Log restart: `run-qr-watchdog.bak` (log sebelum restart, 1 file).
- Bukti live: kill bot -> `hooks.run` restart (PID 5495) -> hidup 3,5 menit
  (4 kartu, 0 gagal); dry-run wake terverifikasi (bot mati -> wake);
  hook AKTIF nyalakan sendiri bot sesudah kill (PID 5883, konek, 1 kartu,
  0 gagal, timing queue=210ns).
- Catatan: heartbeat ditulis dalam format RFC3339 — zona waktunya mengikuti
  env proses (hook: UTC `Z`, sesi manual: `+07:00`). Watchdog memakai mtime
  file (epoch), bukan isi file, jadi perbedaan format tidak berpengaruh.
