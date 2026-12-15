package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/store"
)

func TestFuseMarkerToolbar(t *testing.T) {
	for _, dark := range []bool{false, true} {
		a, _, now := fuseToolsFixture(t)
		f := a.fuse
		f.frame = mygo.Rectangle{X: -730, Y: 40, Width: 620, Height: 360}
		f.stage = fuseRectOf(fuseOnScreen(f.frame, fuseStage(f.frame.Width, f.frame.Height)))
		f.see(f.stage)
		a.fuseSetOpen(false)
		base := f.inputRegions()
		rule := store.FusionRule{Kind: fuseArea, Pattern: "FAIL", Area: store.FusionRect{X: .12, Y: .35, W: .7, H: .13}}
		r := fuseActivate(t, a, rule, nil)
		r.primed = true
		rule.Area.Y = .72
		other := fuseActivate(t, a, rule, nil)
		other.primed = true
		view := ui.NewTester(func(c *ui.Context) {
			k := tok(c)
			ui.Box(c).Absolute().Fill().Background(k.card)
			text(c, "Alma  /  Herdr", 14, 20, 550, k.muted).Absolute().Top(35).Left(85)
			text(c, "$ go test ./...", 14, 20, 450, k.fg).Font(fontMono).Absolute().Left(145).Top(136)
			text(c, "BUILD  108   ·   running", 14, 20, 450, k.fg).Font(fontMono).Absolute().Left(145).Top(268)
			ui.Box(c).Absolute().Fill().Children(func() { a.fuseFrameView(c) })
		}, 620, 360)
		settled(view, dark)
		var pt mygo.Point
		fuseCursor = func() mygo.Point { return pt }
		tick := func() { *now = now.Add(100 * time.Millisecond); a.fuseMarkerTick(f); view.Frame() }
		hover := func() {
			view.Frame()
			if len(f.tools.markerHits) != 2 {
				t.Fatal(view.Texts())
			}
			tag := f.tools.markerHits[0]
			pt = mygo.Point{X: f.frame.X + tag.x + 10, Y: f.frame.Y + tag.y + 9}
			tick()
			tick()
			if !slices.Equal(f.inputRegions(), base) {
				t.Fatal("悬停尚未到时")
			}
			tick()
			bar := f.tools.hover.bar
			if !fuseInside(bar, f.markFrame()) || bar.Width < 1 || len(f.inputRegions()) != len(base)+1 || !slices.Contains(f.inputRegions(), bar) || f.open {
				t.Fatal("按钮区或右栏错误", bar, view.Texts())
			}
			view.Move(float32(bar.X+90), float32(bar.Y+10))
			pt.X = f.frame.X + bar.X + 90
			tick()
		}
		shot := func(name string) {
			if d := os.Getenv("TOSKR_SHOT_DIR"); d != "" {
				save(t, filepath.Join(d, name+"-"+map[bool]string{true: "dark", false: "light"}[dark]+".png"), view.Image())
			}
		}
		hover()
		shot("toolbar")
		pt = mygo.Point{}
		tick()
		if !slices.Equal(f.inputRegions(), base) || view.HasText("编辑") {
			t.Fatal("移开未恢复穿透")
		}
		hover()
		toolsClick(t, view, "暂停")
		if f.tools.runs[r.rule.ID] != nil || f.tools.runs[other.rule.ID] != other || f.open {
			t.Fatal("暂停了错误规则")
		}
		hover()
		shot("resume")
		toolsClick(t, view, "范围")
		if q := f.tools.picking; q == nil || q.pausedID != r.rule.ID {
			t.Fatal("暂停后未能调范围")
		} else {
			q.box.X += 10
		}
		toolsClick(t, view, "使用范围")
		if f.open || f.tools.runs[r.rule.ID] != nil || f.cur.pausedRules[r.rule.ID].rule.Area.X <= r.rule.Area.X || !slices.Equal(base, f.inputRegions()) {
			t.Fatal("调整后误启动或未收起")
		}
		hover()
		toolsClick(t, view, "恢复")
		if f.tools.runs[r.rule.ID] == nil || f.open {
			t.Fatal("恢复失败")
		}
		hover()
		toolsClick(t, view, "范围")
		toolsClick(t, view, "取消框选")
		if f.open || f.tools.picking != nil {
			t.Fatal("取消时展开了右栏")
		}
		hover()
		toolsClick(t, view, "编辑")
		if !f.open || !f.tools.visible || f.tools.edit == nil || f.tools.edit.ID != r.rule.ID {
			t.Fatal("编辑入口错误")
		}
		a.fuseSetOpen(false)
		tick()
		tick()
		tick()
		if !slices.Equal(base, f.inputRegions()) {
			t.Fatal("已有草稿时再次拦截")
		}
	}
}
