package main

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 性能基线：按本机真实规模（约 2200 条剪贴 + 100 条笔记）量高频路径。
// go test -run '^$' -bench Perf -benchmem .

func perfApp(b *testing.B) (*app, *ui.Tester) {
	b.Helper()
	st, err := store.OpenDir(b.TempDir(), bytes.Repeat([]byte{1}, 32))
	if err != nil {
		b.Fatal(err)
	}
	apps := []struct{ name, bundle string }{{"微信", "com.tencent.xinWeChat"}, {"Safari", "com.apple.Safari"}, {"终端", "com.apple.Terminal"}, {"VS Code", "com.microsoft.VSCode"}}
	base := time.Now().Add(-48 * time.Hour)
	for i := range 2200 {
		ap := apps[i%len(apps)]
		n := store.Note{Section: store.SectionClipboard, Text: fmt.Sprintf("第 %d 条：下午的评审改到 4 点，会议室换成 3F。剪贴板那块记得演示新列表 #%d", i, i%37),
			SourceApp: ap.name, BundleID: ap.bundle, CreatedAt: base.Add(time.Duration(i) * time.Minute)}
		if i%9 == 0 {
			n.Kind, n.Text, n.URL = "link", fmt.Sprintf("https://example.org/docs/%d", i), fmt.Sprintf("https://example.org/docs/%d", i)
		}
		if _, _, err := st.Add(n); err != nil {
			b.Fatal(err)
		}
	}
	for i := range 100 {
		st.Add(store.Note{Section: store.SectionInbox, Text: fmt.Sprintf("笔记 %d：发布前在正式身份包上再走一遍更新链路", i), SourceApp: "备忘录"})
	}
	a := newApp(nopSys{}, st)
	a.permAX = true
	st.OnChange(a.reload)
	tt := ui.NewTester(a.panelView, 380, 760)
	tt.Frame()
	return a, tt
}

func BenchmarkPerfSearch(b *testing.B) {
	a, _ := perfApp(b)
	notes := a.store.Notes()
	b.ResetTimer()
	for b.Loop() {
		store.SearchAt(notes, "评审 3F", time.Now())
	}
}

func BenchmarkPerfReloadClip(b *testing.B) {
	a, _ := perfApp(b)
	a.page = pageClip
	b.ResetTimer()
	for b.Loop() {
		a.reload()
	}
}

func BenchmarkPerfFrameClip(b *testing.B) {
	a, tt := perfApp(b)
	a.page = pageClip
	a.reload()
	tt.Frame()
	b.ResetTimer()
	for b.Loop() {
		a.invalidateAll()
		tt.Frame()
	}
}

func BenchmarkPerfFrameNotes(b *testing.B) {
	a, tt := perfApp(b)
	a.page = pageNotes
	a.reload()
	tt.Frame()
	b.ResetTimer()
	for b.Loop() {
		a.invalidateAll()
		tt.Frame()
	}
}

func BenchmarkPerfFrameClipSearch(b *testing.B) {
	a, tt := perfApp(b)
	a.page = pageClip
	a.query = "评审"
	a.reload()
	tt.Frame()
	b.ResetTimer()
	for b.Loop() {
		a.invalidateAll()
		tt.Frame()
	}
}
