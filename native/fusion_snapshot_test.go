package main

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/shot"
	"github.com/toskr/native/internal/store"
)

var scenePinAt = mygo.Rectangle{X: 300, Y: 200, Width: 90, Height: 60}

// sceneTestApp：7 Cursor、8 Claude 的融合（当前是 8），屏上一张 150%、透明度 60% 的钉图；恢复时建的钉图是假窗口。
func sceneTestApp(t *testing.T) (*app, *fakeFuseHost) {
	t.Helper()
	a, h := splitTestApp(t)
	old := pinOpen
	pinOpen = func(_ *app, p *pinWin, b mygo.Rectangle) { p.frame = &fakePinFrame{r: b} }
	t.Cleanup(func() { pinOpen = old })
	now := time.Date(2026, 12, 21, 14, 33, 0, 0, time.Local)
	a.clock = func() time.Time { return now }
	img := image.NewRGBA(image.Rect(0, 0, 60, 40))
	img.Set(7, 9, color.RGBA{R: 200, G: 30, B: 60, A: 255})
	a.pinAdd(&pinWin{img: img, w: 60, h: 40, factor: 1.5, alpha: 60}, scenePinAt)
	return a, h
}

func scenePinFiles() []string {
	var out []string
	files, _ := os.ReadDir(scenePinDir())
	for _, f := range files {
		out = append(out, f.Name())
	}
	return out
}

func sceneLedger() (out []string) {
	for _, e := range fuseReadHides(fuseHidePath())[fuseHideScene] {
		out = append(out, e.Bundle)
	}
	slices.Sort(out)
	return out
}

// 完整往返：封存后融合退出、应用藏起、钉图收走，磁盘上都是密文；像重启那样重新读出来，恢复后全部原样，卡片和文件都清掉。
func TestSceneSealRestore(t *testing.T) {
	a, h := sceneTestApp(t)
	notes := sceneNotes(t, h)
	f := a.fuse
	a.fuseStashNow(sceneDock(t, a, "暂存的"), nil, ui.Rect{})
	fuseTicks(a, fuseSettleTicks)
	note := sceneDock(t, a, "停着的")
	by := func(id uint32) *fuseSlot {
		return f.slots[slices.IndexFunc(f.slots, func(s *fuseSlot) bool { return s.ID == id })]
	}
	p := &fuseSplit{slots: []*fuseSlot{by(7), note}, shares: []float64{.65, .35}, joined: []*fuseSlot{by(7), note}, last: by(7)}
	a.fusePlaceSplitAs(f, p, by(7), true, nil)
	if f.split == nil || f.cur.ID != 7 {
		t.Fatal("现场没搭好")
	}
	frame := f.frame
	h.wins[7].win.Title = "支付回调.go" // 加入之后标题变了：按现在的记

	a.sceneSeal()
	if a.fuse != nil || a.shelf.busy || len(a.pins) != 0 || notes["停着的"].closed != 1 || notes["暂存的"].closed != 1 {
		t.Fatal("封存后应退出融合，收走笔记和钉图", a.fuse != nil, a.shelf.busy, len(a.pins))
	}
	if !h.hiddenApps[42] || !h.hiddenApps[43] || !slices.Equal(sceneLedger(), []string{bossClaude, bossCursor}) {
		t.Fatal("应用应藏起来并记账", h.hiddenApps, sceneLedger())
	}
	if h.wins[7].win.Frame != fuseTestOrigin {
		t.Fatal("窗口应先放回原位", h.wins[7].win.Frame)
	}
	if a.hudKind != "ok" || a.hudText != "已封存现场：支付回调.go" {
		t.Fatal("提示不对", a.hudKind, a.hudText)
	}
	files := scenePinFiles()
	raw, err := os.ReadFile(scenePath())
	if err != nil || !store.Sealed(raw) || bytes.Contains(raw, []byte("支付")) || len(files) != 1 {
		t.Fatal("快照应加密落盘", err, files)
	}
	pin, _ := os.ReadFile(filepath.Join(scenePinDir(), files[0]))
	_, other := a.store.IMLedgerCodec()
	if _, err := other(pin); !store.Sealed(pin) || err == nil {
		t.Fatal("钉图应加密，且别的用途解不开")
	}
	for _, path := range []string{scenePath(), filepath.Join(scenePinDir(), files[0])} {
		if st, _ := os.Stat(path); st.Mode().Perm() != 0o600 {
			t.Fatal("只应本人可读", path, st.Mode())
		}
	}

	a.shelf = sceneShelf{} // 像重启后那样从磁盘读
	cards := a.sceneCards()
	if len(cards) != 1 || cards[0].Name != "支付回调.go" || cards[0].notes() != 2 || cards[0].At != a.now().UnixMilli() {
		t.Fatalf("读回来的不对 %+v", cards)
	}
	if got := cards[0].Pins; len(got) != 1 || got[0].Frame != scenePinAt || got[0].Factor != 1.5 || got[0].Alpha != 60 {
		t.Fatalf("钉图没记全 %+v", got)
	}

	a.sceneOpen(cards[0].ID)
	g := a.fuse
	if g == nil || g.frame != frame || g.cur.ID != 7 || g.split == nil || len(g.split.slots) != 2 || g.split.slots[1] != a.fuseNoteSlot("停着的") || math.Abs(g.split.shares[0]-.65) > .01 {
		t.Fatalf("应原样摆回 %+v", g)
	}
	if len(g.stash) != 1 || h.hiddenApps[42] || h.hiddenApps[43] || fileThere(fuseHidePath()) {
		t.Fatal("暂存的笔记和应用应回来", len(g.stash), h.hiddenApps)
	}
	if len(a.pins) != 1 {
		t.Fatal("钉图应回来", len(a.pins))
	}
	q := a.pins[0]
	if q.frame.Bounds() != scenePinAt || q.factor != 1.5 || q.alpha != 60 || q.w != 60 || q.h != 40 || q.img.RGBAAt(7, 9) != (color.RGBA{R: 200, G: 30, B: 60, A: 255}) {
		t.Fatalf("钉图的位置、缩放、透明度和图应原样 %+v %+v", q.frame.Bounds(), q)
	}
	if len(a.sceneCards()) != 0 || fileThere(scenePath()) || len(scenePinFiles()) != 0 || a.hudText != "已恢复「支付回调.go」" || a.shelf.busy {
		t.Fatal("恢复后卡片和文件都应清掉", len(a.sceneCards()), scenePinFiles(), a.hudText)
	}
	fuseTicks(a, fuseSettleTicks)
	if a.fuse != g || g.split == nil {
		t.Fatal("摆回之后应稳定")
	}
}

