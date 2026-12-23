package main

import (
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

func TestCopiedFilesBecomeImagesOrPaths(t *testing.T) {
	a, tt := testApp(t)
	dir := t.TempDir()
	finder := macos.FrontApp{PID: 9, Name: "访达", BundleID: "com.apple.finder"}
	var imgs []string
	for i, name := range []string{"截图 1.png", "b.png", "c.png"} {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, colorPNG(t, 40+i, 30, color.RGBA{uint8(60 * i), 90, 120, 255}), 0o600); err != nil {
			t.Fatal(err)
		}
		imgs = append(imgs, p)
	}
	clips := func() []store.Note { return a.store.Section(store.SectionClipboard) }

	// 三张图片 → 三张图片卡，标题是文件名，顺序同访达
	a.addClipFiles(core.ClipEvent{Files: imgs, Source: finder})
	got := clips()
	if len(got) != 3 || got[0].Kind != "image" || got[0].Title != "截图 1.png" || got[0].ImageW != 40 || got[2].Title != "c.png" {
		t.Fatalf("%+v", got)
	}
	// 夹着别的文件 → 一条，正文是全部路径
	pdf := filepath.Join(dir, "合同.pdf")
	a.addClipFiles(core.ClipEvent{Files: []string{pdf, imgs[1], imgs[2]}, Source: finder})
	if got = clips(); len(got) != 4 || got[0].Text != strings.Join([]string{pdf, imgs[1], imgs[2]}, "\n") || got[0].Title != "合同.pdf 等 3 个文件" {
		t.Fatalf("%+v", got[0])
	}
	if s, ok := noteSendText(got[0]); !ok || !strings.HasPrefix(s, pdf) {
		t.Fatalf("发送应贴路径：%q", s)
	}
	// 单个文件：路径样式；路径里有空格时用标题写文件名
	a.addClipFiles(core.ClipEvent{Files: []string{pdf}, Source: finder})
	if _, base, ok := notePath(clips()[0]); !ok || base != "合同.pdf" {
		t.Fatalf("%+v", clips()[0])
	}
	a.addClipFiles(core.ClipEvent{Files: []string{"/Users/me/My Docs/a b.pdf"}, Source: finder})
	if n := clips()[0]; n.Title != "a b.pdf" || n.Text != "/Users/me/My Docs/a b.pdf" {
		t.Fatalf("%+v", n)
	}
	// 读不了的图片退回路径
	n0 := len(clips())
	bad := filepath.Join(dir, "坏的.png")
	_ = os.WriteFile(bad, []byte("x"), 0o600)
	a.addClipFiles(core.ClipEvent{Files: []string{bad}, Source: finder})
	if n := clips()[0]; len(clips()) != n0+1 || n.Kind == "image" || n.Text != bad {
		t.Fatalf("%+v", n)
	}
	// 别的应用附带位图：用位图，不读它的文件
	a.addClipFiles(core.ClipEvent{Files: []string{"/没有/这个.png"}, PNG: colorPNG(t, 77, 30, color.RGBA{1, 2, 3, 255}), W: 77, H: 30, Source: macos.FrontApp{Name: "微信"}})
	if n := clips()[0]; n.Kind != "image" || n.ImageW != 77 {
		t.Fatalf("%+v", n)
	}
	a.drainUpdates()
	a.switchPage(pageClip)
	tt.Frame()
	shotLD(t, a, tt, "clip-files")
}
