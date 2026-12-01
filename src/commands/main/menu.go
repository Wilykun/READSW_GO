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
	var str string
	str += fmt.Sprintf("Nah %s, Ini List Command nya\n\n", m.Info.PushName)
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

	// Footer: versi akurat (dibaca live dari runtime, bukan hardcode) +
	// link wa.me owner biar bisa diketuk langsung.
	goVer, wmVer, waVer := menuVersions()
	str += " *Version*\n"
	str += fmt.Sprintf("• Go: %s\n", goVer)
	if wmVer != "" {
		str += fmt.Sprintf("• Whatsmeow: %s\n", wmVer)
	}
	if waVer != "" {
		str += fmt.Sprintf("• WA Web: %s\n", waVer)
	}
	if len(helpers.WilykunOwners()) > 0 {
		str += "\n *Owner*\n"
		str += fmt.Sprintf("• https://wa.me/%s\n", helpers.WilykunOwners()[0])
	}

	// Thumbnail: kirim menu sebagai caption gambar (foto profil owner /
	// URL custom dari settings.MenuImageURL). Gagal ambil gambar →
	// fallback ke balasan teks biasa, menu tetap sampai.
	replyWithThumbnail(conn, m, str)
	return true
}

// replyWithThumbnail kirim teks sebagai caption gambar thumbnail
// (foto profil owner / MenuImageURL). Gagal ambil gambar atau gagal
// upload → fallback ke balasan teks biasa. Dipakai .menu dan .ping.
func replyWithThumbnail(conn *libs.IClient, m *libs.IMessage, text string) bool {
	if img := menuThumbnail(conn); img != nil {
		exp := m.Expiration
		ctxInfo := &waE2E.ContextInfo{
			StanzaID:      &m.Info.ID,
			Participant:   proto.String(m.Info.Sender.String()),
			QuotedMessage: m.Message,
			Expiration:    &exp,
		}
		if _, err := conn.SendImage(m.Info.Chat, img, text, ctxInfo); err == nil {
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

// menuThumbnail ambil gambar thumbnail .menu:
//  1. MenuImageURL di settings (kalau diisi),
//  2. foto profil owner (nomor pertama di Owner),
//  3. nil → menu dikirim sebagai teks biasa.
func menuThumbnail(conn *libs.IClient) []byte {
	if settings.MenuImageURL != "" {
		if b, err := conn.GetBytes(settings.MenuImageURL); err == nil && len(b) > 0 {
			return b
		}
	}
	if len(helpers.WilykunOwners()) > 0 {
		ownerJID := types.NewJID(helpers.WilykunOwners()[0], types.DefaultUserServer)
		info, err := conn.WA.GetProfilePictureInfo(context.Background(), ownerJID, &whatsmeow.GetProfilePictureParams{})
		if err == nil && info != nil && info.URL != "" {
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