// 焦点模式随现场存盘、恢复。
func TestSceneKeepsFocus(t *testing.T) {
	a, _ := sceneTestApp(t)
	a.fuseFocusSet(a.fuse, true, true, "测试")
	fuseTicks(a, fuseSettleTicks)
	a.sceneSeal()
	a.shelf = sceneShelf{}
	a.sceneOpen(a.sceneCards()[0].ID)
	if f := a.fuse; f == nil || f.focus == nil || !f.focus.left || f.cur.ID != 8 {
		t.Fatal("焦点模式和当前窗口应回来")
	}
}

// 开着别的融合时恢复：当前现场自动封存成最前面的卡片；两边都用的应用不藏，别的卡片藏着的不放出来。
func TestSceneSwitch(t *testing.T) {
	a, h := sceneTestApp(t)
	a.sceneSeal() // 一：7 Cursor、8 Claude、钉图
	first := a.sceneCards()[0].ID
	h.setHidden(42, false) // 用户自己把 Cursor 叫了出来
	a.target = macos.FrontApp{PID: 42, BundleID: bossCursor, Name: "Cursor"}
	a.fuseEnterTarget()
	fuseAddWin(a, h, 9, 44, "Chat", fuseWinC)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	if !slices.Equal(fuseIDs(a.fuse), []uint32{7, 9}) {
		t.Fatal("第二个现场没搭好", fuseIDs(a.fuse))
	}
	calls := len(h.calls)

	a.sceneOpen(first)
	if a.fuse == nil || !slices.Equal(fuseIDs(a.fuse), []uint32{7, 8}) || len(a.pins) != 1 {
		t.Fatal("应换成第一个现场", a.fuse)
	}
	cards := a.sceneCards()
	if len(cards) != 1 || cards[0].ID == first || !slices.Equal(cards[0].bundles(), []string{bossCursor, bossChat}) || len(cards[0].Pins) != 0 {
		t.Fatalf("原来开着的应自动封存 %+v", cards)
	}
	if h.hiddenApps[42] || h.hiddenApps[43] || !h.hiddenApps[44] || !slices.Equal(sceneLedger(), []string{bossChat}) {
		t.Fatal("只该藏着 Chat", h.hiddenApps, sceneLedger())
	}
	if n := len(slices.DeleteFunc(slices.Clone(h.calls[calls:]), func(s string) bool { return s != "hide" })); n != 1 {
		t.Fatal("两边都用的应用不该藏一下又放出来", n)
	}

	a.sceneOpen(cards[0].ID) // 再换回去
	if !slices.Equal(fuseIDs(a.fuse), []uint32{7, 9}) || h.hiddenApps[44] || !h.hiddenApps[43] || len(a.pins) != 0 || len(a.sceneCards()) != 1 || len(a.sceneCards()[0].Pins) != 1 {
		t.Fatal("来回换应对称", fuseIDs(a.fuse), h.hiddenApps, len(a.pins))
	}
}

