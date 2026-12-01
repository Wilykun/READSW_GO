package commands

import (
	"context"
	"fmt"
	"hisoka/src/helpers"
	"hisoka/src/libs"
	"math/rand"
	"sync"
	"time"

	"go.mau.fi/whatsmeow/types"
)

// seenStatusIDs — dedup ID status (seperti swSet di ReadSwEsm_V1):
// satu status cukup diproses sekali walau event-nya datang dua kali.
var seenStatusIDs sync.Map

// readsw — port dari ReadSwEsm_V1 (SEMUA_FITUR/event/event.js, bot utama).
// ReadSW + ReactionSW itu SATU fitur dengan SATU delay — delay-nya
// NYATU BARENGAN, bukan kepisah:
//
//  1. Status masuk (status@broadcast); status sendiri (fromMe) dilewati,
//     begitu juga reaksi/pesan sistem (bukan story asli).
//  2. Emoji acak dipilih dari pool JSON (helpers.GetRandomEmoji — baca
//     data/emoji.json tiap status, realtime seperti Node).
//  3. SATU delay acak 1–20 detik (randomDelay ? rand(delayMinMs..delayMaxMs)
//     : fixedDelayMs) — persis config.json autoReadStory Node. Delay ini
//     dihitung SEKALI di awal dan dipakai barengan untuk read + react.
//     Setting delay diatur via .readsw delay, tersimpan di data/readsw.json
//     (JSON, realtime — dibaca ulang tiap status, tanpa restart).
//  4. Sesudah delay, dalam SATU alur (tanpa goroutine terpisah lagi):
//     read dulu (receipt, ditunggu selesai) → react LANGSUNG sesudahnya
//     tanpa jeda tambahan → satu kartu log gabungan.
//     Persis Node: `await sleep(delayMs)` lalu
//     `await Promise.all([readPromise, reactPromise])`.
//  5. Read pakai semua varian key (Node: receiptKeys — participant asli,
//     LID, PN hasil resolve) supaya WA cocokkan dengan state story.
//  6. Reaksi HANYA bila nomor pengirim (PN) ketemu; LID saja → read only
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

			// Config live dari JSON (realtime — .readsw delay langsung
			// berlaku tanpa restart). Nonaktif → tidak baca/react.
			cfg := helpers.LoadReadswConfig()
			if !cfg.Enabled {
				return
			}

			// Resolusi sender — PN diutamakan (m.Sender sudah resolve
			// via SenderAlt), fallback ke sender asli.
			senderJID := m.Sender
			if senderJID.IsEmpty() {
				senderJID = m.Info.Sender
			}
			senderIsLID := senderJID.IsEmpty() || senderJID.Server == types.HiddenUserServer

			// Coba resolve LID → PN via store whatsmeow (Node:
			// signalRepository lidMapping.getPNForLID) supaya react
			// bisa jalan walau sender aslinya LID.
			resolvedPN := senderJID
			if senderIsLID && !senderJID.IsEmpty() {
				if pn, err := conn.WA.Store.LIDs.GetPNForLID(context.Background(), senderJID); err == nil && !pn.IsEmpty() {
					resolvedPN = pn
					senderIsLID = false
				}
			}

			// Emoji acak dari pool JSON (realtime, seperti Node).
			randomEmoji := helpers.GetRandomEmoji()

			// SATU delay — dihitung sekali di awal, dipakai barengan
			// untuk read + react (Node: delayMs dihitung sekali).
			delayMs := cfg.FixedDelayMs
			if cfg.RandomDelay {
				span := cfg.DelayMaxMs - cfg.DelayMinMs
				if span < 0 {
					span = 0
				}
				delayMs = cfg.DelayMinMs + rand.Intn(span+1)
			}
			delay := time.Duration(delayMs) * time.Millisecond

			// Jalan di goroutine sendiri (seperti handler async di Node):
			// delay 1–20 detik tidak boleh menahan pemrosesan pesan lain.
			go func() {
				// SATU delay — read + react SAMA-SAMA nunggu delay ini.
				time.Sleep(delay)

				// Cek ulang setting live sesudah delay (Node: re-check
				// config sebelum read/react — .readsw yang diubah saat
				// delay berjalan ikut berlaku).
				liveCfg := helpers.LoadReadswConfig()
				shouldReact := liveCfg.Enabled && liveCfg.AutoReaction && !senderIsLID

				// [1] READ dulu — receipt ke semua varian key (Node:
				// receiptKeys), ditunggu selesai, satu alur.
				for _, variant := range receiptSenders(m.Info.Sender, senderJID, resolvedPN) {
					if err := conn.WA.MarkRead(
						context.Background(),
						[]types.MessageID{m.Info.ID},
						m.Info.Timestamp,
						m.Info.Chat,
						variant,
						types.ReceiptTypeRead,
					); err != nil {
						helpers.ErrorLogger.Println("MarkRead status:", err)
					}
				}

				// [2] REACT langsung sesudah read — tanpa jeda tambahan.
				// Barengan dalam satu alur yang sama.
				if shouldReact {
					if _, err := m.React(randomEmoji); err != nil {
						helpers.ErrorLogger.Println("React status:", err)
					}
				}

				// Satu kartu log gabungan (Node: logsw, ada Delay-nya).
				delayStr := fmt.Sprintf("⏱ %.1f dtk", delay.Seconds())
				if shouldReact {
					helpers.StatusViewReactLog(m.Info.PushName, resolvedPN.User, randomEmoji+"  "+delayStr)
				} else if senderIsLID {
					helpers.StatusViewLog(m.Info.PushName, resolvedPN.User+"  ⏭️ Skip (LID)")
				} else {
					helpers.StatusViewLog(m.Info.PushName, resolvedPN.User)
				}
			}()
		},
	})
}

// receiptSenders — varian sender untuk receipt (Node: receiptKeys):
// participant asli dari key, lalu LID & PN hasil resolve — didedup.
func receiptSenders(raw, sender, resolved types.JID) []types.JID {
	seen := map[string]bool{}
	var out []types.JID
	for _, j := range []types.JID{raw, sender, resolved} {
		if j.IsEmpty() {
			continue
		}
		key := j.String()
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, j)
	}
	return out
}
