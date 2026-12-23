package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/store"
)

// 现场封存：把整份融合（窗口、比例、焦点、笔记）连同屏上的钉图收成一张卡片，应用藏起来腾空桌面；之后点卡片原样摆回
// （fusion_scene.go）。卡片加密存在 fusion-scenes.bin，钉图各存一个加密文件，放在自己的目录里——不进媒体库，免得被
// GCMedia 当没人引用的图片清掉。
//
// 藏应用记在隐藏账本的 scene 名下，几张卡片共用：恢复、删除一张时只放出它的应用。退出 Toskr 时应用照旧全部显示回来，
// 卡片还在，重启后仍能恢复。

// scenePin 是卡片里的一张钉图。
type scenePin struct {
	File    string         // scenePinDir 里的文件名
	Frame   mygo.Rectangle // 封存时在屏幕上的位置和大小
	W, H    float64        // 原大小（pt）
	Factor  float64
	Alpha   int
	Caption string `json:",omitempty"` // 图上批注的说明
}

type sceneCard struct {
	ID    string
	Name  string
	At    int64 // 封存时刻（毫秒）
	Scene *fuseScene
	Pins  []scenePin `json:",omitempty"`
	Wake  int64      `json:",omitempty"` // 到这个时刻提醒恢复（毫秒，收工卡的「明早叫我」）；0 = 不提醒
}

// sceneShelf：封存着的全部现场。只在界面线程读写。
type sceneShelf struct {
	cards   []*sceneCard // 新的在前
	loaded  bool
	err     error      // 文件在但读不了（没有密钥、磁盘出错）：不往上写，免得盖掉
	bad     bool       // 文件解不开，已改名留着
	view    *sceneView // 面板里开着快照抽屉（fusion_snapshot_view.go）
	busy    bool       // 正在封存或恢复
	turn    int
	opening string // 正在恢复的卡片：它里面没开着的应用正在打开（fusion_snapshot_view.go 写在卡片上）
	said    string // 恢复完说这句，代替「已恢复」（换现场没换成、回到原来那份）
	freeing bool   // 删掉的卡片正在放出它藏的应用。不归 turn 管：sceneStop 停不了它，放完才能动别的现场
}

func scenePath() string   { return filepath.Join(filepath.Dir(fuseRestorePath()), "fusion-scenes.bin") }
func scenePinDir() string { return filepath.Join(filepath.Dir(fuseRestorePath()), "fusion-scene-pins") }

// —— 落盘 ——

func (a *app) sceneCards() []*sceneCard {
	s := &a.shelf
	if s.loaded {
		return s.cards
	}
	s.loaded = true
	var err error
	switch s.cards, err = a.sceneRead(scenePath()); {
	case errors.Is(err, os.ErrNotExist):
	case errors.Is(err, store.ErrCorrupt):
		s.bad = true
		diag.Push("现场: 快照文件解不开，改名留着: %v", os.Rename(scenePath(), sceneBadPath()))
		return nil // 刚改的名：不用马上再试一遍
	case err != nil:
		s.err = err
		diag.Push("现场: 快照文件读不了: %v", err)
		return nil
	}
	a.sceneRescue()
	sceneSweep(s.cards)
	return s.cards
}

func (a *app) sceneRead(path string) ([]*sceneCard, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	_, open := a.store.SceneCodec()
	if raw, err = open(raw); err != nil {
		return nil, err
	}
	var cards []*sceneCard
	if json.Unmarshal(raw, &cards) != nil {
		return nil, store.ErrCorrupt
	}
	return slices.DeleteFunc(cards, func(x *sceneCard) bool {
		return x == nil || x.ID == "" || x.Scene == nil || !x.Scene.sane()
	}), nil
}

func sceneBadPath() string { return scenePath() + ".bad" }

// sceneRescue：上次解不开、改名留着的那份现在解得开了（密钥找回来了）：里面的卡片并回来，坏文件删掉。
func (a *app) sceneRescue() {
	old, err := a.sceneRead(sceneBadPath())
	if err != nil {
		return
	}
	cards := slices.Clone(a.shelf.cards)
	for _, x := range old {
		if !slices.ContainsFunc(cards, func(y *sceneCard) bool { return y.ID == x.ID }) {
			cards = append(cards, x)
		}
	}
	if err = a.sceneCommit(cards); err == nil {
		err = os.Remove(sceneBadPath())
	}
	diag.Push("现场: 留着的坏文件解开了，找回 %d 张卡片: %v", len(old), err)
}

