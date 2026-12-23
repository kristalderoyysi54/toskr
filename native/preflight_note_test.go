package main

import (
	"image"
	"strings"
	"testing"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 发2：图片卡的文字备注会一起贴出去，预检、预览和化名都要算上它；替换只改这次发送的副本。
func TestImageNoteCheckedBeforeSend(t *testing.T) {
	orig, origGo := pfOCR, pfGo
	t.Cleanup(func() { pfOCR, pfGo = orig, origGo })
	pfGo = func(f func()) { f() }
	pfOCR = func(*image.RGBA) ([]macos.OCRLine, error) { return nil, nil }
	a, tt := testApp(t)
	tt.SetSize(380, 900)
	sys := &pngSys{}
	a.sys = sys
	a.target = macos.FrontApp{PID: 42, Name: "Cursor"}
	if msg := a.addAliasEntity("", "星河项目"); msg != "" {
		t.Fatal(msg)
	}
	mail := "carol" + "@corp.io"
	n := imageNote(t, a)
	note := "星河项目的后台，账号 " + mail
	_ = a.store.Update(n.ID, note)
	n = mustNote(t, a, n.ID)
	a.send([]store.Note{n})
	tt.Frame()
	tt.Frame()
	if len(a.pf.items) != 1 {
		t.Fatalf("备注里的邮箱要列进预检：%+v", a.pf.items)
	}
	if len(a.pfAliasHits()) != 1 {
		t.Error("备注里的词典词要化名")
	}
	if !strings.Contains(a.pfAssembled(), mail) || !tt.HasText("随图发送的备注") {
		t.Errorf("预览里要有备注：%q %v", a.pfAssembled(), tt.Texts())
	}
	shotLD(t, a, tt, "pf-image-note")
	if err := tt.Click("一键全部替换"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	_ = tt.Click("发送")
	waitFor(t, func() bool { sys.pmu.Lock(); defer sys.pmu.Unlock(); return len(sys.pngs) > 1 })
	for _, s := range sys.sent() {
		if strings.Contains(s, mail) || strings.Contains(s, "星河项目") {
			t.Fatalf("发出去的还带着原文：%q", s)
		}
	}
	if got := mustNote(t, a, n.ID); got.Text != note {
		t.Fatalf("原卡备注不变：%q", got.Text)
	}
}
