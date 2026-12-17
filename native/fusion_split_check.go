package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

// runSplitCheck（开发用）：TOSKR_SPLIT_CHECK=<报告文件>，可选 TOSKR_SPLIT_RUNS=<次数>（默认 10）。
// 用已经开着的融合（启动后 3 分钟内要有两扇在当前桌面上的窗口，没有就等用户开），反复「并排 → 打开总览 → 结束并排」，
// 每次记：摆放用时、收起总览后外框第一帧隔了多久、两扇铺满用时，淡出时长过后只取外框窗口自己的舞台中心
// （不合成下面的窗口）看还有没有画着东西——有就是总览残留。分清「界面线程被卡住」和「画了但没到屏上」。
// 取外框画面会点亮菜单栏的录屏紫点，只在开发时用。
func (a *app) runSplitCheck(out string, runs int) {
	var b strings.Builder
	line := func(f string, args ...any) { fmt.Fprintf(&b, f+"\n", args...) }
	defer func() {
		line("结束")
		_ = os.WriteFile(out, []byte(b.String()), 0o600)
		diag.Push("融合: 横排进出核对完成，报告已写出")
	}()
	wait := func(d time.Duration) { time.Sleep(d) }
	on := func(f func()) { mygo.RunOnMain(f) }
	until := func(limit time.Duration, ok func() bool) (time.Duration, bool) {
		start := time.Now()
		for time.Since(start) < limit {
			if ok() {
				return time.Since(start), true
			}
			wait(10 * time.Millisecond)
		}
		return time.Since(start), ok()
	}
	// 两扇在当前桌面上的窗口：当前窗口和另一扇
	pair := func(f *fusion) (l, r *fuseSlot) {
		for _, s := range f.slots {
			if s.away || !f.splitLive(s) {
				continue
			}
			if l == nil {
				l = s
			} else if r == nil {
				r = s
			}
		}
		return
	}
	var f *fusion
	if _, ok := until(3*time.Minute, func() bool {
		var l, r *fuseSlot
		on(func() {
			if f = a.fuse; f != nil {
				l, r = pair(f)
			}
		})
		return r != nil && l != nil
	}); !ok {
		line("失败 3 分钟内没有两扇在当前桌面上的融合窗口")
		return
	}
	line("授权 辅助功能=%v 屏幕录制=%v 次数=%d", macos.AXTrusted(false), macos.ScreenCaptureAllowed(), runs)
	var residue, stuck int
	var worstFirst, worstPlace, worstFill time.Duration
	for i := 1; i <= runs; i++ {
		var l, r *fuseSlot
		on(func() {
			if a.fuse == f && f.split != nil {
				a.fuseEndSplit()
			}
			l, r = pair(f)
		})
		if _, ok := until(5*time.Second, func() (idle bool) { on(func() { idle = !f.aligning && !f.placing }); return }); !ok || l == nil || r == nil {
			line("第 %d 次 失败 窗口没空下来或不够两扇", i)
			break
		}
		on(func() { a.fuseStartSplit(f, l, r) })
		place, ok := until(6*time.Second, func() (done bool) { on(func() { done = f.split != nil && !f.placing }); return })
		if !ok {
			line("第 %d 次 失败 %v 内没横排上", i, place.Round(time.Millisecond))
			continue
		}
		worstPlace = max(worstPlace, place)
		wait(800)
		on(func() {
			if f.overview == nil {
				a.fuseToggleOverview(f)
			}
		})
		wait(700) // 展开动画
		var frameNum uint32
		var fr mygo.Rectangle
		on(func() {
			fr = f.frame
			if f.win != nil {
				frameNum = macos.WindowNumber(f.win.NativeHandle())
			}
			// 同「结束并排」按钮
			if f.overview != nil && f.split != nil && f.resize == nil {
				a.fuseEndSplit()
				a.fuseSwitch(f.cur)
			}
		})
		first, drawn := until(4*time.Second, func() (ok bool) { on(func() { ok = f.overviewShut.IsZero() }); return })
		fill, filled := until(6*time.Second, func() (ok bool) { on(func() { ok = !f.aligning }); return })
		worstFirst, worstFill = max(worstFirst, first), max(worstFill, fill)
		wait(fuseOverviewFade + 300*time.Millisecond)
		var open, ghost bool
		on(func() { open, ghost = f.overview != nil, f.overviewGhost != nil })
		st := fuseStage(fr.Width, fr.Height)
		cx, cy := float64(fr.X+st.X+st.Width/2), float64(fr.Y+st.Y+st.Height/2)
		alpha := -1
		if frameNum != 0 && macos.ScreenCaptureAllowed() {
			if pix, _, _ := macos.CaptureWindow(frameNum, cx-20, cy-20, 40, 40, false); pix != nil {
				alpha = 0
				for j := 3; j < len(pix); j += 4 {
					alpha = max(alpha, int(pix[j]))
				}
			}
		}
		left := open || ghost || alpha > 0
		if left {
			residue++
		}
		if !drawn || !filled {
			stuck++
		}
		line("第 %d 次 摆放 %dms | 收起后第一帧 %dms（画了=%v） 铺满 %dms（完成=%v） | 总览还开着=%v 淡出未撤=%v 舞台中心外框不透明度=%d 残留=%v",
			i, place.Milliseconds(), first.Milliseconds(), drawn, fill.Milliseconds(), filled, open, ghost, alpha, left)
		wait(500)
	}
	var names []string
	on(func() {
		for _, s := range f.slots {
			names = append(names, s.Bundle)
		}
	})
	slices.Sort(names)
	line("汇总 残留 %d/%d 卡住 %d 最长摆放 %dms 最长第一帧 %dms 最长铺满 %dms 成员 %v",
		residue, runs, stuck, worstPlace.Milliseconds(), worstFirst.Milliseconds(), worstFill.Milliseconds(), names)
}