// sceneSweep：删掉没有卡片引用的钉图文件（存到一半崩溃、坏文件里的卡片留下的）。
// 还留着坏文件时，它写成之前就有的钉图可能是它引用的，不删；那之后的与它无关。
func sceneSweep(cards []*sceneCard) {
	var keep time.Time
	if st, err := os.Stat(sceneBadPath()); err == nil {
		keep = st.ModTime()
	} else if !errors.Is(err, os.ErrNotExist) {
		return
	}
	used := map[string]bool{}
	for _, x := range cards {
		for _, p := range x.Pins {
			used[p.File] = true
		}
	}
	files, _ := os.ReadDir(scenePinDir())
	for _, f := range files {
		if used[f.Name()] {
			continue
		}
		if st, err := f.Info(); err == nil && st.ModTime().After(keep) {
			_ = os.Remove(filepath.Join(scenePinDir(), f.Name()))
		}
	}
}

// sceneCommit：写盘并换掉内存里的，然后清掉没人引用的钉图（调用方先写好新卡片的钉图再来）。
func (a *app) sceneCommit(cards []*sceneCard) error {
	if a.shelf.err != nil {
		return a.shelf.err
	}
	if len(cards) == 0 {
		if err := os.Remove(scenePath()); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		a.shelf.cards = nil
		sceneSweep(nil)
		return nil
	}
	raw, err := json.Marshal(cards)
	if err != nil {
		return err
	}
	seal, _ := a.store.SceneCodec()
	if raw, err = seal(raw); err != nil {
		return err
	}
	if err = fuseReplaceFile(scenePath(), raw); err != nil {
		return err
	}
	a.shelf.cards = cards
	sceneSweep(cards)
	return nil
}

func (a *app) sceneIndex(id string) int {
	return slices.IndexFunc(a.sceneCards(), func(x *sceneCard) bool { return x.ID == id })
}

// sceneWritePins：把钉图写进自己的目录，返回各张的记录（出错时也返回，由调用方清掉写了一半的）。
func (a *app) sceneWritePins(pins []*pinWin) ([]scenePin, error) {
	if len(pins) == 0 {
		return nil, nil
	}
	if err := os.MkdirAll(scenePinDir(), 0o700); err != nil {
		return nil, err
	}
	out, errs := make([]scenePin, len(pins)), make([]error, len(pins))
	seal, _ := a.store.SceneCodec()
	var wg sync.WaitGroup // 一张整屏图压缩要几十毫秒：几张一起压
	for i, p := range pins {
		out[i] = scenePin{File: rand.Text() + ".bin", Frame: p.frame.Bounds(), W: p.w, H: p.h, Factor: p.factor, Alpha: p.alpha, Caption: p.caption}
		wg.Go(func() {
			raw, err := seal(p.png())
			if err == nil {
				err = os.WriteFile(filepath.Join(scenePinDir(), out[i].File), raw, 0o600)
			}
			errs[i] = err
		})
	}
	wg.Wait()
	return out, errors.Join(errs...)
}

func sceneDropPins(pins []scenePin) {
	for _, p := range pins {
		if err := os.Remove(filepath.Join(scenePinDir(), p.File)); err != nil && !errors.Is(err, os.ErrNotExist) {
			diag.Push("现场: 钉图文件没删掉: %v", err)
		}
	}
}

// sceneReadPins：读回各张钉图，读不出来的为 nil。后台调。
func sceneReadPins(open func([]byte) ([]byte, error), pins []scenePin) []*image.RGBA {
	out := make([]*image.RGBA, len(pins))
	for i, p := range pins {
		raw, err := os.ReadFile(filepath.Join(scenePinDir(), p.File))
		if err == nil {
			raw, err = open(raw)
		}
		if err == nil {
			out[i], err = decodeRGBA(raw)
		}
		if err != nil {
			diag.Push("现场: 第 %d 张钉图读不出来: %v", i+1, err)
		}
	}
	return out
}

// —— 封存 ——

