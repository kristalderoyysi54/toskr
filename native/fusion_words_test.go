package main

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

func TestFuseWordsSplit(t *testing.T) {
	long := strings.Repeat("这一段很长，", 40)
	for _, c := range []struct{ name, md, head, tail string }{
		{"短的全放", "超时改成 30 秒，**12 个测试**全过。\n\n要我提交吗？", "超时改成 30 秒，12 个测试全过。\n要我提交吗？", ""},
		{"长的取两头", "## 结论\n\n修好了，见 [`main.go`](/a/b/main.go)。\n\n" + long + "\n\n" + long + "\n\n要我提交吗？", "结论\n修好了，见 main.go。", "要我提交吗？"},
		{"开头不停在小标题上", "修好了。\n\n## 改动\n\n" + long + "\n\n## 下一步\n\n要我提交吗？", "修好了。", "下一步\n要我提交吗？"},
		{"代码块不要", "改好了：\n\n```go\nfunc main() {}\n```\n\n跑一下试试。", "改好了：\n跑一下试试。", ""},
		{"只有代码块", "```\ngo test ./...\n```", "go test ./...", ""},
		{"一整段取末尾的整句", long + "先做这一步。要我现在接着改第二处吗？", long + "先做这一步。要我现在接着改第二处吗？", "要我现在接着改第二处吗？"},
		{"没有句号的长段", strings.Repeat("长", 300), strings.Repeat("长", 300), "…" + strings.Repeat("长", 61)},
		{"空的", " \n\n", "", ""},
	} {
		if head, tail := fuseWordsSplit(c.md); head != c.head || tail != c.tail {
			t.Errorf("%s：\n开头 %q\n末尾 %q", c.name, head, tail)
		}
	}
}

// 话只归给能确定的窗口；正在看的窗口不出。
func TestFuseWordsFrom(t *testing.T) {
	cur, term, claude := &fuseSlot{fuseDock: fuseDock{ID: 1, PID: 41}}, &fuseSlot{fuseDock: fuseDock{ID: 2, PID: 42}}, &fuseSlot{fuseDock: fuseDock{ID: 3, PID: 43}}
	twin := &fuseSlot{fuseDock: fuseDock{ID: 4, PID: 43}}
	codex, ag := &fuseSlot{fuseDock: fuseDock{ID: 5, PID: 45}}, &fuseSlot{fuseDock: fuseDock{ID: 6, PID: 46}}
	f := &fusion{cur: cur, slots: []*fuseSlot{cur, term, claude, twin, codex, ag}, codexRun: true}
	f.codexSlot.Store(codex)
	f.agSlot.Store(ag)
	f.agents.owner = map[int32]int32{400: 41, 410: 42, 411: 42, 412: 42, 420: 43, 421: 43, 430: 0}
	f.agents.sess = map[string]*fuseSess{
		"claude:now":  {pid: 400, state: fuseDone, window: 1, bound: true},
		"claude:done": {pid: 410, state: fuseDone, window: 2, bound: true},
		"claude:ask":  {pid: 411, state: fuseAsk, window: 2, bound: true},
		"claude:seen": {pid: 412, state: fuseQuiet},
		"claude:mine": {pid: 420, state: fuseRun, window: 3, bound: true},
		"claude:who":  {pid: 421, state: fuseAsk, bound: true}, // 同进程两个窗口，分不清
		"claude:else": {pid: 430, state: fuseAsk},
	}
	check := func(slot *fuseSlot, agent string, state fuseState, many bool, sids ...string) {
		t.Helper()
		from, ok := f.wordsFrom(slot)
		slices.Sort(from.sids)
		if ok != (agent != "") || from.agent != agent || ok && (from.state != state || from.many != many || !slices.Equal(from.sids, sids)) {
			t.Errorf("窗口 %d：%+v %v", slot.ID, from, ok)
		}
	}
	check(cur, "", 0, false)
	check(term, "claude", fuseAsk, true, "ask")
	check(claude, "claude", fuseRun, false, "mine")
	check(twin, "", 0, false)
	check(codex, "codex", fuseRun, false)
	check(ag, "antigravity", fuseQuiet, false)
	delete(f.agents.sess, "claude:ask")
	delete(f.agents.sess, "claude:done")
	check(term, "claude", fuseQuiet, false, "seen") // 看过之后仍算这个窗口的
	f.agents.sess = map[string]*fuseSess{"claude:#410": {pid: 410, state: fuseRun, window: 2, bound: true}}
	check(term, "", 0, false) // 没有会话号，认不出是哪份记录
	f.split = &fuseSplit{slots: []*fuseSlot{cur, codex}}
	check(codex, "", 0, false) // 并排着正看着
}

