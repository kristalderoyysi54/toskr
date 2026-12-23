package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/store"
)

// 面1：同一组状态下，默认布局画出来的横幅、按钮、浮层和页签，Platinum 里也要有。
func TestPlatinumShowsWhatDefaultShows(t *testing.T) {
	old := curScheme
	t.Cleanup(func() { curScheme = old })
	for _, c := range []struct {
		name string
		set  func(a *app)
		want []string // 两种布局都要出现
	}{
		{"目录没接上", func(a *app) {
			a.dataDirMissing = "/Volumes/外置盘/Toskr"
			a.store.SetHold(store.ErrDirMissing)
		}, []string{"数据只读：自定义数据目录没接上", "接上后重试"}},
		{"更新版本写入", func(a *app) {
			_ = a.store.Flush()
			raw, _ := json.Marshal(map[string]any{"version": store.SchemaVersion + 1})
			if err := os.WriteFile(filepath.Join(a.store.Dir(), store.DataFile), raw, 0o600); err != nil {
				t.Fatal(err)
			}
			if err := a.store.ReloadFromDisk(); err != nil || !a.store.Newer() {
				t.Fatalf("夹具没做成「更新版本写入」%v", err)
			}
		}, []string{"数据只读：由更新版本的 Toskr 写入", "检查更新"}},
		{"有新版本", func(a *app) { a.upd.avail = &mygo.Update{Version: "9.9.9"} }, []string{"更新"}},
		{"等确认回车", func(a *app) { a.enterAsk = a.store.Notes() }, []string{"粘贴并回车", "仅粘贴"}},
		{"回复检查", func(a *app) {
			src := a.store.Notes()[0]
			a.finishDeliver(a.target, []string{src.ID}, []string{src.Text}, nil, 0, sendRedaction{counts: map[string]int{}}, "稳妥发送", core.CheckVerified, nil)
			reply, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Text: "回复"})
			a.store.LinkResult(a.store.Deliveries()[0].ID, reply.ID)
			reply, _ = a.store.Note(reply.ID)
			a.openVerify(reply)
		}, []string{"回复检查", "加检查条件"}},
		{"页签", func(a *app) {
			a.patchSettings(func(s *store.Settings) {
				s.ClipboardWatch = false
				s.PageOrder = store.MovePage(s.PageOrder, "tasks", "notes")
			})
			for range 3 {
				a.store.AddTask(store.Task{Text: "过期", DueAt: a.now().Add(-time.Hour)})
			}
			a.reload()
		}, []string{"任务", "3"}},
	} {
		for _, scheme := range []string{old, "platinum"} {
			curScheme = scheme
			a, _ := testApp(t, "一张卡")
			c.set(a)
			tt := ui.NewTester(a.panelView, 380, 760)
			tt.Frame()
			tt.Advance(time.Second)
			tt.Frame()
			texts := tt.Texts()
			for _, w := range c.want {
				if !slices.ContainsFunc(texts, func(s string) bool { return s == w || len([]rune(w)) > 1 && strings.Contains(s, w) }) {
					t.Errorf("%s · %q 缺 %q：%v", c.name, scheme, w, texts[:min(30, len(texts))])
				}
			}
			if c.name == "页签" {
				notes, _ := tt.Find("笔记")
				tasks, _ := tt.Find("任务")
				if tt.HasText("剪贴") || tasks.X > notes.X {
					t.Errorf("%q 页签要按设置的顺序和开关：%v", scheme, texts[:min(30, len(texts))])
				}
			}
			if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" && scheme == "platinum" {
				save(t, filepath.Join(dir, "pt-"+c.name+".png"), tt.Image())
			}
		}
	}
}
