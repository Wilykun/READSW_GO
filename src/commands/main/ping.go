package commands

import (
	"fmt"
	"hisoka/src/helpers"
	"hisoka/src/libs"
	"runtime"
	"time"
)

// botStartTime — waktu proses bot mulai (var package-level diisi saat
// binary start, jadi uptime dihitung dari situ).
var botStartTime = time.Now()

var wibDays = []string{"Minggu", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu"}
var wibMonths = []string{"Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"}

// formatLatency tampilkan durasi sebagai "420 ms" (< 1 detik) atau
// "1.23 dtk".
func formatLatency(d time.Duration) string {
	if d < time.Second {
		return fmt.Sprintf("%d ms", d.Milliseconds())
	}
	return fmt.Sprintf("%.2f dtk", d.Seconds())
}

// formatDuration tampilkan durasi sebagai "2 jam 14 mnt 30 dtk"
// (atau "3 hari 2 jam ..." bila lebih dari sehari).
func formatDuration(d time.Duration) string {
	d = d.Round(time.Second)
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	s := int(d.Seconds()) % 60
	if h >= 24 {
		return fmt.Sprintf("%d hari %d jam %d mnt %d dtk", h/24, h%24, m, s)
	}
	if h > 0 {
		return fmt.Sprintf("%d jam %d mnt %d dtk", h, m, s)
	}
	if m > 0 {
		return fmt.Sprintf("%d mnt %d dtk", m, s)
	}
	return fmt.Sprintf("%d dtk", s)
}

// pingText — isi pesan .ping/.p (pure, bisa dites): statistik + mode +
// link wa.me owner di bawah (bisa diketuk).
func pingText(latency, uptime, clock string, ramMB float64, goroutines int, status, botNum, mode, goVer, waVer, owner string) string {
	msg := fmt.Sprintf("🏓 *PONG!*\n"+
		"• Latensi: %s\n"+
		"• Uptime: %s\n"+
		"• Jam: %s WIB\n"+
		"• RAM: %.1f MB · Goroutine: %d\n"+
		"• Status: %s · %s\n"+
		"• Mode: %s\n"+
		"• Go: %s · WA: %s\n",
		latency, uptime, clock, ramMB, goroutines, status, botNum, mode, goVer, waVer)
	if owner != "" {
		msg += fmt.Sprintf("\n👤 Owner: %s\n💬 https://wa.me/%s\n", owner, owner)
	}
	return msg
}

func init() {
	libs.NewCommands(&libs.ICommand{
		Name:     "(ping|p)",
		As:       []string{"ping", "p"},
		Tags:     "main",
		IsPrefix: true,
		Execute: func(conn *libs.IClient, m *libs.IMessage) bool {
			start := time.Now()

			// Latensi realtime: umur pesan saat diterima (jaringan + antrean).
			latency := start.Sub(m.Info.Timestamp)

			// Jam realtime WIB.
			now := time.Now()
			if loc, err := time.LoadLocation("Asia/Jakarta"); err == nil {
				now = now.In(loc)
			} else {
				now = now.In(time.FixedZone("WIB", 7*3600))
			}
			clock := fmt.Sprintf("%s · %s, %d %s %d",
				now.Format("15:04:05"), wibDays[now.Weekday()],
				now.Day(), wibMonths[int(now.Month())-1], now.Year())

			// Uptime proses bot.
			uptime := formatDuration(time.Since(botStartTime))

			// RAM + goroutine realtime.
			var mem runtime.MemStats
			runtime.ReadMemStats(&mem)
			ramMB := float64(mem.Alloc) / 1024 / 1024

			// Status koneksi WA + nomor bot.
			status := "Terputus ❌"
			if conn.WA.IsConnected() {
				status = "Terhubung ✓"
			}
			botNum := "-"
			if id := conn.WA.Store.ID; id != nil {
				botNum = id.User
			}

			// Versi live (Go + WA Web) — sama seperti footer .menu.
			goVer, _, waVer := menuVersions()
			owner := ""
			if len(helpers.WilykunOwners()) > 0 {
				owner = helpers.WilykunOwners()[0]
			}
			msg := pingText(formatLatency(latency), uptime, clock, ramMB, runtime.NumGoroutine(), status, botNum, helpers.WilykunMode(), goVer, waVer, owner)

			// Kirim + kartu link (thumbnail foto profil owner + URL wa.me
			// owner), fallback ke teks biasa bila gambar gagal diambil.
			replyWithLinkCard(conn, m, "🏓 PONG! — READSW GO", "Owner: "+owner, msg)
			return true
		},
	})
}