// wordsFixture：当前窗口 Notes，左栏另有一个 Cursor（终端里跑着 Claude）。reads 是读会话记录的次数。
func wordsFixture(t *testing.T, on bool) (a *app, tt *ui.Tester, h *fakeFuseHost, now *time.Time, reads *int, hover func(label string)) {
	t.Helper()
	a, _, h, now = fuseTestApp(t)
	a.fuseEnterTarget()
	fuseAddWin(a, h, 9, 44, "Notes", fuseWinC)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	a.patchSettings(func(s *store.Settings) { s.FuseLastWords = on })
	f := a.fuse
	f.agents.owner = map[int32]int32{500: 42}
	f.agents.sess = map[string]*fuseSess{"claude:s": {agent: "claude", pid: 500, state: fuseDone, window: 7, bound: true, at: *now}}
	reads = new(int)
	old := fuseReadWords
	t.Cleanup(func() { fuseReadWords = old })
	fuseReadWords = func(from fuseWordsFrom) (macos.AgentWords, bool) {
		*reads++
		return macos.AgentWords{Text: "超时改成 30 秒并补了重试，**12 个测试**全过。\n\n要我提交吗？", At: now.Add(-3 * time.Minute), Began: now.Add(-11 * time.Minute), Dir: "/Users/me/demo"}, true
	}
	tt = ui.NewTester(a.fuseFrameView, 620, 480)
	settled(tt, false)
	hover = func(label string) {
		t.Helper()
		r, ok := tt.Find(label)
		if !ok {
			t.Fatalf("没找到 %s：%v", label, tt.Texts())
		}
		x, y := r.X+r.W/2, r.Y+r.H/2
		fuseCursor = func() mygo.Point { return mygo.Point{X: f.frame.X + int(x), Y: f.frame.Y + int(y)} }
		tt.Move(x, y)
		tt.Frame()
		*now = now.Add(400 * time.Millisecond)
		a.fuseTick()
		settled(tt, false)
		tt.Advance(time.Second)
		tt.Frame()
	}
	return a, tt, h, now, reads, hover
}

func TestFuseWordsOff(t *testing.T) {
	a, tt, _, _, reads, hover := wordsFixture(t, false)
	hover("Cursor · 已完成")
	if *reads != 0 || a.fuse.preview == nil || a.fuse.preview.rect.Width != 0 || tt.HasText("要我提交吗") {
		t.Fatalf("没打开时不读记录、不出卡片：读了 %d 次 %v", *reads, tt.Texts())
	}
	if !tt.HasText("Cursor · 已完成") {
		t.Fatalf("应照旧出文字提示：%v", tt.Texts())
	}
}

