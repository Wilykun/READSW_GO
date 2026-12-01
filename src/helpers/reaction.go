package helpers

import (
	"sync/atomic"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types"
)

// ReactionRecipients — penerima react status (targeted, fork whatsmeow):
// hanya pemilik status + bot sendiri, persis Node statusJidList
// (Baileys: sendMessage(status@broadcast, {react}, {statusJidList})).
//
// Tanpa ini, SendMessage resolve daftar broadcast PENUH (semua kontak —
// akun ini 4327 orang) + SKD per peserta di bawah messageSendLock, jadi
// react antre bermenit-menit di belakang banjir status sementara read
// (receipt) melesat. Dengan 2 penerima, react semurah read.
//
// ownID berupa pointer (Store.ID) — bila nil/kosong (belum login),
// kembalikan hanya pengirim supaya tidak ada JID kosong di daftar.
func ReactionRecipients(ownID *types.JID, senderPN types.JID) []types.JID {
	if ownID == nil || ownID.IsEmpty() {
		return []types.JID{senderPN.ToNonAD()}
	}
	return []types.JID{ownID.ToNonAD(), senderPN.ToNonAD()}
}

var reactTimingSamples atomic.Int32

// LogReactTiming — bukti react murah: log timing 5 react pertama sesudah
// (re)start + tiap react yang antre >1 detik di messageSendLock.
// Sehat = Queue hitungan ms (targeted, 2 penerima). Antre detik/menit =
// regresi ke broadcast penuh / banjir status.
func LogReactTiming(resp whatsmeow.SendResponse) {
	q := resp.DebugTimings.Queue
	n := reactTimingSamples.Add(1)
	if n <= 5 || q > time.Second {
		t := resp.DebugTimings
		InfoLogger.Printf("react timing: queue=%s participants=%s encrypt=%s send=%s (sampel #%d)",
			q, t.GetParticipants, t.GroupEncrypt, t.Send, n)
	}
}
