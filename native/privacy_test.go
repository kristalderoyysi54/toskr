package main

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/toskr/native/internal/store"
)

// 界面上出现过的全部文字（含无障碍标签之外的正文）里有没有 s。
func showsPart(texts []string, s string) bool {
	return slices.ContainsFunc(texts, func(t string) bool { return strings.Contains(t, s) })
}

// 剪6：紧凑列表同样打码；凡是到点会删的（含链接、长文、模糊的）都写剩余时间。
func TestClipCompactMasksAndCountsDown(t *testing.T) {
	a, tt, _ := objFixture(t, 380)
	now := time.Now().Add(2 * time.Minute)
	a.clock = func() time.Time { return now }
	key := testAPIKey()
	add := func(n store.Note) store.Note {
		n.Section, n.CreatedAt, n.SourceApp = store.SectionClipboard, now, "终端"
		got, _, err := a.store.Add(n)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	add(store.Note{Text: "OPENAI_API_KEY=" + key})
	add(store.Note{Title: "测试环境", Text: "DEPLOY_KEY=" + key + "x"})
	add(store.Note{Kind: "link", LinkTitle: "回调", Text: "https://api.example.org/cb?token=" + key, URL: "https://api.example.org/cb?token=" + key})
	add(store.Note{Text: strings.Repeat("INFO request ok\n", 2000) + "OPENAI_API_KEY=" + key})
	add(store.Note{Text: "GITHUB_TOKEN=" + key + "b", Blur: true})
	now = now.Add(2 * time.Minute)
	a.reload()
	tt.Frame()
	count := func(s string) (n int) {
		for _, x := range tt.Texts() {
			if x == s {
				n++
			}
		}
		return n
	}
	if got := count("含密钥 · 8 分后删除"); got != 4 {
		t.Errorf("舒适列表：没模糊的 4 条都写什么时候删，got %d", got)
	}
	if got := count("8 分后删除"); got != 1 {
		t.Errorf("舒适列表：模糊的只写剩余时间，got %d", got)
	}
	shotLD(t, a, tt, "clip-secret-rows")

	a.patchSettings(func(x *store.Settings) { x.CardDensity = clipCompact })
	a.reload()
	tt.Frame()
	if showsPart(tt.Texts(), key) {
		t.Errorf("紧凑列表露出了密钥：%v", tt.Texts())
	}
	if got := count("8 分"); got != 5 {
		t.Errorf("紧凑列表：5 条都写剩余时间，got %d：%v", got, tt.Texts())
	}
	shotLD(t, a, tt, "clip-secret-compact")
}

// 笔4：捕获进默认模糊的分组，气泡、「替换相似旧卡」和多选拖动的小卡都不露正文。
func TestBlurredGroupCaptureHidden(t *testing.T) {
	const old, now = "工资卡尾号 4821 房贷每月 9300", "工资卡尾号 4821 房贷每月 9400"
	a, _ := testApp(t)
	a.sys = clipTextSys{text: now}
	for _, s := range a.store.Sections() {
		if s.ID == a.captureSection() {
			s.Blur = true
			_ = a.store.UpdateSection(s)
		}
	}
	o, _, _ := a.store.Add(store.Note{Section: a.captureSection(), Text: old})
	a.clipboardToFirstCard()
	if a.hudText != "已模糊" {
		t.Errorf("气泡露了正文：%q", a.hudText)
	}
	a.hudKind, a.hudTarget = "added", "x"
	a.hudOfferReplace(o, store.Note{ID: "x"})
	if a.hudReplaceTo != "已模糊" {
		t.Errorf("替换按钮露了正文：%q", a.hudReplaceTo)
	}
	liveApp = a
	cardDragOptions([]store.Note{o, {ID: "b", Text: "y"}}, false)
	if dragPreviewCache.key.text != "已模糊" {
		t.Errorf("拖动小卡露了正文：%q", dragPreviewCache.key.text)
	}
}

// 笔4：模糊的卡（自己模糊的、所在组默认模糊的）在列表以外的地方也不露正文。
func TestBlurredNoteNeverShowsBody(t *testing.T) {
	const quick, inbox, inbox2, grouped = "工资卡尾号 4821", "体检报告 甲状腺结节", "合同底价 39800", "病历号 77120"
	a, tt := testApp(t)
	inboxDrawer = true
	tt.SetSize(360, 900)
	sec := a.store.AddSection("资料")
	for _, s := range a.store.Sections() {
		if s.ID == sec {
			s.Blur = true
			_ = a.store.UpdateSection(s)
		}
	}
	add := func(n store.Note) store.Note {
		n.SourceApp = "Safari"
		got, _, err := a.store.Add(n)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	add(store.Note{Section: sec, Text: grouped})
	q := add(store.Note{Section: sec, Text: quick, Kept: true})
	add(store.Note{Section: store.SectionInbox, Text: inbox, Blur: true})
	last := add(store.Note{Section: store.SectionInbox, Text: inbox2, Blur: true})
	a.reload()
	tt.Frame()
	leak := func(where string) {
		t.Helper()
		for _, s := range []string{quick, inbox, inbox2, grouped} {
			if showsPart(tt.Texts(), s) {
				t.Errorf("%s露出了「%s」", where, s)
			}
		}
	}
	leak("列表 / 常用方块 / 收件箱收起条")
	if n := len(slices.DeleteFunc(slices.Clone(tt.Texts()), func(s string) bool { return s != "已模糊" })); n < 3 {
		t.Errorf("方块、列表行、收件箱条都写「已模糊」，got %d：%v", n, tt.Texts())
	}
	if !tt.HasText("Safari") {
		t.Errorf("列表里模糊的行保留来源：%v", tt.Texts())
	}
	shotLD(t, a, tt, "blur-notes")

	a.patchSettings(func(x *store.Settings) { x.CardDensity = "compact" })
	a.reload()
	tt.Frame()
	leak("紧凑列表")
	shotLD(t, a, tt, "blur-notes-compact")
	a.patchSettings(func(x *store.Settings) { x.CardDensity = "" })

	a.triageOn, a.triageSkip = true, map[string]bool{}
	tt.Frame()
	leak("逐条整理")
	shotLD(t, a, tt, "blur-triage")
	if err := tt.Click("显示正文"); err != nil {
		t.Fatalf("逐条整理点一下才显示正文：%v", err)
	}
	tt.Frame()
	if !tt.HasText(inbox2) {
		t.Errorf("点开后显示正文：%v", tt.Texts())
	}
	a.triageOn = false

	for _, it := range a.commandItems("工资卡") {
		if strings.Contains(it.label, quick) {
			t.Errorf("⌘K 结果露出正文：%q", it.label)
		}
	}
	for _, id := range []string{last.ID, q.ID} {
		a.deleteNotesUndo([]string{id}, "")
		if a.hudText != "已删除 1 张模糊的卡" {
			t.Errorf("删除气泡：%q", a.hudText)
		}
	}
}