// sceneReady：现在能不能动现场；不能时说明原因。
func (a *app) sceneReady() bool {
	why := ""
	switch {
	case a.boss != nil: // 屏上不是用户自己的布局
		why = trAs("先切回原来的窗口，再用现场", "Switch back first, then use scenes")
	case a.fuseSwapped():
		why = trAs("专注结束后再用现场", "Scenes are available after focus ends")
	case a.shelf.busy, a.shelf.freeing, a.hides.doing[fuseHideScene] != nil: // 最后一种：上一程被停手了，应用还在藏 / 放的途中
		why = trAs("请稍后再试", "Try again in a moment")
	case a.deliverBusy:
		why = trAs("请先完成当前发送", "Finish the current send first")
	default:
		return true
	}
	a.showHUD("info", why)
	return false
}

// scenePinEditing：有钉图开着标注窗。封存会关掉钉图，标注完成时就没有地方写回了：先不动，提醒用户。
func (a *app) scenePinEditing() bool {
	if !slices.ContainsFunc(a.pins, (*pinWin).editing) {
		return false
	}
	a.showHUD("info", trAs("钉图正在标注，请先完成或关闭标注窗", "Finish or close the pin you're annotating first"))
	return true
}

// sceneNext 开始新的一程；返回的函数在被 sceneStop 或下一程顶掉后变成 false。
func (a *app) sceneNext() (live func() bool) {
	s := &a.shelf
	s.turn++
	s.busy = true
	n := s.turn
	return func() bool { return s.turn == n }
}

// sceneStop：正在做的停手（fuseClearWay：别处要整组换窗口了）。恢复到一半的卡片还留着，没有消费掉。
func (a *app) sceneStop() {
	a.shelf.turn, a.shelf.busy, a.shelf.opening, a.shelf.said = a.shelf.turn+1, false, "", ""
}

// sceneSoon：换窗口的动作推到这一帧画完之后。
func (a *app) sceneSoon(fn func()) { fuseAsync(func() { a.onMain(fn) }) }

// sceneSeal：封存当前现场（快捷键、菜单、命令、抽屉共用）。
func (a *app) sceneSeal() { a.sceneSealWake(time.Time{}) }

// sceneSealWake：封存，到 wake 提醒恢复（零 = 不提醒）。
func (a *app) sceneSealWake(wake time.Time) {
	if !a.sceneReady() {
		return
	}
	none := func() {
		a.showHUD("info", trAs("融合开着时才能封存现场", "Start Fusion first, then set it aside"))
	}
	if a.fuse == nil {
		none()
		return
	}
	if a.scenePinEditing() {
		return
	}
	h, live := a.fuseDragHost(), a.sceneNext()
	fuseAsync(func() {
		titles := sceneTitles(h)
		a.onMain(func() {
			switch {
			case !live():
				return
			case a.fuse == nil: // 取标题的时候退出了
				a.sceneStop()
				none()
				return
			case a.deliverBusy:
				a.sceneStop()
				a.sceneReady()
				return
			case a.scenePinEditing(): // 取标题的时候打开了标注窗
				a.sceneStop()
				return
			}
			card, pins := a.sceneTake(titles, wake)
			if card == nil {
				a.sceneStop()
				return
			}
			reopen := a.shelf.view != nil && a.fuse.prevShown // 从抽屉里封存、面板还会留在屏上：接着看抽屉
			live := a.sceneLeave("封存现场", pins)
			said := fmt.Sprintf(trAs("已封存现场：%s", "Set aside: %s"), card.Name)
			if !wake.IsZero() {
				said = fmt.Sprintf(trAs("已封存，%s 叫你", "Set aside. Reminder: %s"), wakeText(wake, a.now()))
			}
			a.showHUD("ok", said) // 先弹：有应用没藏成时由后一条顶掉
			n := a.fuseHideApps(fuseHideScene, card.bundles(), func(failed []string) {
				if !live() { // 藏到一半去了工作台：那边的提示不能被这条顶掉
					return
				}
				a.shelf.busy = false // 都藏好才能恢复：恢复会让没藏完的停手
				if len(failed) > 0 {
					a.showHUD("warn", fmt.Sprintf(trAs("%s 没能隐藏", "Could not hide %s"), a.focusNames(failed)))
				}
			})
			diag.Push("现场: 封存，窗口 %d 个 笔记 %d 条 钉图 %d 张 隐藏应用 %d 个，共 %d 张卡片", len(card.Scene.Set.Members), card.notes(), len(card.Pins), n, len(a.shelf.cards)) // 名字、标题是用户内容：不进日志
			if reopen {
				a.sceneViewOpen()
			}
		})
	})
}

