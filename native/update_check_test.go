package main

import (
	"context"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

func aboutText(tt *ui.Tester) string { tt.Frame(); return strings.Join(tt.Texts(), "\n") }

// 查成、没查成都写在版本号下面；没查成给「重试」和「打开下载页」，满 7 天左栏出小点；重启后还记得。
func TestUpdateCheckResultShown(t *testing.T) {
	a, _ := testApp(t)
	stubUpdater(t, nil)
	now := time.Date(2026, 12, 18, 14, 30, 0, 0, time.Local)
	a.clock = func() time.Time { return now }
	var opened string
	openLink = func(u string) { opened = u }
	tt := settingsAt(t, a, "关于")
	if s := aboutText(tt); !strings.Contains(s, "还没检查过更新") {
		t.Fatal(s)
	}
	a.silentUpdate()
	if s := aboutText(tt); !strings.Contains(s, "已是最新 · 今天 14:30 检查过") || strings.Contains(s, "打开下载页") {
		t.Fatal(s)
	}
	flowShot(t, tt, "about-latest")

	updaterCheck = func(context.Context) (*mygo.Update, error) {
		return nil, &url.Error{Op: "Get", URL: "https://github.com", Err: errors.New("timeout")}
	}
	now = now.AddDate(0, 0, 1)
	a.hudText = ""
	a.silentUpdate()
	if s := aboutText(tt); !strings.Contains(s, "连不上 GitHub · 上次查成是 12 月 18 日") || !strings.Contains(s, "重试") || a.hudText != "" {
		t.Fatalf("%s hud=%q", s, a.hudText)
	}
	if a.updStale() {
		t.Fatal("才失败一次")
	}
	if err := tt.Click("打开下载页"); err != nil || opened != repoURL+"/releases/latest" {
		t.Fatalf("%v %q", err, opened)
	}
	now = now.AddDate(0, 0, 7)
	if !a.updStale() {
		t.Fatal("连续 7 天没查成应提示")
	}
	flowShot(t, tt, "about-offline")

	b, _ := testApp(t) // 重启：时间还在
	b.clock = a.clock
	if !b.updStale() || !strings.Contains(aboutText(settingsAt(t, b, "关于")), "上次查成是 12 月 18 日") {
		t.Fatal("重启后忘了")
	}
	off := false
	b.patchSettings(func(x *store.Settings) { x.AutoCheckUpdate = &off })
	if b.updStale() {
		t.Fatal("自动检查关着时不提示")
	}
	updaterCheck = func(context.Context) (*mygo.Update, error) {
		return nil, errors.New("mygo: no release is published in x")
	}
	a.checkUpdate() // 还没发布过：算查成
	waitFor(t, func() bool { return !a.upd.checking })
	if s := aboutText(tt); !strings.Contains(s, "已是最新") || a.updStale() {
		t.Fatal(s)
	}
}

// 下载中可以收到后台、可以取消；收起后标题栏写着进度。
func TestDownloadInBackgroundAndCancel(t *testing.T) {
	a, tt := testApp(t)
	stubUpdater(t, &mygo.Update{Version: "9.9.9"})
	restarts := 0
	relaunch = func(...string) { restarts++ }
	updateInstall = func(ctx context.Context, _ *mygo.Update, p func(int64, int64)) error {
		p(43, 100)
		<-ctx.Done()
		return ctx.Err()
	}
	a.silentUpdate()
	a.openUpdate()
	tt.Frame()
	if err := tt.Click("下载并安装 v9.9.9"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { return a.upd.progress == 43 })
	tt.Frame()
	tt.Advance(time.Second)
	flowShot(t, tt, "download-dialog")
	if err := tt.Click("后台下载"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.upd.dialogOpen || !a.upd.installing || !tt.HasText("下载中 43%") {
		t.Fatalf("open=%v installing=%v %v", a.upd.dialogOpen, a.upd.installing, tt.Texts())
	}
	tt.Advance(time.Second)
	flowShot(t, tt, "download-pill")
	flowShot(t, settingsAt(t, a, "关于"), "about-download")
	if err := tt.Click("下载中 43%"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Advance(time.Second)
	a.hudText = ""
	if err := tt.Click("取消"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { return !a.upd.installing })
	tt.Frame()
	if !tt.HasText("下载并安装 v9.9.9") || a.hudText != "" || a.updateMsg != "" || restarts != 0 {
		t.Fatalf("hud=%q msg=%q 重启 %d", a.hudText, a.updateMsg, restarts)
	}
}

// 下载完：有没存的内容不重启，给「重启更新」；没有就照旧自动重启。
func TestInstallWaitsForUnsavedWork(t *testing.T) {
	a, tt := testApp(t)
	stubUpdater(t, &mygo.Update{Version: "9.9.9"})
	restarts := 0
	relaunch = func(...string) { restarts++ }
	a.silentUpdate()
	a.taskDraft = "还没提交的任务"
	a.installUpdate()
	waitFor(t, func() bool { return !a.upd.installing })
	tt.Frame()
	if restarts != 0 || !a.updReady() || !tt.HasText("重启更新") || a.hudText != "v9.9.9 已下载 · 重启后生效" || a.hudAct == nil {
		t.Fatalf("重启 %d ready=%v hud=%q", restarts, a.updReady(), a.hudText)
	}
	a.hudActNow()
	if restarts != 1 {
		t.Fatal("点「重启更新」应重启")
	}
	a.taskDraft, a.upd.ready = "", ""
	a.installUpdate()
	waitFor(t, func() bool { return restarts == 2 })
}

// 自动备份失败一直写着原因和上次成功时间；超过 3 天左栏出小点；成功后变回正常。
func TestBackupStatusRow(t *testing.T) {
	a, _ := testApp(t)
	t.Cleanup(func() { backupFailAt.Store(0) })
	now := time.Date(2026, 12, 18, 21, 34, 0, 0, time.Local)
	a.clock = func() time.Time { return now }
	dir := filepath.Join(t.TempDir(), "备份")
	a.patchSettings(func(x *store.Settings) { x.AutoBackupDir = dir })
	a.runAutoBackup(true, now)
	tt := settingsAt(t, a, "数据与备份")
	if s := aboutText(tt); !strings.Contains(s, "备份正常") || !strings.Contains(s, "今天 21:34 · 共 1 份") {
		t.Fatal(s)
	}
	flowShot(t, tt, "backup-ok")
	blocked := filepath.Join(t.TempDir(), "file")
	_ = os.WriteFile(blocked, nil, 0o600)
	a.patchSettings(func(x *store.Settings) { x.AutoBackupDir = filepath.Join(blocked, "x") })
	now = now.AddDate(0, 0, 2)
	a.runAutoBackup(false, now)
	if s := aboutText(tt); !strings.Contains(s, "备份失败") || !strings.Contains(s, "找不到备份位置 · 上次成功是 12 月 18 日") || !strings.Contains(s, "换位置…") || !strings.Contains(s, "重试") {
		t.Fatal(s)
	}
	if a.backupStale() != "" {
		t.Fatal("还不到 3 天")
	}
	now = now.AddDate(0, 0, 2)
	if a.backupStale() == "" {
		t.Fatal("超过 3 天应提示")
	}
	flowShot(t, tt, "backup-fail")
	a.patchSettings(func(x *store.Settings) { x.AutoBackupDir = dir })
	a.runAutoBackup(true, now)
	if s := aboutText(tt); !strings.Contains(s, "备份正常") || a.backupStale() != "" {
		t.Fatal(s)
	}
}

type diagClip struct {
	nopSys
	got *string
}

func (s diagClip) Write(items []macos.Item, _ bool) int {
	*s.got = string(items[0][macos.TypeString])
	return 0
}

// 复制的诊断信息里没有用户目录、分组名、标签、组合名；诊断页能先看全文，复制的就是看到的那份。
func TestDiagReportHidesNames(t *testing.T) {
	diag.Init(t.TempDir())
	stubUpdater(t, nil)
	a, _ := testApp(t)
	home, _ := os.UserHomeDir()
	a.store.AddSection("客户甲项目")
	n, _, err := a.store.Add(store.Note{Text: "x"})
	if err != nil {
		t.Fatal(err)
	}
	_ = a.store.SetTags(n.ID, []string{"绝密标签"})
	diag.Push("分组速览: 打开「客户甲项目」3 条")
	diag.Push("整理 客户甲项目 绝密标签 失败")
	diag.Push("自动备份失败: open %s/公司/x: permission denied", home)
	diag.Push("链接预览失败 https://wiki.corp.com：404")
	diag.Push("发送: 1 条 → com.apple.Terminal 方案=default")
	r := a.diagReport(true, false)
	for _, s := range []string{home, "客户甲", "绝密", "公司", "corp.com"} {
		if strings.Contains(r, s) {
			t.Errorf("泄露 %q：\n%s", s, r)
		}
	}
	for _, s := range []string{"macOS ", "今天失败：3 次", "屏幕录制 ✗", "com.apple.Terminal", "open ~/…: permission denied", currentVersion()} {
		if !strings.Contains(r, s) {
			t.Errorf("缺 %q：\n%s", s, r)
		}
	}
	tt := settingsAt(t, a, "诊断")
	flowShot(t, tt, "diag")
	if err := tt.Click("看看会复制什么"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	diag.Push("展开之后才有的一行")
	var got string
	a.sys = diagClip{got: &got}
	if err := tt.Click("复制诊断信息"); err != nil {
		t.Fatal(err)
	}
	if got != a.diagSee || got == "" || strings.Contains(got, "展开之后") {
		t.Fatalf("复制的应是看到的那份：%q", got)
	}
	flowShot(t, tt, "diag-see")
}
