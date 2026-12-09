package linkmeta

import "testing"

// 网页标题 / 图标解析吃的是任意网站返回的内容：任何输入都不能 panic。
func FuzzExtract(f *testing.F) {
	f.Add(`<html><head><title>标题</title><link rel="icon" href="/f.ico"></head></html>`, "https://example.org/a")
	f.Add(`<meta property="og:title" content="x"><link rel=icon href=//cdn/x.png>`, "https://example.org")
	f.Add(`<title>`, "")
	f.Add("<link rel=\"shortcut icon\" href=\"data:image/png;base64,AAAA\"", "not a url")
	f.Fuzz(func(t *testing.T, html, base string) {
		Extract(html, base)
		Origin(base)
		Detect(html)
	})
}

func FuzzDecodeIcon(f *testing.F) {
	f.Add([]byte("\x89PNG\r\n\x1a\n"))
	f.Add([]byte{0, 0, 1, 0, 1, 0, 16, 16, 0, 0, 1, 0, 32, 0, 0xff, 0xff, 0xff, 0x7f, 22, 0, 0, 0}) // ICO 头，长度与偏移离谱
	f.Add([]byte("GIF89a"))
	f.Fuzz(func(t *testing.T, b []byte) {
		DecodeIcon(b)
	})
}