// sceneTitles：各窗口现在的标题（加入融合时记的可能早变了）。要问各应用，后台调。
func sceneTitles(h fuseHost) map[uint32]string {
	out := map[uint32]string{}
	for _, w := range h.Windows() {
		out[w.ID] = strings.TrimSpace(w.Title)
	}
	return out
}

// sceneTake：把现在的现场存成一张卡片，返回卡片和收进去的钉图。先存好再动窗口：没存成时什么都没动，已经提示过，返回 nil。
func (a *app) sceneTake(titles map[uint32]string, wake time.Time) (*sceneCard, []*pinWin) {
	sc, now := a.fuseSceneTake(), a.now()
	pins := slices.DeleteFunc(sc.Pins, func(p *pinWin) bool {
		hidden := a.shot != nil && slices.Contains(a.shot.hiddenPins, p) // 截图时暂时藏起的，也在屏上
		return p.img == nil || p.frame == nil || !p.frame.IsVisible() && !hidden
	})
	sc.Pins = nil
	for i, w := range sc.Wins {
		if t := titles[w.ID]; w.ID != 0 && t != "" {
			sc.Wins[i].Title = t
		}
	}
	card := &sceneCard{ID: rand.Text(), Name: sceneName(sc, now), At: now.UnixMilli(), Scene: sc}
	if !wake.IsZero() {
		card.Wake = wake.UnixMilli()
	}
	cards, err := a.sceneCards(), error(nil)
	if card.Pins, err = a.sceneWritePins(pins); err == nil {
		err = a.sceneCommit(slices.Insert(slices.Clone(cards), 0, card))
	}
	if err != nil {
		sceneDropPins(card.Pins)
		diag.Push("现场: 没存成，窗口没有动: %v", err)
		a.showHUD("warn", trAs("现场没能保存，窗口没有动", "Could not save the scene. Nothing was moved."))
		return nil, nil
	}
	return card, pins
}

// sceneName：默认用当前窗口的标题，没有标题用时间。
func sceneName(sc *fuseScene, now time.Time) string {
	if t := preview(sc.Wins[sc.Cur].Title, fuseNameMax-1); t != "" {
		return t
	}
	return trAs("现场 ", "Scene ") + clockText(now, "15:04")
}

// sceneLeave：退出当前融合，关掉已经存进卡片的钉图。
func (a *app) sceneLeave(why string, pins []*pinWin) (live func() bool) {
	a.fuseClearWay()
	live = a.sceneNext() // fuseClearWay 会让上一程停手
	fused := a.fuse != nil
	if a.fuseExit(why); fused {
		a.fuseSaveSet(fuseSet{}) // 已经收进卡片：不再当「上次融合」，否则下次启动会照它再打开一份
	}
	for _, p := range pins {
		a.closePin(p)
	}
	return live
}

// bundles：卡片涉及的应用，不重复。
func (x *sceneCard) bundles() (out []string) {
	for _, w := range x.Scene.Wins {
		if w.Bundle != "" && !slices.Contains(out, w.Bundle) {
			out = append(out, w.Bundle)
		}
	}
	return out
}

// noteIDs：停靠的和暂存的笔记。
func (x *sceneCard) noteIDs() []string {
	ids := slices.Clone(x.Scene.Stash)
	for _, w := range x.Scene.Wins {
		if w.Note != "" {
			ids = append(ids, w.Note)
		}
	}
	return ids
}

func (x *sceneCard) notes() int { return len(x.noteIDs()) }

// —— 恢复 ——