// 几张卡片共用应用：删掉一张只放出没有别的卡片要它藏着的；钉图文件一起删，撤销时放回来。
func TestSceneDelete(t *testing.T) {
	a, h := sceneTestApp(t)
	a.sceneSeal()
	fuseAddWin(a, h, 9, 44, "Chat", fuseWinC)
	a.fuseEnterTarget()
	h.setHidden(43, false)
	a.target = macos.FrontApp{PID: 43, BundleID: bossClaude, Name: "Claude"}
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	a.sceneSeal()
	if len(a.sceneCards()) != 2 || !h.hiddenApps[42] || !h.hiddenApps[43] || !h.hiddenApps[44] {
		t.Fatal("准备：两张卡片，三个应用都藏着", h.hiddenApps)
	}
	old := a.sceneCards()[1] // Cursor、Claude、钉图
	a.sceneDelete(old.ID)
	if h.hiddenApps[42] || !h.hiddenApps[43] || !h.hiddenApps[44] || !slices.Equal(sceneLedger(), []string{bossChat, bossClaude}) {
		t.Fatal("只该放出 Cursor", h.hiddenApps, sceneLedger())
	}
	if len(a.sceneCards()) != 1 || len(scenePinFiles()) != 0 || a.hudUndo == nil {
		t.Fatal("卡片和钉图文件应删掉，能撤销")
	}
	a.hudUndo()
	a.shelf = sceneShelf{}
	if got := a.sceneCards(); len(got) != 2 || got[1].ID != old.ID || len(scenePinFiles()) != 1 {
		t.Fatal("撤销应放回原来的位置", len(got), scenePinFiles())
	}
	a.sceneOpen(old.ID)
	if a.fuse == nil || !slices.Equal(fuseIDs(a.fuse), []uint32{7, 8}) || len(a.pins) != 1 {
		t.Fatal("撤销回来的应能恢复")
	}

	for len(a.sceneCards()) > 0 {
		a.sceneDelete(a.sceneCards()[0].ID)
	}
	if h.hiddenApps[43] || h.hiddenApps[44] || fileThere(fuseHidePath()) || fileThere(scenePath()) {
		t.Fatal("全删掉后不该还藏着应用", h.hiddenApps)
	}
}

// 在工作台上、专注切到了心流组合、没开融合、正在发送时都不动，说明原因；中英文都有。
func TestSceneRefused(t *testing.T) {
	defer setLanguage("zh", nil)
	for _, c := range []struct {
		name   string
		set    func(a *app)
		zh, en string
	}{
		{"工作台", func(a *app) { a.boss = &fuseBoss{away: true} }, "先切回原来的窗口", "Switch back first"},
		{"心流组合", func(a *app) { a.flock = &focusLock{scene: &fuseScene{}} }, "专注结束后", "after focus ends"},
		{"正在发送", func(a *app) { a.deliverBusy = true }, "请先完成当前发送", "Finish the current send"},
		{"正在恢复另一张", func(a *app) { a.shelf.busy = true }, "请稍后再试", "Try again"},
	} {
		a, h := sceneTestApp(t)
		a.sceneSeal()
		id := a.sceneCards()[0].ID
		fuseAddWin(a, h, 9, 44, "Chat", fuseWinC)
		a.fuseEnterTarget()
		fuseTicks(a, fuseSettleTicks)
		c.set(a)
		f, raw := a.fuse, len(h.calls)
		for lang, want := range map[string]string{"zh": c.zh, "en": c.en} {
			setLanguage(lang, nil)
			for what, run := range map[string]func(){"封存": a.sceneSeal, "恢复": func() { a.sceneOpen(id) }, "删除": func() { a.sceneDelete(id) }} {
				a.hudText = ""
				run()
				if !strings.Contains(a.hudText, want) || a.fuse != f || len(a.sceneCards()) != 1 || len(h.calls) != raw || !h.hiddenApps[43] {
					t.Fatalf("%s时不该%s：%q", c.name, what, a.hudText)
				}
			}
		}
		setLanguage("zh", nil)
	}
	a, _ := sceneTestApp(t)
	a.fuseExit("测试")
	a.sceneSeal()
	if !strings.Contains(a.hudText, "融合开着时才能封存") || fileThere(scenePath()) || len(a.pins) != 1 || a.shelf.busy {
		t.Fatal("没开融合不能封存", a.hudText)
	}
}

