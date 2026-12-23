package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
)

// 换命名组合的全局快捷键，都只在融合开着时注册（用户 2026-12-22）：下一份 / 上一份按组合列表的顺序轮，数字键直达第几份。

func init() { // 快捷键的名字经 tr 显示
	en["融合：下一份组合"] = "Fusion: next set"
	en["融合：上一份组合"] = "Fusion: previous set"
	en["融合：数字键直达组合"] = "Fusion: jump to set by number"
}

func (a *app) fuseNextSet() { a.fuseStepSet(1) }
func (a *app) fusePrevSet() { a.fuseStepSet(-1) }

// fuseStepSet：往后（dir = 1）或往回（-1）换一份；现在这份不是命名组合时，往后从第一份、往回从最后一份开始。
func (a *app) fuseStepSet(dir int) {
	f, sets := a.fuse, a.fuseNamedSets()
	if f == nil || a.fuseSetsLocked() {
		return
	}
	i, n := a.fuseNamedIndex(f.named), len(sets)
	switch {
	case n == 0:
		a.showHUD("info", trAs("还没有存过组合，先用融合选项里的「存为组合…」", "No saved sets yet. Use “Save as set…” in Fusion options"))
		return
	case n == 1 && i == 0:
		a.showHUD("info", trAs("只存了这一份组合", "This is your only saved set"))
		return
	}
	if i < 0 && dir < 0 {
		i = 0
	}
	at := func(k int) *fuseNamedSet { return sets[((i+k*dir)%n+n)%n] }
	ns, after, next := at(1), at(2), ""
	if after != ns {
		next = fmt.Sprintf(trAs(" · 再按到「%s」", " · Next: “%s”"), after.Name)
	}
	a.fuseGoSet(ns, next)
}

// fuseJumpSet：直接换到组合列表的第 i 份（从 0 数）。
func (a *app) fuseJumpSet(i int) {
	f, sets := a.fuse, a.fuseNamedSets()
	if f == nil || i >= len(sets) || a.fuseSetsLocked() {
		return
	}
	if strings.EqualFold(f.named, sets[i].Name) {
		a.showHUD("info", trAs("已经是这个组合", "Already in this set"))
		return
	}
	a.fuseGoSet(sets[i], "")
}

// fuseSetsLocked：屏上是秒切工作台或专注替用户换上来的组合时不换，只说明：换掉它，藏着的应用可能跟着露出来。
func (a *app) fuseSetsLocked() bool {
	switch {
	case a.boss != nil:
		a.showHUD("info", trAs("先切回原来的窗口，再换组合", "Switch back first, then change sets"))
	case a.fuseSwapped():
		a.showHUD("info", trAs("专注结束后再换组合", "You can change sets after focus ends"))
	default:
		return false
	}
	return true
}

// fuseGoSet：把现在的融合换成 ns。成员应用都开着就直接换，不开选窗和总览；有没开的走 fuseOpenNamed，由它把应用打开。
// next 接在「已切到…」后面。
func (a *app) fuseGoSet(ns *fuseNamedSet, next string) {
	if a.fuseBatchRefused() {
		return
	}
	h := a.fuseDragHost()
	if !h.Trusted() || slices.ContainsFunc(ns.Set.Members, func(m fuseMember) bool { return len(h.Running(m.Bundle)) == 0 }) {
		a.fuseOpenNamed(ns)
		return
	}
	said := fmt.Sprintf(trAs("已切到「%s」", "Switched to “%s”"), ns.Name) + next
	q := fuseQuietOpen{set: ns.Set, titles: ns.Titles, named: ns.Name, guess: func(string) bool { return true }}
	q.set.Members = slices.Clone(ns.Set.Members)
	live := func() bool { return a.fuse == nil && a.batch == nil && !a.fuseSwapped() } // 等的时候用户另开了融合，或按了秒切工作台
	diag.Push("融合: 快捷键换组合（%d 个窗口），先放回现在的 %d 个", len(ns.Set.Members), len(a.fuse.slots))
	a.fuseExit("快捷键换组合")
	a.fuseAfterGiving(func() {
		a.fuseOpenQuiet(q, live, func(slots []*fuseSlot) {
			lost := 0
			for _, s := range slots {
				if s == nil {
					lost++
				}
			}
			switch {
			case a.fuse == nil:
				a.showHUD("warn", fmt.Sprintf(trAs("「%s」的窗口都没打开", "No windows from “%s” are open"), ns.Name))
			case lost > 0:
				a.showHUD("warn", fmt.Sprintf(trAs("已切到「%s」，%s没找到", "Switched to “%s”. %s not found"), ns.Name, trn("%d 个窗口", lost)))
			default:
				a.showHUD("ok", said)
			}
		})
	})
}

