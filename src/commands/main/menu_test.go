package commands

import (
	"strings"
	"testing"
	"time"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"hisoka/src/libs"
	"hisoka/src/settings"
)

// TestMenuHeader — header .menu harus berisi nama bot, nomor owner (polos,
// TANPA https), mode, status online, dan uptime. Link wa.me TIDAK BOLEH
// muncul di caption (tersembunyi, hanya di kartu preview).
func TestMenuHeader(t *testing.T) {
	h := menuHeader("Wily", "6289688206739", "self", true, "5 jam 12 mnt")
	for _, want := range []string{
		"READSW GO",
		"Halo Wily",
		"6289688206739",
		"Mode: self",
		"🟢 Online",
		"Uptime: 5 jam 12 mnt",
	} {
		if !strings.Contains(h, want) {
			t.Fatalf("menuHeader tidak berisi %q:\n%s", want, h)
		}
	}
	if strings.Contains(h, "https://") || strings.Contains(h, "wa.me/") {
		t.Fatalf("menuHeader tidak boleh berisi link https/wa.me (tersembunyi di kartu):\n%s", h)
	}
	if strings.Contains(h, "🔴 Offline") {
		t.Fatalf("menuHeader (online) tidak boleh berisi '🔴 Offline':\n%s", h)
	}
	off := menuHeader("Wily", "6289688206739", "public", false, "1 mnt")
	if !strings.Contains(off, "🔴 Offline") || !strings.Contains(off, "Mode: public") {
		t.Fatalf("menuHeader (offline/public) salah:\n%s", off)
	}
	noOwner := menuHeader("Wily", "", "self", true, "1 mnt")
	if strings.Contains(noOwner, "wa.me/") || strings.Contains(noOwner, "https://") {
		t.Fatalf("menuHeader tanpa owner tidak boleh berisi link:\n%s", noOwner)
	}
}

// TestMenuFooter — footer .menu: versi sebagai daftar berpoint + kode,
// lalu kutipan tips berisi command `.ping` (kode).
func TestMenuFooter(t *testing.T) {
	f := menuFooter("go1.27.4", "v0.0.0-20261130", "2.3000.1056658690")
	for _, want := range []string{
		"*Version*",
		"- *Go:* `go1.27.4`",
		"- *Whatsmeow:* `v0.0.0-20261130`",
		"- *WA Web:* `2.3000.1056658690`",
		"> _Tips: ketik `.ping` untuk cek latensi & RAM server_",
	} {
		if !strings.Contains(f, want) {
			t.Fatalf("menuFooter tidak berisi %q:\n%s", want, f)
		}
	}
	kosong := menuFooter("go1.27.4", "", "")
	if strings.Contains(kosong, "Whatsmeow") || strings.Contains(kosong, "WA Web") {
		t.Fatalf("menuFooter versi kosong harus menghilangkan barisnya:\n%s", kosong)
	}
}

// TestDisplayOwnerURL — owner + URL kartu dari settings.go; kalau kosong,
// fallback ke data/wilykun.json (owner) dan wa.me+owner (URL).
func TestDisplayOwnerURL(t *testing.T) {
	if got := displayOwner(); got != "6289688206739" {
		t.Fatalf("displayOwner() = %q, mau '6289688206739' (settings.Owner)", got)
	}
	if got := displayThumbnailURL(); got != "https://wa.me/6289688206739" {
		t.Fatalf("displayThumbnailURL() = %q, mau 'https://wa.me/6289688206739' (settings.ThumbnailURL)", got)
	}
	oldOwner, oldURL := settings.Owner, settings.ThumbnailURL
	settings.Owner, settings.ThumbnailURL = "", ""
	defer func() { settings.Owner, settings.ThumbnailURL = oldOwner, oldURL }()
	if got := displayOwner(); got != "6289688206739" {
		t.Fatalf("displayOwner() fallback = %q, mau '6289688206739'", got)
	}
	if got := displayThumbnailURL(); got != "https://wa.me/6289688206739" {
		t.Fatalf("displayThumbnailURL() fallback = %q, mau 'https://wa.me/6289688206739'", got)
	}
}

// TestExternalAdReply — kartu link harus berisi judul, isi, URL wa.me,
// thumbnail, dan tipe gambar (bukan kartu kosong).
func TestExternalAdReply(t *testing.T) {
	thumb := []byte{0xFF, 0xD8, 0xFF} // awal file JPEG
	card := externalAdReply("🤖 READSW GO — Menu", "Owner: 6289688206739 · Mode: self", "https://wa.me/6289688206739", thumb)
	if card == nil {
		t.Fatal("externalAdReply = nil")
	}
	if card.Title == nil || *card.Title != "🤖 READSW GO — Menu" {
		t.Fatalf("Title = %v, mau '🤖 READSW GO — Menu'", card.Title)
	}
	if card.Body == nil || !strings.Contains(*card.Body, "6289688206739") {
		t.Fatalf("Body = %v, mau berisi nomor owner", card.Body)
	}
	if card.SourceURL == nil || *card.SourceURL != "https://wa.me/6289688206739" {
		t.Fatalf("SourceURL = %v, mau 'https://wa.me/6289688206739'", card.SourceURL)
	}
	if card.MediaType == nil || *card.MediaType != waE2E.ContextInfo_ExternalAdReplyInfo_IMAGE {
		t.Fatalf("MediaType = %v, mau IMAGE", card.MediaType)
	}
	if len(card.Thumbnail) != 3 {
		t.Fatalf("Thumbnail len = %d, mau 3 (thumb ikut terkirim)", len(card.Thumbnail))
	}
	if card.RenderLargerThumbnail == nil || !*card.RenderLargerThumbnail {
		t.Fatalf("RenderLargerThumbnail = %v, mau true", card.RenderLargerThumbnail)
	}
}

