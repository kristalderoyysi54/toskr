package main

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 编9：行内代码 ⌃⌘C、删除线 ⇧⌘X，再按一次去掉；编辑和阅读时划词都能用，阅读时会进编辑。
func TestSelBarCodeAndStrike(t *testing.T) {
	src := "改 notify_url 和旧名"
	for _, x := range []struct {
		label string
		mods  ui.Modifiers
		key   ui.Key
		want  string
	}{
		{"行内代码（⌃⌘C）", ui.Ctrl | ui.Cmd, ui.KeyC, "改 `notify_url` 和旧名"},
		{"删除线（⇧⌘X）", ui.Shift | ui.Cmd, ui.KeyX, "改 ~~notify_url~~ 和旧名"},
	} {
		a, _ := testApp(t, src)
		dt := editTester(t, a, a.store.Notes()[0])
		dt.SetClipboard("别动")
		for _, by := range []func(){func() { dt.Key(x.mods, x.key) }, func() { mustClick(t, dt, x.label) }} {
			for _, want := range []string{x.want, src} {
				lo := len([]rune(a.detail.text[:strings.Index(a.detail.text, "notify_url")]))
				a.detail.editSel = [2]int{lo, lo + 10}
				dt.Frame()
				dt.Frame()
				by()
				dt.Frame()
				if a.detail.text != want {
					t.Errorf("%s：%q，应为 %q", x.label, a.detail.text, want)
				}
			}
		}
		if dt.Clipboard() != "别动" {
			t.Errorf("%s 动了剪贴板：%q", x.label, dt.Clipboard())
		}

		a, _ = testApp(t, src)
		dt = detailTester(t, a, a.store.Notes()[0])
		mustClick(t, dt, "选词")
		mustClick(t, dt, "notify_url")
		dt.Frame()
		dt.Key(x.mods, x.key)
		dt.Frame()
		if !a.detail.edit || a.detail.text != x.want {
			t.Errorf("%s 阅读时：编辑=%v %q", x.label, a.detail.edit, a.detail.text)
		}
	}
}

// 工具条在各种窗宽、两种语言下都完整留在窗内；放不下时只收掉「已选 N 字」。
func TestSelBarFitsWindow(t *testing.T) {
	defer setLanguage("zh", nil)
	for _, lang := range []string{"zh", "en"} {
		for _, edit := range []bool{true, false} {
			for _, w := range []int{380, 420, 447, 448, 480, 520, 560, 800} {
				a, _ := testApp(t, "## 改 notify_url 和旧名")
				setLanguage(lang, nil)
				dt := detailTester(t, a, a.store.Notes()[0])
				if edit {
					a.enterDetailEdit(a.store.Notes()[0])
					dt.Frame()
					a.detail.editSel = [2]int{5, 15}
				} else {
					a.detail.pick = true
					dt.Frame()
					mustClick(t, dt, "notify_url")
				}
				dt.SetSize(w, 540)
				for range 4 {
					dt.Frame()
				}
				name := fmt.Sprintf("%s 编辑=%v 宽 %d", lang, edit, w)
				g := a.detail.sel
				if g.barW == 0 || g.barX < 6-0.5 || g.barX+g.barW > float32(w)-6+0.5 {
					t.Errorf("%s：工具条 %.0f 宽 %.0f 超出窗口", name, g.barX, g.barW)
				}
				r, ok := dt.Find(tr("处理选中内容"))
				if !ok || r.X+r.W > float32(w)-6 {
					t.Errorf("%s：最右边的按钮 %v（找到=%v）", name, r, ok)
				}
				_, count := dt.Find(trn("已选 %d 字", 10))
				if !count && w >= 560 {
					t.Errorf("%s：放得下时应显示字数", name)
				}
				t.Logf("%s：宽 %.0f 字数=%v", name, g.barW, count)
				setLanguage("zh", nil)
			}
		}
	}
}

