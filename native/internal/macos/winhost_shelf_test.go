//go:build darwin

package macos

import "testing"

// 数据取自 2026-12-15 台前调度开着时的窗口服务器列表：左侧条里的缩略图各有一个同框替身；
// 按住标题栏拖动舞台上的窗口时替身同样存在，但大小是窗口原样，不算收在左侧。
func TestMarkShelved(t *testing.T) {
	ws := []StackWin{
		{ID: 532, Frame: Rect{X: 1743, Y: 788, W: 63, H: 64}},       // 左侧条里的 Claude
		{ID: 1448, Frame: Rect{X: 1952, Y: 161, W: 1402, H: 951}},   // 舞台上的窗口，没有替身
		{ID: 3184, Frame: Rect{X: 15, Y: 439, W: 143, H: 146}},      // 另一块屏左侧条里的 Outlook
		{ID: 230, Frame: Rect{X: 1743, Y: 455, W: 149, H: 152}},     // 没有替身的同尺寸小窗口
		{ID: 1581, Frame: Rect{X: 1795, Y: 762, W: 500, H: 600}},    // 正被按住标题栏拖动
		{ID: 912, Frame: Rect{X: 1735.4, Y: 863, W: 123.2, H: 166}}, // 替身坐标有小数
	}
	stage := []Rect{
		{X: 1743, Y: 788, W: 63, H: 64},
		{X: 15, Y: 439, W: 143, H: 146},
		{X: 1795, Y: 762, W: 500, H: 600},
		{X: 1735, Y: 863, W: 123, H: 166},
		{X: 1721, Y: 808, W: 66, H: 82}, // 应用图标小块，没有对应窗口
	}
	want := map[uint32]bool{532: true, 3184: true, 912: true}
	for _, w := range markShelved(ws, stage) {
		if w.Shelved != want[w.ID] {
			t.Errorf("窗口 %d Shelved=%v，应为 %v", w.ID, w.Shelved, want[w.ID])
		}
	}
}
