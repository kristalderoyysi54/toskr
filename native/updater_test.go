package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

func stubUpdater(t *testing.T, up *mygo.Update) (checks, installs *int) {
	t.Helper()
	oE, oC, oI, oR, oL := updaterEnabled, updaterCheck, updateInstall, relaunch, openLink
	oF, oS, oV, oN := fetchReleases, skipFile, currentVersion, seenFile
	t.Cleanup(func() {
		updaterEnabled, updaterCheck, updateInstall, relaunch, openLink = oE, oC, oI, oR, oL
		fetchReleases, skipFile, currentVersion, seenFile = oF, oS, oV, oN
	})
	fetchReleases = func(context.Context) ([]ghRelease, error) { return nil, nil } // 不连网：走清单说明
	skip := filepath.Join(t.TempDir(), "skip.txt")
	skipFile = func() string { return skip }
	seen := filepath.Join(t.TempDir(), "seen.txt")
	seenFile = func() string { return seen }
	currentVersion = func() string { return "1.0.0" }
	var c, i int
	updaterEnabled = func() bool { return true }
	updaterCheck = func(context.Context) (*mygo.Update, error) { c++; return up, nil }
	updateInstall = func(_ context.Context, _ *mygo.Update, p func(int64, int64)) error {
		i++
		if p != nil {
			p(50, 100)
		}
		return nil
	}
	relaunch = func(...string) {}
	return &c, &i
}

// 同 Tauri silentUpdateFlow：发现新版弹可点气泡、亮「更新」；同一版本只处理一次；关掉自动检查不查。
func TestSilentUpdateNotifiesOnce(t *testing.T) {
	a, tt := testApp(t)
	checks, installs := stubUpdater(t, &mygo.Update{Version: "9.9.9"})
	a.silentUpdate()
	if a.upd.avail == nil || a.hudText != "发现新版本 v9.9.9 · 点击查看" || !a.hudActionable() || *installs != 0 {
		t.Fatalf("hud=%q avail=%v", a.hudText, a.upd.avail)
	}
	tt.Frame()
	if !tt.HasText("更新") {
		t.Fatal("标题栏应亮「更新」")
	}
	a.hudOpen() // 点气泡 → 面板内更新对话框
	tt.Frame()
	if !a.upd.dialogOpen || !tt.HasText("软件更新") || !tt.HasText("v9.9.9") {
		t.Fatalf("应打开更新对话框 %v", tt.Texts())
	}
	if err := tt.Click("下载并安装 v9.9.9"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { tt.Frame(); return *installs == 1 })
	a.upd.dialogOpen = false
	a.hudText = ""
	a.silentUpdate()
	if a.hudText != "" {
		t.Fatal("同一版本不应重复提醒")
	}
	st := a.store.Settings()
	off := false
	st.AutoCheckUpdate = &off
	_ = a.store.SetSettings(st)
	n := *checks
	a.silentUpdate()
	if *checks != n {
		t.Fatal("关闭自动检查后不应检查")
	}
}

func TestSilentUpdateAutoInstall(t *testing.T) {
	a, _ := testApp(t)
	_, installs := stubUpdater(t, &mygo.Update{Version: "9.9.9"})
	st := a.store.Settings()
	st.AutoInstallUpdate = true
	_ = a.store.SetSettings(st)
	a.silentUpdate()
	if *installs != 1 || a.hudText != "已更新到 v9.9.9 · 重启应用后生效" || !a.updReady() {
		t.Fatalf("installs=%d hud=%q ready=%q", *installs, a.hudText, a.upd.ready)
	}
	a.silentUpdate()
	if *installs != 1 {
		t.Fatal("下载好的版本不应再下载")
	}
}

// 自动下载好之后：标题栏亮「重启更新」，对话框和「关于」都直接重启，不再下载；不给「跳过此版本」（退出时就会换上）。
func TestDownloadedUpdateRestarts(t *testing.T) {
	a, tt := testApp(t)
	_, installs := stubUpdater(t, &mygo.Update{Version: "9.9.9"})
	restarts := 0
	relaunch = func(args ...string) {
		if len(args) > 0 {
			t.Fatalf("手动重启不该带参数 %v", args)
		}
		restarts++
	}
	a.patchSettings(func(x *store.Settings) { x.AutoInstallUpdate = true })
	a.silentUpdate()
	tt.Frame()
	if err := tt.Click("重启更新"); err != nil {
		t.Fatal(err, tt.Texts())
	}
	tt.Frame()
	if tt.HasText("跳过此版本") {
		t.Fatal("已下载好的版本跳不过")
	}
	if err := tt.Click("重启并更新到 v9.9.9"); err != nil {
		t.Fatal(err, tt.Texts())
	}
	st := settingsAt(t, a, "关于")
	if !st.HasText("v9.9.9 已下载，重启后生效") {
		t.Fatalf("关于页缺状态 %v", st.Texts())
	}
	if err := st.Click("重启并更新"); err != nil {
		t.Fatal(err)
	}
	if restarts != 2 || *installs != 1 {
		t.Fatalf("restarts=%d installs=%d", restarts, *installs)
	}
}