// 专注只藏应用、没切组合时：被它藏着的应用摆不回来，先不动卡片；别的现场照常恢复。
func TestSceneHeldByFocus(t *testing.T) {
	a, h := sceneTestApp(t)
	a.sceneSeal()
	a.flock = &focusLock{apps: []string{bossClaude}}
	a.sceneOpen(a.sceneCards()[0].ID)
	if a.fuse != nil || len(a.sceneCards()) != 1 || !h.hiddenApps[42] || !strings.Contains(a.hudText, "专注藏着") {
		t.Fatal("应提示并留着卡片", a.hudText)
	}
	a.flock.apps = []string{bossChat}
	a.sceneOpen(a.sceneCards()[0].ID)
	if a.fuse == nil || len(a.sceneCards()) != 0 {
		t.Fatal("没藏着里面的应用就照常恢复")
	}
}

// 缺窗：关掉一扇，其余照常；全关了还有钉图也能恢复；什么都不剩、或窗口还在却摆不回来时，卡片留着。
func TestSceneMissing(t *testing.T) {
	gone := func(h *fakeFuseHost, ids ...uint32) {
		for _, id := range ids {
			delete(h.wins, id)
			h.order = slices.DeleteFunc(h.order, func(x uint32) bool { return x == id })
		}
	}
	a, h := sceneTestApp(t)
	a.sceneSeal()
	gone(h, 8)
	a.sceneOpen(a.sceneCards()[0].ID)
	if a.fuse == nil || !slices.Equal(fuseIDs(a.fuse), []uint32{7}) || len(a.pins) != 1 || len(a.sceneCards()) != 0 || !strings.Contains(a.hudText, "有窗口没找到") {
		t.Fatal("其余应照常恢复", a.hudText)
	}

	a, h = sceneTestApp(t)
	a.sceneSeal()
	gone(h, 7, 8)
	a.sceneOpen(a.sceneCards()[0].ID)
	if a.fuse != nil || len(a.pins) != 1 || len(a.sceneCards()) != 0 || !strings.Contains(a.hudText, "有窗口没找到") || a.shelf.busy {
		t.Fatal("窗口全关了，钉图还应回来", len(a.pins), a.hudText)
	}

	a, h = sceneTestApp(t)
	a.closePin(a.pins[0])
	a.sceneSeal()
	gone(h, 7, 8)
	a.sceneOpen(a.sceneCards()[0].ID)
	if len(a.sceneCards()) != 1 || !strings.Contains(a.hudText, "都已关闭") || a.shelf.busy {
		t.Fatal("什么都不剩时应说明并留着卡片", a.hudText)
	}

	a, h = sceneTestApp(t)
	a.sceneSeal()
	h.hideStuck = map[int32]int{42: 99, 43: 99} // 应用一直没显示出来
	a.sceneOpen(a.sceneCards()[0].ID)
	if a.fuse != nil || len(a.sceneCards()) != 1 || len(scenePinFiles()) != 1 || len(a.pins) != 0 || !strings.Contains(a.hudText, "卡片还留着") || a.shelf.busy {
		t.Fatal("窗口还在却摆不回来：不能消费掉卡片", a.hudText)
	}
	h.hideStuck = nil
	h.setHidden(42, false)
	h.setHidden(43, false)
	a.sceneOpen(a.sceneCards()[0].ID)
	if a.fuse == nil || len(a.pins) != 1 || len(a.sceneCards()) != 0 {
		t.Fatal("之后应能再恢复一次")
	}
}

// 恢复到一半按了秒切工作台：停手，卡片和钉图文件都留着，切回后还能恢复。
func TestSceneInterrupted(t *testing.T) {
	a, h := sceneTestApp(t)
	sceneNotes(t, h)
	sceneDock(t, a, "停着的")
	a.patchSettings(func(s *store.Settings) { s.PrivateApps = []string{bossChat} })
	fuseAddWin(a, h, 9, 44, "Chat", fuseWinC)
	a.sceneSeal()
	dock, cut := fuseSceneNote, false
	fuseSceneNote = func(a *app, id string, then func(bool)) {
		if !cut {
			cut = true
			a.fuseBossKey()
		}
		dock(a, id, then)
	}
	id := a.sceneCards()[0].ID
	a.sceneOpen(id)
	if !cut || a.boss == nil || a.shelf.busy || len(a.sceneCards()) != 1 || len(scenePinFiles()) != 1 || len(a.pins) != 0 {
		t.Fatal("应停手并留着卡片", cut, a.boss != nil, a.shelf.busy, len(a.sceneCards()))
	}
	a.fuseBossKey()
	if a.boss != nil {
		t.Fatal("应切得回来")
	}
	a.sceneOpen(id)
	if a.fuse == nil || a.fuseNoteSlot("停着的") == nil || len(a.pins) != 1 {
		t.Fatal("切回后应能恢复")
	}
}

