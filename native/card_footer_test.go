package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 同 Tauri NoteCard 页脚：标签 #chip（最多 3 个 +N）；含词典占位符时「含 N 处化名 · 点击恢复」；回复卡「来自发送结果」/ 来源缺失警示。
func TestCardFooterParity(t *testing.T) {
	a, tt := testApp(t)
	n, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Text: "带标签的笔记", SourceApp: "Safari"})
	_ = a.store.SetTags(n.ID, []string{"工作", "周报", "AI", "复盘"})
	tt.Frame()
	for _, s := range []string{"#工作", "#周报", "#AI", "+1", "Safari"} { // 来源应用在通栏上，页脚只留标签
		if !tt.HasText(s) {
			t.Fatalf("缺 %q %v", s, tt.Texts())
		}
	}
	_ = a.addAliasEntity("USER", "张三")
	ph := a.store.Settings().AliasEntities[0].Placeholder
	m, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Text: "请 " + ph + " 处理"})
	tt.Frame()
	tt.Advance(time.Second) // 等行的增删平移播完再点（动画途中下面的行还压在原位置上）
	mustClick(t, tt, "含 1 处化名 · 点击恢复")
	if got, _ := a.store.Note(m.ID); got.Text != "请 张三 处理" {
		t.Fatalf("点击恢复化名 %q", got.Text)
	}
	src, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Text: "源卡"})
	d := a.store.AddDelivery(store.Delivery{TargetName: "ChatGPT", Status: "sent", SourceIDs: []string{src.ID}})
	reply, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Text: "回复内容"})
	a.store.LinkResult(d.ID, reply.ID)
	tt.Frame()
	if !tt.HasText("来自发送结果") {
		t.Fatalf("回复卡页脚 %v", tt.Texts())
	}
	a.store.Delete(src.ID)
	tt.Frame()
	if !tt.HasText("发送结果 · 来源缺失") {
		t.Fatalf("来源缺失应提示 %v", tt.Texts())
	}
}

// 紧凑行：命名卡「标题 — 摘要」；完成卡弱化不报错。
func TestCompactRowTitle(t *testing.T) {
	a, tt := testApp(t)
	n, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Text: "正文摘要"})
	_ = a.store.SetTitle(n.ID, "周报")
	st := a.store.Settings()
	st.CardDensity = "compact"
	_ = a.store.SetSettings(st)
	a.reload()
	tt.Frame()
	if !tt.HasText("周报 — 正文摘要") {
		t.Fatalf("紧凑行标题 %v", tt.Texts())
	}
}

// 笔记卡信息层级（同 Tauri NoteCard）：通栏写自定义标题或类型；页脚常驻——左来源 / 标签 / 状态，右时间；
// 发过的卡带发送次数，失败的发送不计数。
func TestNoteCardHeaderHierarchy(t *testing.T) {
	a, tt := testApp(t)
	plain, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Text: "一段纯文本", SourceApp: "Microsoft Remote Desktop Beta"})
	titled, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Text: "带标题的卡", SourceApp: "Cursor"})
	_ = a.store.SetTitle(titled.ID, "周五对比报告")
	_, _, _ = a.store.Add(store.Note{Section: store.SectionInbox, Text: "SELECT id FROM notes WHERE section = 'inbox' ORDER BY created_at DESC;", SourceApp: "Arc", Kind: "code", CodeLang: "sql"})
	bare, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Text: "没有来源的卡"})
	_, _ = a.store.SetSendCount(plain.ID, 12) // 页脚次数读永久计数（发送成功 MarkSent +1）
	a.store.AddDelivery(store.Delivery{TargetName: "Cursor", Status: "failed", SourceIDs: []string{bare.ID}})
	_ = a.store.SetTags(plain.ID, []string{"报告", "周会", "复盘", "归档"})
	a.reload()
	tt.Frame()
	for _, s := range []string{"周五对比报告", "Cursor", "Arc", "sql · 1 行", "×12", "刚刚", "#报告", "+1"} { // 发送次数：没有发送时间的旧计数是灰字「×N」（笔记页改版 F3）；元数据与剪贴行一致按独立「·」隔开
		if !tt.HasText(s) {
			t.Fatalf("缺 %q %v", s, tt.Texts())
		}
	}
	if slices.Contains(tt.Texts(), "文本") {
		t.Fatalf("纯文字卡不写「文本」（笔记页改版 F2）%v", tt.Texts())
	}
	if !slices.Contains(tt.Texts(), "Microsoft Remote Desktop Beta") {
		t.Fatalf("底行应包含来源应用名 %v", tt.Texts())
	}
	if n, _ := a.store.Note(bare.ID); n.SendCount != 0 {
		t.Fatal("失败的发送不计数")
	}
	if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
		for _, dark := range []bool{false, true} {
			v := ui.NewTester(a.panelView, 320, 700)
			v.SetDark(dark)
			v.Frame()
			v.Frame()
			save(t, filepath.Join(dir, "card-a-"+map[bool]string{false: "light", true: "dark"}[dark]+".png"), v.Image())
		}
	}
}
