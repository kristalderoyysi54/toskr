package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 半分钟一次地记：同一类接着延长，中间漏一次也算连着；换了类别另起一段，不和上一段重叠；跨零点从零点起。
func TestWorkLogAdd(t *testing.T) {
	at := func(h, m, s int) time.Time { return time.Date(2026, 12, 22, h, m, s, 0, time.Local) }
	var w workLog
	for _, x := range []struct {
		kind workKind
		at   time.Time
	}{
		{workCode, at(9, 0, 30)}, {workCode, at(9, 1, 0)}, {workCode, at(9, 1, 32)}, // 定时会晚一点
		{workCode, at(9, 2, 30)},                           // 漏了一次
		{workChat, at(9, 2, 50)},                           // 早了一点：不和上一段重叠
		{workChat, at(9, 10, 0)},                           // 离开了一阵
		{workChat, at(9, 9, 0)},                            // 系统时间往回调过
		{workCode, at(9, 9, 5)}, {workCode, at(9, 10, 40)}, // 调回来之后接着记
	} {
		w.add(x.kind, x.at)
	}
	want := []workSpan{{workCode, at(9, 0, 0), at(9, 2, 30)}, {workChat, at(9, 2, 30), at(9, 2, 50)}, {workChat, at(9, 9, 30), at(9, 10, 0)}, {workCode, at(9, 10, 10), at(9, 10, 40)}}
	if !slices.Equal(w.spans, want) {
		t.Fatalf("\n%v\n应为\n%v", w.spans, want)
	}
	w = workLog{}
	if w.add(workCode, at(0, 0, 10)); !w.spans[0].From.Equal(at(0, 0, 0)) {
		t.Fatal("跨零点的只算今天那一截", w.spans)
	}
}

type workRig struct {
	*app
	sys         *chatSys
	video, call bool
	idle        float64
	at          time.Time
	category    map[string]string
}

func workApp(t *testing.T) *workRig {
	t.Helper()
	r := &workRig{sys: &chatSys{}, at: day(2026, 12, 22, 10, 0), category: map[string]string{}}
	r.app, _ = testApp(t)
	r.app.sys = r.sys
	r.app.clock = func() time.Time { return r.at }
	awake, category, idle, path := workAwake, workCategory, workIdle, fuseRestorePath
	t.Cleanup(func() { workAwake, workCategory, workIdle, fuseRestorePath = awake, category, idle, path })
	dir := t.TempDir()
	fuseRestorePath = func() string { return filepath.Join(dir, fuseRestoreFile) }
	workAwake = func(int32) (bool, bool) { return r.video, r.call }
	workCategory = func(b string) string { return r.category[b] }
	workIdle = func() float64 { return r.idle }
	r.patchSettings(func(s *store.Settings) { s.WorkOn = true })
	return r
}

func (r *workRig) use(bundle string) { r.sys.front(macos.FrontApp{PID: 77, BundleID: bundle}) }

func (r *workRig) spend(d time.Duration) {
	for end := r.at.Add(d); r.at.Before(end); {
		r.at = r.at.Add(reminderTick)
		r.worklogTick()
	}
}

func TestWorkNow(t *testing.T) {
	r := workApp(t)
	r.category = map[string]string{"dev.zed.Zed": "developer-tools", "com.bilibili.bilibiliPC": "developer-tools", "com.tencent.qq": "developer-tools", "ru.keepcoder.Telegram": "social-networking", "com.cntv.cboxmac": "entertainment", "com.apple.iWork.Keynote": "productivity"}
	r.patchSettings(func(s *store.Settings) { s.SocialApps = []string{"com.example.forum"} })
	const none = workKind(-1)
	for _, x := range []struct {
		name, bundle string
		video, call  bool
		idle         float64
		want         workKind
	}{
		{"终端", "com.mitchellh.ghostty", false, false, 0, workCode},
		{"Claude", "com.anthropic.claudefordesktop", false, false, 0, workCode},
		{"按声明的类别", "dev.zed.Zed", false, false, 0, workCode},
		{"微信", "com.tencent.xinWeChat", false, false, 0, workChat},
		{"声明成开发者工具的 QQ", "com.tencent.qq", false, false, 0, workChat},
		{"声明为社交的", "ru.keepcoder.Telegram", false, false, 0, workChat},
		{"用户自己列为社交的", "com.example.forum", false, false, 0, workChat},
		{"声明成开发者工具的哔哩哔哩", "com.bilibili.bilibiliPC", false, false, 0, workVideo},
		{"声明为娱乐的", "com.cntv.cboxmac", false, false, 0, workVideo},
		{"浏览器", "com.google.Chrome", false, false, 0, workOther},
		{"浏览器里放视频，手没动", "com.google.Chrome", true, false, 900, workVideo},
		{"浏览器里开会", "com.google.Chrome", true, true, 900, workMeet},
		{"腾讯会议，手没动", "com.tencent.meeting", true, false, 900, workMeet},
		{"飞书里开会", "com.electron.lark", true, false, 900, workMeet},
		{"微信里看视频仍算聊天", "com.tencent.xinWeChat", true, false, 0, workChat},
		{"放幻灯片不算看视频", "com.apple.iWork.Keynote", true, false, 0, workOther},
		{"三分钟没动", "com.mitchellh.ghostty", false, false, 180, none},
		{"锁着屏", "com.apple.loginwindow", false, false, 0, none},
	} {
		r.use(x.bundle)
		r.video, r.call, r.idle = x.video, x.call, x.idle
		got, ok := r.workNow()
		if !ok {
			got = none
		}
		if got != x.want {
			t.Errorf("%s：%d，应为 %d", x.name, got, x.want)
		}
	}
	r.video, r.call, r.idle = false, false, 0
	r.sys.front(macos.FrontApp{PID: 1, BundleID: "com.toskr.native"})
	r.lastFront = macos.FrontApp{PID: 77, BundleID: "com.tencent.xinWeChat"}
	if got, ok := r.workNow(); !ok || got != workChat {
		t.Error("前台是 Toskr 自己时，看它下面那个应用", got, ok)
	}
}