// 存不进磁盘：窗口、钉图、融合都不动，不留下没人认的图片文件。恢复前要自动封存时也一样。
func TestSceneSaveFails(t *testing.T) {
	a, h := sceneTestApp(t)
	if err := os.Mkdir(scenePath()+".tmp", 0o700); err != nil {
		t.Fatal(err)
	}
	f := a.fuse
	a.sceneSeal()
	if a.fuse != f || h.hiddenApps[42] || len(a.pins) != 1 || len(scenePinFiles()) != 0 || a.shelf.busy || !strings.Contains(a.hudText, "窗口没有动") {
		t.Fatal("没存成就什么都不该动", a.hudText, scenePinFiles())
	}
	_ = os.Remove(scenePath() + ".tmp")
	a.sceneSeal()
	fuseAddWin(a, h, 9, 44, "Chat", fuseWinC)
	a.fuseEnterTarget()
	_ = os.Mkdir(scenePath()+".tmp", 0o700)
	f = a.fuse
	a.sceneOpen(a.sceneCards()[0].ID)
	if a.fuse != f || len(a.sceneCards()) != 1 || !h.hiddenApps[42] || h.hiddenApps[44] || a.shelf.busy {
		t.Fatal("当前现场没存成就不该换走")
	}
}

// 文件解不开：改名留着，照常能封存新的；读不了（不是坏了）：不往上写。孤儿钉图文件在读取时清掉。
func TestSceneBadFile(t *testing.T) {
	a, _ := sceneTestApp(t)
	if err := os.WriteFile(scenePath(), []byte("TSK1 坏的"), 0o600); err != nil {
		t.Fatal(err)
	}
	if len(a.sceneCards()) != 0 || !a.shelf.bad || !fileThere(scenePath()+".bad") {
		t.Fatal("坏文件应改名留着")
	}
	a.sceneSeal()
	if len(a.sceneCards()) != 1 {
		t.Fatal("之后应照常封存")
	}

	a, _ = sceneTestApp(t)
	_ = os.Mkdir(scenePath(), 0o700)
	f := a.fuse
	a.sceneSeal()
	if a.fuse != f || a.shelf.err == nil || len(scenePinFiles()) != 0 || a.hudKind != "warn" {
		t.Fatal("读不了时不该封存", a.hudText)
	}

	a, _ = sceneTestApp(t)
	a.sceneSeal()
	_ = os.WriteFile(filepath.Join(scenePinDir(), "ORPHAN.bin"), []byte("x"), 0o600)
	a.shelf = sceneShelf{}
	if a.sceneCards(); len(scenePinFiles()) != 1 {
		t.Fatal("没人引用的钉图应清掉", scenePinFiles())
	}
}

// 退出 Toskr：藏着的应用显示回来，卡片还在；下次启动仍能恢复。
func TestSceneSurvivesQuit(t *testing.T) {
	a, h := sceneTestApp(t)
	a.sceneSeal()
	a.fuseQuit()
	a.fuseHideQuit()
	if h.hiddenApps[42] || h.hiddenApps[43] || fileThere(fuseHidePath()) || !fileThere(scenePath()) {
		t.Fatal("退出时应显示应用、留着卡片", h.hiddenApps)
	}
	a.shelf = sceneShelf{}
	a.sceneOpen(a.sceneCards()[0].ID)
	if a.fuse == nil || !slices.Equal(fuseIDs(a.fuse), []uint32{7, 8}) || len(a.pins) != 1 {
		t.Fatal("重启后应能恢复")
	}
}

// 原来的屏幕拔掉了：钉图放到还在的屏上，大小不变。
func TestScenePinOffScreen(t *testing.T) {
	a, _ := sceneTestApp(t)
	_ = a
	if got := scenePinFrame(scenePinAt); got != scenePinAt {
		t.Fatal("屏幕还在就不该动", got)
	}
	got := scenePinFrame(mygo.Rectangle{X: 9000, Y: -4000, Width: 90, Height: 60})
	if got.Width != 90 || got.Height != 60 || !fuseInside(got, fuseTestWork) {
		t.Fatal("应放回看得见的地方", got)
	}
}

func TestSceneTime(t *testing.T) {
	defer setLanguage("zh", nil)
	now := time.Date(2026, 12, 21, 14, 33, 0, 0, time.Local) // 周一
	for _, c := range []struct {
		at     time.Time
		zh, en string
	}{
		{now.Add(-time.Hour), "13:33", "13:33"},
		{now.AddDate(0, 0, -1), "昨天 14:33", "Yesterday 14:33"},
		{now.AddDate(0, 0, -4), "周四 14:33", "Thu 14:33"},
		{now.AddDate(0, 0, -20), "12/1 14:33", "12/1 14:33"},
	} {
		setLanguage("zh", nil)
		if got := sceneTime(c.at, now); got != c.zh {
			t.Errorf("中文 %q，想要 %q", got, c.zh)
		}
		setLanguage("en", nil)
		if got := sceneTime(c.at, now); got != c.en {
			t.Errorf("英文 %q，想要 %q", got, c.en)
		}
	}
}

