package main

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 点链接只打开、不写入：定位到那条任务或笔记，两边的内容都不变，也不会发出去。
func TestLinkOpensTaskAndNote(t *testing.T) {
	a, _ := testApp(t, "甲", "乙", "丙")
	sys := &recSys{}
	a.sys = sys
	task := a.store.AddTask(store.Task{Text: "复核账单提醒逻辑"})
	other := a.store.AddTask(store.Task{Text: "回复设计评审"})
	a.reload()
	note := noteByText(a, "乙")
	state := func() string {
		b, err := json.Marshal([]any{a.store.Tasks(), a.store.Notes()})
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	was := state()

	a.openLink("toskr-native://task/" + task.ID)
	if a.page != pageTasks || a.taskOpen != task.ID {
		t.Fatalf("应打开那条任务：page=%d open=%q", a.page, a.taskOpen)
	}
	a.openLink("toskr-native://note/" + note.ID)
	if a.page != pageNotes || a.notes[a.selected].ID != note.ID {
		t.Fatalf("应定位到那条笔记：page=%d", a.page)
	}
	if state() != was || len(sys.sent()) != 0 {
		t.Fatal("点链接不该改内容，也不该发送")
	}

	// 正在改这一条时又点了它的链接：打到一半的字不能丢
	a.openLink("toskr-native://task/" + other.ID)
	a.taskTitle = "回复设计评审，今天"
	a.openLink("toskr-native://task/" + other.ID)
	if a.taskTitle != "回复设计评审，今天" {
		t.Fatalf("没存的字被冲掉了：%q", a.taskTitle)
	}
}

func TestLinkIgnoresWhatItDoesNotKnow(t *testing.T) {
	a, _ := testApp(t, "甲")
	id := a.store.AddTask(store.Task{Text: "任务"}).ID
	a.hudKind, a.hudText = "", ""
	for _, raw := range []string{
		"", "toskr-native:", "toskr-native://", "toskr-native://task", "toskr-native://task/",
		"toskr://task/" + id, "https://task/" + id, // 别的名字：正式版的由正式版接
		"toskr-native://send/" + id, "toskr-native://tasks/" + id, "toskr-native://TASK/" + id,
		"toskr-native://task/" + id + "?send=1", "toskr-native://task/" + id + "#x", "toskr-native://task/" + id + "/done",
		"toskr-native://task//" + id, "toskr-native://me@task/" + id, "toskr-native://task:1/" + id,
		"toskr-native://task/" + id + "%20", "toskr-native://task/" + id + "\n", "toskr-native://task/../" + id,
		"toskr-native://task/" + strings.Repeat("a", 65),
	} {
		a.openLink(raw)
		if a.page != pageNotes || a.taskOpen != "" || a.hudText != "" {
			t.Fatalf("%q 不该有动作：page=%d open=%q hud=%q", raw, a.page, a.taskOpen, a.hudText)
		}
	}
}

func TestLinkSaysWhenGone(t *testing.T) {
	a, _ := testApp(t, "甲")
	for link, want := range map[string]string{
		"toskr-native://task/0123456789abcdef":                     "这条任务已经不在了",
		"toskr-native://note/7b0c1f7e-3f0b-4c55-9d0e-0a5f6f1f2c11": "这条笔记已经不在了",
	} {
		a.openLink(link)
		if a.hudText != want || a.page != pageNotes {
			t.Fatalf("%s：page=%d %q，应为 %q", link, a.page, a.hudText, want)
		}
	}
}

// 核对发送内容时来了链接：等着确认的那几条不动，也不会替用户确认。
func TestLinkLeavesPendingSendAlone(t *testing.T) {
	a, _ := testApp(t, "甲", "乙")
	sys := &recSys{}
	a.sys = sys
	a.pending = []store.Note{noteByText(a, "甲")}
	id := a.store.AddTask(store.Task{Text: "任务"}).ID
	a.openLink("toskr-native://task/" + id)
	if len(a.pending) != 1 || a.pending[0].Text != "甲" || len(sys.sent()) != 0 {
		t.Fatalf("等确认的内容被动了：%d 条，发出 %d 次", len(a.pending), len(sys.sent()))
	}
}

// 安装包声明的名字要和代码认的一致；正式版由发版脚本改写，那一行不能丢。
func TestLinkSchemeMatchesPackage(t *testing.T) {
	b, err := os.ReadFile("mygo.json")
	if err != nil {
		t.Fatal(err)
	}
	var cfg struct{ URLSchemes []string }
	if err := json.Unmarshal(b, &cfg); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(cfg.URLSchemes, []string{linkScheme()}) {
		t.Errorf("mygo.json 声明的是 %q，代码认的是 %q", cfg.URLSchemes, linkScheme())
	}
	defer setReleased(true)()
	b, err = os.ReadFile("../script/release-native.sh")
	if err != nil {
		t.Fatal(err)
	}
	if want := `d["urlSchemes"] = ["` + linkScheme() + `"]`; !strings.Contains(string(b), want) {
		t.Errorf("release-native.sh 里没有 %s", want)
	}
}

// 提醒里的地址：各写各的名字，读的时候都认。正式版必须还是 toskr://task/，旧版写过的提醒靠它对上。
func TestReminderLinksPerIdentity(t *testing.T) {
	want := map[bool]string{false: "toskr-native://task/t1", true: "toskr://task/t1"}
	for on, link := range want {
		restore := setReleased(on)
		ops := remindersOps(store.ReminderPlan{Create: []string{"t1"}, Adopt: [][2]string{{"i", "t1"}}}, []store.DesiredReminder{{TaskID: "t1"}})
		for _, op := range ops {
			if op.URL != link {
				t.Errorf("正式版=%v %s 写的是 %q，应为 %q", on, op.Kind, op.URL, link)
			}
		}
		for _, l := range want {
			if got := fromMacReminder(macos.Reminder{URL: l}).TaskID; got != "t1" {
				t.Errorf("正式版=%v 没认出 %q", on, l)
			}
		}
		restore()
	}
	for _, l := range []string{"", "https://example.com/task/t1", "toskr://note/t1"} {
		if got := fromMacReminder(macos.Reminder{URL: l}).TaskID; got != "" {
			t.Errorf("%q 不是任务地址，认成了 %q", l, got)
		}
	}
}