// 记下的只有类别和时间，加密存盘；重启后接着；第二天清掉；关掉时连文件一起删，不再记。
func TestWorkLogKeep(t *testing.T) {
	r := workApp(t)
	r.use("com.mitchellh.ghostty")
	r.spend(20 * time.Minute)
	r.use("com.tencent.xinWeChat")
	r.spend(6 * time.Minute)
	r.idle = 600
	r.spend(30 * time.Minute)
	want := []workSpan{{workCode, day(2026, 12, 22, 10, 0), day(2026, 12, 22, 10, 20)}, {workChat, day(2026, 12, 22, 10, 20), day(2026, 12, 22, 10, 26)}}
	if got := r.workSpans(); !slices.EqualFunc(got, want, func(x, y workSpan) bool { return x.Kind == y.Kind && x.From.Equal(y.From) && x.To.Equal(y.To) }) {
		t.Fatalf("%v", got)
	}
	r.workFlush() // 退出时
	raw, err := os.ReadFile(workLogPath())
	if err != nil || !store.Sealed(raw) {
		t.Fatal("应加密存着", err)
	}
	_, open := r.store.WorkLogCodec()
	plain, err := open(raw)
	if err != nil || bytes.Contains(plain, []byte("com.")) || bytes.Contains(plain, []byte("77")) {
		t.Fatalf("只存类别和时间：%s %v", plain, err)
	}

	r.worklog = workLog{} // 重启
	if got := r.workSpans(); len(got) != 2 {
		t.Fatal("重启后应接着", got)
	}
	r.at, r.idle = day(2026, 12, 23, 9, 0), 0
	r.worklogTick()
	if got := r.workSpans(); len(got) != 1 || !got[0].To.Equal(r.at) {
		t.Fatal("第二天清掉前一天的", got)
	}
	r.workFlush()
	r.patchSettings(func(s *store.Settings) { s.WorkLogOff = true })
	r.worklogTick()
	if _, err := os.Stat(workLogPath()); !os.IsNotExist(err) || len(r.workSpans()) != 0 {
		t.Fatal("关掉时连文件一起删", err)
	}
	if r.spend(time.Minute); len(r.workSpans()) != 0 {
		t.Fatal("关着时不记")
	}

	_ = os.WriteFile(workLogPath(), []byte("坏的"), 0o600)
	r.worklog = workLog{}
	r.patchSettings(func(s *store.Settings) { s.WorkLogOff = false })
	if r.spend(time.Minute); len(r.workSpans()) != 1 {
		t.Fatal("读不出时从现在重新记", r.workSpans())
	}
}

// 设置里的开关：下班倒计时开着才有这一行；关掉当场删。
func TestWorkLogSetting(t *testing.T) {
	agentTestHome(t)
	r := workApp(t)
	r.bark.loaded = true
	r.use("com.mitchellh.ghostty")
	r.spend(6 * time.Minute)
	r.openSettingsState()
	r.setJump = "融合"
	tt := ui.NewTester(r.settingsView, 1040, 1700)
	settled(tt, false)
	row, ok := tt.Find("时间条")
	if !ok || !tt.HasText("在日报里自己看，只记类别和时长") {
		t.Fatal(tt.Texts())
	}
	shotLD(t, r.app, tt, "worklog-setting")
	for x := float32(1035); x > row.X && !r.store.Settings().WorkLogOff; x -= 12 { // 开关没有文字标签：沿这一行从右往左点
		tt.ClickAt(x, row.Y+row.H/2+8)
		tt.Frame()
	}
	if !r.store.Settings().WorkLogOff || len(r.workSpans()) != 0 {
		t.Fatal("关掉当场删", r.store.Settings().WorkLogOff, r.workSpans())
	}
	r.patchSettings(func(s *store.Settings) { s.WorkOn = false })
	settled(tt, false)
	if tt.HasText("时间条") {
		t.Fatal("下班倒计时关着时不出这一行")
	}
}
