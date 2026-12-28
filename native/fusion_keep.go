package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/toskr/native/internal/diag"
)

// 拆掉融合之前先留一份现场，之后按窗口号原样摆回：撤销退出、换组合没换成或点「退回」、Toskr 重启后接着。

type fuseKeep struct {
	sc  *fuseScene
	set *fuseSet      // 「上次融合」存着的那份；nil = 不写
	out []*fuseOutbox // 待发：窗口号和进程号都没变的才接回

	same bool // 换之前就是这份组合，只是改过：这次是还原
}

func (a *app) fuseKeepNow() *fuseKeep {
	a.fuseSnapshot()
	k := &fuseKeep{sc: a.fuseSceneTake(), set: a.fuseSetCopy()}
	k.sc.Pins = nil
	for _, q := range a.fuse.tools.outbox { // 分出窗口时原件会被改成「没有目标」：留副本
		cp := *q
		k.out = append(k.out, &cp)
	}
	return k
}

// queued：待发一共几条。
func (k *fuseKeep) queued() (n int) {
	for _, q := range k.out {
		n += len(q.refs)
	}
	return n
}

// fuseKeepBack：等窗口都放回原位后按 k 摆回来。then 得到少了几扇（-1 = 一扇都没摆回来）；
// 期间用户另开了融合、按了秒切工作台就算了，不调 then。
func (a *app) fuseKeepBack(k *fuseKeep, then func(lost int)) {
	turn, began := a.sceneNext(), false
	live := func() bool {
		if began || !turn() {
			return turn()
		}
		if began = a.fuse == nil && a.batch == nil && !a.fuseSwapped(); !began {
			a.sceneStop()
		}
		return began
	}
	a.fuseWhenFree(fuseBossTries, turn, func() {
		if a.fuse != nil || a.batch != nil || a.fuseSwapped() || a.deliverBusy {
			a.sceneStop()
			return
		}
		if k.set != nil {
			a.fuseSaveSet(*k.set)
		}
		diag.Push("融合: 摆回留着的那份，窗口 %d 个", len(k.sc.Set.Members))
		a.fuseSceneRestore(k.sc, live, func(bool) {
			a.shelf.busy = false
			f, lost := a.fuse, -1
			if f == nil && len(k.sc.Set.Members) == 0 { // 只有笔记：已经各自开成独立窗口
				lost = 0
			}
			if f != nil {
				lost = 0
				for i, w := range k.sc.Wins[:len(k.sc.Set.Members)] {
					if !w.Away && slices.ContainsFunc(f.missing, func(m fuseMissingMember) bool { return m.index == i && m.slow == nil }) {
						lost++
					}
				}
				for _, q := range k.out {
					if q.slot != nil { // nil = 退出前窗口就关了，待发照样留着
						i := slices.IndexFunc(f.slots, func(s *fuseSlot) bool { return s.own == nil && s.ID == q.slot.ID && s.PID == q.slot.PID })
						if i < 0 {
							continue
						}
						q.slot = f.slots[i]
					}
					f.tools.outbox = append(f.tools.outbox, q)
				}
			}
			then(lost)
		})
	})
}

// fuseSwitched：换到了 name（或把它还原了），lost 扇没找到，next 接在后面。气泡第二行给「退回」，30 秒内有效。
func (a *app) fuseSwitched(k *fuseKeep, name string, lost int, next string) {
	said, back := fmt.Sprintf(trAs("已切到「%s」", "Switched to “%s”"), name), trAs("退回", "Go back")
	if k.same {
		said, back = fmt.Sprintf(trAs("已还原「%s」", "Restored “%s”"), name), trAs("撤销", "Undo")
	}
	if lost -= a.fuse.slowN(); lost > 0 {
		a.showHUD("warn", said+fmt.Sprintf(trAs("，%s没找到", ". %s not found"), trn("%d 个窗口", lost)))
	} else {
		a.showHUD("ok", said+next)
	}
	a.fuseSlowNote()
	at := fuseNow()
	a.hudOfferAction(back, "undo-2", func() {
		if a.fuse == nil || a.fuseSwapped() || a.fuseUndoStale(at) {
			return
		}
		a.fuseExit("退回原来的组合")
		a.fuseKeepBack(k, a.fuseKeptSay(""))
	})
}

// fuseSwitchFailed：name 一扇窗都没摆上，回到原来那份。
func (a *app) fuseSwitchFailed(k *fuseKeep, name string) {
	a.fuseKeepBack(k, a.fuseKeptSay(fmt.Sprintf(trAs("「%s」没有开着的窗口，已回到原来的窗口", "“%s” has no open windows. Back to your windows."), name)))
}

