package commands

import (
        "context"
        "fmt"
        "hisoka/src/helpers"
        "hisoka/src/libs"
        "hisoka/src/settings"
        "math/rand"
        "sync"
        "time"

        "go.mau.fi/whatsmeow/types"
)

// seenStatusIDs — dedup ID status (seperti swSet di ReadSwEsm_V1):
// satu status cukup diproses sekali walau event-nya datang dua kali.
var seenStatusIDs sync.Map

// readsw — port dari ReadSwEsm_V1 (index.js autoReadStory +
// src/helper/jadibot.js handleJadibotSW):
//
//  1. Status masuk (status@broadcast); status sendiri (fromMe) dilewati,
//     begitu juga reaksi/pesan sistem (bukan story asli).
//  2. Emoji acak dipilih dari pool (settings.StatusEmojis).
//  3. SATU delay acak 1–20 detik (randomDelay ? rand(delayMinMs..delayMaxMs)
//     : fixedDelayMs) — persis config.json autoReadStory Node.
//  4. Sesudah delay: cek ulang setting live, lalu read + react BARENGAN
//     (paralel, setelah delay yang sama).
//  5. Reaksi HANYA bila nomor pengirim (PN) ketemu; LID saja → read only
//     (Node: 'Skip (LID belum resolve)').
func init() {
        libs.NewCommands(&libs.ICommand{
                Before: func(conn *libs.IClient, m *libs.IMessage) {
                        if m.Info.Chat.String() != "status@broadcast" {
                                return
                        }
                        // Status sendiri jangan dibaca/direact (Node: fromMe
                        // diblokir untuk status@broadcast).
                        if m.Info.IsFromMe {
                                return
                        }
                        // Bukan story asli — hanya reaksi/sistem.
                        if m.Message.GetReactionMessage() != nil || m.Message.GetProtocolMessage() != nil {
                                return
                        }
                        // Dedup: sudah diproses → lewati.
                        if _, loaded := seenStatusIDs.LoadOrStore(m.Info.ID, true); loaded {
                                return
                        }

                        // Resolusi sender — PN diutamakan (m.Sender sudah
                        // resolve via SenderAlt), fallback ke sender asli.
                        // SerializeMessage sudah menjelaskan kenapa: sender
                        // "<id>@lid" diabaikan diam-diam oleh server pada
                        // jalur read-receipt.
                        senderJID := m.Sender
                        if senderJID.IsEmpty() {
                                senderJID = m.Info.Sender
                        }
                        senderIsLID := senderJID.IsEmpty() || senderJID.Server == types.HiddenUserServer

                        // Emoji acak dari pool Node (customEmojis emoji.json,
                        // mode custom). Kosong → fallback ❤️.
                        emojis := settings.StatusEmojis
                        randomEmoji := "❤️"
                        if len(emojis) > 0 {
                                rand.Seed(time.Now().UnixNano())
                                randomEmoji = emojis[rand.Intn(len(emojis))]
                        }

                        // SATU delay acak SEBELUM read+react (Node: delay
                        // dihitung sekali di awal, lalu dipakai barengan).
                        delayMs := settings.ReactFixedDelayMs
                        if settings.ReactRandomDelay {
                                span := settings.ReactDelayMaxMs - settings.ReactDelayMinMs
                                if span < 0 {
                                        span = 0
                                }
                                delayMs = settings.ReactDelayMinMs + rand.Intn(span+1)
                        }
                        delay := time.Duration(delayMs) * time.Millisecond

                        // Jalan di goroutine sendiri (seperti handler async
                        // di Node): delay 1–20 detik tidak boleh menahan
                        // pemrosesan pesan lain.
                        go func() {
                                time.Sleep(delay)

                                // Cek ulang setting live sesudah delay (Node:
                                // re-check config sebelum read/react).
                                shouldReact := settings.ReactStatus && !senderIsLID

                                // Read + react BARENGAN (paralel, setelah
                                // delay yang sama).
                                var wg sync.WaitGroup

                                wg.Add(1)
                                go func() {
                                        defer wg.Done()
                                        if err := conn.WA.MarkRead(
                                                context.Background(),
                                                []types.MessageID{m.Info.ID},
                                                m.Info.Timestamp,
                                                m.Info.Chat,
                                                senderJID,
                                                types.ReceiptTypeRead,
                                        ); err != nil {
                                                helpers.ErrorLogger.Println("MarkRead status:", err)
                                        }
                                }()

                                if shouldReact {
                                        wg.Add(1)
                                        go func() {
                                                defer wg.Done()
                                                if _, err := m.React(randomEmoji); err != nil {
                                                        helpers.ErrorLogger.Println("React status:", err)
                                                }
                                        }()
                                }

                                wg.Wait()

                                // Satu kartu log gabungan (Node: logsw, ada
                                // Delay-nya) — jangan dua kotak terpisah.
                                delayStr := fmt.Sprintf("⏱ %.1f dtk", delay.Seconds())
                                if shouldReact {
                                        helpers.StatusViewReactLog(m.Info.PushName, senderJID.User, randomEmoji+"  "+delayStr)
                                } else if senderIsLID {
                                        helpers.StatusViewLog(m.Info.PushName, senderJID.User+"  ⏭️ Skip (LID)")
                                } else {
                                        helpers.StatusViewLog(m.Info.PushName, senderJID.User)
                                }
                        }()
                },
        })
}
