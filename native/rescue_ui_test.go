package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/toskr/native/internal/store"
)

type rescueRun struct {
	reopened []string
	quit     int
	shown    []string
	file     string
}

func stubRescue(t *testing.T) *rescueRun {
	t.Helper()
	run := &rescueRun{}
	m, k, q, s, f := rescueMain, rescueKey, rescueQuit, rescueShow, rescueFile
	t.Cleanup(func() { rescueMain, rescueKey, rescueQuit, rescueShow, rescueFile = m, k, q, s, f })
	rescueMain = func(fn func()) { fn() }
	rescueKey = func(fresh bool) ([]byte, error) { return []byte(strings.Repeat("n", 32)), nil }
	rescueQuit = func() { run.quit++ }
	rescueShow = func(p string) { run.shown = append(run.shown, p) }
	rescueFile = func() string { return run.file }
	return run
}

func ask(run *rescueRun, dir string, key []byte, why error) {
	r := newRescue(dir, key, why)
	r.reopen = func(old string) { run.reopened = append(run.reopened, old) }
	r.ask("")
}

// 数据文件坏了：主按钮用最近的恢复点打开，写明时间和条数；「在访达中显示」不关窗；坏文件留着。
func TestRescueDamagedFile(t *testing.T) {
	run, sheet := stubRescue(t), sheetTester(t)
	dir, key := t.TempDir(), []byte(strings.Repeat("k", 32))
	st, _ := store.OpenDir(dir, key)
	_, _, _ = st.Add(store.Note{Section: store.SectionInbox, Text: "还在"})
	_ = st.Flush()
	if _, err := st.WriteRecoveryPoint("launch", time.Now()); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, store.DataFile)
	if err := os.WriteFile(file, []byte("坏了"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, why := store.OpenDir(dir, key)

	ask(run, dir, key, why)
	w := sheet()
	sheetShot(t, w, "rescue-damaged")
	for _, s := range []string{"数据文件坏了", "今天 ", "1 条笔记", "不删除", "退出"} {
		if !w.HasText(s) {
			t.Fatal("缺少", s)
		}
	}
	sheetClick(t, w, "在访达中显示")
	if len(run.shown) != 1 || run.shown[0] != file || run.quit != 0 || !w.HasText("数据文件坏了") {
		t.Fatal("看一眼文件不该关窗", run)
	}
	sheetClick(t, w, "退出")
	if run.quit != 1 {
		t.Fatal("应退出")
	}

	run.file = filepath.Join(t.TempDir(), "x.toskr-backup") // 选了打不开的文件：回到原来的窗口并写明原因
	_ = os.WriteFile(run.file, []byte("不是备份"), 0o600)
	ask(run, dir, key, why)
	sheetClick(t, sheet(), "选备份文件…")
	w = sheet()
	if !w.HasText("备份无法使用：") || run.quit != 1 {
		t.Fatal("应回到原来的窗口并写明原因")
	}
	sheetClick(t, w, "用最近的恢复点打开")
	if len(run.reopened) != 1 {
		t.Fatal("应重新启动", run)
	}
	if got, _ := os.ReadFile(filepath.Join(run.reopened[0], store.DataFile)); string(got) != "坏了" {
		t.Fatal("坏文件应留着")
	}
	if st, err := store.OpenDir(dir, key); err != nil || len(st.Notes()) != 1 {
		t.Fatal(err)
	}
}

// 没读到密钥：主按钮是重试，什么都不改。
func TestRescueKeyRefused(t *testing.T) {
	run, sheet := stubRescue(t), sheetTester(t)
	dir := t.TempDir()
	ask(run, dir, nil, keyRefused{errors.New("已取消")})
	w := sheet()
	sheetShot(t, w, "rescue-refused")
	if !w.HasText("数据没有动过") || w.HasText("重新开始") {
		t.Fatal("只该给重试")
	}
	sheetClick(t, w, "重试")
	if len(run.reopened) != 1 || run.reopened[0] != "" {
		t.Fatal(run)
	}
	if left, _ := os.ReadDir(dir); len(left) != 0 {
		t.Fatal("不该动目录", left)
	}
	if newRescue(dir, nil, errors.New("辅助程序身份校验失败")) != nil {
		t.Fatal("不认得的原因照旧弹系统提示")
	}
}

// 密钥没了：没密码的备份说清楚打不开；带密码的问密码后恢复；重新开始前再问一次，取消就退回来。
func TestRescueKeyMissing(t *testing.T) {
	run, sheet := stubRescue(t), sheetTester(t)
	oldKey, newKey := []byte(strings.Repeat("k", 32)), []byte(strings.Repeat("n", 32))
	dir := t.TempDir()
	st, _ := store.OpenDir(dir, oldKey)
	_, _, _ = st.Add(store.Note{Section: store.SectionInbox, Text: "带走"})
	plain, locked := filepath.Join(t.TempDir(), "plain.toskr-backup"), filepath.Join(t.TempDir(), "pw.toskr-backup")
	_, _ = st.ExportBackup(plain)
	_ = st.SetBackupPassword("correct horse")
	if _, err := st.ExportBackup(locked); err != nil {
		t.Fatal(err)
	}

	ask(run, dir, nil, errKeyMissing)
	w := sheet()
	sheetShot(t, w, "rescue-nokey")
	sheetClick(t, w, "重新开始，旧文件保留")
	w = sheet()
	sheetShot(t, w, "rescue-startover")
	sheetClick(t, w, "取消")
	w = sheet()
	if !w.HasText("这台电脑的密钥不在了") || len(run.reopened) != 0 {
		t.Fatal("取消应退回原来的窗口")
	}
	run.file = plain
	sheetClick(t, w, "用带密码的备份恢复…")
	w = sheet()
	sheetShot(t, w, "rescue-nokey-problem")
	if !w.HasText("这份备份没设密码") {
		t.Fatal("应说清楚为什么打不开")
	}
	run.file = locked
	sheetClick(t, w, "用带密码的备份恢复…")
	w = sheet()
	if !w.HasText("输入备份密码") {
		t.Fatal("应先问密码")
	}
	w.Type("correct horse")
	w.Frame()
	sheetClick(t, w, "打开备份")
	if len(run.reopened) != 1 {
		t.Fatal(run)
	}
	if st, err := store.OpenDir(dir, newKey); err != nil || len(st.Notes()) != 1 {
		t.Fatal("应在新密钥下打开备份里的笔记", err)
	}
	if st, err := store.OpenDir(run.reopened[0], oldKey); err != nil || len(st.Notes()) != 1 {
		t.Fatal("旧数据应原样留着", err)
	}

	_ = os.Rename(run.reopened[0], run.reopened[0]+"-1") // 同一秒里换两次会重名
	ask(run, dir, nil, errKeyMissing)
	sheetClick(t, sheet(), "重新开始，旧文件保留")
	sheetClick(t, sheet(), "重新开始")
	if st, err := store.OpenDir(dir, newKey); err != nil || len(st.Notes()) != 0 || len(run.reopened) != 2 {
		t.Fatal("应从空白开始", err, run)
	}
}

// 数据由更新版本写入的只读横幅：给一个「检查更新」。
func TestNewerBannerChecksUpdate(t *testing.T) {
	a, tt := testApp(t, "x")
	checks, _ := stubUpdater(t, nil)
	_ = a.store.Flush()
	raw, _ := json.Marshal(map[string]any{"version": store.SchemaVersion + 1})
	if err := os.WriteFile(filepath.Join(a.store.Dir(), store.DataFile), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := a.store.ReloadFromDisk(); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Advance(time.Second) // 横幅展开
	flowShot(t, tt, "newer-banner")
	mustClick(t, tt, "检查更新")
	waitFor(t, func() bool { return *checks == 1 && !a.upd.checking })
}