// 自动下载失败：没下成就早点再检查、再下，不打扰，「关于」写着会再试；正看着更新对话框时不收走它。
// 试够次数才提醒，不再下载；换了更新的版本重新算。标题栏一直留着「更新」可以自己点。
func TestAutoDownloadFailure(t *testing.T) {
	a, tt := testApp(t)
	up := &mygo.Update{Version: "9.9.9"}
	stubUpdater(t, up)
	n, fail := 0, true
	updateInstall = func(context.Context, *mygo.Update, func(int64, int64)) error {
		n++
		if fail {
			return errors.New("断网")
		}
		return nil
	}
	a.patchSettings(func(x *store.Settings) { x.AutoInstallUpdate = true })
	about := settingsAt(t, a, "关于")
	const again = "v9.9.9 没下载成，稍后自动再试"
	if a.silentUpdate() || n != 1 || a.hudText != "" {
		t.Fatalf("第一次没下成应早点再试、不弹气泡 n=%d %q", n, a.hudText)
	}
	about.Frame()
	tt.Frame()
	if !about.HasText(again) || !tt.HasText("更新") || tt.HasText("重启更新") {
		t.Fatalf("%v %v", about.Texts(), tt.Texts())
	}
	a.openUpdate()
	if a.silentUpdate() || n != 1 || !a.upd.dialogOpen {
		t.Fatal("正看着更新对话框：这次不重试，早点再来", n)
	}
	a.upd.dialogOpen = false
	a.silentUpdate()
	if a.silentUpdate(); n != updateDLTries || a.hudKind != "warn" {
		t.Fatalf("试够次数应提醒 n=%d hud=%s %q", n, a.hudKind, a.hudText)
	}
	about.Frame()
	if !a.silentUpdate() || n != updateDLTries || about.HasText(again) || a.upd.avail == nil {
		t.Fatalf("之后不再自己下载 n=%d %v", n, about.Texts())
	}
	up.Version, a.hudKind, a.hudText = "9.9.10", "", ""
	if a.silentUpdate() || n != updateDLTries+1 || a.hudText != "" {
		t.Fatalf("新版本应重新算次数 n=%d %q", n, a.hudText)
	}
	fail = false
	if !a.silentUpdate() || !a.updReady() {
		t.Fatal("再试时下载好了应能重启换上")
	}
}

// 检查间隔：到点才查；睡着的时间也算；查失败最多半小时后再试；总开关关着不查。
func TestUpdateDue(t *testing.T) {
	off := false
	now := time.Now()
	for _, c := range []struct {
		name string
		st   store.Settings
		gone time.Duration
		ok   bool
		want bool
	}{
		{"默认半小时没到", store.Settings{}, 29 * time.Minute, true, false},
		{"默认半小时到了", store.Settings{}, 30 * time.Minute, true, true},
		{"6 小时没到", store.Settings{UpdateEveryMin: 360}, 5 * time.Hour, true, false},
		{"6 小时到了", store.Settings{UpdateEveryMin: 360}, 6 * time.Hour, true, true},
		{"24 小时但上次失败", store.Settings{UpdateEveryMin: 1440}, 31 * time.Minute, false, true},
		{"认不出的值按默认", store.Settings{UpdateEveryMin: 7}, 10 * time.Minute, true, false},
		{"系统时间往回调过", store.Settings{UpdateEveryMin: 1440}, -time.Hour, true, true},
		{"总开关关着", store.Settings{AutoCheckUpdate: &off}, 48 * time.Hour, true, false},
	} {
		if got := updateDue(c.st, now.Add(-c.gone), now, c.ok); got != c.want {
			t.Errorf("%s: %v", c.name, got)
		}
	}
	if !updateDue(store.Settings{UpdateEveryMin: 1440}, time.Time{}, now, true) {
		t.Error("启动后应先查一次")
	}
}