// sceneOpen：恢复一张卡片。融合开着时先把当前现场封存成新卡片。所有检查都在动窗口之前做完。
func (a *app) sceneOpen(id string) {
	i := a.sceneIndex(id)
	if i < 0 || !a.sceneReady() || a.fuse != nil && a.scenePinEditing() { // 开着的融合会先封存
		return
	}
	card, h := a.sceneCards()[i], a.fuseDragHost()
	l := a.flock
	switch {
	case !h.Trusted():
		a.showHUD("warn", tr("融合需要辅助功能授权"))
		return
	case l != nil && slices.ContainsFunc(card.Scene.Wins, func(w fuseSceneWin) bool { return !w.Away && l.holds(w) }):
		a.showHUD("info", trAs("专注藏着其中的应用，结束后再恢复", "Focus is hiding an app in this scene. Restore it after focus ends."))
		return
	case !a.sceneHasAny(card) && len(card.bundles()) == 0:
		a.showHUD("info", trAs("里面的窗口都已关闭，没法恢复", "All windows in this scene are closed"))
		return
	}
	shut := card.shut(h)
	live := a.sceneNext()
	if len(shut) > 0 {
		a.shelf.opening = card.ID
		a.showHUD("info", fmt.Sprintf(trAs("正在打开 %s…", "Opening %s…"), joinNames(shut)))
	}
	_, open := a.store.SceneCodec()
	fused := a.fuse != nil
	fuseAsync(func() {
		if len(shut) > 0 { // 没开着的先打开（同打开窗口组合），最多等 10 秒；还没出现的记成暂时不在
			fuseLaunchSet(context.Background(), h, &card.Scene.Set)
		}
		imgs := sceneReadPins(open, card.Pins)
		var titles map[uint32]string
		if fused {
			titles = sceneTitles(h)
		}
		a.onMain(func() {
			if live() {
				a.sceneSwitch(card, imgs, titles)
			}
		})
	})
}

// shut：封存时在桌面上、现在没在运行的应用（名字）。
func (x *sceneCard) shut(h fuseHost) (out []string) {
	for i, m := range x.Scene.Set.Members {
		if !x.Scene.Wins[i].Away && len(h.Running(m.Bundle)) == 0 && !slices.Contains(out, m.App) {
			out = append(out, m.App)
		}
	}
	return out
}

// sceneWakeTick：到了「明早叫我」的时间：出气泡，一点就恢复。正忙时等忙完；到点时应用没开着的，启动后补。
func (a *app) sceneWakeTick() {
	now := a.now().UnixMilli()
	due := func(x *sceneCard) bool { return x.Wake > 0 && x.Wake <= now }
	i := slices.IndexFunc(a.sceneCards(), due)
	if i < 0 || a.busyWhy() != "" {
		return
	}
	cards := slices.Clone(a.sceneCards())
	card := cards[i] // 新的在前：几张一起到点时只说最近封存的那张，其余的在「现场」里
	for j, x := range cards {
		if due(x) {
			cp := *x
			cp.Wake = 0
			cards[j] = &cp
		}
	}
	err := a.sceneCommit(cards)
	if err != nil {
		a.shelf.cards = cards // 没写成也别每 30 秒提醒一次
	}
	diag.Push("现场: 到了提醒恢复的时间，销掉提醒: %v", err)
	a.showHUDForce("due", fmt.Sprintf(trAs("接着做「%s」", "Pick up where you left off: %s"), card.Name))
	a.hudOfferAction(trAs("恢复现场", "Restore"), "rotate-ccw", func() { a.sceneOpen(card.ID) })
}

// sceneHasAny：不算应用窗口，卡片里还有能恢复的笔记或钉图。
func (a *app) sceneHasAny(x *sceneCard) bool {
	return len(x.Pins) > 0 || slices.ContainsFunc(x.noteIDs(), func(id string) bool { _, ok := a.store.Note(id); return ok })
}

func (a *app) sceneSwitch(card *sceneCard, imgs []*image.RGBA, titles map[uint32]string) {
	if a.deliverBusy { // 读钉图的时候开始了发送
		a.sceneStop()
		a.sceneReady()
		return
	}
	want := card.bundles()
	var hide []string
	var pins []*pinWin
	var from *sceneCard // 换之前的那份，刚封存成卡片
	if a.fuse != nil {
		if a.scenePinEditing() { // 读钉图的时候打开了标注窗
			a.sceneStop()
			return
		}
		var cur *sceneCard
		if cur, pins = a.sceneTake(titles, time.Time{}); cur == nil {
			a.sceneStop()
			return
		}
		from = cur
		hide = slices.DeleteFunc(cur.bundles(), func(b string) bool { return slices.Contains(want, b) })
	}
	a.shelf.view = nil
	said := a.shelf.said
	live := a.sceneLeave("恢复现场", pins)
	a.shelf.said = said
	diag.Push("现场: 恢复，窗口 %d 个 笔记 %d 条 钉图 %d 张，另隐藏应用 %d 个", len(card.Scene.Set.Members), card.notes(), len(card.Pins), len(hide))
	// 同一个作用域里后一次会让前一次停手：藏完再放出来，不能同时做
	a.fuseHideApps(fuseHideScene, hide, func([]string) {
		if !live() {
			return
		}
		a.fuseShowSome(fuseHideScene, func(b string) bool { return slices.Contains(want, b) }, func(bool) {
			a.fuseWhenFree(fuseBossTries, live, func() {
				if a.fuse != nil || a.deliverBusy { // 等的时候用户另开了融合，或者一直在发送
					a.sceneKept(from)
					return
				}
				a.fuseSceneRestore(card.Scene, live, func(complete bool) { a.sceneOpened(card, from, imgs, complete) })
			})
		})
	})
}

