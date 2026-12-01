package commands

import (
	"strings"
	"testing"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"hisoka/src/libs"
)

// TestMenuHeader — header .menu harus berisi nama bot, link wa.me owner,
// mode, status online, dan uptime (rapih + lengkap).
func TestMenuHeader(t *testing.T) {
	h := menuHeader("Wily", "6289688206739", "self", true, "5 jam 12 mnt")
	for _, want := range []string{
		"READSW GO",
		"Halo Wily",
		"6289688206739",
		"https://wa.me/6289688206739",
		"Mode: self",
		"🟢 Online",
		"Uptime: 5 jam 12 mnt",
	} {
		if !strings.Contains(h, want) {
			t.Fatalf("menuHeader tidak berisi %q:\n%s", want, h)
		}
	}
	if strings.Contains(h, "🔴 Offline") {
		t.Fatalf("menuHeader (online) tidak boleh berisi '🔴 Offline':\n%s", h)
	}
	off := menuHeader("Wily", "6289688206739", "public", false, "1 mnt")
	if !strings.Contains(off, "🔴 Offline") || !strings.Contains(off, "Mode: public") {
		t.Fatalf("menuHeader (offline/public) salah:\n%s", off)
	}
	noOwner := menuHeader("Wily", "", "self", true, "1 mnt")
	if strings.Contains(noOwner, "wa.me/") {
		t.Fatalf("menuHeader tanpa owner tidak boleh berisi wa.me:\n%s", noOwner)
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

// TestPingText — pesan .ping/.p harus berisi statistik + mode + link wa.me owner.
func TestPingText(t *testing.T) {
	msg := pingText("420 ms", "5 jam 12 mnt", "05:47:12 · Rabu, 2 Des 2026", 45.2, 42, "Terhubung ✓", "6289688206739", "self", "go1.27.4", "2.3000.1056658690", "6289688206739")
	for _, want := range []string{
		"PONG",
		"420 ms",
		"5 jam 12 mnt",
		"45.2 MB",
		"Goroutine: 42",
		"Terhubung ✓",
		"Mode: self",
		"go1.27.4",
		"https://wa.me/6289688206739",
	} {
		if !strings.Contains(msg, want) {
			t.Fatalf("pingText tidak berisi %q:\n%s", want, msg)
		}
	}
	noOwner := pingText("1 ms", "1 mnt", "jam", 1, 1, "Terhubung ✓", "6289688206739", "self", "go1.27.4", "2.3000.1", "")
	if strings.Contains(noOwner, "wa.me/") {
		t.Fatalf("pingText tanpa owner tidak boleh berisi wa.me:\n%s", noOwner)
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
