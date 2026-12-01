package commands

import (
	"encoding/json"
	"hisoka/src/libs"
	"strings"

	"github.com/robertkrimen/otto"
)

// codeBlock — bungkus teks jadi blok kode WA (```...```). "```" di dalam
// isi diganti "”'" supaya blok tidak putus di tengah. Kosong → "(kosong)".
// Dipakai .c (eval JS) dan .$ (shell) — outputnya memang kode/teks mentah.
func codeBlock(s string) string {
	if strings.TrimSpace(s) == "" {
		return "_(kosong)_"
	}
	return "```\n" + strings.ReplaceAll(s, "```", "'''") + "\n```"
}

func init() {
	libs.NewCommands(&libs.ICommand{
		Name:     `c`,
		As:       []string{"c"},
		Tags:     "owner",
		IsPrefix: false,
		IsOwner:  true,
		Execute: func(conn *libs.IClient, m *libs.IMessage) bool {
			vm := otto.New()
			vm.Set("M", m)
			vm.Set("Conn", conn)

			h, err := vm.Run(m.Text)
			if err != nil {
				m.Reply("❌ *Error:*\n" + codeBlock(err.Error()))
				return false
			}

			if h.IsObject() {
				var data interface{}
				h, _ := vm.Run("JSON.stringify(" + m.Text + ")")
				json.Unmarshal([]byte(h.String()), &data)
				pe, _ := json.MarshalIndent(data, "", "  ")
				m.Reply(codeBlock(string(pe)))
			} else {
				m.Reply(codeBlock(h.String()))
			}

			return true
		},
	})
}
