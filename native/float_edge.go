package main

import "github.com/egoist/mygo/ui"

// 投影只有五档，照东西停多久选（用户 2026-12-25 定，做法参考 Quiet）：停得越久、越要先处理，影子越深。
// 直接写 .Shadow(…) 会被 TestShadowsUseTiers 拦下。不算投影的照旧直接写：描边和键帽厚度（模糊是 0）、画布。
// 剪贴物件、用户自己调的图片外框这类画的是实物，行尾注明 token-exception。Platinum 有自己的斜面，不归这里管。
type shadeTier int

const (
	shadeRest shadeTier = iota // 静止在页面上：按钮
	shadePick                  // 选中的一块：分段、页签、开关的滑块
	shadeLift                  // 悬停、拖动、几秒就走：抬起的卡、悬停钮、操作条、速览、气泡
	shadePop                   // 点开才有、点别处就关：菜单、弹层
	shadeAsk                   // 盖住整页、要先处理完：对话框
)

// shade 给 e 画第 n 档投影。
func shade(e ui.Element, k tokens, n shadeTier) ui.Element {
	return shadeVia(e, k, n, func(_ string, col ui.Color) ui.Color { return col })
}

// shadeVia 同 shade，每层颜色先过一遍 via（淡入淡出、按下时收掉）。
func shadeVia(e ui.Element, k tokens, n shadeTier, via func(key string, col ui.Color) ui.Color) ui.Element {
	switch n {
	case shadeRest:
		return e.Shadow(0, 1, 2, 0, via("e2a", k.btnShadow))
	case shadePick:
		return e.Shadow(0, 1, 2, 0, via("e2a", k.pillShadow))
	case shadeLift:
		return e.Shadow(0, 1, 2, 0, via("e2a", k.floatCastA)).Shadow(0, 4, 12, -2, via("e2b", k.floatCastB))
	case shadePop:
		return e.Shadow(0, 2, 6, 0, via("e2a", k.floatShadowA)).Shadow(0, 8, 24, -4, via("e2b", k.floatShadowB))
	default:
		return e.Shadow(0, 4, 12, -4, via("e2a", k.floatShadowA)).Shadow(0, 24, 48, -12, via("e2b", k.askShadow))
	}
}

// shadePress：按钮的投影，按下时收掉。
func shadePress(b ui.Element, k tokens, ctl ui.Animation) ui.Element {
	return shadeVia(b, k, shadeRest, func(key string, col ui.Color) ui.Color {
		if b.Pressed() {
			col = ui.Transparent
		}
		return b.AnimateColor(key, col, ctl)
	})
}

// floatEdge 给独立浮层套统一的边缘（用户 2026-11-25 定，参考 Dia 的标签悬停卡）：
// 灰填充 + 1px 外暗线 + 整圈 1px 内亮线 + 贴身影 + 环境影。亮线靠灰填充才看得见，所以填充一起给。
// 内亮线是均匀的一整圈（模糊 0、内扩 1），不是顶缘高光。圆角由调用方定。
// 主题生效时不接管（返回 false），调用方保留原来的画法。
// 与 drawer.go 的 floatSurface（弹层底，仍是旧画法）并存。用在：分组速览、图片窥视、标题栏菜单、行内工具浮条、
// 批量选择条、详情窗选区浮条及其弹层、剪贴卡操作条、秘文解锁胶囊、拖出预览小卡；HUD 气泡纸色不同，用 hudEdge 只取两条线。
func floatEdge(e ui.Element, k tokens) bool {
	if isTheme(curScheme) {
		return false
	}
	shade(e.Background(k.floatFill).Border(1, k.floatLine).InsetShadow(0, 0, 0, 1, k.floatRim), k, shadeLift)
	return true
}

// lifted 按 on 在 150ms 内淡入 / 淡出列表卡的抬起态：1px 外暗线 + 与浮层同一组投影；卡面填充不变、不加内亮线
// （内缘留给选中柔光）。外暗线画成外扩 1 的投影，不占版面。只给自己没有描边的卡用；
// 带描边的常亮容器（收件箱分组框、收件箱抽屉、今日时间块）仍用 elevated，免得出两条线。
func lifted(e ui.Element, k tokens, on bool) {
	pick := func(key string, col ui.Color) ui.Color {
		if !on {
			col = col.Alpha(0)
		}
		return e.AnimateColor(key, col, tweenTw)
	}
	if k.th.Elevation(e, pick) { // 主题自己的抬升画法
		return
	}
	shadeVia(e.Shadow(0, 0, 0, 1, pick("e2l", k.floatLine)), k, shadeLift, pick)
}