// 数字键直达：录一次「修饰键 + 任一数字」，1–9 都用这套修饰键（设置里存数字 1 的那个组合键）。⌘1–9 是切换左栏窗口，录制时就会被拒绝。

const fuseDigitsID = "fusesetdigits"

// fuseDigitKeys：acc（数字 1 的组合键，空 = 没录过）对应的前 n 个组合键，最多 9 个。
func fuseDigitKeys(acc string, n int) []string {
	base, ok := strings.CutSuffix(acc, "1")
	if !ok {
		return nil
	}
	var keys []string
	for i := range min(n, 9) {
		keys = append(keys, base+itoa(i+1))
	}
	return keys
}

// keys：录成 acc 时实际占用的组合键。
func (s hotkeySlot) keys(acc string) []string {
	if s.id == fuseDigitsID {
		return fuseDigitKeys(acc, 9)
	}
	return []string{acc}
}

// show：acc 在界面上怎么写。
func (s hotkeySlot) show(acc string) string {
	if s.id == fuseDigitsID && acc != "" {
		return keyLabel(acc) + "–9"
	}
	return keyLabel(acc)
}

// recordable：录制时按下的这一下，录成什么、要逐个查冲突的是哪几个键；ok = false 是这个动作不认的键。
func (s hotkeySlot) recordable(mods ui.Modifiers, key ui.Key) (acc string, keys []ui.Key, ok bool) {
	if s.id != fuseDigitsID {
		acc, ok = accelFrom(mods, key)
		return acc, []ui.Key{key}, ok
	}
	if key < ui.Key1 || key > ui.Key9 {
		return "", nil, false
	}
	for k := ui.Key1; k <= ui.Key9; k++ {
		keys = append(keys, k)
	}
	acc, ok = accelFrom(mods, ui.Key1)
	return acc, keys, ok
}

// fuseDigitsHold：把占着的数字键换成 want（第 i 个直达第 i 份组合；nil = 全部让出），返回注册不上的。界面线程。
func (a *app) fuseDigitsHold(want []string) (failed []string) {
	old := a.digitHeld
	for i, acc := range old {
		if acc != "" && (i >= len(want) || want[i] != acc) {
			hotkeyOff(acc)
		}
	}
	a.digitHeld = make([]string, len(want))
	for i, acc := range want {
		if i < len(old) && old[i] == acc {
			a.digitHeld[i] = acc
			continue
		}
		if err := hotkeyOn(acc, func() {
			diag.Push("融合：数字键直达组合快捷键 %s 触发", acc)
			a.fuseJumpSet(i)
		}); err != nil {
			diag.Push("融合：数字键直达组合快捷键 %s 注册失败: %v", acc, err)
			failed = append(failed, keyLabel(acc))
			continue
		}
		a.digitHeld[i] = acc
	}
	if len(want) != len(old) {
		diag.Push("融合：数字键直达组合快捷键占着 %d 个", len(want)-len(failed))
	}
	return failed
}

// fuseDigitsSync：只占用得上的几个——融合开着，存了几份组合就占几个。进融合、存删组合、换绑之后调。
func (a *app) fuseDigitsSync() []string {
	acc := a.store.Settings().FuseSetDigits
	if a.fuse == nil || acc == "" {
		return a.fuseDigitsHold(nil)
	}
	return a.fuseDigitsHold(fuseDigitKeys(acc, len(a.fuseNamedSets())))
}

// fuseDigitsRebind：换绑。九个键都先注册一遍，有一个注册不上就不改、换回原来的。
func (a *app) fuseDigitsRebind(acc string) error {
	if failed := a.fuseDigitsHold(fuseDigitKeys(acc, 9)); len(failed) > 0 {
		a.fuseDigitsSync()
		return fmt.Errorf(tr("%s 用不了，可能被别的应用占用"), strings.Join(failed, " "))
	}
	st := a.store.Settings()
	st.FuseSetDigits = acc
	err := a.store.SetSettings(st)
	a.fuseDigitsSync()
	return err
}

// fuseSetLine：组合列表里第 i 份的说明；它的数字键此刻能用时写在最前面（原生菜单不画 Trailing，两处都写在副标题）。
func (a *app) fuseSetLine(i int, ns *fuseNamedSet) string {
	line := fuseSetSummary(&ns.Set)
	if i < len(a.digitHeld) && a.digitHeld[i] != "" {
		line = keyLabel(a.digitHeld[i]) + " · " + line
	}
	return line
}

// fuseDigitsHint：设置 › 快捷键 里这一行的说明。
func (a *app) fuseDigitsHint() string {
	if len(a.fuseNamedSets()) == 0 {
		return trAs("存过组合后生效", "Works once you save a set")
	}
	return trAs("1–9 对应组合列表的前九份", "1–9 match the first nine sets")
}
