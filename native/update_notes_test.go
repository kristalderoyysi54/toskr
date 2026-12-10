package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const relBody = "## Toskr %s\n\n### 剪贴列表\n\n- **新的行样式** 每条剪贴左边是原文两行。\n- 时间段可折叠。\n\n### 修复\n\n- 一整行没有断点的长串（如 `=====`）不再越出行框。\n\n### 下载\n\n| 机型 | 文件 |\n| --- | --- |\n| Intel | `toskr.dmg` |\n\n其余文件供应用内自动更新使用。"

func rel(tag string, day int) ghRelease {
	v := strings.TrimPrefix(strings.TrimPrefix(tag, "native-"), "v")
	return ghRelease{Tag: tag, Body: strings.ReplaceAll(relBody, "%s", v), Published: time.Date(2026, 11, day, 12, 0, 0, 0, time.UTC)}
}

func TestCleanNotesDropsTitleAndDownload(t *testing.T) {
	got := cleanNotes(rel("v1.0.5", 1).Body)
	if strings.Contains(got, "Toskr 1.0.5") || strings.Contains(got, "下载") || strings.Contains(got, "Intel") || strings.Contains(got, "其余文件") {
		t.Fatalf("应去掉标题与下载段：%q", got)
	}
	if !strings.HasPrefix(got, "### 剪贴列表") || !strings.Contains(got, "### 修复") {
		t.Fatalf("正文应保留：%q", got)
	}
	if s := notesSummary(got); s != "新的行样式 每条剪贴左边是原文两行。" {
		t.Fatalf("摘要 %q", s)
	}
}

const relBodyEN = "\n\n## English\n\n### Clip list\n\n- **New rows** Each clip shows its first two lines.\n\n### Download\n\n| Mac | File |\n| --- | --- |\n| Intel | `toskr.dmg` |\n"

// 英文说明：排在中文「下载」段之后；按界面语言取，切换语言立即跟着换；没写英文的旧版本照常给中文；1.0.9 及更早的应用看不到英文。
func TestNotesFollowLanguage(t *testing.T) {
	defer setLanguage("zh", nil)
	both := rel("v1.0.5", 1)
	both.Body = strings.ReplaceAll(both.Body+relBodyEN, "\n", "\r\n") // GitHub 网页上改过的正文是 CRLF
	if old := cleanNotes(both.Body); strings.Contains(old, "English") || strings.Contains(old, "New rows") {
		t.Fatalf("旧版应用会露出英文：%q", old)
	}
	ns := pickNotes([]ghRelease{both, rel("v1.0.4", 27)}, "1.0.4", "1.0.5")
	zh, zhOld := ns[0].text(), ns[1].text()
	if !strings.HasPrefix(zh, "### 剪贴列表") || strings.Contains(zh, "New rows") {
		t.Fatalf("中文界面：%q", zh)
	}
	setLanguage("en", nil)
	if got := ns[0].text(); got != "### Clip list\n\n- **New rows** Each clip shows its first two lines." {
		t.Fatalf("英文界面：%q", got)
	}
	if ns[1].text() != zhOld {
		t.Fatalf("没有英文的版本应给中文：%q", ns[1].text())
	}

	a, tt := testApp(t)
	stubUpdater(t, &mygo.Update{Version: "1.0.5"})
	currentVersion = func() string { return "1.0.4" }
	fetchReleases = func(context.Context) ([]ghRelease, error) { return []ghRelease{both}, nil }
	a.silentUpdate()
	waitFor(t, func() bool { return !a.upd.notesLoading && len(a.upd.notes) == 1 })
	if s := a.notesHint(); s != "New rows Each clip shows its first two lines." {
		t.Fatalf("设置里的一行摘要 %q", s)
	}
	a.openUpdate()
	tt.Frame()
	if all := strings.Join(tt.Texts(), "\n"); !strings.Contains(all, "New rows") || hasHan(all) {
		t.Fatalf("英文更新弹窗：%v", tt.Texts())
	}
	setLanguage("zh", nil)
	tt.Frame()
	if all := strings.Join(tt.Texts(), "\n"); !strings.Contains(all, "新的行样式") || strings.Contains(all, "New rows") {
		t.Fatalf("切回中文：%v", tt.Texts())
	}
}