// 封存后用户自己把应用叫了出来：之后工作台、专注再藏它一次，放回时要显示出来，不能因为卡片还记着它就一直藏着。
func TestSceneAppShownByUser(t *testing.T) {
	a, h := sceneTestApp(t)
	a.patchSettings(func(s *store.Settings) { s.PrivateApps = []string{bossClaude} })
	a.sceneSeal()
	h.setHidden(43, false)
	a.fuseBossKey()
	if a.boss == nil || !h.hiddenApps[43] {
		t.Fatal("工作台应藏起它")
	}
	a.fuseBossKey()
	if a.boss != nil || h.hiddenApps[43] || !h.hiddenApps[42] {
		t.Fatal("切回后它应照原样显示，没叫出来的仍藏着", h.hiddenApps)
	}

	a.fuseHideApps(fuseHideFocus, []string{bossClaude}, nil) // 专注藏它也一样
	a.fuseShowApps(fuseHideFocus, nil)
	if h.hiddenApps[43] || !slices.Equal(sceneLedger(), []string{bossCursor}) {
		t.Fatal("专注结束后它应显示", h.hiddenApps, sceneLedger())
	}

	a, h = sceneTestApp(t) // 反过来：一直藏着没动过的，切回后仍藏着
	a.patchSettings(func(s *store.Settings) { s.PrivateApps = []string{bossClaude} })
	a.sceneSeal()
	a.fuseBossKey()
	a.fuseBossKey()
	if !h.hiddenApps[43] {
		t.Fatal("封存着的应用切回后不该露出来")
	}
	a.sceneOpen(a.sceneCards()[0].ID)
	if a.fuse == nil || h.hiddenApps[43] {
		t.Fatal("恢复后应显示")
	}
}

// 删掉卡片后正在放出它的应用：这时不能打开、封存、再删别的现场（按过秒切工作台也一样），放完才行；账本里不留没人认的记录。
func TestSceneDeleteMidway(t *testing.T) {
	setup := func(t *testing.T) (a *app, h *fakeFuseHost, chat, old string) {
		a, h = sceneTestApp(t)
		a.sceneSeal() // Cursor、Claude、钉图
		fuseAddWin(a, h, 9, 44, "Chat", fuseWinC)
		a.fuseEnterTarget()
		fuseTicks(a, fuseSettleTicks)
		a.sceneSeal()
		if len(a.sceneCards()) != 2 || !slices.Equal(sceneLedger(), []string{bossChat, bossClaude, bossCursor}) {
			t.Fatal("准备：两张卡片", sceneLedger())
		}
		return a, h, a.sceneCards()[0].ID, a.sceneCards()[1].ID
	}
	t.Run("马上动别的现场", func(t *testing.T) {
		a, h, chat, old := setup(t)
		h.hideStuck = map[int32]int{43: 1}
		run := hideMidway(t, func() {
			a.sceneStop() // 别处整组换窗口时会调：停的是封存和恢复，停不了它
			for what, try := range map[string]func(){"打开": func() { a.sceneOpen(chat) }, "封存": a.sceneSeal, "删除": func() { a.sceneDelete(chat) }} {
				a.hudText = ""
				try()
				if a.hudText != "请稍后再试" || a.fuse != nil || len(a.sceneCards()) != 1 {
					t.Errorf("还没放完时不该能%s：%q", what, a.hudText)
				}
			}
		})
		a.sceneDelete(old)
		run()
		if h.hiddenApps[42] || h.hiddenApps[43] || !h.hiddenApps[44] || !slices.Equal(sceneLedger(), []string{bossChat}) {
			t.Fatal("被删的应放完并销账", h.hiddenApps, sceneLedger())
		}
		a.sceneOpen(chat)
		if a.fuse == nil || !slices.Equal(fuseIDs(a.fuse), []uint32{9}) || fileThere(fuseHidePath()) {
			t.Fatal("放完之后应能打开", a.hudText)
		}
	})
	t.Run("被同一作用域的下一次顶掉", func(t *testing.T) {
		a, h, chat, old := setup(t)
		h.hideStuck = map[int32]int{43: 1}
		run := hideMidway(t, func() {
			a.fuseHideApps(fuseHideScene, []string{bossChat}, nil)
			a.hudText = ""
			a.sceneOpen(chat)
			if a.hudText != "请稍后再试" {
				t.Errorf("补放之前也要拦着：%q", a.hudText)
			}
		})
		a.sceneDelete(old)
		run()
		if h.hiddenApps[42] || h.hiddenApps[43] || !h.hiddenApps[44] || !slices.Equal(sceneLedger(), []string{bossChat}) || a.shelf.freeing {
			t.Fatal("应补放并销账", h.hiddenApps, sceneLedger())
		}
	})
}