// 设置「软件更新」五行：默认值不改变原来的行为；间隔、按钮存得下；自动重启和自动下载互相带着；总开关关掉后收起后三行。
func TestUpdateSettings(t *testing.T) {
	a, tt := testApp(t)
	_, installs := stubUpdater(t, &mygo.Update{Version: "9.9.9"})
	a.silentUpdate() // 先提醒过，之后才打开自动下载
	set := func() store.Settings { return a.store.Settings() }
	if st := set(); st.UpdateButtonOff || !st.AutoCheckOn() || st.UpdateEvery() != 30*time.Minute || st.AutoInstallUpdate || st.AutoRestartUpdate {
		t.Fatalf("默认值变了 %+v", st)
	}
	v := settingsAt(t, a, "关于")
	click := func(s string) {
		t.Helper()
		if err := v.Click(s); err != nil {
			t.Fatal(err, v.Texts())
		}
		v.Frame()
	}
	click("6 小时")
	if set().UpdateEvery() != 6*time.Hour {
		t.Fatalf("间隔 %v", set().UpdateEvery())
	}
	var right float32
	row := func(title string) { // 点这一行的开关
		t.Helper()
		v.Frame() // 下载好后上面会多一行，位置先更新
		b, ok := v.Find(title)
		ref, _ := v.Find("24 小时") // 控件右对齐：开关和分段控件的右缘在同一处
		if ref.W > 0 {
			right = ref.X + ref.W
		}
		if !ok {
			t.Fatalf("缺 %q %v", title, v.Texts())
		}
		v.ClickAt(right-8, b.Y+b.H/2+8)
		v.Frame()
	}
	hold := make(chan struct{})
	updateInstall = func(context.Context, *mygo.Update, func(int64, int64)) error { <-hold; *installs++; return nil }
	row("自动重启更新")
	waitFor(t, func() bool { return a.upd.fetched != "" })
	v.Frame()
	if a.upd.avail != nil || !v.HasText("正在下载 v9.9.9…") || v.HasText("下载并安装") {
		t.Fatalf("下载途中不应还能点出一份下载 %v", v.Texts())
	}
	close(hold)
	if st := set(); !st.AutoRestartUpdate || !st.AutoInstallUpdate {
		t.Fatal("打开自动重启应同时打开自动下载")
	}
	waitFor(t, func() bool { return a.updReady() }) // 已提醒过的版本马上下载
	if *installs != 1 {
		t.Fatalf("installs=%d", *installs)
	}
	row("自动下载更新")
	if st := set(); st.AutoRestartUpdate || st.AutoInstallUpdate {
		t.Fatal("关掉自动下载应同时关掉自动重启")
	}
	tt.Frame()
	if !tt.HasText("重启更新") {
		t.Fatal("标题栏应亮按钮")
	}
	row("更新按钮")
	tt.Frame()
	if !set().UpdateButtonOff || tt.HasText("重启更新") {
		t.Fatal("关掉「更新按钮」后标题栏不应再显示")
	}
	row("自动更新")
	if set().AutoCheckOn() || v.HasText("检查更新间隔") || v.HasText("自动下载更新") || v.HasText("自动重启更新") {
		t.Fatalf("总开关关掉后应收起后三行 %v", v.Texts())
	}
}

// 空闲自动重启：开关没全开、没下载好、不空闲、有事在做时都不重启；带上面板状态和版本；没换上的版本不再重启。
func TestAutoRestart(t *testing.T) {
	a, _ := testApp(t)
	stubUpdater(t, &mygo.Update{Version: "9.9.9"})
	oi := updateIdle
	t.Cleanup(func() { updateIdle = oi })
	idle := 600.0
	updateIdle = func() float64 { return idle }
	var got []string
	relaunch = func(args ...string) { got = args }
	try := func(name string, want bool) {
		t.Helper()
		got = nil
		if a.autoRestart(); (got != nil) != want {
			t.Fatalf("%s: 重启参数 %v", name, got)
		}
	}
	a.patchSettings(func(x *store.Settings) { x.AutoInstallUpdate = true })
	try("还没有新版本", false)
	a.silentUpdate()
	try("没开自动重启", false)
	a.patchSettings(func(x *store.Settings) { x.AutoRestartUpdate = true })
	idle = 299
	try("还在用电脑", false)
	idle = 600
	for _, c := range []struct {
		name    string
		on, off func()
	}{
		{"融合", func() { a.fuse = &fusion{} }, func() { a.fuse = nil }},
		{"专注", func() { a.focus = &focusState{} }, func() { a.focus = nil }},
		{"发送中", func() { a.deliverBusy = true }, func() { a.deliverBusy = false }},
		{"等确认", func() { a.pending = []store.Note{{}} }, func() { a.pending = nil }},
		{"AI", func() { a.aiBusy = "x" }, func() { a.aiBusy = "" }},
		{"工作台藏着应用", func() { a.hides.scopes = map[string][]*fuseHidden{fuseHideScene: {{}}, fuseHideBoss: {{}}} }, func() { a.hides.scopes = nil }},
		{"现场的应用正在藏", func() {
			a.hides.scopes = map[string][]*fuseHidden{fuseHideScene: {{}}}
			a.hides.doing = map[string]*fuseHideJob{fuseHideScene: {}}
		}, func() { a.hides = fuseHides{} }},
		{"没提交的图片", func() { a.draftImgs = []pastedImage{{}} }, func() { a.draftImgs = nil }},
		{"没提交的任务", func() { a.taskDraft = "买菜" }, func() { a.taskDraft = "" }},
	} {
		c.on()
		try(c.name, false)
		c.off()
	}
	a.upd.stuck = "9.9.9"
	try("上次没换上", false)
	a.upd.stuck = ""
	try("空闲", true)
	if len(got) != 1 || got[0] != "--idle-restart=hidden,9.9.9" {
		t.Fatalf("参数 %v", got)
	}
}

