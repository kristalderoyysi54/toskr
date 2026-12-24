package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/imwatch"
	"github.com/toskr/native/internal/store"
)

// imFixture：选好目标，自动接入换成假的；返回「断开」和被调用的次数。
func imFixture(t *testing.T) (a *app, tt *ui.Tester, drop func(error), starts *int) {
	t.Helper()
	a, tt = msgApp(t)
	oldStart, oldStop, oldRun, oldAsk := imStartAuto, imStopAuto, imRunning, imAsk
	t.Cleanup(func() { imStartAuto, imStopAuto, imRunning, imAsk = oldStart, oldStop, oldRun, oldAsk })
	starts = new(int)
	var onErr func(error)
	imStartAuto = func(_ *imwatch.Bridge, _ store.IMProfile, _ []imwatch.Rule, f func(error)) (context.CancelFunc, *exec.Cmd, error) {
		*starts++
		onErr = f
		return func() {}, nil, nil
	}
	imStopAuto = func(context.CancelFunc, *exec.Cmd, string) {}
	imRunning = func(string) []int32 { return nil }
	a.setIMProfile(&store.IMProfile{AppName: "推推", BundleID: "com.example.im", BinPath: "/Applications/IM.app/Contents/MacOS/IM"})
	return a, tt, func(err error) { onErr(err); a.drainUpdates() }, starts
}

func imIdle(t *testing.T, a *app) {
	t.Helper()
	waitFor(t, func() bool { a.drainUpdates(); return !a.im.busy })
}

// 信1：自动接入断开——状态已断开、提醒一次、点了才重启 IM；重启 Toskr 后提醒一次。
func TestIMDropped(t *testing.T) {
	a, tt, drop, starts := imFixture(t)
	a.setIMAuto(true)
	imIdle(t, a)
	if a.restartBusy() != "消息监听开着" {
		t.Fatal("监听开着时不自动重启 Toskr", a.restartBusy())
	}
	drop(context.Canceled)
	if a.im.mode != "cdp" {
		t.Fatal("自己取消的不算断开")
	}
	drop(errors.New("CDP 连接断开：EOF"))
	if st := a.imStat(); st.kind != imLost || st.why != "推推 已经退出" || a.im.mode != "" {
		t.Fatalf("%+v %q", st, a.im.mode)
	}
	if a.hudText != "消息监听断开了" || a.hudSub != "重新接入会重启 推推" || a.hudActLabel != "重新接入" || *starts != 1 {
		t.Fatalf("%q %q %q %d", a.hudText, a.hudSub, a.hudActLabel, *starts)
	}
	a.store.SetMessagesStatus([]string{a.store.Messages()[0].ID, a.store.Messages()[1].ID}, "done")
	a.reload()
	tt.Frame()
	if !tt.HasText("已断开") || !tt.HasText("去看看") {
		t.Fatalf("消息页写明已断开 %v", tt.Texts())
	}
	a.hudActNow()
	imIdle(t, a)
	if *starts != 2 || a.im.mode != "cdp" || a.im.lost != "" {
		t.Fatalf("重新接入 %d %q %q", *starts, a.im.mode, a.im.lost)
	}

	// 退出（shutdownIM）不清掉「上次开着」；下次启动提醒一次，只一次
	a.shutdownIM()()
	a.hudText = ""
	a.imRemindStopped()
	if a.hudText != "Toskr 重启后，消息监听停了" || a.hudActLabel != "重新接入" {
		t.Fatalf("%q %q", a.hudText, a.hudActLabel)
	}
	a.hudText = ""
	a.imRemindStopped()
	if a.hudText != "" {
		t.Fatal("只提醒一次", a.hudText)
	}
	// 自己停掉的不提醒
	a.setIMAuto(true)
	imIdle(t, a)
	a.setIMAuto(false)
	imIdle(t, a)
	if _, err := os.Stat(a.imKeepPath()); err == nil {
		t.Fatal("自己停掉后不该再记着")
	}
}

// 接入还没收尾就断开：收尾后照样报断开，不留在「正在接入」。
func TestIMDroppedWhileStarting(t *testing.T) {
	a, _, _, _ := imFixture(t)
	imStartAuto = func(_ *imwatch.Bridge, _ store.IMProfile, _ []imwatch.Rule, f func(error)) (context.CancelFunc, *exec.Cmd, error) {
		f(errors.New("未找到 IM 页面（加载超时）"))
		return func() {}, nil, nil
	}
	a.setIMAuto(true)
	imIdle(t, a)
	if st := a.imStat(); st.kind != imLost || a.im.mode != "" {
		t.Fatalf("%+v %q", st, a.im.mode)
	}
}