// 选版本：(当前, 最新] 从新到旧 + 上一版本；跳过草稿 / 预发布 / native-v；找不到最新版返回 nil。
func TestPickNotes(t *testing.T) {
	draft := rel("v1.0.6", 2)
	draft.Draft = true
	pre := rel("v1.0.7", 3)
	pre.Prerelease = true
	rels := []ghRelease{draft, pre, rel("native-v1.0.9", 4), rel("v1.0.5", 1), rel("v1.0.3", 18), rel("v1.0.4", 27), rel("v1.0.2", 16)}
	vers := func(ns []relNote) string {
		var out []string
		for _, n := range ns {
			out = append(out, n.Version)
		}
		return strings.Join(out, ",")
	}
	for _, c := range []struct{ cur, latest, want string }{
		{"1.0.4", "1.0.5", "1.0.5,1.0.4"},             // 只差一版：上一版本就是本机版本
		{"1.0.2", "1.0.5", "1.0.5,1.0.4,1.0.3,1.0.2"}, // 跨多版：中间各版都列，再到当前
		{"0.9.0", "1.0.5", "1.0.5,1.0.4,1.0.3,1.0.2"}, // 本机比所有发版都旧
		{"1.0.4", "1.0.6", ""},                        // 最新版是草稿 / 没发布：退回清单说明
		{"0.1.0", "1.0.9", ""},                        // 迭代期 native-v 不算
	} {
		if got := vers(pickNotes(rels, c.cur, c.latest)); got != c.want {
			t.Errorf("cur=%s latest=%s: got %q want %q", c.cur, c.latest, got, c.want)
		}
	}
	var many []ghRelease
	for i := 1; i <= 9; i++ {
		many = append(many, rel("v2.0."+itoa(i), i))
	}
	if got := pickNotes(many, "2.0.1", "2.0.9"); len(got) != maxNoteVersions || got[0].Version != "2.0.9" {
		t.Fatalf("最多 %d 个版本：%v", maxNoteVersions, vers(got))
	}
	if cmpVer("1.0.10", "1.0.9") <= 0 || cmpVer("v1.0", "1.0.0") != 0 {
		t.Fatal("版本比较应按数字")
	}
}

