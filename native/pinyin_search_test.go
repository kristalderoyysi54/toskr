package main

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/toskr/native/internal/store"
)

// 静2：打拼音能搜到卡片。文字命中的排前面，按拼音对上的接在后面，对上的那几个字标琥珀底；正文不按拼音搜。
func TestPinyinSearchCards(t *testing.T) {
	a, tt := testApp(t, "银行回调周报：本周联调进展", "zbx-2041 工单已关闭", "买牛奶")
	titled, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Title: "接口说明", Text: "周报写在正文里"})
	order := func() (out []string) {
		for _, g := range a.noteGroups {
			for _, n := range g.open {
				out = append(out, preview(cmpOr(n.Title, n.Text), 6))
			}
		}
		return
	}
	for q, want := range map[string][]string{
		"yhhd": {"银行回调周报…"}, "zhoubao": {"银行回调周报…"}, "zb": {"zbx-20…", "银行回调周报…"}, "jksm": {"接口说明"}, "n": nil,
	} {
		searchFor(a, tt, q)
		if got := order(); !slices.Equal(got, want) {
			t.Errorf("搜 %s：%v，应为 %v", q, got, want)
		}
	}
	searchFor(a, tt, "zb")
	if segs := splitHighlight("银行回调周报：本周联调进展", a.marksFor(noteByText(a, "银行回调周报：本周联调进展"))); len(segs) != 3 || !segs[1].hit || segs[1].text != "周报" {
		t.Fatalf("标出「周报」：%+v", segs)
	}
	if q := a.marksFor(titled); q != "zb" {
		t.Fatalf("正文不按拼音标：%q", q)
	}
	shotLD(t, a, tt, "pinyin-cards")
	a.toggleDensity()
	searchFor(a, tt, "yhhd")
	shotLD(t, a, tt, "pinyin-compact")
}

// 静2：分组名、标签、来源也认；归组用的分组搜索里，文字命中的仍排第一（⏎ 选的就是它）。
func TestPinyinSearchNames(t *testing.T) {
	a, tt := testApp(t, "买牛奶")
	flt, zf := a.store.AddSection("支付联调"), a.store.AddSection("zf 旧资料")
	in, _, _ := a.store.Add(store.Note{Section: flt, Text: "核对订单号"})
	wx, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Text: "todo", SourceApp: "微信"})
	_ = a.store.SetTags(in.ID, []string{"账单"})
	a.reload()
	names := func(q string) (out []string) {
		for _, s := range filterSections(a.noteSections(), q) {
			out = append(out, s.ID)
		}
		return
	}
	if got := names("zf"); !slices.Equal(got, []string{zf, flt}) {
		t.Fatalf("分组：%v", got)
	}
	searchFor(a, tt, "zflt")
	if got := shownNotes(a); !slices.Equal(got, []string{"核对订单号"}) {
		t.Fatalf("分组名按拼音命中要列出整组：%v", got)
	}
	shotLD(t, a, tt, "pinyin-group")
	searchFor(a, tt, "zhangdan")
	if got := shownNotes(a); !slices.Equal(got, []string{"核对订单号"}) {
		t.Fatalf("标签：%v", got)
	}
	shotLD(t, a, tt, "pinyin-tag")
	searchFor(a, tt, "weix")
	if got := shownNotes(a); !slices.Equal(got, []string{"todo"}) {
		t.Fatalf("来源：%v", got)
	}
	searchFor(a, tt, "#zd")
	tt.Advance(time.Second)
	tt.Frame()
	if !slices.ContainsFunc(tt.Texts(), func(s string) bool { return strings.HasPrefix(s, "#账单") }) {
		t.Fatalf("打 #zd 应提示「#账单」：%v", tt.Texts())
	}
	searchFor(a, tt, "app:wx")
	if !slices.ContainsFunc(tt.Texts(), func(s string) bool { return strings.HasPrefix(s, "微信 ·") }) {
		t.Fatalf("打 app:wx 应提示「微信」：%v", tt.Texts())
	}
	// ⌘K 里同样
	has := func(q, id string) bool {
		return slices.ContainsFunc(a.commandItems(q), func(it cmdItem) bool { return it.id == id })
	}
	if !has("hddd", "note:"+in.ID) || !has("zflt", "sec:"+flt) || has("mn", "note:"+wx.ID) {
		t.Fatal("⌘K 里也要能按拼音找到")
	}
}
