package libs

import (
	"context"
	"hisoka/src/helpers"
	"strings"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	waTypes "go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/proto"
)

func SerializeMessage(mess *events.Message, conn *IClient) *IMessage {
        var media whatsmeow.DownloadableMessage
        var text string
        var args []string
        var owner []string
        var isOwner = false
        var isMedia string
        var sender waTypes.JID

        if mess.Info.AddressingMode == "lid" {
                sender = mess.Info.SenderAlt
        } else {
                sender = mess.Info.Sender
        }

        mess.Message = helpers.ParseMessage(mess)
        body := helpers.GetTextMessage(mess)
        command := strings.ToLower(strings.Split(body, " ")[0])
        // Owner dari data/wilykun.json (realtime — .mode / edit file
        // langsung berlaku tanpa restart), cocok PERSIS (bukan substring
        // seperti kode lama).
        //
        // Identitas pengirim dicek dari SEMUA alamat yang ada (sender
        // hasil AddressingMode + Info.Sender mentah + Info.SenderAlt),
        // masing-masing juga versi PN-nya bila beralamat LID — resolve
        // via store lokal (tanpa jaringan, seperti hook readsw).
        // Alasan: pesan dari akun bot sendiri / owner sering datang
        // beralamat LID (mis. 274255723921630@lid = nomor bot
        // 6289681008411) dengan SenderAlt kosong — tanpa resolve,
        // IsOwner selalu false dan command owner (.mode, .emoji,
        // .readsw, $, c) diam-diam diabaikan. Nomor bot sendiri juga
        // owner — supaya di mode self, perintah yang dikirim dari akun
        // bot (device lain) tetap direspon.
        owner = helpers.WilykunOwners()
        ownerNums := map[string]bool{}
        for _, v := range owner {
                if d := helpers.NormalizeWilykunNumber(v); d != "" {
                        ownerNums[d] = true
                }
        }
        var botUser string
        if conn.WA.Store != nil && conn.WA.Store.ID != nil {
                botUser = conn.WA.Store.ID.ToNonAD().User
        }
        for _, id := range senderIdentities(conn, mess, sender) {
                nid := helpers.NormalizeWilykunNumber(id)
                if ownerNums[nid] || (botUser != "" && nid == botUser) {
                        isOwner = true
                        break
                }
        }

        if strings.HasPrefix(body, "@"+conn.WA.Store.ID.ToNonAD().User) {
                body = strings.Trim(strings.Replace(body, "@"+conn.WA.Store.ID.ToNonAD().User, "", 1), " ")
        }

        if HasCommand(command) {
                text = strings.Join(strings.Split(body, " ")[1:], ` `)
                args = helpers.ArrayFilter(strings.Split(text, " "), "")
        } else {
                text = body
                args = helpers.ArrayFilter(strings.Split(body, " "), "")
        }

        quotedMsg := helpers.ParseQuotedMessage(mess.Message)

        if quotedMsg != nil {
                media = helpers.GetMediaMessage(quotedMsg)
                isMedia = helpers.GetMediaType(quotedMsg)
        } else if mess.Message != nil {
                media = helpers.GetMediaMessage(mess.Message)
                isMedia = helpers.GetMediaType(mess.Message)
        } else {
                media = nil
        }

        return &IMessage{
                Info:       mess.Info,
                Sender:     sender,
                IsOwner:    isOwner,
                Body:       body,
                Text:       text,
                Args:       args,
                Command:    command,
                Message:    mess.Message,
                IsMedia:    isMedia,
                Media:      media,
                Expiration: helpers.GetContextInfo(mess.Message).GetExpiration(),
                Quoted:     helpers.GetContextInfo(mess.Message),
                Reply: func(text string, opts ...whatsmeow.SendRequestExtra) (whatsmeow.SendResponse, error) {
                        var Expiration uint32
                        if helpers.GetContextInfo(mess.Message) != nil {
                                Expiration = helpers.GetContextInfo(mess.Message).GetExpiration()
                        } else {
                                Expiration = uint32(0)
                        }
                        return conn.SendText(mess.Info.Chat, text, &waE2E.ContextInfo{
                                StanzaID:      &mess.Info.ID,
                                Participant:   proto.String(mess.Info.Sender.String()),
                                QuotedMessage: mess.Message,
                                Expiration:    &Expiration,
                        }, opts...)
                },
                React: func(emoji string, opts ...whatsmeow.SendRequestExtra) (whatsmeow.SendResponse, error) {
                        return conn.WA.SendMessage(context.Background(), mess.Info.Chat, conn.WA.BuildReaction(mess.Info.Chat, mess.Info.Sender, mess.Info.ID, emoji), opts...)
                },
        }
}

// senderIdentities — semua identitas pengirim yang mungkin, dipakai
// HANYA untuk cek owner (m.Sender tidak diubah). Tiap alamat
// dikembalikan apa adanya + versi PN-nya bila beralamat LID (resolve
// via store lokal whatsmeow, tanpa jaringan — sama seperti hook
// readsw). Urutan: sender hasil AddressingMode, Info.Sender mentah,
// Info.SenderAlt.
func senderIdentities(conn *IClient, mess *events.Message, sender waTypes.JID) []string {
        seen := map[string]bool{}
        var out []string
        add := func(j waTypes.JID) {
                if j.IsEmpty() {
                        return
                }
                if u := j.ToNonAD().User; u != "" && !seen[u] {
                        seen[u] = true
                        out = append(out, u)
                }
                if j.Server == waTypes.HiddenUserServer && conn != nil && conn.WA != nil &&
                        conn.WA.Store != nil && conn.WA.Store.LIDs != nil {
                        if pn, err := conn.WA.Store.LIDs.GetPNForLID(context.Background(), j); err == nil && !pn.IsEmpty() {
                                if u := pn.ToNonAD().User; u != "" && !seen[u] {
                                        seen[u] = true
                                        out = append(out, u)
                                }
                        }
                }
        }
        add(sender)
        add(mess.Info.Sender)
        add(mess.Info.SenderAlt)
        return out
}
