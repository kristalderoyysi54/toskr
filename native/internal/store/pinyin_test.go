package store

import (
	"strings"
	"testing"
	"time"
)

// 全拼、首字母、混着打都算；从某个字的开头起，最后一个字打到一半也算。
func TestSpellAt(t *testing.T) {
	hit := func(s, q, want string) {
		t.Helper()
		from, to := SpellAt(s, q)
		if got := s[max(from, 0):max(to, 0)]; got != want {
			t.Errorf("%q 里搜 %s：标出 %q，应为 %q", s, q, got, want)
		}
	}
	for q, want := range map[string]string{"biji": "笔记", "bj": "笔记", "bji": "笔记", "bij": "笔记", "jiben": "基本", "jb": "记基", "jibe": "基本", "pythonbj": "Python 笔记", "nbiji": "n 笔记"} {
		if q == "jb" { // 「记」j、「基」不是 b：第一处是「基本」
			want = "基本"
		}
		hit("Python 笔记基本", q, want)
	}
	hit("2026 计划", "jihua", "计划")
	hit("第2章", "d2z", "第2章")
	hit("银行回调周报", "yhhd", "银行回调") // 多音字：每个读音都算
	hit("银行回调周报", "yinhang", "银行")
	hit("银行回调周报", "yinx", "银行") // 代价：不对的读音也会命中
	hit("长沙出差", "changsha", "长沙")
	hit("长沙出差", "chuch", "出差")
	hit("侵略与战略", "zhanlue", "战略")
	hit("绿色通道", "lvse", "绿色")
	hit("标题：错误码说明", "cwm", "错误码")
	for _, c := range [][2]string{{"笔记", "iji"}, {"笔记", "bi3"}, {"笔记", "BJ"}, {"notes", "no"}, {"n o t e s", "note"}, {"笔记", ""}, {"笔记", "bjx"}, {"笔记", "b"}, {"笔记", "33"}, {"周，报", "zb"}} {
		hit(c[0], c[1], "")
	}
	start := time.Now() // 同一个字母一路对得上，也不能越试越多
	hit(strings.Repeat("啊", 60), strings.Repeat("a", 39)+"b", "")
	if d := time.Since(start); d > 50*time.Millisecond {
		t.Errorf("用了 %v", d)
	}
}

// 搜笔记：标题（没有就取首行）、来源、标签认拼音，正文不认；文字命中的在前。
func TestSearchByPinyin(t *testing.T) {
	now := time.Now()
	notes := []Note{
		{ID: "a", Text: "周报：支付联调进展\n下周安排在这里", CreatedAt: now},
		{ID: "b", Title: "接口说明", Text: "周报写在正文里", CreatedAt: now},
		{ID: "c", Text: "zb-2041 工单", CreatedAt: now},
		{ID: "d", Text: "todo", SourceApp: "微信", CreatedAt: now},
		{ID: "e", Text: "todo", Tags: []string{"账单"}, CreatedAt: now},
	}
	ids := func(q string) (out string) {
		for _, n := range SearchAt(notes, q, now) {
			out += n.ID
		}
		return
	}
	for q, want := range map[string]string{
		"zb": "ca", "zhoubao": "a", "z": "c", "xzap": "", "weixin": "d", "wx": "d", "zhangdan": "e", "zd": "e", "jksm": "b",
		"zb 联调": "a", "zb jz": "a", "zb 账单": "", "app:微信 zb": "",
	} {
		if got := ids(q); got != want {
			t.Errorf("搜 %q：%q，应为 %q", q, got, want)
		}
	}
	if hits, exact := SearchRanked(notes, "zb", now); exact != 1 || len(hits) != 2 {
		t.Errorf("文字命中 %d 条，共 %d 条", exact, len(hits))
	}
}

func TestSpellMarks(t *testing.T) {
	for _, c := range []struct{ q, name, want string }{
		{"zb", "周报：支付联调", `zb "周报"`}, {"zflt 进展", "周报：支付联调进展", `zflt 进展 "支付联调"`}, {"周报", "周报", "周报"},
		{"zb", "zb 周报", "zb"}, {"", "周报", ""}, {"app:微信 zb", "周报", `app:微信 zb "周报"`},
	} {
		if got := WithSpelled(c.q, c.name); got != c.want {
			t.Errorf("%q / %q：%q，应为 %q", c.q, c.name, got, c.want)
		}
	}
}

func BenchmarkSpell(b *testing.B) {
	var notes []Note
	for i := range 3000 {
		notes = append(notes, Note{ID: string(rune('a'+i%26)) + strings.Repeat("x", i%7) + time.Duration(i).String(), Text: "第 " + time.Duration(i).String() + " 条支付联调的结论和待办事项，核对回调日志"})
	}
	FoldAll(notes)
	b.ResetTimer()
	for range b.N {
		SearchAt(notes, "liantiaojl", time.Time{})
	}
}