// sceneKept：没恢复成，卡片留着；刚才那份（from，可以没有）已经收走了，直接摆回来。
func (a *app) sceneKept(from *sceneCard) {
	a.sceneStop()
	diag.Push("现场: 没恢复成，卡片留着")
	if from != nil && a.fuse == nil && !a.deliverBusy {
		a.shelf.said = trAs("现场没能恢复，已回到原来的窗口", "Could not restore that scene. Back to your windows.")
		if a.sceneOpen(from.ID); !a.shelf.busy { // 摆完了，或者当场就被挡下
			a.shelf.said = ""
		}
		return
	}
	a.showHUD("warn", trAs("现场没能恢复，卡片还留着", "Could not restore. The card is still there."))
}

// sceneOpened：窗口和笔记摆完了：放回钉图，去掉卡片。一个窗口都没摆回来、而窗口其实还在时，卡片留着再试。
// from 是换之前的那份：没成时摆回它，成了给「退回」。
func (a *app) sceneOpened(card, from *sceneCard, imgs []*image.RGBA, complete bool) {
	h := a.fuseDragHost()
	there := slices.ContainsFunc(card.Scene.Wins, func(w fuseSceneWin) bool {
		pid, ok := h.Owner(w.ID)
		return w.ID != 0 && !w.Away && ok && pid == w.PID
	})
	want := card.bundles()
	back := a.fuse != nil && slices.ContainsFunc(a.fuse.slots, func(s *fuseSlot) bool { return slices.Contains(want, s.Bundle) }) // 开着的可能是用户这期间另开的
	if !back && (there || !a.sceneHasAny(card)) {
		a.sceneKept(from)
		return
	}
	said, away := a.shelf.said, card.shut(h)
	a.shelf.busy, a.shelf.opening, a.shelf.said = false, "", ""
	lost := 0
	for i, p := range card.Pins {
		if imgs[i] == nil {
			lost++
			continue
		}
		a.pinAdd(&pinWin{img: imgs[i], w: p.W, h: p.H, factor: p.Factor, alpha: p.Alpha, caption: p.Caption}, scenePinFrame(p.Frame))
	}
	rest := slices.DeleteFunc(slices.Clone(a.sceneCards()), func(x *sceneCard) bool { return x.ID == card.ID })
	if err := a.sceneCommit(rest); err != nil {
		diag.Push("现场: 恢复后卡片没去掉: %v", err)
		a.showHUD("warn", trAs("已恢复，但卡片没能移除", "Restored, but the card could not be removed"))
		return
	}
	sceneDropPins(card.Pins)
	diag.Push("现场: 已恢复，窗口都在=%v 钉图缺 %d 张", complete, lost)
	switch {
	case said != "":
		a.showHUD("warn", said)
	case len(away) > 0:
		a.showHUD("info", fmt.Sprintf(trAs("已恢复，%s 还没打开", "Restored. %s isn't open yet."), joinNames(away)))
	case !complete:
		a.showHUD("info", fmt.Sprintf(trAs("已恢复「%s」，有窗口没找到", "Restored “%s”. Some windows were not found."), card.Name))
	case lost > 0:
		a.showHUD("info", fmt.Sprintf(trAs("已恢复「%s」，有钉图读不出来", "Restored “%s”. Some pins could not be read."), card.Name))
	default:
		a.showHUD("ok", fmt.Sprintf(trAs("已恢复「%s」", "Restored “%s”"), card.Name))
	}
	if from != nil {
		at := fuseNow()
		a.hudOfferAction(trAs("退回", "Go back"), "undo-2", func() {
			if !a.fuseUndoStale(at) {
				a.sceneOpen(from.ID)
			}
		})
	}
}

