package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// sheetTester：接住下一扇确认窗，在无头测试里画出来。
func sheetTester(t *testing.T) func() *ui.Tester {
	t.Helper()
	var cw *confirmWin
	old := openSheet
	openSheet = func(s confirmSpec, answer func(bool)) { cw = &confirmWin{spec: s, answer: answer} }
	t.Cleanup(func() { openSheet, importPreview = old, nil })
	return func() *ui.Tester {
		t.Helper()
		if cw == nil {
			t.Fatal("没有弹出小窗")
		}
		w := cw
		cw = nil
		tt := ui.NewTester(func(c *ui.Context) {
			bd := gray(0.96, 1)
			if tok(c).dark {
				bd = gray(0.16, 1)
			}
			if w.answer != nil {
				confirmView(c, w)
			}
			c.Root().Background(bd)
		}, confirmW, 320)
		tt.Frame()
		return tt
	}
}

func sheetShot(t *testing.T, tt *ui.Tester, name string) {
	if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
		for _, dark := range []bool{false, true} {
			tt.SetDark(dark)
			tt.Frame()
			tt.Frame()
			save(t, filepath.Join(dir, name+"-"+map[bool]string{false: "light", true: "dark"}[dark]+".png"), tt.Image())
		}
		tt.SetDark(false)
		tt.Frame()
	}
}

func sheetClick(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	tt.Frame()
	if err := tt.Click(label); err != nil {
		t.Fatal(label, err, tt.Texts())
	}
	tt.Frame()
}

// 没设密码就点「导出…」：先出小窗；太短、两次不一样都就地提示；设好接着导出，之后直接导出；也能不设直接导出。
func TestBackupPasswordSheet(t *testing.T) {
	a, _ := testApp(t)
	sheet := sheetTester(t)
	path := filepath.Join(t.TempDir(), "x.toskr-backup")
	oldSave := backupSavePath
	backupSavePath = func(*app) string { return path }
	t.Cleanup(func() { backupSavePath = oldSave })
	a.openSettingsState()
	a.setJump = "数据与备份"
	set := ui.NewTester(a.settingsView, 1040, 760)
	settled(set, false)
	if !set.HasText("没设密码的备份只能在这台电脑打开") {
		t.Fatal(set.Texts())
	}
	sheetShot(t, set, "backup-row-off")

	sheetClick(t, set, "导出…")
	tt := sheet()
	sheetShot(t, tt, "backup-sheet")
	sheetClick(t, tt, "只在本机用，直接导出")
	if _, err := os.Stat(path); err != nil || a.store.HasBackupPassword() {
		t.Fatal("应直接导出，不设密码", err)
	}
	_ = os.Remove(path)

	sheetClick(t, set, "导出…")
	tt = sheet()
	tt.Type("short")
	sheetClick(t, tt, "设置密码并导出")
	if !tt.HasText("至少 8 个字符") {
		t.Fatal(tt.Texts())
	}
	sheetClick(t, tt, "密码")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("short-but-longer")
	tt.Frame()
	if tt.HasText("至少 8 个字符") {
		t.Fatal("改了输入后提示应收起")
	}
	sheetClick(t, tt, "再输一次")
	tt.Type("different")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !tt.HasText("两次输入的不一样") || a.store.HasBackupPassword() {
		t.Fatal(tt.Texts())
	}
	sheetShot(t, tt, "backup-sheet-err")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("short-but-longer")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if _, err := os.Stat(path); err != nil || !a.store.HasBackupPassword() {
		t.Fatal("应设好密码并导出", err, tt.Texts())
	}
	_ = os.Remove(path)
	settled(set, false)
	if !set.HasText("已设置") || !set.HasText("每天一次，用备份密码可以在别的电脑恢复") {
		t.Fatal(set.Texts())
	}
	sheetShot(t, set, "backup-row-on")
	sheetClick(t, set, "导出…")
	if _, err := os.Stat(path); err != nil {
		t.Fatal("设过密码应直接导出", err)
	}
	sheetClick(t, set, "更改密码…")
	sheetClick(t, sheet(), "以后不用密码")
	if a.store.HasBackupPassword() {
		t.Fatal("应去掉密码")
	}
}

// 换了电脑：导入时问密码，输错就地重试；整份恢复前确认，默认勾上「同时带回…」。
func TestBackupRestoreOnAnotherMac(t *testing.T) {
	src, _ := store.OpenDir(t.TempDir(), bytes.Repeat([]byte{5}, 32))
	_, _, _ = src.Add(store.Note{Section: store.SectionInbox, Text: "旧电脑的笔记"})
	st := src.Settings()
	st.AIActions = []store.AIAction{{ID: "x", Label: "总结"}}
	_ = src.SetSettings(st)
	_ = src.SetBackupPassword("correct horse")
	path := filepath.Join(t.TempDir(), "x.toskr-backup")
	if _, err := src.ExportBackup(path); err != nil {
		t.Fatal(err)
	}

	a, _ := testApp(t)
	sheet := sheetTester(t)
	a.openBackup(path)
	tt := sheet()
	sheetShot(t, tt, "backup-ask")
	tt.Type("wrong")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !tt.HasText("密码不对，再试一次") || importPreview != nil {
		t.Fatal(tt.Texts())
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("correct horse")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if importPreview == nil {
		t.Fatal("密码对了应打开备份", tt.Texts())
	}

	a.askReplaceBackup(importPreview)
	tt = sheet()
	sheetShot(t, tt, "backup-replace")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if importPreview == nil {
		t.Fatal("单按 ⏎ 不该恢复")
	}
	sheetClick(t, tt, "整份恢复")
	if n := a.store.Section(store.SectionInbox); len(n) != 1 || n[0].Text != "旧电脑的笔记" || len(a.store.Settings().AIActions) != 1 || importPreview != nil {
		t.Fatal("应换成备份里的数据并带回自建内容", n)
	}
	if strings.Contains(a.hudText, "全部数据") {
		t.Fatal(a.hudText)
	}

	// 本机已经有自建内容：默认不勾，不带。
	p, _ := src.InspectBackup(path)
	a.patchSettings(func(x *store.Settings) { x.AIActions = []store.AIAction{{ID: "mine", Label: "我的"}} })
	a.askReplaceBackup(p)
	sheetClick(t, sheet(), "整份恢复")
	if got := a.store.Settings().AIActions; len(got) != 1 || got[0].ID != "mine" {
		t.Fatal(got)
	}
}