// TestPingText — pesan .ping/.p harus berisi SEMUA format WA sesuai konteks
// (tebal, miring, coret, kode, daftar bernomor, daftar berpoint, kutip) +
// statistik bot & server yang akurat. Link wa.me TIDAK BOLEH muncul di
// caption (tersembunyi, hanya di kartu preview).
func TestPingText(t *testing.T) {
	info := pingInfo{
		latency: "420 ms", uptime: "5 jam 12 mnt 30 dtk",
		clock:     "05:47:12 · Rabu, 2 Des 2026",
		procRAMMB: 45.2, goroutines: 42, connected: true,
		botNum: "6289688206739", mode: "self",
		goVer: "go1.27.4", waVer: "2.3000.1056658690",
		owner:         "6289688206739",
		serverTotalMB: 7934, serverAvailMB: 464, cpu: 4,
		serverUptime: 5428 * time.Second, serverOK: true,
	}
	msg := pingText(info)
	for _, want := range []string{
		"*PONG!*",                // tebal (judul)
		"_READSW GO_",            // miring (subjudul)
		"> _Bot online",          // kutip + miring
		"~gangguan~",             // coret
		"*📊 Statistik Bot*",      // tebal (seksi)
		"1. *Latensi:* `420 ms`", // daftar bernomor + tebal + kode
		"2. *Uptime bot:* `5 jam 12 mnt 30 dtk`",
		"3. *Mode:* `self`",
		"4. *Status:* 🟢 _Terhubung ✓_", // miring (status)
		"5. *Nomor bot:* `6289688206739`",
		"*🖥️ Server*",               // tebal (seksi)
		"- *RAM proses:* `45.2 MB`", // daftar berpoint + tebal + kode
		"- *RAM server:* `7.3 GB / 7.7 GB` — sisa `0.5 GB`",
		"- *CPU:* `4 core` · *Goroutine:* `42`",
		"- *Go:* `go1.27.4` · *WA:* `2.3000.1056658690`",
		"- *Uptime server:* `1 jam 30 mnt 28 dtk`",
		"👤 *Owner:* 6289688206739",
	} {
		if !strings.Contains(msg, want) {
			t.Fatalf("pingText tidak berisi %q:\n%s", want, msg)
		}
	}
	if strings.Contains(msg, "https://") || strings.Contains(msg, "wa.me/") {
		t.Fatalf("pingText tidak boleh berisi link https/wa.me (tersembunyi di kartu):\n%s", msg)
	}
	off := pingText(pingInfo{latency: "1 ms", uptime: "1 dtk", clock: "jam", connected: false, botNum: "6289688206739", mode: "self", goVer: "go1.27.4", waVer: "2.3000.1"})
	if !strings.Contains(off, "🔴 _Putus ✗_") {
		t.Fatalf("pingText (offline) harus berisi '🔴 _Putus ✗_':\n%s", off)
	}
	if !strings.Contains(off, "`tidak terbaca`") {
		t.Fatalf("pingText tanpa serverOK harus berisi 'tidak terbaca':\n%s", off)
	}
	noOwner := pingText(pingInfo{latency: "1 ms", uptime: "1 dtk", clock: "jam", connected: true, botNum: "6289688206739", mode: "self", goVer: "go1.27.4", waVer: "2.3000.1", serverOK: true, serverTotalMB: 7934, serverAvailMB: 464, cpu: 4, serverUptime: time.Second})
	if strings.Contains(noOwner, "wa.me/") || strings.Contains(noOwner, "https://") {
		t.Fatalf("pingText tanpa owner tidak boleh berisi link:\n%s", noOwner)
	}
}

// TestReadServerStats — /proc/meminfo + /proc/uptime harus terbaca di
// Linux ini: total > sisa >= 0, uptime >= 0. (Di non-Linux ok=false,
// bukan angka palsu — tes ini skip bila begitu.)
func TestReadServerStats(t *testing.T) {
	total, avail, uptime, ok := readServerStats()
	if !ok {
		t.Skip("readServerStats: /proc tidak tersedia (bukan Linux)")
	}
	if total <= 0 || avail < 0 || avail > total {
		t.Fatalf("readServerStats: total=%.1f avail=%.1f (harus total > 0, 0 <= avail <= total)", total, avail)
	}
	if uptime < 0 {
		t.Fatalf("readServerStats: uptime %v (harus >= 0)", uptime)
	}
}

// TestPingAliasListed — .ping DAN .p harus sama-sama muncul di daftar menu
// (keduanya memicu handler yang sama).
func TestPingAliasListed(t *testing.T) {
	found := false
	for _, c := range libs.GetList() {
		if c.Name != "(ping|p)" {
			continue
		}
		found = true
		hasPing, hasP := false, false
		for _, a := range c.As {
			if a == "ping" {
				hasPing = true
			}
			if a == "p" {
				hasP = true
			}
		}
		if !hasPing || !hasP {
			t.Fatalf("command ping As = %v, mau berisi 'ping' dan 'p'", c.As)
		}
	}
	if !found {
		t.Fatal("command '(ping|p)' tidak terdaftar di libs.GetList()")
	}
}