// 信1：粘贴的脚本很久没有回应算断开。
func TestIMScriptQuiet(t *testing.T) {
	a, _, _, _ := imFixture(t)
	a.setIMManual(true)
	t.Cleanup(func() { a.im.bridge.Stop() })
	if a.imStat().kind != imWait {
		t.Fatal(a.imStat())
	}
	resp, err := httpGet(a.im.bridge.Status().Endpoint)
	if err != nil || resp != 200 {
		t.Fatal(err, resp)
	}
	if a.imStat().kind != imOn {
		t.Fatal(a.imStat())
	}
	later := time.Now().Add(3 * time.Minute)
	a.clock = func() time.Time { return later }
	if st := a.imStat(); st.kind != imLost || !strings.Contains(st.why, "推推") {
		t.Fatal(st)
	}
}

// 信2：图文连图发，只有图的按图片卡发；右键和悬停按钮同一套。
func TestMessageNote(t *testing.T) {
	a, tt := msgApp(t)
	if _, ok := messageNote(store.Message{ID: "x", Text: " "}); ok {
		t.Fatal("空消息没有可发的")
	}
	if n, _ := messageNote(store.Message{Text: "看图", Images: []string{"a.png", "b.png"}}); n.Text != "看图" || len(n.Attachments) != 2 {
		t.Fatalf("%+v", n)
	}
	if n, _ := messageNote(store.Message{Images: []string{"a.png", "b.png"}}); n.Kind != "image" || n.ImageFile != "a.png" || !slices.Equal(n.Attachments, []string{"b.png"}) {
		t.Fatalf("%+v", n)
	}
	a.store.IngestMessages([]store.Message{{ConversationID: "g1", MessageID: "3", SenderName: "小赵", Images: []string{"a.png"}, OccurredAtMs: time.Now().UnixMilli()}}, false)
	a.reload()
	tt.Frame()
	tt.Advance(time.Second) // 等卡片移到位
	r, _ := tt.Find("小赵")
	tt.RightClickAt(r.X+20, r.Y+12) // 卡片中间是图片
	if m := tt.Menu(); !slices.Contains(m, "发送到对话") || slices.Contains(m, "复制正文") {
		t.Fatalf("只有图的消息能发，没有正文可复制 %v", m)
	}
}

// 信4：转任务可撤销；等待回复能直接恢复；再选「提醒我」改原任务的时间；再转任务给「查看任务」。
func TestMessageTaskUndo(t *testing.T) {
	a, tt := msgApp(t)
	msg := func() store.Message { return a.store.Messages()[0] }
	for _, mode := range []string{"waiting", "reminder", "task"} {
		a.messageToTask(msg(), mode, time.Now().Add(time.Hour))
		if len(a.store.Tasks()) != 1 || msg().LinkedTaskID == "" {
			t.Fatal(mode)
		}
		a.hudUndo()
		if m := msg(); len(a.store.Tasks()) != 0 || m.Status != "new" || m.LinkedTaskID != "" {
			t.Fatalf("撤销 %s：%+v", mode, m)
		}
	}
	a.messageToTask(msg(), "waiting", time.Time{})
	due := a.now().AddDate(0, 0, 1)
	due = time.Date(due.Year(), due.Month(), due.Day(), 9, 0, 0, 0, due.Location())
	a.messageToTask(msg(), "reminder", due)
	if ts := a.store.Tasks(); len(ts) != 1 || !ts[0].DueAt.Equal(due) || msg().Status != "waiting" || !strings.HasPrefix(a.hudText, "提醒改到 明天") {
		t.Fatalf("%+v %q", ts, a.hudText)
	}
	a.hudUndo()
	if !a.store.Tasks()[0].DueAt.IsZero() {
		t.Fatal("撤销改时间")
	}
	a.messageToTask(msg(), "task", time.Time{})
	if a.hudText != "已经转过任务" || a.hudActLabel != "查看任务" {
		t.Fatalf("%q %q", a.hudText, a.hudActLabel)
	}
	a.hudActNow()
	if a.page != pageTasks || a.taskOpen != msg().LinkedTaskID {
		t.Fatal("查看任务")
	}
	a.switchPage(pageNotes)
	a.noteSub, a.msgFilter = subMessages, "waiting"
	tt.Frame()
	tt.RightClick("小张")
	if err := tt.ChooseMenuItem("恢复为待处理"); err != nil {
		t.Fatalf("%v %v", err, tt.Menu())
	}
	if msg().Status != "new" {
		t.Fatal(msg().Status)
	}
	// 做完的任务再设提醒：重新打开，撤销回到做完
	a.store.CompleteTask(msg().LinkedTaskID, true, a.now())
	a.messageToTask(msg(), "reminder", due)
	if x := a.store.Tasks()[0]; x.Status == "done" || !x.DueAt.Equal(due) {
		t.Fatalf("%+v", x)
	}
	a.hudUndo()
	if a.store.Tasks()[0].Status != "done" {
		t.Fatal("撤销应回到做完")
	}
}

