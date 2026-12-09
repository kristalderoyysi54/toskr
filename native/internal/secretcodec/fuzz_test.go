package secretcodec

import "testing"

// 秘文识别 / 解开吃的是剪贴板里的任意文字：任何输入都不能 panic，不像秘文的不能报成解开。
func FuzzOpen(f *testing.F) {
	keys := []Key{{ID: "k1", Label: "测试", Passphrase: "correct horse"}}
	for _, st := range []Style{StyleClassic, StyleCode, StyleLog, StyleQuote} {
		s, err := Seal("第一行\n第二行", "correct horse", st)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(s)
	}
	f.Add("话说")
	f.Add("")
	f.Fuzz(func(t *testing.T, text string) {
		r := Open(text, keys)
		if r.Status == "plaintext" && !IsEnvelope(text) {
			t.Fatalf("不是秘文却解开了：%q", text)
		}
		Fingerprint(text)
	})
}
