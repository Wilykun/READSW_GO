package conn

import (
        "context"
        "encoding/json"
        "hisoka/src/handlers"
        "hisoka/src/helpers"
        "hisoka/src/settings"
        "os"
        "os/signal"
        "regexp"
        "strings"
        "syscall"
        "time"

        _ "hisoka/src/commands"

        _ "github.com/mattn/go-sqlite3"
        "github.com/mdp/qrterminal"
        "go.mau.fi/whatsmeow"
        "go.mau.fi/whatsmeow/proto/waCompanionReg"
        "go.mau.fi/whatsmeow/store"
        "go.mau.fi/whatsmeow/store/sqlstore"
        "go.mau.fi/whatsmeow/types"
        "google.golang.org/protobuf/proto"
)

type Template struct {
        Nama   string
        Status bool
}

func init() {
        store.DeviceProps.PlatformType = waCompanionReg.DeviceProps_EDGE.Enum()
        store.DeviceProps.Os = proto.String("Linux")
}

// resolveWaVersion pilih versi WA Web untuk handshake. Urutan: (1) versi
// tersimpan di wa-version.json bila lebih baru dari bawaan — versi live
// yang baru naik kadang belum diterima soket WA (405), sementara versi
// tersimpan sudah terbukti jalan (dipakai bot Node); (2) fetch live dari
// web.whatsapp.com; (3) versi bawaan whatsmeow (saat ini 2.3000.1054751086,
// whatsmeow Nov 2026 — versi April 2026 yang lama, 2.3000.1037753511,
// sudah basi dan WA menutup soket dengan 405).
func resolveWaVersion() {
        bundled := store.GetWAVersion()
        if data, err := os.ReadFile("wa-version.json"); err == nil {
                var saved store.WAVersionContainer
                if err := json.Unmarshal(data, &saved); err == nil && !saved.IsZero() && bundled.LessThan(saved) {
                        store.SetWAVersion(saved)
                        helpers.Step("Versi WA: " + saved.String() + " (tersimpan)")
                        return
                }
        }
        ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
        defer cancel()
        if latest, err := whatsmeow.GetLatestVersion(ctx, nil); err == nil {
                store.SetWAVersion(*latest)
                if data, err := json.Marshal(latest); err == nil {
                        _ = os.WriteFile("wa-version.json", data, 0644)
                }
                helpers.Step("Versi WA: " + latest.String() + " (live)")
                return
        } else {
                helpers.SocketDown("Gagal ambil versi WA live: " + err.Error())
        }
        helpers.Step("Versi WA: " + store.GetWAVersion().String() + " (bawaan)")
}

func StartClient() {
        helpers.Banner()
        resolveWaVersion()

        ctx := context.Background()
        dbLog := helpers.PrettyWALogger("db")
        container, err := sqlstore.New(ctx, "sqlite3", "file:session.db?_foreign_keys=on&_journal_mode=WAL&_busy_timeout=10000&_synchronous=NORMAL", dbLog)
        if err != nil {
                panic(err)
        }
        handler := handlers.NewHandler(container)
        helpers.Step("Menyiapkan socket…")
        conn := handler.Client()
        conn.PrePairCallback = func(jid types.JID, platform, businessName string) bool {
                helpers.Connected()
                return true
        }

        if conn.Store.ID == nil {
                // No ID stored, new login — cara login dipilih dari settings.
                // "pairing" butuh PairingNumber; sisanya (termasuk "qr" dan
                // PairingNumber kosong) jatuh ke QR.
                pairingNumber := settings.PairingNumber
                usePairing := settings.LoginMethod == "pairing" && pairingNumber != ""
                if settings.LoginMethod == "pairing" && pairingNumber == "" {
                        helpers.SocketDown("LoginMethod 'pairing' tapi PairingNumber kosong — pakai QR saja.")
                }

                if usePairing {
                        pairingNumber = regexp.MustCompile(`\D+`).ReplaceAllString(pairingNumber, "")
                        handler.PairingNumber = pairingNumber

                        if err := conn.Connect(); err != nil {
                                panic(err)
                        }

                        var code string
                        for attempt := 1; ; attempt++ {
                                var err error
                                code, err = conn.PairPhone(context.Background(), pairingNumber, true, whatsmeow.PairClientChrome, "Edge (Linux)")
                                if err == nil {
                                        break
                                }
                                if strings.Contains(err.Error(), "rate-overlimit") || strings.Contains(err.Error(), "429") {
                                        wait := time.Duration(15*attempt) * time.Second
                                        if wait > 60*time.Second {
                                                wait = 60 * time.Second
                                        }
                                        helpers.SocketDown("WhatsApp rate-limit, tunggu " + wait.String() + " lalu coba lagi…")
                                        time.Sleep(wait)
                                        continue
                                }
                                panic(err)
                        }

                        handler.MarkPairIssued()
                        helpers.PairingPanel(pairingNumber, code)
                } else {
                        qrChan, _ := conn.GetQRChannel(context.Background())
                        if err := conn.Connect(); err != nil {
                                panic(err)
                        }

                        shown := false
                        for evt := range qrChan {
                                switch string(evt.Event) {
                                case "code":
                                        if !shown {
                                                helpers.QRPanel()
                                                shown = true
                                        }
                                        // Simpan kode mentah supaya bisa dibuatkan
                                        // gambar QR (qr-code.txt) untuk di-scan.
                                        _ = os.WriteFile("qr-code.txt", []byte(evt.Code), 0644)
                                        qrterminal.GenerateHalfBlock(evt.Code, qrterminal.L, os.Stdout)
                                }
                        }
                }
        } else {
                // Already logged in, just connect
                if err := conn.Connect(); err != nil {
                        panic(err)
                }
                helpers.Connected()
        }

        // Heartbeat untuk watchdog (anticrash): disentuh saat konek + tiap
        // 5 menit selama konek. Watchdog restart bot bila file ini basi
        // >10 menit (zombie) atau proses mati.
        helpers.StartHeartbeat(conn.IsConnected, "data/heartbeat.txt", 5*time.Minute)

        // Listen to Ctrl+C (you can also do something else that prevents the program from exiting)
        c := make(chan os.Signal, 1)
        signal.Notify(c, os.Interrupt, syscall.SIGTERM)
        <-c

        conn.Disconnect()
}