// 封存后应用还没藏完就点恢复：先拦下，藏完后能恢复，提示不串。藏到一半去了工作台：那边的提示不被这边顶掉。
func TestSceneSealMidway(t *testing.T) {
	a, h := sceneTestApp(t)
	h.hideStuck = map[int32]int{42: 1}
	run := hideMidway(t, func() {
		if len(a.sceneCards()) != 1 || !a.shelf.busy {
			t.Fatal("准备：应正在藏", a.shelf.busy)
		}
		a.sceneOpen(a.sceneCards()[0].ID)
		if a.hudText != "请稍后再试" || a.fuse != nil {
			t.Errorf("藏完之前不该恢复：%q", a.hudText)
		}
	})
	a.sceneSeal()
	run()
	if a.shelf.busy || !h.hiddenApps[42] || !h.hiddenApps[43] || !slices.Equal(sceneLedger(), []string{bossClaude, bossCursor}) {
		t.Fatal("应照常藏完", a.shelf.busy, h.hiddenApps)
	}
	a.sceneOpen(a.sceneCards()[0].ID)
	if a.fuse == nil || h.hiddenApps[42] || h.hiddenApps[43] || !strings.HasPrefix(a.hudText, "已恢复「") || fileThere(fuseHidePath()) {
		t.Fatal("藏完后应能恢复", a.hudText, h.hiddenApps)
	}

	a, h = sceneTestApp(t)
	a.patchSettings(func(s *store.Settings) { s.PrivateApps = []string{bossChat} })
	fuseAddWin(a, h, 9, 44, "Chat", fuseWinC)
	fuseAudio.(*fakeAudio).can = false
	h.hideStuck = map[int32]int{42: 99}
	run = hideMidway(t, a.fuseBossKey)
	a.sceneSeal()
	run()
	if a.boss == nil || a.shelf.busy || a.hudText != "当前输出设备无法静音" {
		t.Fatalf("旧的一程不该再出提示：%q", a.hudText)
	}
}

// 钉图正在标注：封存、以及恢复别的现场（会先封存当前的）都先不动并提醒；标注写回之后再封存，存的是标注后的图。
func TestScenePinAnnotating(t *testing.T) {
	defer setLanguage("zh", nil)
	a, h := sceneTestApp(t)
	a.sceneSeal()
	first := a.sceneCards()[0].ID
	fuseAddWin(a, h, 9, 44, "Chat", fuseWinC)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	img := image.NewRGBA(image.Rect(0, 0, 60, 40))
	a.pinAdd(&pinWin{img: img, w: 60, h: 40, factor: 1, alpha: 100}, scenePinAt)
	p, f := a.pins[0], a.fuse
	le := p.edited(&longEditor{origin: longOrigin{pin: p}})
	for lang, want := range map[string]string{"zh": "钉图正在标注，请先完成或关闭标注窗", "en": "Finish or close the pin you're annotating first"} {
		setLanguage(lang, nil)
		for what, try := range map[string]func(){"封存": a.sceneSeal, "恢复": func() { a.sceneOpen(first) }} {
			a.hudText = ""
			try()
			if a.hudText != want || a.fuse != f || len(a.pins) != 1 || p.closing || len(a.sceneCards()) != 1 || a.shelf.busy {
				t.Fatalf("标注时不该%s：%q", what, a.hudText)
			}
		}
	}
	setLanguage("zh", nil)

	done := image.NewRGBA(image.Rect(0, 0, 60, 40))
	done.Set(3, 4, color.RGBA{G: 200, A: 255})
	le.close()
	a.pinReplace(p, done, "")
	a.sceneSeal()
	if a.fuse != nil || len(a.sceneCards()) != 2 {
		t.Fatal("标注完应能封存", a.hudText)
	}
	a.sceneOpen(a.sceneCards()[0].ID)
	if len(a.pins) != 1 || a.pins[0].img.RGBAAt(3, 4) != (color.RGBA{G: 200, A: 255}) {
		t.Fatal("存的应是标注后的图")
	}

	// 后台取标题的那一会儿打开了标注窗；没存就关掉、又撤销重开的也算
	p = a.pins[0]
	old := openLongEditorFn
	openLongEditorFn = func(_ *app, img *image.RGBA, _ float64, _ shot.Rect, o longOrigin) *longEditor {
		return &longEditor{d: &shotDisplay{img: img}, origin: o}
	}
	t.Cleanup(func() { openLongEditorFn = old })
	var queue []func()
	async := fuseAsync
	fuseAsync = func(fn func()) { queue = append(queue, fn) }
	a.sceneSeal()
	a.reopenLongEditor(&longEditor{d: &shotDisplay{img: p.img}, origin: longOrigin{pin: p}, closed: true})
	for len(queue) > 0 {
		fn := queue[0]
		queue = queue[1:]
		fn()
	}
	fuseAsync = async
	if a.fuse == nil || len(a.pins) != 1 || !strings.Contains(a.hudText, "正在标注") || a.shelf.busy {
		t.Fatal("动窗口之前要再看一次", a.hudText)
	}
}