func TestFuseWordsCard(t *testing.T) {
	a, tt, h, now, reads, hover := wordsFixture(t, true)
	f := a.fuse
	hover("Notes · 空闲")
	if *reads != 0 || f.preview.words != nil {
		t.Fatal("正在看的窗口不出卡片")
	}
	hover("Cursor · 已完成")
	for _, want := range []string{"超时改成 30 秒并补了重试，12 个测试全过。\n要我提交吗？", "已完成", "3 分钟前", "用时 8 分钟", "切过去"} {
		if !tt.HasText(want) {
			t.Fatalf("卡片上缺「%s」：%v", want, tt.Texts())
		}
	}
	p := f.preview
	btn, _ := tt.Find("切过去")
	was := p.rect
	for range 5 {
		tt.Frame()
	}
	if p.rect != was || was.Width > f.wordsWidth()+2 {
		t.Fatalf("停着不动时位置和大小不该再变：%+v → %+v", was, p.rect)
	}
	if r := p.rect; !slicesHasRect(f.inputRegions(), r) || float32(r.Y+r.Height) < btn.Y+btn.H || float32(r.Y) > btn.Y || r.Y < 0 || r.Y+r.Height > f.frame.Height {
		t.Fatalf("整张卡片都要能点，且不超出外框：%+v，按钮 %+v", p.rect, btn)
	}
	if f.agents.sess["claude:s"].state != fuseDone {
		t.Fatal("只是悬停，不该清掉「已完成」")
	}
	// 指针移进卡片：一直开着，也不重复读
	fuseCursor = func() mygo.Point { return mygo.Point{X: f.frame.X + p.rect.X + 40, Y: f.frame.Y + p.rect.Y + 40} }
	*now = now.Add(time.Second)
	a.fuseTick()
	if f.preview != p || *reads != 1 {
		t.Fatalf("指针在卡片上时应保持，读了 %d 次", *reads)
	}
	mustClick(t, tt, "切过去")
	if f.cur.ID != 7 || f.preview != nil {
		t.Fatalf("点「切过去」应切到那个窗口并收起卡片：当前 %d", f.cur.ID)
	}
	_ = h
}

// 卡片开着时直接点那个图标：切过去、卡片收起；指针还停在图标上，也不会再弹出来盖住刚切到的窗口。
func TestFuseWordsClickIcon(t *testing.T) {
	a, tt, _, now, reads, hover := wordsFixture(t, true)
	f := a.fuse
	r, _ := tt.Find("Cursor · 已完成")
	hover("Cursor · 已完成")
	if f.preview == nil || f.preview.words == nil {
		t.Fatal("应先出卡片")
	}
	tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
	for range 4 {
		tt.Frame()
		*now = now.Add(400 * time.Millisecond)
		a.fuseTick()
	}
	settled(tt, false)
	if f.cur.ID != 7 || tt.HasText("切过去") || f.preview != nil && f.preview.words != nil || *reads != 1 {
		t.Fatalf("当前 %d，读了 %d 次，%v", f.cur.ID, *reads, tt.Texts())
	}
}

// 同一应用开着两个窗口：分不清话是哪个说的，照旧列窗口，也不去读。
func TestFuseWordsTwoWindows(t *testing.T) {
	a, tt, h, _, reads, hover := wordsFixture(t, true)
	h.add(macos.Win{ID: 8, PID: 42, App: "Cursor", Bundle: "com.example.cursor", Title: "第二个项目", Frame: fuseWinB})
	hover("Cursor · 已完成")
	if *reads != 0 || len(a.fuse.preview.rows) != 2 || !tt.HasText("第二个项目") {
		t.Fatalf("应列窗口：读了 %d 次 %v", *reads, tt.Texts())
	}
}

// 有后台任务时那张任务卡还在，话放在任务上面；没打开开关时和原来一样。
func TestFuseWordsWithTasks(t *testing.T) {
	for _, on := range []bool{true, false} {
		a, tt, _, now, reads, hover := wordsFixture(t, on)
		s := a.fuse.slots[0]
		s.claudeTasks, s.claudeDetails = 1, []macos.ClaudeTask{{Name: "跑全量测试", Started: now.Add(-time.Minute)}}
		settled(tt, false)
		hover("Cursor · 运行中 · 1 个后台命令")
		if !tt.HasText("跑全量测试") || tt.HasText("要我提交吗？") != on || tt.HasText("切过去") || (*reads == 1) != on {
			t.Fatalf("开关=%v：读了 %d 次 %v", on, *reads, tt.Texts())
		}
		if p := a.fuse.preview; p != nil && p.rect.Width != 0 {
			t.Fatal("任务卡只是提示，不占鼠标区")
		}
	}
}

