package helpers

import (
	"testing"

	"go.mau.fi/whatsmeow/types"
)

// TestReactionRecipients — react targeted harus tepat 2 penerima (bot +
// pemilik status), keduanya JID polos tanpa device (ToNonAD), supaya
// fork BroadcastRecipients mengenkripsi hanya untuk mereka — bukan 4327 kontak.
func TestReactionRecipients(t *testing.T) {
	own := types.JID{User: "6289688206739", Server: types.DefaultUserServer, Device: 33}
	sender := types.JID{User: "6281393564657", Server: types.DefaultUserServer}
	got := ReactionRecipients(&own, sender)
	if len(got) != 2 {
		t.Fatalf("jumlah penerima = %d, mau 2", len(got))
	}
	if got[0].String() != "6289688206739@s.whatsapp.net" || got[0].Device != 0 {
		t.Fatalf("penerima[0] = %v (device %d), mau 6289688206739@s.whatsapp.net tanpa device", got[0], got[0].Device)
	}
	if got[1].String() != "6281393564657@s.whatsapp.net" || got[1].Device != 0 {
		t.Fatalf("penerima[1] = %v (device %d), mau 6281393564657@s.whatsapp.net tanpa device", got[1], got[1].Device)
	}
	// ownID nil (belum login) -> hanya pengirim, tanpa JID kosong.
	gotNil := ReactionRecipients(nil, sender)
	if len(gotNil) != 1 || gotNil[0].String() != "6281393564657@s.whatsapp.net" {
		t.Fatalf("own nil: penerima = %v, mau hanya pengirim", gotNil)
	}
}