// 编13：选中一行文字再粘贴网址，变成链接；选中的本来是网址、跨行、贴的不只是网址，都照旧替换。三种粘贴一样，⌘Z 一次退掉。
func TestPasteURLOnSelection(t *testing.T) {
	const url = "https://example.com/docs?a=1"
	pastes := map[string]func(dt *ui.Tester){
		"⌘V":  func(dt *ui.Tester) { dt.Key(ui.Cmd, ui.KeyV) },
		"菜单栏": func(dt *ui.Tester) { dt.Command("paste") },
		"右键": func(dt *ui.Tester) {
			r, _ := dt.TextCaret()
			dt.RightClickAt(r.X-4, r.Y+r.H/2)
			_ = dt.ChooseMenuItem("粘贴")
		},
	}
	for name, paste := range pastes {
		for _, x := range []struct {
			src    string
			lo, hi int
			clip   string
			want   string
		}{
			{"见接口文档。", 1, 5, url, "见[接口文档](" + url + ")。"},
			{"见接口文档。", 1, 5, "  " + url + "\n", "见[接口文档](" + url + ")。"},
			{"见接口文档。", 1, 5, "example.com/docs", "见example.com/docs。"},
			{"见接口文档。", 1, 5, "看 " + url, "见看 " + url + "。"},
			{"见 https://old.com 。", 2, 17, url, "见 " + url + " 。"},
			{"一行\n两行", 0, 5, url, url},
			{"见接口文档。", 3, 3, url, "见接口" + url + "文档。"},
		} {
			if name == "右键" && x.lo == x.hi {
				continue // 没有选区时右键会先把光标挪过去
			}
			a, _ := testApp(t, x.src)
			dt := editTester(t, a, a.store.Notes()[0])
			a.detail.editSel = [2]int{x.lo, x.hi}
			dt.Frame()
			dt.Frame()
			dt.SetClipboard(x.clip)
			paste(dt)
			dt.Frame()
			if a.detail.text != x.want {
				t.Errorf("%s：%q 选中 %d-%d 粘贴 %q → %q，应为 %q", name, x.src, x.lo, x.hi, x.clip, a.detail.text, x.want)
				continue
			}
			dt.Command("undo")
			dt.Frame()
			if a.detail.text != x.src {
				t.Errorf("%s：⌘Z 应一次退回：%q", name, a.detail.text)
			}
		}
	}
	a, _ := testApp(t) // 代码卡里照旧替换
	dt := editTester(t, a, addNote(t, a, store.Note{Text: "url = base", Kind: "code", CodeLang: "python"}))
	a.detail.editSel = [2]int{6, 10}
	dt.Frame()
	dt.Frame()
	dt.SetClipboard(url)
	dt.Key(ui.Cmd, ui.KeyV)
	dt.Frame()
	if a.detail.text != "url = "+url {
		t.Errorf("代码卡：%q", a.detail.text)
	}
}

// 截图目检：工具条平常、最窄的窗、停在按钮上的说明（TOSKR_SHOT_DIR）。
func TestShotSelBarMarks(t *testing.T) {
	if os.Getenv("TOSKR_SHOT_DIR") == "" {
		t.Skip("set TOSKR_SHOT_DIR")
	}
	for _, dark := range []bool{false, true} {
		for _, w := range []int{380, 560} {
			a, _ := testApp(t, "改名\n\n把 `notify_url` 换成新的回调地址，旧的先留着。\n\n再补一条用例")
			dt := editTester(t, a, a.store.Notes()[0])
			dt.SetScale(2)
			dt.SetDark(dark)
			dt.SetSize(w, 360)
			a.detail.editSel = [2]int{6, 18}
			editShot(t, dt, fmt.Sprintf("bar-%v-%d", dark, w))
			if r, ok := dt.Find("行内代码（⌃⌘C）"); ok {
				dt.Move(r.X+r.W/2, r.Y+r.H/2)
				dt.Advance(1200 * 1e6)
			}
			editShot(t, dt, fmt.Sprintf("bar-%v-%d-tip", dark, w))
		}
	}
}
