package main

import (
	"testing"

	"github.com/egoist/mygo"
)

func rectArea(r mygo.Rectangle) int { return max(r.Width, 0) * max(r.Height, 0) }

func rectsOverlap(a, b mygo.Rectangle) bool {
	return a.X < b.X+b.Width && b.X < a.X+a.Width && a.Y < b.Y+b.Height && b.Y < a.Y+a.Height
}

// 外框：可用区域内缩后居中、封顶；屏幕太小不进融合。
func TestFuseFrameRect(t *testing.T) {
	r, ok := fuseFrameRect(mygo.Rectangle{X: 0, Y: 25, Width: 1512, Height: 920})
	if !ok || r != (mygo.Rectangle{X: 20, Y: 45, Width: 1472, Height: 880}) {
		t.Fatalf("笔记本屏 %v ok=%v", r, ok)
	}
	r, ok = fuseFrameRect(mygo.Rectangle{X: -2560, Y: 0, Width: 5120, Height: 2880}) // 左侧外接大屏：封顶并在该屏内居中
	if !ok || r.Width != fuseMaxW || r.Height != fuseMaxH || r.X != -2560+(5120-fuseMaxW)/2 || r.Y != (2880-fuseMaxH)/2 {
		t.Fatalf("大屏 %v ok=%v", r, ok)
	}
	if _, ok := fuseFrameRect(mygo.Rectangle{Width: 700, Height: 900}); ok {
		t.Fatal("可用宽度不足时不应进融合")
	}
}

// 舞台、侧脊槽位、图标轨互不重叠，都在内容区里；接鼠标的四块加舞台（连外面让出的一圈）正好铺满窗口连外缘热区。
func TestFuseStageAndAround(t *testing.T) {
	const w, h = 1472, 880
	stage, slot := fuseStage(w, h), fuseSpineSlot(w, h)
	if rectsOverlap(stage, slot) || stage.X != fuseRailW || stage.X+stage.Width+fuseGap != slot.X || slot.X+slot.Width+fusePad != w {
		t.Fatalf("舞台 %v 槽位 %v", stage, slot)
	}
	if stage.Y != fusePad || stage.Y+stage.Height+fusePad != h || slot.Y != stage.Y || slot.Height != stage.Height {
		t.Fatalf("纵向边距 舞台 %v 槽位 %v", stage, slot)
	}
	content := mygo.Rectangle{X: 20, Y: 45, Width: w, Height: h}
	around := fuseAround(content, content, stage)
	// 左右让出 5 点，上下让出 2 点，余下的边缘由外框接收。
	grip := mygo.Rectangle{X: stage.X - fuseGrip, Y: stage.Y - fuseGripY, Width: stage.Width + 2*fuseGrip, Height: stage.Height + 2*fuseGripY}
	if fuseGrip >= fuseGap || fuseGripY >= fusePad {
		t.Fatalf("让出的一圈 %d 不能吃到侧脊槽位（间隔 %d）或窗口外（边距 %d）", fuseGrip, fuseGap, fusePad)
	}
	sum := rectArea(grip)
	for i, r := range around {
		if rectsOverlap(r, grip) {
			t.Fatalf("第 %d 块 %v 盖住了舞台或它外面那一圈", i, r)
		}
		for j := i + 1; j < len(around); j++ {
			if rectsOverlap(r, around[j]) {
				t.Fatalf("第 %d 块与第 %d 块重叠", i, j)
			}
		}
		sum += rectArea(r)
	}
	if want := (w + 2*fuseEdgeOut) * (h + 2*fuseEdgeOut); sum != want {
		t.Fatalf("四块加舞台面积 %d，应为 %d", sum, want)
	}
	if got := fuseOnScreen(content, stage); got.X != 20+fuseRailW || got.Y != 45+fusePad || got.Width != stage.Width {
		t.Fatalf("舞台的屏幕坐标 %v", got)
	}
}

// 面板：收起时等于槽位；展开时右缘不动、向左长，最宽到舞台左缘，不会比侧脊窄。
func TestFusePanelRect(t *testing.T) {
	content := mygo.Rectangle{X: 20, Y: 45, Width: 1472, Height: 880}
	slot := fuseOnScreen(content, fuseSpineSlot(content.Width, content.Height))
	if got := fusePanelRect(content, 380, false); got != slot {
		t.Fatalf("收起 %v，应为槽位 %v", got, slot)
	}
	open := fusePanelRect(content, 380, true)
	if open.Width != 380 || open.X+open.Width != slot.X+slot.Width || open.Y != slot.Y || open.Height != slot.Height {
		t.Fatalf("展开 %v", open)
	}
	if wide := fusePanelRect(content, 5000, true); wide.X != content.X+fuseRailW {
		t.Fatalf("超宽面板应停在舞台左缘 %v", wide)
	}
	if narrow := fusePanelRect(content, 10, true); narrow.Width != fuseSpineW {
		t.Fatalf("展开宽度不应小于侧脊 %v", narrow)
	}
}

// 侧脊槽位要有一块（24×60 以上）落在某块屏上才显示；整个出屏、只搭上一条边都算不在屏上。
func TestFuseSpineShown(t *testing.T) {
	screens := []mygo.Rectangle{{X: 0, Y: 0, Width: 1728, Height: 1117}, {X: 0, Y: -1440, Width: 2560, Height: 1440}}
	for _, c := range []struct {
		slot mygo.Rectangle
		want bool
	}{
		{mygo.Rectangle{X: 1600, Y: 80, Width: 46, Height: 974}, true},
		{mygo.Rectangle{X: 1708, Y: 80, Width: 46, Height: 974}, false}, // 只有 20pt 宽在内建屏上
		{mygo.Rectangle{X: 1828, Y: 100, Width: 46, Height: 974}, false},
		{mygo.Rectangle{X: 2051, Y: 400, Width: 46, Height: 974}, false},
		{mygo.Rectangle{X: 2051, Y: -300, Width: 46, Height: 974}, true}, // 上半截在上方那块屏上
		{mygo.Rectangle{X: 2051, Y: -40, Width: 46, Height: 974}, false}, // 上方那块屏上只有 40pt 高
	} {
		if got := fuseSpineShown(c.slot, screens); got != c.want {
			t.Errorf("槽位 %+v：显示=%v，应为 %v", c.slot, got, c.want)
		}
	}
}

func TestFuseClamp(t *testing.T) {
	in := mygo.Rectangle{X: 0, Y: 33, Width: 1728, Height: 1028}
	for _, c := range []struct{ r, want mygo.Rectangle }{
		{mygo.Rectangle{X: 100, Y: 100, Width: 380, Height: 900}, mygo.Rectangle{X: 100, Y: 100, Width: 380, Height: 900}},
		{mygo.Rectangle{X: 1700, Y: 500, Width: 380, Height: 900}, mygo.Rectangle{X: 1348, Y: 161, Width: 380, Height: 900}},
		{mygo.Rectangle{X: -50, Y: -50, Width: 380, Height: 1200}, mygo.Rectangle{X: 0, Y: 33, Width: 380, Height: 1200}},
	} {
		if got := fuseClamp(c.r, in); got != c.want {
			t.Errorf("fuseClamp(%+v) = %+v，应为 %+v", c.r, got, c.want)
		}
	}
}