// 新进程取走启动参数：之后再重启不会原样带下去。
func TestTakeIdleRestart(t *testing.T) {
	old := os.Args
	t.Cleanup(func() { os.Args = old })
	os.Args = []string{"toskr", "--idle-restart=shown,1.2.0", "x"}
	if r := takeIdleRestart(); !r.on || !r.shown || r.version != "1.2.0" || !slices.Equal(os.Args, []string{"toskr", "x"}) {
		t.Fatalf("%+v %v", r, os.Args)
	}
	if r := takeIdleRestart(); r.on {
		t.Fatal("应只取一次")
	}
}

// 设置「关于」：手动检查 → 下载并安装 → 重启；软件更新五行；链接。
func TestAboutRowsManualInstallAndLinks(t *testing.T) {
	a, _ := testApp(t)
	_, installs := stubUpdater(t, &mygo.Update{Version: "9.9.9", Notes: "修了点东西"})
	var opened string
	openLink = func(u string) { opened = u }
	restarted := false
	relaunch = func(...string) { restarted = true }
	a.openSettingsAt(99, 1) // 夹紧到最后一页「帮助与更新」→ 子页「关于」
	v := ui.NewTester(a.settingsView, 1040, 2400)
	v.Frame()
	for _, s := range []string{"检查更新", "更新按钮", "自动更新", "检查更新间隔", "自动下载更新", "自动重启更新", "更新日志", "项目主页", "报告问题", "隐私与安全", "还没检查过更新"} {
		if !v.HasText(s) {
			t.Fatalf("缺 %q %v", s, v.Texts())
		}
	}
	if err := v.Click("检查更新"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { v.Frame(); return a.upd.avail != nil })
	v.Frame()
	if !v.HasText("修了点东西") {
		t.Fatal("应显示本次更新内容")
	}
	if err := v.Click("下载并安装"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { return restarted })
	if *installs != 1 {
		t.Fatal("应安装一次")
	}
	if err := v.Click("报告问题"); err != nil {
		t.Fatal(err)
	}
	if opened != repoURL+"/issues/new?template=bug_report.md" || a.hudText != "诊断信息已复制，粘贴到正文里" {
		t.Fatalf("%q %q", opened, a.hudText)
	}
}

// TestUpdateSettingShots：「关于」页、标题栏「重启更新」、已下载好的对话框，浅 / 深 / Platinum / 英文 / 窄窗目检（TOSKR_SHOT_DIR 未设时跳过）。
func TestUpdateSettingShots(t *testing.T) {
	dir := os.Getenv("TOSKR_SHOT_DIR")
	if dir == "" {
		t.Skip("set TOSKR_SHOT_DIR")
	}
	old := curScheme
	t.Cleanup(func() { curScheme = old; setLanguage("zh", nil) })
	for _, v := range []struct {
		name, scheme, lang string
		dark               bool
		w                  int
	}{{"light", "", "zh", false, 1040}, {"dark", "", "zh", true, 1040}, {"platinum", "platinum", "zh", false, 1040}, {"en", "", "en", false, 1040}, {"narrow", "", "zh", false, 560}, {"narrow-en", "", "en", true, 560}} {
		curScheme = cmpOr(v.scheme, old)
		setLanguage(v.lang, nil)
		a, _ := testApp(t)
		stubUpdater(t, &mygo.Update{Version: "9.9.9"})
		a.patchSettings(func(x *store.Settings) {
			x.ColorScheme, x.AutoInstallUpdate, x.AutoRestartUpdate, x.UpdateEveryMin = v.scheme, true, v.dark, 360
		})
		a.silentUpdate()
		a.openSettingsState()
		a.setJump = "关于"
		s := ui.NewTester(a.settingsView, v.w, 760)
		p := ui.NewTester(a.panelView, 320, 640)
		for i, x := range []*ui.Tester{s, p} {
			x.SetDark(v.dark)
			x.Frame()
			x.Advance(time.Second)
			x.Frame()
			save(t, filepath.Join(dir, []string{"upd-set-", "upd-pill-"}[i]+v.name+".png"), x.Image())
		}
		a.openUpdate()
		p.Frame()
		p.Advance(time.Second)
		p.Frame()
		save(t, filepath.Join(dir, "upd-dialog-"+v.name+".png"), p.Image())
	}
}