// 信5：消息页右端状态和空状态。
func TestMessagePageState(t *testing.T) {
	a, tt, _, _ := imFixture(t)
	tt.Frame()
	flowShot(t, tt, "msg-off-cards")
	if !tt.HasText("没在监听") {
		t.Fatalf("%v", tt.Texts())
	}
	var ids []string
	for _, m := range a.store.Messages() {
		ids = append(ids, m.ID)
	}
	a.store.SetMessagesStatus(ids, "done")
	a.reload()
	tt.Frame()
	flowShot(t, tt, "msg-off-empty")
	if !tt.HasText("还没开始监听") {
		t.Fatalf("%v", tt.Texts())
	}
	if err := tt.Click("去开启"); err != nil || a.setJump != "消息监听" {
		t.Fatal(err, a.setJump)
	}
	a.setIMManual(true)
	t.Cleanup(func() { a.im.bridge.Stop() })
	if _, err := httpGet(a.im.bridge.Status().Endpoint); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	flowShot(t, tt, "msg-on-empty")
	if !tt.HasText("监听中") || !tt.HasText("没有待处理消息") || !tt.HasText("正在监听 推推") {
		t.Fatalf("%v", tt.Texts())
	}
}

// 信6：两张卡；自动接入先问；一个开着时另一个和「更换」点了没反应。
func TestIMWayCards(t *testing.T) {
	a, _, drop, starts := imFixture(t)
	set := ui.NewTester(a.settingsView, 1040, 900)
	a.setJump = "消息监听"
	set.Frame()
	set.Frame()
	flowShot(t, set, "im-ways")
	asked := make(chan confirmSpec, 2)
	answer := false
	// 先读 answer：发出去之后用例就会改它
	imAsk = func(s confirmSpec) bool { ok := answer; asked <- s; return ok }
	start := func() { // 两张卡的按钮同名，点自动那张（在前）
		t.Helper()
		r, _ := set.Find("开始监听")
		set.ClickAt(r.X+r.W/2, r.Y+r.H/2)
		set.Frame()
	}
	start()
	if s := <-asked; s.title != "要重启 推推 吗" {
		t.Fatal(s)
	}
	a.drainUpdates()
	if *starts != 0 {
		t.Fatal("没同意就重启了")
	}
	answer = true
	start()
	<-asked
	waitFor(t, func() bool { a.drainUpdates(); return !a.im.busy && *starts == 1 }) // 先看 busy：忙着时后台正在写 starts
	set.Frame()
	flowShot(t, set, "im-ways-on")
	if err := set.Click("开始监听"); err != nil || a.im.mode != "cdp" {
		t.Fatal("粘贴脚本那张应置灰", err, a.im.mode)
	}
	set.Click("更换")
	if a.store.Settings().IMProfile == nil {
		t.Fatal("监听时不能换目标")
	}
	drop(errors.New("CDP 连接断开：EOF"))
	set.Frame()
	flowShot(t, set, "im-ways-lost")
	if !set.HasText("推推 已经退出") {
		t.Fatalf("%v", set.Texts())
	}
	set.SetSize(620, 1000)
	set.Frame()
	flowShot(t, set, "im-ways-narrow")
}

func httpGet(url string) (int, error) {
	r, err := http.Get(url)
	if err != nil {
		return 0, err
	}
	defer r.Body.Close()
	return r.StatusCode, nil
}
