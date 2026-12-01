package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"hisoka/src/helpers"
	"hisoka/src/libs"
	"hisoka/src/settings"
	"os"
	"runtime"
	"runtime/debug"
	"sort"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"
)

type item struct {
	Name     []string
	IsPrefix bool
}

type tagSlice []string

func (t tagSlice) Len() int {
	return len(t)
}

func (t tagSlice) Less(i int, j int) bool {
	return t[i] < t[j]
}

func (t tagSlice) Swap(i int, j int) {
	t[i], t[j] = t[j], t[i]
}

func menu(conn *libs.IClient, m *libs.IMessage) bool {
	owner := displayOwner()
	mode := helpers.WilykunMode()
	str := menuHeader(m.Info.PushName, owner, mode, conn.WA.IsConnected(), formatDuration(time.Since(botStartTime)))
	var tags map[string][]item
	for _, list := range libs.GetList() {
		if tags == nil {
			tags = make(map[string][]item)
		}
		if _, ok := tags[list.Tags]; !ok {
			tags[list.Tags] = []item{}
		}
		tags[list.Tags] = append(tags[list.Tags], item{Name: list.As, IsPrefix: list.IsPrefix})
	}

	var keys tagSlice
	for key := range tags {
		if key == "" {
			continue
		} else {
			keys = append(keys, key)
		}
	}

	sort.Sort(keys)

	counter := 1
	for _, key := range keys {
		str += fmt.Sprintf(" *%s*\n", helpers.CapitalizeWords(key))
		for _, e := range tags[key] {
			var prefix string
			if e.IsPrefix {
				prefix = m.Command[:1]
			} else {
				prefix = ""
			}
			for _, nm := range e.Name {
				str += fmt.Sprintf("%d. ```%s%s```\n", counter, prefix, nm)
				counter++
			}
		}
		str += "\n"
	}

	// Footer: versi akurat (dibaca live dari runtime, bukan hardcode).
	// Link wa.me owner sudah di header (atas) — tidak diulang di sini.
	goVer, wmVer, waVer := menuVersions()
	str += menuFooter(goVer, wmVer, waVer)

	// Kartu link (thumbnail foto profil owner + URL wa.me owner yang bisa
	// diketuk). Gagal ambil gambar atau gagal kirim → fallback ke balasan
	// teks biasa, menu tetap sampai.
	replyWithLinkCard(conn, m, "🤖 READSW GO — Menu", "Owner: "+owner+" · Mode: "+mode, str)
	return true
}

// menuHeader — blok info bot di atas daftar command: nama bot, owner
// (nomor saja, TANPA https), mode, status koneksi, uptime. Link wa.me
// TIDAK ditulis di sini (tersembunyi) — hanya di kartu preview.
// Pure (bisa dites).
func menuHeader(pushName, owner, mode string, connected bool, uptime string) string {
	status := "🔴 Offline"
	if connected {
		status = "🟢 Online"
	}
	s := "🤖 *READSW GO — Menu*\n"
	s += fmt.Sprintf("Halo %s 👋\n\n", pushName)
	if owner != "" {
		s += fmt.Sprintf("👤 Owner: %s\n", owner)
	}
	s += fmt.Sprintf("⚙️ Mode: %s · %s\n", mode, status)
	s += fmt.Sprintf("⏱ Uptime: %s\n\n", uptime)
	return s
}

// menuFooter — daftar versi (daftar berpoint + kode) + kutipan tips.
// Pure (bisa dites).
func menuFooter(goVer, wmVer, waVer string) string {
	s := " *Version*\n"
	s += fmt.Sprintf("- *Go:* `%s`\n", goVer)
	if wmVer != "" {
		s += fmt.Sprintf("- *Whatsmeow:* `%s`\n", wmVer)
	}
	if waVer != "" {
		s += fmt.Sprintf("- *WA Web:* `%s`\n", waVer)
	}
	s += "\n> _Tips: ketik `.ping` untuk cek latensi & RAM server_"
	return s
}

// displayOwner — nomor owner untuk tampilan: settings.Owner dulu,
// kalau kosong pakai nomor pertama data/wilykun.json. Dipakai .menu/.ping.
func displayOwner() string {
	if settings.Owner != "" {
		return settings.Owner
	}
	if len(helpers.WilykunOwners()) > 0 {
		return helpers.WilykunOwners()[0]
	}
	return ""
}

// displayThumbnailURL — link kartu thumbnail: settings.ThumbnailURL dulu,
// kalau kosong dibuat dari nomor owner ("https://wa.me/" + owner).
func displayThumbnailURL() string {
	if settings.ThumbnailURL != "" {
		return settings.ThumbnailURL
	}
	if owner := displayOwner(); owner != "" {
		return "https://wa.me/" + owner
	}
	return ""
}

