package main

import (
	"os"

	"github.com/toskr/native/internal/macos"
)

// 融合外框、侧栏都是不激活应用的面板：点它会拿走键盘，前台应用即使在前台也收不到按键。
// 原来靠「藏一下再显示」交还，整圈外框会消失一帧（拖动外框、点开总览里的窗口时那下闪烁）；
// 只藏一个面板不够，AppKit 会把键盘转给另一个面板，所以得全部藏起。
// 现在让应用取消激活：键盘回到前台应用，所有面板留在屏上（对照小程序实测：外框 + 侧栏两个面板时
// 交还后谁都不拿键盘，之后再点外框照常拿到）。1×1 替身面板接键盘再收起不行：收起后 AppKit 立刻把键盘还给外框。
// handBackKey：Toskr 不在前台时取消激活交还键盘，返回 true。Toskr 自己在前台（设置、详情这类普通窗口把它切到了前台）时
// 取消激活不可靠——探针里应用不退出激活、键盘落到本进程别的窗口——返回 false，调用方退回藏一下再显示。
func handBackKey() bool {
	if front, ok := macos.Frontmost(); !ok || front.PID == int32(os.Getpid()) {
		return false
	}
	macos.Deactivate()
	return true
}