// 封存了的现场不算「上次融合」：开着「启动时恢复上次融合」也不会照它再打开一份。没存成、恢复了别的现场时照旧。
func TestSceneNotReopenedAtLaunch(t *testing.T) {
	a, _ := sceneTestApp(t)
	a.patchSettings(func(s *store.Settings) { s.FuseRestoreOnLaunch = true })
	if err := os.Mkdir(scenePath()+".tmp", 0o700); err != nil {
		t.Fatal(err)
	}
	fuseTicks(a, fuseSettleTicks)
	a.sceneSeal()
	if !fileThere(fuseSetPath()) {
		t.Fatal("没封存成：上次融合不该清掉")
	}
	_ = os.Remove(scenePath() + ".tmp")
	a.sceneSeal()
	if fileThere(fuseSetPath()) || len(a.fuseLastSet().Members) != 0 {
		t.Fatal("封存后不该还留着上次融合")
	}
	a.lastSet = nil // 像重新启动
	a.shelf = sceneShelf{}
	a.fuseRecoverAtStart()
	if a.fuse != nil || a.batch != nil || len(a.sceneCards()) != 1 {
		t.Fatal("启动时不该再打开已封存的现场")
	}
	a.sceneOpen(a.sceneCards()[0].ID)
	if set := fuseReadSet(fuseSetPath()); a.fuse == nil || len(set.Members) != 2 {
		t.Fatalf("恢复出来的就是上次融合：%+v", set.Members)
	}
}

// 没人引用的钉图：每次写成之后清掉，不等下次启动。留着坏文件时，它写成之前就有的先不删；坏文件解得开了就把卡片找回来。
func TestSceneSweep(t *testing.T) {
	a, h := sceneTestApp(t)
	orphan := func(name string, at time.Time) string {
		path := filepath.Join(scenePinDir(), name)
		_ = os.MkdirAll(scenePinDir(), 0o700)
		if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		_ = os.Chtimes(path, at, at)
		return path
	}
	x := orphan("X.bin", time.Now())
	a.sceneSeal()
	if fileThere(x) || len(scenePinFiles()) != 1 {
		t.Fatal("封存成功后应清掉，自己的留着", scenePinFiles())
	}
	x = orphan("X.bin", time.Now())
	a.sceneDelete(a.sceneCards()[0].ID)
	if len(scenePinFiles()) != 0 {
		t.Fatal("删掉最后一张后应全部清掉", scenePinFiles())
	}
	a.hudUndo()
	if len(a.sceneCards()) != 1 || len(scenePinFiles()) != 1 {
		t.Fatal("撤销删除后钉图应在", scenePinFiles())
	}

	good, _ := os.ReadFile(scenePath()) // 解不开的坏文件：里面引用着哪几张不知道
	if err := os.WriteFile(scenePath(), []byte("TSK1 坏的"), 0o600); err != nil {
		t.Fatal(err)
	}
	pin := scenePinFiles()[0]
	a.shelf = sceneShelf{}
	a.sceneCards()
	bad, err := os.Stat(sceneBadPath())
	if err != nil {
		t.Fatal(err)
	}
	x = orphan("X.bin", bad.ModTime().Add(time.Second))
	a.target = macos.FrontApp{PID: 42, BundleID: bossCursor, Name: "Cursor"}
	h.setHidden(42, false)
	a.fuseEnterTarget()
	fuseTicks(a, fuseSettleTicks)
	a.sceneSeal()
	if fileThere(x) || !slices.Equal(scenePinFiles(), []string{pin}) {
		t.Fatal("只删坏文件之后才有的", scenePinFiles())
	}
	a.shelf = sceneShelf{}
	if a.sceneCards(); len(scenePinFiles()) != 1 {
		t.Fatal("还解不开就继续留着")
	}

	if err := os.WriteFile(sceneBadPath(), good, 0o600); err != nil { // 密钥找回来了
		t.Fatal(err)
	}
	x = orphan("X.bin", time.Unix(1, 0))
	a.shelf = sceneShelf{}
	if cards := a.sceneCards(); len(cards) != 2 || len(cards[1].Pins) != 1 || fileThere(sceneBadPath()) || !slices.Equal(scenePinFiles(), []string{pin}) {
		t.Fatal("应找回卡片、删掉坏文件、清掉没人引用的", len(cards), scenePinFiles())
	}
	a.shelf = sceneShelf{}
	if len(a.sceneCards()) != 2 {
		t.Fatal("找回的应已写盘")
	}
}
