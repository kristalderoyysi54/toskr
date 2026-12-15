package main

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

const almaTestLayout = `{"value":{"spaces":[
	{"id":"one","name":"Toskr","tabs":[
		{"name":"编译迭代版","root":{"content":{"terminal":"t7"}}},
		{"name":"发布检查","root":{"children":[{"content":{"terminal":"t8"}},{"content":{"terminal":"t9"}}]}},
		{"name":"远程工作","root":{"content":{"terminal":"remote/t7"}}},
		{"name":"已退出","root":{"content":{"terminal":"ta"}}},
		{"name":"重复引用","root":{"content":{"terminal":"t7"}}}
	]},
	{"id":"two","folder":"/Users/test/Sites/Docs","tabs":[
		{"root":{"content":{"terminal":"tb"}}},
		{"name":"已被替换","root":{"content":{"terminal":"tc"}}}
	]}
]}}`

const almaTestLive = `{"terminals":[
	{"address":"tb","state":"live","created_ms":125,"pid":55,"labels":{"herdr.space":"two"},"title":"编辑文档","first_message":"不可读取"},
	{"address":"t8","state":"live","created_ms":124,"pid":51,"labels":{"herdr.space":"one"},"status":{"state":"working"}},
	{"address":"t9","state":"live","created_ms":124,"pid":52,"labels":{"herdr.space":"one"},"status":{"state":"blocked"}},
	{"address":"ta","state":"finished","created_ms":125,"pid":53,"labels":{"herdr.space":"one"}},
	{"address":"tc","state":"live","created_ms":125,"pid":56,"labels":{"herdr.space":"another"}},
	{"address":"td","state":"live","created_ms":125,"pid":57,"title":"其他窗口","labels":{"herdr.space":"one"}},
	` + herdrTestTerm + `
]}`

func almaFixture(t *testing.T) (*app, *ui.Tester) {
	t.Helper()
	a, tt, _, d, _ := webFixture(t)
	f := a.fuse
	f.cur.Bundle, f.cur.App, f.cur.Title, d.front.BundleID = fuseAlma, "Alma", "Alma", fuseAlma
	tt.SetSize(320, 620)
	t.Setenv("HOME", t.TempDir())
	return a, tt
}

func TestFuseAlmaChoose(t *testing.T) {
	a, tt := almaFixture(t)
	u := &a.fuse.tools
	done := herdrTestServer(t, herdrTestCore, almaTestLayout, almaTestLive)
	toolsClick(t, tt, "终端直连")
	if !tt.HasText("选择 Alma 终端") || tt.HasText("本机窗格标识") {
		t.Fatal("不应要求输入终端编号", tt.Texts())
	}
	if calls := strings.Join(<-done, " "); calls != `server.status:{} doc.get:{"name":"herdr-app"} terminal.list:{}` {
		t.Fatal("选择前只能取布局和终端信息", calls)
	}
	for _, s := range []string{"Toskr", "Docs", "编译迭代版", "编辑文档", "运行中", "等待输入"} {
		if !tt.HasText(s) {
			t.Fatal("缺少", s, tt.Texts())
		}
	}
	for _, v := range []string{"HC_TERMINAL_ID", "hc:t7", "Shell", "其他窗口", "远程工作", "重复引用", "已被替换", "已退出", "不可读取", "/Users"} {
		if strings.Contains(strings.Join(tt.Texts(), " "), v) {
			t.Fatal("显示了无关信息", v)
		}
	}
	tt.Move(2, 2)
	flowShot(t, tt, "alma-list")
	toolsClick(t, tt, "搜索项目或终端")
	tt.Type("toskr")
	tt.Frame()
	if tt.HasText("编辑文档") || !tt.HasText("编译迭代版") {
		t.Fatal(tt.Texts())
	}
	done = herdrTestServer(t, herdrTestCore, herdrTestTerm, `{"how":"screen","text":"旧内容\n开始构建\n检查完成\nPASS"}`)
	toolsClick(t, tt, "编译迭代版")
	if calls := strings.Join(<-done, " "); calls != `server.status:{} terminal.get:{"terminal":"t7"} terminal.read:{"lines":0,"terminal":"t7"}` {
		t.Fatal(calls)
	}
	if !tt.HasText("确认绑定") || !tt.HasText("开始构建") || tt.HasText("旧内容") || u.edit.Pane != "" || len(u.runs) != 0 || u.sample != nil {
		t.Fatal(tt.Texts())
	}
	tt.Move(2, 2)
	flowShot(t, tt, "alma-preview")
	toolsClick(t, tt, "确认绑定")
	if !tt.HasText("编译迭代版") || u.edit.Pane != herdrTestID || u.binding != nil || u.sample == nil || len(u.runs) != 0 || len(a.store.Settings().FusionRules) != 0 {
		t.Fatal(u.edit, tt.Texts())
	}
	flowShot(t, tt, "alma-bound")
}