// 在跑的是窗口里的项目、会话早就做完了：不拿会话的话去配「运行中」；会话自己也在跑时照常出。
func TestFuseWordsProjectRunning(t *testing.T) {
	for _, run := range []bool{true, false} {
		a, tt, _, _, reads, hover := wordsFixture(t, true)
		f := a.fuse
		f.slots[0].claudeBusy = true
		if run {
			for _, s := range f.agents.sess {
				s.state = fuseRun
			}
		}
		settled(tt, false)
		hover("Cursor · 运行中")
		if (*reads > 0) != run || tt.HasText("要我提交吗？") != run {
			t.Fatalf("会话在跑=%v：读了 %d 次 %v", run, *reads, tt.Texts())
		}
	}
}

// 做完的是窗口里的项目、会话的回答早就看过了：不拿那句话去配「已完成」。
func TestFuseWordsProjectDone(t *testing.T) {
	a, tt, _, _, reads, hover := wordsFixture(t, true)
	f := a.fuse
	f.slots[0].claudeDone = true
	for _, s := range f.agents.sess {
		s.state = fuseQuiet
	}
	settled(tt, false)
	hover("Cursor · 已完成")
	if *reads != 0 || tt.HasText("要我提交吗？") {
		t.Fatalf("读了 %d 次 %v", *reads, tt.Texts())
	}
}

// 读到之前指针已经移开、窗口已经切过去：结果作废。
func TestFuseWordsLate(t *testing.T) {
	for _, left := range []bool{true, false} {
		a, tt, _, _, reads, hover := wordsFixture(t, true)
		f := a.fuse
		var queue []func()
		sync := fuseAsync
		fuseAsync = func(fn func()) { queue = append(queue, fn) }
		hover("Cursor · 已完成")
		if len(queue) == 0 {
			t.Fatal("应在后台读")
		}
		if left {
			fuseCursor = func() mygo.Point { return mygo.Point{X: -5000, Y: -5000} }
			tt.Move(-50, -50)
			a.fuseTick()
		} else {
			f.cur = f.slots[0]
		}
		fuseAsync = sync
		for _, fn := range queue {
			fn()
		}
		settled(tt, false)
		if tt.HasText("要我提交吗") || left && *reads != 0 {
			t.Fatalf("移开=%v：过时的结果不该显示 %v", left, tt.Texts())
		}
	}
}

func TestFuseWordsUnread(t *testing.T) {
	a, tt, _, _, _, hover := wordsFixture(t, true)
	fuseReadWords = func(fuseWordsFrom) (macos.AgentWords, bool) { return macos.AgentWords{}, false }
	hover("Cursor · 已完成")
	if a.fuse.preview.rect.Width != 0 || !tt.HasText("Cursor · 已完成") {
		t.Fatalf("读不到时照旧出文字提示：%v", tt.Texts())
	}
}

// 左栏靠下的图标：卡片往上长，不超出外框；一个窗口里有几个会话时写出是哪个目录的。
func TestFuseWordsLowIcon(t *testing.T) {
	a, tt, _, _, _, hover := wordsFixture(t, true)
	f := a.fuse
	f.agents.sess["claude:old"] = &fuseSess{agent: "claude", pid: 500, state: fuseQuiet}
	hover("Cursor · 已完成")
	if !tt.HasText("用时 8 分钟 · demo") {
		t.Fatalf("两个会话应写出目录：%v", tt.Texts())
	}
	words := f.preview.words
	f.closePreview()
	y := f.frame.Height - 40
	fuseCursor = func() mygo.Point { return mygo.Point{X: f.frame.X + 20, Y: f.frame.Y + y} }
	low := ui.NewTester(a.fuseFrameView, f.frame.Width, f.frame.Height)
	f.preview = &fusePreview{slot: f.slots[0], y: y, started: true, ready: true}
	f.openWords(f.preview, words)
	settled(low, false)
	if r := f.preview.rect; r.Y+r.Height > f.frame.Height || r.Y+r.Height < y || r.Height < 100 {
		t.Fatalf("卡片应贴着图标往上长：%+v，图标 %d，外框高 %d", r, y, f.frame.Height)
	}
}

