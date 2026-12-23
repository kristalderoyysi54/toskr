package main

import (
	"strings"
	"testing"
	"time"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 发送记录记下来源、模板和格式，「重新准备」照原样拼好进预检；目标变了写明并能换回；原卡改过时片段改发整张。
func TestResendKeepsWhatWasSent(t *testing.T) {
	a, tt := testApp(t, "第一行\n第二行\n第三行")
	st := a.store.Settings()
	st.PromptSnippets = append(st.PromptSnippets, store.PromptSnippet{ID: "sn-1", Label: "翻译", Text: "请翻译：{content}"})
	_ = a.store.SetSettings(st)
	sys := &stuckSys{}
	sys.deny.Store(42)
	a.sys = sys
	a.target = macos.FrontApp{PID: 42, Name: "ChatGPT", BundleID: "com.openai.chat"}
	n := a.store.Notes()[0]
	*a.detail = detailState{id: n.ID, pickAnchor: -1, pickEnd: -1, editSel: [2]int{-1, -1}}

	a.sendMode = "code"
	a.pendingTmpl = ""
	frag := fragNote(n, "第二行", a.fragRange(n, "第二行"))
	a.sendWithTemplate([]store.Note{frag}, store.PromptSnippet{ID: "sn-1", Text: "请翻译：{content}"})
	tt.Frame()
	submitPending(a)
	deliverSettled(t, a)
	d := a.store.Deliveries()[0]
	if d.Status != "failed" || d.DeliveryHow != (store.DeliveryHow{Kind: "fragment", From: 4, To: 7, Template: "sn-1", Format: "code"}) {
		t.Fatalf("%+v", d)
	}

	a.retry, a.band = nil, nil
	a.target = macos.FrontApp{PID: 43, Name: "微信", BundleID: "com.tencent.xinWeChat"}
	a.drawerOpen = true
	settle := func() {
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
	}
	settle()
	if !tt.HasText("选中的一段 · “第二行”") {
		t.Fatal(tt.Texts())
	}
	mustClick(t, tt, "重新准备")
	settle()
	if len(a.pending) != 1 || a.pending[0].Text != "第二行" || a.pendingTmpl != "请翻译：{content}" || a.sendMode != "code" || a.drawerOpen {
		t.Fatalf("应照原样进预检 %+v %q %q", a.pending, a.pendingTmpl, a.sendMode)
	}
	if !tt.HasText("上次发往 ChatGPT，这次是 微信") {
		t.Fatal(tt.Texts())
	}
	shotLD(t, a, tt, "again-pf")
	old := runningTargets
	t.Cleanup(func() { runningTargets = old })
	runningTargets = func() []macos.AppInfo { return nil }
	mustClick(t, tt, "换回 ChatGPT")
	if !strings.Contains(a.hudText, "没在运行") || a.target.PID != 43 {
		t.Fatalf("没开着要说明 %q", a.hudText)
	}
	runningTargets = func() []macos.AppInfo {
		return []macos.AppInfo{{PID: 44, Name: "ChatGPT", BundleID: "com.openai.chat", StartedMs: 5}}
	}
	mustClick(t, tt, "换回 ChatGPT")
	settle()
	if a.target.PID != 44 || a.draftTarget.pid != 44 || tt.HasText("换回 ChatGPT") {
		t.Fatalf("应换回 %+v", a.target)
	}
	submitPending(a)
	deliverSettled(t, a)
	if got := sys.sent(); len(got) != 1 || !strings.Contains(got[0], "第二行") || strings.Contains(got[0], "第一行") {
		t.Fatalf("%q", got)
	}

	// 原卡改过：记录写明，片段改发整张
	_ = a.store.Update(n.ID, "全改了")
	a.drawerOpen = true
	settle()
	if !tt.HasText("原卡之后改过") {
		t.Fatal(tt.Texts())
	}
	mustClick(t, tt, "重新准备") // 失败的那条（需处理在最前）
	settle()
	if len(a.pending) != 1 || a.pending[0].Text != "全改了" || !strings.Contains(a.hudText, "改成发整张") {
		t.Fatalf("%+v %q", a.pending, a.hudText)
	}
	a.cancelPending()
}

// 任务、消息、截图文字按类型写摘要；原件没了才写「原内容已删除」；发成功的能再发一次，识别的文字没存过、做不了。
func TestDrawerSourceKinds(t *testing.T) {
	a, tt := testApp(t, "一张卡")
	now := time.Now()
	task := a.store.AddTask(store.Task{Text: "写周报", Status: "todo"})
	a.store.IngestMessages([]store.Message{{MessageID: "m1", ConversationID: "c1", ConversationName: "项目群", SenderName: "同事", Text: "群里问什么时候上线", MentionedSelf: true, OccurredAtMs: now.UnixMilli(), SourceApp: "Chat", SourceBundle: "com.example.im"}}, false)
	msg := a.store.Messages()[0].ID
	a.reload()
	if h := a.sentHow([]store.Note{{FromShot: true, Text: "识别的"}}, "", "", nil); h.Kind != "ocr" {
		t.Fatalf("%+v", h)
	}
	if s := a.sentLookup().source(store.Delivery{SourceIDs: []string{""}}); s.summary != "无正文内容" {
		t.Fatalf("没有编号又不是截图文字的不能说成截图 %q", s.summary)
	}
	kinds := a.sentLookup()
	for id, want := range map[string]string{"task:" + task.ID: "task", msg: "message", "": "", a.store.Notes()[0].ID: ""} {
		if got := kinds.kindOf(id); got != want {
			t.Fatalf("%q 是 %q，应 %q", id, got, want)
		}
	}
	for i, x := range []struct{ kind, id string }{{"task", "task:没了"}, {"ocr", ""}, {"message", msg}, {"", "task:" + task.ID}} { // 最后一条是旧记录：没存类型
		a.store.AddDelivery(store.Delivery{TargetName: "ChatGPT", TargetBundle: "com.openai.chat", Status: "sent", At: now.Add(-time.Duration(4-i) * time.Minute),
			SourceIDs: []string{x.id}, TextChars: 5, DeliveryHow: store.DeliveryHow{Kind: x.kind}})
	}
	a.target = macos.FrontApp{PID: 42, Name: "ChatGPT", BundleID: "com.openai.chat"}
	a.drawerOpen = true
	tt.SetSize(380, 900)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	for _, s := range []string{"任务 · 写周报", "消息 · 群里问什么时候上线", "截图识别的文字", "原内容已删除"} {
		if !tt.HasText(s) {
			t.Fatalf("缺 %q：%v", s, tt.Texts())
		}
	}
	if got := strings.Count(strings.Join(tt.Texts(), "|"), "再发一次"); got != 4 { // 每个按钮连读屏标签算两次
		t.Fatalf("只有任务和消息能再发 %d", got)
	}
	shotLD(t, a, tt, "drawer-kinds")
	setLanguage("en", nil)
	tt.Frame()
	flowShot(t, tt, "drawer-kinds-en")
	setLanguage("zh", nil)
	tt.Frame()
	mustClick(t, tt, "再发一次")
	tt.Frame()
	if len(a.pending) != 1 || a.pending[0].Text != "写周报" || a.pf.last.BundleID != "com.openai.chat" || tt.HasText("换回 ChatGPT") {
		t.Fatalf("%+v", a.pending)
	}
	a.cancelPending()
	a.drawerOpen = true
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	mustClick(t, tt, "查看发送内容")
	tt.Frame()
	if a.page != pageTasks || a.taskOpen != task.ID || a.drawerOpen {
		t.Fatal("点任务的摘要要定位到那条任务")
	}
}