func TestFuseAlmaChanged(t *testing.T) {
	a, tt := almaFixture(t)
	u := &a.fuse.tools
	done := herdrTestServer(t, herdrTestCore, almaTestLayout, almaTestLive)
	toolsClick(t, tt, "终端直连")
	<-done
	done = herdrTestServer(t, herdrTestCore, strings.Replace(herdrTestTerm, "123", "999", 1))
	toolsClick(t, tt, "编译迭代版")
	if calls := strings.Join(<-done, " "); calls != `server.status:{} terminal.get:{"terminal":"t7"}` || u.binding.key != "" || tt.HasText("确认绑定") || !tt.HasText("刷新终端列表") {
		t.Fatal(calls, tt.Texts())
	}
	flowShot(t, tt, "alma-changed")
	done = herdrTestServer(t, herdrTestCore, almaTestLayout, almaTestLive)
	toolsClick(t, tt, "刷新终端列表")
	if len(<-done) != 3 || !tt.HasText("编辑文档") {
		t.Fatal(tt.Texts())
	}
	done = herdrTestServer(t, herdrTestCore, herdrTestTerm, `{"text":"未绑定的预览","how":"screen"}`)
	toolsClick(t, tt, "编译迭代版")
	<-done
	toolsClick(t, tt, "返回列表")
	if tt.HasText("未绑定的预览") || u.binding.key != "" || u.edit.Pane != "" || u.sample != nil {
		t.Fatal(tt.Texts())
	}
}

func TestFuseAlmaOffline(t *testing.T) {
	a, tt := almaFixture(t)
	toolsClick(t, tt, "终端直连")
	if tt.HasText("读取预览") || tt.HasText("窗格标识") || !tt.HasText("框选画面监听") {
		t.Fatal(tt.Texts())
	}
	flowShot(t, tt, "alma-offline")
	toolsClick(t, tt, "框选画面监听")
	q := a.fuse.tools.picking
	if q == nil || q.herdr || q.web {
		t.Fatal(q)
	}
	q.box.X, q.box.Y, q.box.W, q.box.H = 25, 40, 300, 175
	frame := ui.NewTester(a.fuseFrameView, a.fuse.frame.Width, a.fuse.frame.Height)
	toolsClick(t, frame, "使用范围")
	tt.Frame()
	u := &a.fuse.tools
	if u.binding != nil || u.edit.Area.W == 0 || u.edit.Pane != "" || u.sample == nil || len(u.runs) != 0 || !tt.HasText("监听范围") {
		t.Fatal(tt.Texts())
	}
}

func TestFuseAlmaLateList(t *testing.T) {
	a, tt := almaFixture(t)
	oldAsync := fuseAsync
	t.Cleanup(func() { fuseAsync = oldAsync })
	done := herdrTestServer(t, herdrTestCore, almaTestLayout, almaTestLive)
	var jobs []func()
	fuseAsync = func(job func()) { jobs = append(jobs, job) }
	toolsClick(t, tt, "终端直连")
	b := a.fuse.tools.binding
	if !b.busy || len(jobs) != 1 {
		t.Fatal(len(jobs))
	}
	toolsClick(t, tt, "返回融合工具")
	jobs[0]()
	<-done
	if b.panes != nil || a.fuse.tools.binding != nil || a.fuse.tools.edit != nil {
		t.Fatal("离开后不能回填终端列表")
	}
}

func TestFuseAlmaNames(t *testing.T) {
	a, tt := almaFixture(t)
	tt.SetSize(300, 496)
	layout := `{"value":{"spaces":[{"id":"one","name":"Toskr","tabs":[{"name":"本地开发","root":{"content":{"terminal":"t7"}}},{"name":"调试终端选择、重新连接以及文字识别流程中的异常和重试操作","root":{"content":{"terminal":"t8"}}},{"name":"本地开发","root":{"content":{"terminal":"t9"}}}]}]}}`
	done := herdrTestServer(t, herdrTestCore, layout, almaTestLive)
	toolsClick(t, tt, "终端直连")
	if len(<-done) != 3 || !tt.HasText("标签 1 · 本地开发") || !tt.HasText("标签 3 · 本地开发") {
		t.Fatal(tt.Texts())
	}
	tt.Move(2, 2)
	flowShot(t, tt, "alma-names")
	done = herdrTestServer(t, herdrTestCore, `{"address":"t9","state":"live","created_ms":124,"pid":52,"labels":{"herdr.space":"one"}}`, `{"text":"selected","how":"screen"}`)
	toolsClick(t, tt, "标签 3 · 本地开发")
	if calls := strings.Join(<-done, " "); !strings.Contains(calls, `terminal.read:{"lines":0,"terminal":"t9"}`) {
		t.Fatal(calls)
	}
	toolsClick(t, tt, "返回终端列表")
	if tt.HasText("selected") || a.fuse.tools.binding == nil || !tt.HasText("标签 1 · 本地开发") {
		t.Fatal(tt.Texts())
	}
}
