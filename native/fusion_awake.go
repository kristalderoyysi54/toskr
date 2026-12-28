package main

import (
	"slices"

	"github.com/egoist/mygo"

	"github.com/toskr/native/internal/diag"
)

// 融合里有 AI 在跑时，电脑不因为没人动就睡眠，不然任务会停在半路。屏幕照常熄灭，合上盖子仍会睡眠；
// 最后一个停下就恢复。30 分钟没有新动静的（fuseStale）不算在跑：多半是收尾的事件丢了，不能一直占着。

// keepAwake：占着不让电脑闲置睡眠，返回怎么放开。测试替换。
var keepAwake = func() (release func()) {
	return mygo.Power.KeepAwake(trAs("融合里有 AI 在跑", "AI is working in Fusion"), false) // 「活动监视器」和 pmset 里写的理由
}

// fuseAwakeTick：该占就占，该放就放。fuseTick 每拍调。
func (a *app) fuseAwakeTick(f *fusion) {
	want := slices.ContainsFunc(f.slots, func(s *fuseSlot) bool { return f.stateOf(s) == fuseRun }) && !a.store.Settings().FuseAwakeOff
	switch {
	case !want:
		f.letSleep()
	case f.awake == nil:
		f.awake = keepAwake()
		diag.Push("融合: 有 AI 在跑，电脑先不睡眠")
	}
}

func (f *fusion) letSleep() {
	if f.awake != nil {
		f.awake()
		f.awake = nil
		diag.Push("融合: 恢复自动睡眠")
	}
}