// 设置 › 融合 › 应用状态：默认关，点一下打开。
func TestFuseWordsSetting(t *testing.T) {
	if store.DefaultSettings().FuseLastWords {
		t.Fatal("要读会话记录，默认应关着")
	}
	agentTestHome(t)
	a, _ := testApp(t)
	a.openSettingsState()
	a.setJump = "融合"
	set := ui.NewTester(a.settingsView, 1040, 760)
	settled(set, false)
	r, ok := set.Find("悬停显示最后的回答")
	if !ok || !set.HasText("只读本机的会话记录，不保存、不上传") {
		t.Fatalf("应有这一行：%v", set.Texts())
	}
	shotLD(t, a, set, "words-setting")
	clicked := false
	for x := float32(1000); x > r.X+200 && !clicked; x -= 10 { // 开关没有自己的文字，从行右端往左找
		set.ClickAt(x, r.Y+r.H)
		set.Frame()
		clicked = a.store.Settings().FuseLastWords
	}
	if !clicked {
		t.Fatal("点开关应打开")
	}
}

// 浅色、深色存图目检（TOSKR_SHOT_DIR）。
func TestFuseWordsShots(t *testing.T) {
	if shotPath("") == "" {
		t.Skip("没设 TOSKR_SHOT_DIR")
	}
	long := "修好了：超时从 5 秒改成 30 秒，失败后最多重试 3 次。\n\n## 改动\n\n- `client.go` 加了重试\n- `client_test.go` 补了 4 个用例\n- 配置项写进了 README\n\n## 验证\n\n全部 128 个测试通过，用本地服务断网重连也试过。\n\n还有一处没改：上传接口用的是另一套超时，要不要一起改成 30 秒？"
	for _, c := range []struct {
		name  string
		state fuseState
		text  string
		tasks bool
		en    bool
	}{
		{"done", fuseDone, "", false, false},
		{"long", fuseDone, long, false, false},
		{"run", fuseRun, "先看现有的超时设置和重试逻辑。", false, false},
		{"ask", fuseAsk, "上传接口也改成 30 秒吗？", false, false},
		{"tasks", fuseDone, long, true, false},
		{"en", fuseDone, "Raised the timeout to 30 seconds and added retries. All 12 tests pass. Should I commit?", false, true},
	} {
		a, tt, _, now, _, hover := wordsFixture(t, true)
		s := a.fuse.slots[0]
		s.App = "Claude"
		a.fuse.agents.sess["claude:s"].state = c.state
		if c.text != "" {
			fuseReadWords = func(fuseWordsFrom) (macos.AgentWords, bool) {
				return macos.AgentWords{Text: c.text, At: now.Add(-3 * time.Minute), Began: now.Add(-11 * time.Minute)}, true
			}
		}
		if c.tasks {
			s.claudeTasks, s.claudeDetails = 1, []macos.ClaudeTask{{Name: "跑全量测试", Started: now.Add(-time.Minute)}}
		}
		if c.en {
			langEN.Store(true)
			t.Cleanup(func() { langEN.Store(false) })
		}
		settled(tt, false)
		label := "Claude · " + tr(fuseStateNames[a.fuse.stateOf(s)])
		if c.tasks {
			label += " · 1 个后台命令"
		}
		hover(label)
		shotLD(t, a, tt, "words-"+c.name)
		if c.en {
			langEN.Store(false)
		}
	}
}