// 时间线：读到发版说明后列出各版本与标签；「当前版本」接在最后。
func TestUpdateDialogTimeline(t *testing.T) {
	a, tt := testApp(t)
	stubUpdater(t, &mygo.Update{Version: "1.0.5"})
	currentVersion = func() string { return "1.0.3" }
	fetchReleases = func(context.Context) ([]ghRelease, error) {
		return []ghRelease{rel("v1.0.5", 1), rel("v1.0.4", 27), rel("v1.0.3", 18)}, nil
	}
	a.silentUpdate()
	waitFor(t, func() bool { return !a.upd.notesLoading && len(a.upd.notes) == 3 })
	a.openUpdate()
	tt.Frame()
	for _, s := range []string{"将从 v1.0.3 更新到 v1.0.5，包含 2 个版本", "v1.0.5", "v1.0.4", "v1.0.3", "上一版本", "当前版本", "新的行样式", "下载并安装 v1.0.5", "跳过此版本", "在 GitHub 查看"} {
		if !tt.HasText(s) && !strings.Contains(strings.Join(tt.Texts(), "\n"), s) {
			t.Fatalf("缺 %q：%v", s, tt.Texts())
		}
	}
	var opened string
	openLink = func(u string) { opened = u }
	if err := tt.Click("在 GitHub 查看"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if opened != repoURL+"/releases/tag/v1.0.5" {
		t.Fatalf("%q", opened)
	}
}

// 下载大小：有从本机版本出发的增量包按它显示并带完整包对照；没有就显示完整包；都没有（native-v、草稿、读不到）不显示。
func TestUpdateDownloadSize(t *testing.T) {
	r := rel("v1.0.6", 2)
	r.Assets = []ghAsset{
		{"toskr-1.0.6-darwin-arm64.tar.gz", 11986696}, {"toskr-1.0.6-darwin-amd64.tar.gz", 12898990},
		{"toskr-1.0.5-to-1.0.6-darwin-arm64.delta", 1740926}, {"toskr-1.0.4-to-1.0.6-darwin-arm64.delta", 1977812},
	}
	draft := rel("v1.0.7", 3)
	draft.Draft, draft.Assets = true, r.Assets
	rels := []ghRelease{draft, r, rel("v1.0.5", 1)}
	for _, c := range []struct {
		cur, latest, arch string
		delta, full       int64
	}{
		{"1.0.5", "1.0.6", "arm64", 1740926, 11986696},
		{"1.0.4", "1.0.6", "arm64", 1977812, 11986696},
		{"1.0.3", "1.0.6", "arm64", 0, 11986696}, // 没有从 1.0.3 出发的增量包：下整包
		{"1.0.5", "1.0.6", "amd64", 0, 12898990},
		{"1.0.6", "1.0.7", "arm64", 0, 0}, // 草稿不算
		{"0.1.0", "1.0.9", "arm64", 0, 0},
	} {
		if d, f := updateDownload(rels, c.cur, c.latest, c.arch); d != c.delta || f != c.full {
			t.Errorf("%s→%s %s: got %d/%d want %d/%d", c.cur, c.latest, c.arch, d, f, c.delta, c.full)
		}
	}
	a, _ := testApp(t)
	for _, c := range []struct {
		delta, full int64
		short, long string
	}{
		{1740926, 11986696, "增量下载 1.7 MB", "增量下载 1.7 MB（完整包 12.0 MB）"},
		{0, 11986696, "下载 12.0 MB", "下载 12.0 MB"},
		{1740926, 0, "增量下载 1.7 MB", "增量下载 1.7 MB"},
		{0, 0, "", ""},
	} {
		a.upd.dlDelta, a.upd.dlFull = c.delta, c.full
		if s, l := a.updSizeText(false), a.updSizeText(true); s != c.short || l != c.long {
			t.Errorf("%d/%d: %q / %q", c.delta, c.full, s, l)
		}
	}
}

// 更新对话框与设置「关于」显示下载大小。
func TestUpdateSizeShown(t *testing.T) {
	a, tt := testApp(t)
	stubUpdater(t, &mygo.Update{Version: "1.0.6"})
	currentVersion = func() string { return "1.0.5" }
	r := rel("v1.0.6", 2)
	r.Assets = []ghAsset{{"toskr-1.0.6-darwin-" + runtime.GOARCH + ".tar.gz", 11986696}, {"toskr-1.0.5-to-1.0.6-darwin-" + runtime.GOARCH + ".delta", 1740926}}
	fetchReleases = func(context.Context) ([]ghRelease, error) { return []ghRelease{r, rel("v1.0.5", 1)}, nil }
	a.silentUpdate()
	waitFor(t, func() bool { return !a.upd.notesLoading && a.upd.dlDelta > 0 })
	a.openUpdate()
	tt.Frame()
	if !tt.HasText("增量下载 1.7 MB（完整包 12.0 MB）") {
		t.Fatalf("对话框缺下载大小：%v", tt.Texts())
	}
	st := settingsAt(t, a, "关于")
	if !st.HasText("发现新版本 v1.0.6 · 增量下载 1.7 MB") {
		t.Fatalf("设置缺下载大小：%v", st.Texts())
	}
}

// 跳过此版本：同一版本静默检查不再提醒、不亮胶囊；手动检查照常；更新的版本照常提醒；重启后仍记得。
func TestSkipUpdate(t *testing.T) {
	a, tt := testApp(t)
	up := &mygo.Update{Version: "1.0.5"}
	stubUpdater(t, up)
	a.silentUpdate()
	a.openUpdate()
	tt.Frame()
	if err := tt.Click("跳过此版本"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.upd.avail != nil || a.upd.dialogOpen || !strings.Contains(a.hudText, "已跳过 v1.0.5") {
		t.Fatalf("avail=%v open=%v hud=%q", a.upd.avail, a.upd.dialogOpen, a.hudText)
	}
	if b, _ := os.ReadFile(skipFile()); strings.TrimSpace(string(b)) != "1.0.5" {
		t.Fatalf("跳过记录 %q", b)
	}

	b, _ := testApp(t) // 「重启」：新实例从文件读回
	b.hudText = ""
	b.silentUpdate()
	if b.upd.avail != nil || b.hudText != "" {
		t.Fatalf("跳过的版本不应提醒 hud=%q", b.hudText)
	}
	b.checkUpdate() // 手动检查照常
	waitFor(t, func() bool { return !b.upd.checking })
	if b.upd.avail == nil {
		t.Fatal("手动检查应能看到跳过的版本")
	}

	c, _ := testApp(t)
	*up = mygo.Update{Version: "1.0.6"}
	c.silentUpdate()
	if c.upd.avail == nil || !strings.Contains(c.hudText, "v1.0.6") {
		t.Fatalf("更新的版本应提醒 hud=%q", c.hudText)
	}
}

// TestUpdateDialogShots：时间线对话框浅深两色 + 英文 + 读取中，最坏数据（3 个版本、长说明、窄面板）。
func TestUpdateDialogShots(t *testing.T) {
	dir := os.Getenv("TOSKR_SHOT_DIR")
	if dir == "" {
		t.Skip("set TOSKR_SHOT_DIR")
	}
	real := map[string]string{}
	for _, v := range []string{"1.0.5", "1.0.4", "1.0.3"} {
		b, err := os.ReadFile(filepath.Join("..", "docs", "releases", "v"+v+".md"))
		if err != nil {
			t.Fatal(err)
		}
		real[v] = string(b)
	}
	for _, c := range []struct {
		name    string
		dark    bool
		en      bool
		loading bool
		w, h    int
	}{{"light", false, false, false, 360, 640}, {"dark", true, false, false, 360, 640}, {"en", false, true, false, 320, 640}, {"loading", true, false, true, 360, 640}, {"tall", false, false, false, 360, 2400}, {"news", true, false, false, 360, 640}} {
		a, _ := testApp(t)
		stubUpdater(t, &mygo.Update{Version: "1.0.5", Date: time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)})
		currentVersion = func() string { return "1.0.2" }
		block := make(chan struct{})
		fetchReleases = func(context.Context) ([]ghRelease, error) {
			if c.loading {
				<-block
			}
			return []ghRelease{
				{Tag: "v1.0.5", Body: real["1.0.5"], Published: time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC),
					Assets: []ghAsset{{"toskr-1.0.5-darwin-" + runtime.GOARCH + ".tar.gz", 11700779}, {"toskr-1.0.2-to-1.0.5-darwin-" + runtime.GOARCH + ".delta", 2261685}}},
				{Tag: "v1.0.4", Body: real["1.0.4"], Published: time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)},
				{Tag: "v1.0.3", Body: real["1.0.3"], Published: time.Date(2026, 11, 18, 12, 0, 0, 0, time.UTC)},
			}, nil
		}
		langEN.Store(c.en)
		updNotesMax = 380
		if c.h > 1000 {
			updNotesMax = 5000
		}
		a.silentUpdate()
		if !c.loading {
			waitFor(t, func() bool { return !a.upd.notesLoading })
		}
		a.openUpdate()
		if c.name == "news" {
			a.upd.news, a.upd.newsFrom, a.upd.newsOpen = pickNotes([]ghRelease{
				{Tag: "v1.0.5", Body: real["1.0.5"], Published: time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)},
				{Tag: "v1.0.4", Body: real["1.0.4"], Published: time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)},
			}, "1.0.4", "1.0.5"), "1.0.4", true
			currentVersion = func() string { return "1.0.5" }
		}
		v := ui.NewTester(a.panelView, c.w, c.h)
		v.SetDark(c.dark)
		v.Frame()
		v.Advance(time.Second)
		v.Frame()
		save(t, filepath.Join(dir, "update-"+c.name+".png"), v.Image())
		langEN.Store(false)
		updNotesMax = 380
		close(block)
	}
}

