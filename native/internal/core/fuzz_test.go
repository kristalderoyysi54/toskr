package core

import (
	"testing"

	"github.com/toskr/native/internal/store"
)

// 剪贴板里的任意 HTML / 文字：富文本解析、密钥扫描、化名替换都不能 panic。
func FuzzParseRichHTML(f *testing.F) {
	f.Add("a", `<p>段落<img src="https://x/a.png"><b>粗</b></p>`, "https://example.org")
	f.Add("", `<table><tr><td><ul><li>`, "")
	f.Add("x", `<img src="data:image/png;base64,====">`, "file:///etc/passwd")
	f.Fuzz(func(t *testing.T, plain, html, url string) {
		ParseRichHTML(plain, html, url)
	})
}

func FuzzScan(f *testing.F) {
	f.Add("OPENAI_API_KEY=sk-" + "Ab3Ab3Ab3Ab3Ab3Ab3Ab3Ab3Ab3Ab3")
	f.Add("password: hunter2\nAKIA" + "ABCDEFGHIJKLMNOP")
	f.Add("-----BEGIN " + "PRIVATE KEY-----\nMIIB")
	dict := []store.AliasEntity{{OriginalText: "张三", Placeholder: "【人名1】"}, {OriginalText: "a", Placeholder: "b"}}
	f.Fuzz(func(t *testing.T, text string) {
		Scan(text, Rules{CustomFields: []string{"token"}})
		ScanComplete(text)
		MaskedPreview(text)
		ApplyAliases(text, dict)
		AliasOccurrences(text, dict)
	})
}