// scenePinFrame：原来的屏幕还在就放回原位；拔掉了的放到光标所在屏的左上角。
func scenePinFrame(r mygo.Rectangle) mygo.Rectangle {
	if !slices.ContainsFunc(fuseDisplays(), func(d mygo.Rectangle) bool {
		return r.X < d.X+d.Width && d.X < r.X+r.Width && r.Y < d.Y+d.Height && d.Y < r.Y+r.Height
	}) {
		w := fuseWorkArea(fuseCursor())
		r.X, r.Y = w.X+24, w.Y+24
	}
	return r
}

// —— 管理 ——

// sceneRename：改名；返回不能改的原因（空 = 改好了）。
func (a *app) sceneRename(id, name string) string {
	i := a.sceneIndex(id)
	if name = strings.TrimSpace(name); i < 0 || name == a.sceneCards()[i].Name {
		return ""
	}
	if name == "" {
		return trAs("请输入名称", "Enter a name")
	}
	if len([]rune(name)) > fuseNameMax {
		return fmt.Sprintf(trAs("名称最多 %d 个字", "Use %d characters or fewer"), fuseNameMax)
	}
	cards := slices.Clone(a.sceneCards())
	cp := *cards[i]
	cp.Name = name
	cards[i] = &cp
	if err := a.sceneCommit(cards); err != nil {
		diag.Push("现场: 改名没写成: %v", err)
		return trAs("未能保存名称", "Could not save the name")
	}
	return ""
}

// sceneFree：放出没有卡片要藏着的应用并销账。放完之前不能动别的现场（sceneReady）：同一个作用域里后一次会让前一次停手，
// 卡片已经没了，留下的记录再没有人会去放。万一还是被顶掉，等那一次做完再放一遍。
func (a *app) sceneFree() {
	a.shelf.freeing = true
	a.fuseShowSome(fuseHideScene, func(b string) bool {
		return !slices.ContainsFunc(a.sceneCards(), func(x *sceneCard) bool { return slices.Contains(x.bundles(), b) })
	}, func(done bool) {
		if done {
			a.shelf.freeing = false
			return
		}
		diag.Push("现场: 放出应用的途中被顶掉，稍后再放")
		a.sceneFreeAgain()
	})
}

func (a *app) sceneFreeAgain() {
	fuseAsync(func() {
		fuseSleep(fuseSceneWait)
		a.onMain(func() {
			switch {
			case a.quitting:
			case a.hides.doing[fuseHideScene] != nil:
				a.sceneFreeAgain()
			default:
				a.sceneFree()
			}
		})
	})
}

// sceneDelete：删掉一张卡片和它的钉图文件，放出只有它还藏着的应用；气泡里可撤销（应用不再藏回去）。
func (a *app) sceneDelete(id string) {
	i := a.sceneIndex(id)
	if i < 0 || !a.sceneReady() { // 在工作台上放出应用会露到屏幕上
		return
	}
	cards := slices.Clone(a.sceneCards())
	gone := cards[i]
	raws := make([][]byte, len(gone.Pins)) // 撤销时写回去，原样的密文
	for j, p := range gone.Pins {
		raws[j], _ = os.ReadFile(filepath.Join(scenePinDir(), p.File))
	}
	cards = slices.Delete(cards, i, i+1)
	if err := a.sceneCommit(cards); err != nil {
		diag.Push("现场: 删除没写成: %v", err)
		a.showHUD("warn", trAs("未能删除现场", "Could not delete the scene"))
		return
	}
	sceneDropPins(gone.Pins)
	a.sceneFree()
	diag.Push("现场: 删除一张卡片（钉图 %d 张），还剩 %d 张", len(gone.Pins), len(cards))
	a.showHUDUndo("info", fmt.Sprintf(trAs("已删除现场「%s」", "Deleted “%s”"), gone.Name), func() {
		if a.sceneIndex(gone.ID) >= 0 {
			return
		}
		var err error
		for j, p := range gone.Pins {
			err = errors.Join(err, os.WriteFile(filepath.Join(scenePinDir(), p.File), raws[j], 0o600))
		}
		if err == nil {
			back := slices.Clone(a.sceneCards())
			err = a.sceneCommit(slices.Insert(back, min(i, len(back)), gone))
		}
		if err != nil {
			sceneDropPins(gone.Pins)
			diag.Push("现场: 撤销删除没写成: %v", err)
			a.showHUD("warn", trAs("未能撤销删除", "Could not undo the deletion"))
		}
	})
}