// 新版本内容：没有记录只记版本不提醒；版本变新后提醒一次、点气泡打开时间线；再启动不重复；读不到说明不提醒。
func TestWhatsNewAfterUpdate(t *testing.T) {
	a, tt := testApp(t)
	stubUpdater(t, nil)
	fetchReleases = func(context.Context) ([]ghRelease, error) {
		return []ghRelease{rel("v1.0.5", 1), rel("v1.0.4", 27), rel("v1.0.3", 18)}, nil
	}
	currentVersion = func() string { return "1.0.3" }
	if a.checkWhatsNew() || a.hudText != "" {
		t.Fatal("首次运行（没有记录）不应提醒")
	}
	currentVersion = func() string { return "1.0.5" }
	if !a.checkWhatsNew() || a.hudText != "已更新到 v1.0.5 · 点击查看新内容" || !a.hudActionable() {
		t.Fatalf("更新后应提醒 hud=%q", a.hudText)
	}
	a.hudOpen()
	tt.Frame()
	for _, s := range []string{"已更新到 v1.0.5", "从 v1.0.3 更新而来，以下是新内容", "当前版本", "更新前", "v1.0.4", "新的行样式", "好的"} {
		if !tt.HasText(s) {
			t.Fatalf("缺 %q：%v", s, tt.Texts())
		}
	}
	if tt.HasText("跳过此版本") {
		t.Fatal("新版本内容不应有更新操作")
	}
	if err := tt.Click("好的"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.upd.newsOpen {
		t.Fatal("「好的」应关闭")
	}
	a.hudText = ""
	if a.checkWhatsNew() || a.hudText != "" {
		t.Fatal("同一版本只提醒一次")
	}
	currentVersion = func() string { return "1.0.6" } // 没有发版说明（如迭代期）：只记版本
	if a.checkWhatsNew() || a.hudText != "" {
		t.Fatal("读不到说明不应提醒")
	}
	if b, _ := os.ReadFile(seenFile()); strings.TrimSpace(string(b)) != "1.0.6" {
		t.Fatalf("版本记录 %q", b)
	}
}

// 下载进度：显示已下 / 总量；增量包没用上（总量变了、从 0 重来）时提示改下完整包。
func TestUpdateProgressBytes(t *testing.T) {
	a, tt := testApp(t)
	stubUpdater(t, &mygo.Update{Version: "1.0.6"})
	step, done := make(chan [2]int64), make(chan struct{})
	updateInstall = func(_ context.Context, _ *mygo.Update, p func(int64, int64)) error {
		for s := range step {
			p(s[0], s[1])
		}
		<-done
		return errors.New("测试结束")
	}
	a.silentUpdate()
	a.openUpdate()
	tt.Frame()
	if err := tt.Click("下载并安装 v1.0.6"); err != nil {
		t.Fatal(err)
	}
	expect := func(want ...string) {
		t.Helper()
		waitFor(t, func() bool {
			tt.Frame()
			all := strings.Join(tt.Texts(), "\n")
			for _, w := range want {
				if !strings.Contains(all, w) {
					return false
				}
			}
			return true
		})
	}
	step <- [2]int64{870000, 1740926}
	expect("下载中，完成后自动重启", "0.9 / 1.7 MB")
	step <- [2]int64{1200000, 11986696} // 增量包失败，改下整包
	expect("增量包不可用，改下完整包", "1.2 / 12.0 MB")
	if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
		for _, dark := range []bool{false, true} {
			v := ui.NewTester(a.panelView, 360, 640)
			v.SetDark(dark)
			v.Frame()
			v.Advance(time.Second)
			v.Frame()
			save(t, filepath.Join(dir, "update-progress-"+map[bool]string{false: "light", true: "dark"}[dark]+".png"), v.Image())
		}
	}
	st := settingsAt(t, a, "关于")
	if !st.HasText("1.2 / 12.0 MB · 完成后自动重启") {
		t.Fatalf("设置缺进度：%v", st.Texts())
	}
	close(step)
	close(done)
	waitFor(t, func() bool { return !a.upd.installing })
}
