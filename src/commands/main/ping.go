package commands

import (
	"fmt"
	"hisoka/src/helpers"
	"hisoka/src/libs"
	"os"
	"runtime"
	"strconv"
	"strings"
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

// pingInfo — semua data .ping/.p, dibaca live saat command jalan.
type pingInfo struct {
	latency    string // sudah diformat ("420 ms")
	uptime     string // uptime bot, sudah diformat
	clock      string // jam WIB realtime ("15:04:05 · Rabu, 2 Des 2026")
	procRAMMB  float64
	goroutines int
	connected  bool
	botNum     string
	mode       string
	goVer      string
	waVer      string
	owner      string
	// Server (realtime, dari /proc): 0 + serverOK=false bila tidak terbaca.
	serverTotalMB float64
	serverAvailMB float64
	cpu           int
	serverUptime  time.Duration
	serverOK      bool
}

// readServerStats — baca RAM server + uptime server dari /proc (Linux):
// MemTotal & MemAvailable (kB) dari /proc/meminfo, uptime (detik) dari
// /proc/uptime. Gagal baca (bukan Linux) → ok=false; pemanggil tampilkan
// "tidak terbaca", bukan angka palsu.
func readServerStats() (totalMB, availMB float64, uptime time.Duration, ok bool) {
	mem, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0, 0, 0, false
	}
	var totalKB, availKB float64
	for _, line := range strings.Split(string(mem), "\n") {
		f := strings.Fields(line)
		if len(f) < 2 {
			continue
		}
		v, err := strconv.ParseFloat(f[1], 64)
		if err != nil {
			continue
		}
		switch f[0] {
		case "MemTotal:":
			totalKB = v
		case "MemAvailable:":
			availKB = v
		}
	}
	if totalKB <= 0 {
		return 0, 0, 0, false
	}
	totalMB, availMB = totalKB/1024, availKB/1024
	up, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return totalMB, availMB, 0, true
	}
	fields := strings.Fields(string(up))
	if len(fields) == 0 {
		return totalMB, availMB, 0, true
	}
	secs, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return totalMB, availMB, 0, true
	}
	return totalMB, availMB, time.Duration(secs * float64(time.Second)), true
}

// pingText — isi pesan .ping/.p (pure, bisa dites). Pakai SEMUA format WA
// sesuai konteks:
//
//	*tebal* — judul + label, _miring_ — subjudul/kutipan/status,
//	~coret~ — "gangguan" yang tidak ada, `kode` — semua angka/teknis,
//	1. daftar bernomor — statistik bot, - daftar berpoint — server,
//	> kutip — baris status.
//
// Link wa.me TIDAK ditulis (tersembunyi) — hanya di kartu preview.
func pingText(info pingInfo) string {
	status := "🔴 _Putus ✗_"
	if info.connected {
		status = "🟢 _Terhubung ✓_"
	}
	msg := "🏓 *PONG!* — _READSW GO_\n"
	msg += fmt.Sprintf("_🕐 %s WIB_\n\n", info.clock)
	msg += "> _Bot online & siap dipakai — tanpa ~gangguan~_\n\n"
	msg += "*📊 Statistik Bot*\n"
	msg += fmt.Sprintf("1. *Latensi:* `%s`\n", info.latency)
	msg += fmt.Sprintf("2. *Uptime bot:* `%s`\n", info.uptime)
	msg += fmt.Sprintf("3. *Mode:* `%s`\n", info.mode)
	msg += fmt.Sprintf("4. *Status:* %s\n", status)
	msg += fmt.Sprintf("5. *Nomor bot:* `%s`\n", info.botNum)
	msg += "\n*🖥️ Server*\n"
	msg += fmt.Sprintf("- *RAM proses:* `%.1f MB`\n", info.procRAMMB)
	if info.serverOK {
		usedMB := info.serverTotalMB - info.serverAvailMB
		if usedMB < 0 {
			usedMB = 0
		}
		msg += fmt.Sprintf("- *RAM server:* `%.1f GB / %.1f GB` — sisa `%.1f GB`\n",
			usedMB/1024, info.serverTotalMB/1024, info.serverAvailMB/1024)
	} else {
		msg += "- *RAM server:* `tidak terbaca`\n"
	}
	msg += fmt.Sprintf("- *CPU:* `%d core` · *Goroutine:* `%d`\n", info.cpu, info.goroutines)
	msg += fmt.Sprintf("- *Go:* `%s` · *WA:* `%s`\n", info.goVer, info.waVer)
	if info.serverOK && info.serverUptime > 0 {
		msg += fmt.Sprintf("- *Uptime server:* `%s`\n", formatDuration(info.serverUptime))
	} else {
		msg += "- *Uptime server:* `tidak terbaca`\n"
	}
	if info.owner != "" {
		msg += fmt.Sprintf("\n👤 *Owner:* %s\n", info.owner)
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

			// RAM proses + goroutine realtime.
			var mem runtime.MemStats
			runtime.ReadMemStats(&mem)
			ramMB := float64(mem.Alloc) / 1024 / 1024

			// RAM + uptime server realtime (dari /proc).
			totalMB, availMB, serverUptime, serverOK := readServerStats()

			// Nomor bot.
			botNum := "-"
			if id := conn.WA.Store.ID; id != nil {
				botNum = id.User
			}

			// Versi live (Go + WA Web) — sama seperti footer .menu.
			goVer, _, waVer := menuVersions()
			info := pingInfo{
				latency:       formatLatency(latency),
				uptime:        uptime,
				clock:         clock,
				procRAMMB:     ramMB,
				goroutines:    runtime.NumGoroutine(),
				connected:     conn.WA.IsConnected(),
				botNum:        botNum,
				mode:          helpers.WilykunMode(),
				goVer:         goVer,
				waVer:         waVer,
				owner:         displayOwner(),
				serverTotalMB: totalMB,
				serverAvailMB: availMB,
				cpu:           runtime.NumCPU(),
				serverUptime:  serverUptime,
				serverOK:      serverOK,
			}
			msg := pingText(info)

			// Kirim + kartu link (thumbnail foto profil owner + URL wa.me
			// owner), fallback ke teks biasa bila gambar gagal diambil.
			replyWithLinkCard(conn, m, "🏓 PONG! — READSW GO", "Owner: "+info.owner, msg)
			return true
		},
	})
}