// externalAdReply — kartu preview (thumbnail + URL) untuk pesan teks:
// thumbnail = foto profil owner, URL = wa.me owner (diketuk → buka chat).
// Pure (bisa dites) — pengiriman ada di replyWithLinkCard.
func externalAdReply(title, body, sourceURL string, thumb []byte) *waE2E.ContextInfo_ExternalAdReplyInfo {
	return &waE2E.ContextInfo_ExternalAdReplyInfo{
		Title:                 proto.String(title),
		Body:                  proto.String(body),
		MediaType:             waE2E.ContextInfo_ExternalAdReplyInfo_IMAGE.Enum(),
		Thumbnail:             thumb,
		SourceURL:             proto.String(sourceURL),
		SourceType:            proto.String("website"),
		RenderLargerThumbnail: proto.Bool(true),
	}
}

// replyWithLinkCard kirim teks + kartu preview (thumbnail foto profil owner
// + URL wa.me owner yang bisa diketuk). URL HANYA ada di kartu (tersembunyi)
// — tidak ditulis di caption. Thumbnail gagal diambil atau kirim
// gagal → fallback ke balasan teks biasa. Dipakai .menu dan .ping.
// (Bukan caption gambar: caption WhatsApp maks 1024 karakter, menu bisa
// lebih panjang — kartu link tidak punya batas itu.)
func replyWithLinkCard(conn *libs.IClient, m *libs.IMessage, title, body, text string) bool {
	owner := displayOwner()
	url := displayThumbnailURL()
	if img := menuThumbnail(conn); img != nil && owner != "" && url != "" {
		exp := m.Expiration
		ctxInfo := &waE2E.ContextInfo{
			StanzaID:        &m.Info.ID,
			Participant:     proto.String(m.Info.Sender.String()),
			QuotedMessage:   m.Message,
			Expiration:      &exp,
			ExternalAdReply: externalAdReply(title, body, url, img),
		}
		if _, err := conn.SendText(m.Info.Chat, text, ctxInfo); err == nil {
			return true
		}
	}
	m.Reply(text)
	return true
}

// menuVersions baca versi live dari runtime (akurat, bukan hardcode):
//   - Go: runtime.Version() (mis. go1.27.4)
//   - Whatsmeow: versi modul dari build info (mis. v0.0.0-20261130...)
//   - WA Web: versi tersimpan di wa-version.json (mis. 2.3000.1056658690),
//     ditulis resolveWaVersion tiap bot connect.
//
// Nilai yang gagal dibaca dikembalikan "" dan tidak ditampilkan.
func menuVersions() (goVer, wmVer, waVer string) {
	goVer = runtime.Version()
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, dep := range info.Deps {
			if dep.Path == "go.mau.fi/whatsmeow" {
				wmVer = dep.Version
				break
			}
		}
	}
	if b, err := os.ReadFile("wa-version.json"); err == nil {
		var v []int
		if err := json.Unmarshal(b, &v); err == nil && len(v) == 3 {
			waVer = fmt.Sprintf("%d.%d.%d", v[0], v[1], v[2])
		}
	}
	return goVer, wmVer, waVer
}

// menuThumbnail ambil gambar thumbnail .menu/.ping:
//  1. MenuImageURL di settings (kalau diisi),
//  2. foto profil owner (nomor pertama di Owner),
//  3. preview foto profil owner (kecil, sering tersedia bila yang penuh gagal),
//  4. nil → dikirim sebagai teks biasa.
func menuThumbnail(conn *libs.IClient) []byte {
	if settings.MenuImageURL != "" {
		if b, err := conn.GetBytes(settings.MenuImageURL); err == nil && len(b) > 0 {
			return b
		}
	}
	if owner := displayOwner(); owner != "" {
		ownerJID := types.NewJID(owner, types.DefaultUserServer)
		if info, err := conn.WA.GetProfilePictureInfo(context.Background(), ownerJID, &whatsmeow.GetProfilePictureParams{}); err == nil && info != nil && info.URL != "" {
			if b, err := conn.GetBytes(info.URL); err == nil && len(b) > 0 {
				return b
			}
		}
		if info, err := conn.WA.GetProfilePictureInfo(context.Background(), ownerJID, &whatsmeow.GetProfilePictureParams{Preview: true}); err == nil && info != nil && info.URL != "" {
			if b, err := conn.GetBytes(info.URL); err == nil && len(b) > 0 {
				return b
			}
		}
	}
	return nil
}

func init() {
	libs.NewCommands(&libs.ICommand{
		Name:     "menu",
		As:       []string{"menu"},
		Tags:     "main",
		IsPrefix: true,
		Execute:  menu,
	})
}