// fuseKeptSay：摆回之后说什么；said 为空 = 全都回来了就不说。
func (a *app) fuseKeptSay(said string) func(lost int) {
	return func(lost int) {
		switch {
		case lost < 0:
			a.showHUD("warn", trAs("原来的窗口没能摆回来", "Could not bring your windows back"))
		case said != "":
			a.showHUD("warn", said)
		case lost > 0:
			a.showHUD("info", trn("已恢复，%d 扇窗已关闭", lost))
		}
	}
}

// —— 重启后接着 ——

// fuseResumeFor：重启隔这么久以内才接着摆，再久就当用户不想要了。
const fuseResumeFor = 2 * time.Minute

func fuseResumePath() string {
	return filepath.Join(filepath.Dir(fuseRestorePath()), "fusion-resume.bin")
}

type fuseResumeFile struct {
	At    int64
	Scene *fuseScene
}

// fuseResumeSave：退出 Toskr 时融合开着，把现场加密存下（同现场卡片）。工作台、专注替用户摆着的不存。
func (a *app) fuseResumeSave() {
	if a.fuse == nil || a.fuseSwapped() {
		return
	}
	raw, err := json.Marshal(fuseResumeFile{fuseNow().UnixMilli(), a.fuseSceneTake()})
	if err == nil {
		seal, _ := a.store.SceneCodec()
		if raw, err = seal(raw); err == nil {
			err = os.WriteFile(fuseResumePath(), raw, 0o600)
		}
	}
	diag.Push("融合: 退出时记下现场，重启后接着: %v", err)
}

// fuseResumeLoad：读出来就删，只用一次；过了时限、解不开的不要。
func (a *app) fuseResumeLoad() *fuseKeep {
	raw, err := os.ReadFile(fuseResumePath())
	if err != nil {
		return nil
	}
	_ = os.Remove(fuseResumePath())
	_, open := a.store.SceneCodec()
	var x fuseResumeFile
	if raw, err = open(raw); err == nil {
		err = json.Unmarshal(raw, &x)
	}
	age := fuseNow().Sub(time.UnixMilli(x.At))
	if sc := x.Scene; err != nil || sc == nil || !sc.sane() || age < 0 || age > fuseResumeFor {
		diag.Push("融合: 退出时记下的现场不用了（隔了 %d 秒）: %v", int(age.Seconds()), err)
		return nil
	}
	return &fuseKeep{sc: x.Scene}
}

// fuseResumeGo：启动后把退出前的融合摆回来，不打开没在运行的应用。没摆成时照设置里的「启动时恢复上次融合」来。
func (a *app) fuseResumeGo(k *fuseKeep) {
	diag.Push("融合: 接着重启前的那份")
	a.fuseKeepBack(k, func(lost int) {
		if lost < 0 {
			a.fuseRestoreAtLaunch()
			return
		}
		said := trAs("已接着原来的融合", "Fusion is back where you left it")
		if lost > 0 {
			said = trn("已接着原来的融合，%d 扇窗没找到", lost)
		}
		a.showHUD("ok", said)
		a.fuseSlowNote()
		a.hudOfferAction(tr("退出融合"), "log-out", func() { a.fuseExitByUser("重启接续后退出") })
	})
}

// sane：下标都对得上（读盘的内容不能直接信）。
func (sc *fuseScene) sane() bool {
	return sc.Cur >= 0 && sc.Cur < len(sc.Wins) && len(sc.Set.Members) <= len(sc.Wins)
}

// —— 没放回的窗口 ——

// fuseWaitNote：退出后还有几扇没放回、等什么；没有为空。
func (a *app) fuseWaitNote() string {
	screen, desk := 0, 0
	for _, d := range a.fuseOwed {
		switch {
		case !d.waitDesktop || d.folded:
		case fuseSys.HasDisplay(d.Origin):
			desk++
		default:
			screen++
		}
	}
	switch {
	case screen > 0 && desk > 0:
		return trn("%d 扇窗等屏幕接上或切到那个桌面再放回", screen+desk)
	case screen > 0:
		return trn("%d 扇窗等屏幕接上再放回", screen)
	case desk > 0:
		return trn("%d 扇窗等切到那个桌面再放回", desk)
	}
	return ""
}

// leftAt：记下没放回的窗口当时停在哪，之后被挪过就不再动它。
func (d *fuseDock) leftAt(h fuseHost) { d.Left, _ = h.Bounds(d.ID) }

// moved：窗口现在不在当时停着的地方，也不在原位——用户重新摆过了。
func (d fuseDock) moved(h fuseHost) bool {
	r, ok := h.Bounds(d.ID)
	return ok && d.Left.W > 0 && !fuseNearBy(r, d.Left, 4) && !fuseNear(r, d.Origin)
}
