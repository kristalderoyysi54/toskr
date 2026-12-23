package main

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	"github.com/toskr/native/internal/store"
)

// 旧版单独存的默认组合并进列表一次、标着「默认」；取消默认、删掉之后都不再并一次。旧文件留着。
func TestFuseDefaultMerged(t *testing.T) {
	a, tt, h, _ := fuseTestApp(t)
	a.patchSettings(func(s *store.Settings) { s.FuseTourSeen = true })
	fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
	old := testNamedSet("", "Cursor", "Ghostty").Set
	if err := fuseWriteSet(fuseDefaultPath(), old); err != nil {
		t.Fatal(err)
	}
	mine := testNamedSet("默认", "Cursor") // 已经有一份叫「默认」；用途只记在组合里（更早的数据）
	mine.Roles = []string{fuseRoleWork}
	raw, _ := json.Marshal([]*fuseNamedSet{mine})
	if err := os.WriteFile(fuseSetsPath(), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	a.namedSets = nil
	ns := a.fuseRoleSet(fuseRoleDefault)
	if ns == nil || ns.Name != "默认 2" || len(ns.Set.Members) != 2 || a.fuseRoleSet(fuseRoleWork) == nil || a.fuseRoleSet(fuseRoleWork).Name != "默认" {
		t.Fatal("应并进来、换个不重的名字，别的用途不断", fuseNamedNames(a))
	}
	a.namedSets = nil
	if got := fuseNamedNames(a); !slices.Equal(got, []string{"默认", "默认 2"}) {
		t.Fatal("只并一次", got)
	}

	// 融合按钮先打开它。
	tt.Frame()
	if set, _ := a.fuseOpenSet(); set == nil || len(set.Members) != 2 || a.fuseOpenLabel() != "打开「默认 2」" {
		t.Fatal("融合按钮应打开默认那份", a.fuseOpenLabel())
	}
	a.fuseOpenFirst(false)
	if a.fuse == nil || a.fuse.named != "默认 2" || len(a.fuse.slots) != 2 {
		t.Fatal("应打开默认那份的两扇窗口")
	}
	a.fuseExit("测试")

	a.fuseAssignRole(fuseRoleDefault, "")
	a.namedSets = nil
	if a.fuseRoleSet(fuseRoleDefault) != nil || len(a.fuseNamedSets()) != 2 {
		t.Fatal("取消默认后不该再并一次", fuseNamedNames(a))
	}
	a.fuseDeleteNamed("默认 2")
	a.namedSets = nil
	if got := fuseNamedNames(a); !slices.Equal(got, []string{"默认"}) || !fileThere(fuseDefaultPath()) {
		t.Fatal("删掉后不该再并一次，旧文件留着", got)
	}
}

// 组合页：改动写在当前那行上，悬停能更新、还原、设为默认；更新和还原都能撤销。
func TestFuseSetChanged(t *testing.T) {
	a, tt := fuseSetsApp(t)
	h := fuseSys.(*fakeFuseHost)
	a.fuseEnterTarget()
	if !a.fuseSaveNamed("写代码", nil) {
		t.Fatal("没存成")
	}
	at := func() *fuseNamedSet { return a.fuseNamedSets()[a.fuseNamedIndex("写代码")] }
	changed := func() bool { _, c := a.fuseSetNow(at()); return c }
	a.fuseSwitch(a.fuse.slots[0])
	if changed() {
		t.Fatal("换一扇看不算改动")
	}
	fuseAddWin(a, h, 9, 44, "Claude", fuseWinB)
	a.fuseEnterTarget()
	if !changed() {
		t.Fatal("加了一扇应算改动", fuseIDs(a.fuse))
	}

	a.fuseNameOpen(false)
	tt.SetSize(312, 520)
	tt.Frame()
	if !tt.HasText("当前 · 有改动") || !tt.HasText("存了 2 个窗口，现在 3 个") {
		t.Fatal("当前那行应写明改动", tt.Texts())
	}
	flowShot(t, tt, "sets-changed")
	hover := func() {
		t.Helper()
		row, ok := tt.Find("写代码")
		if !ok {
			t.Fatal("没有这一行", tt.Texts())
		}
		tt.Move(row.X+10, row.Y+10)
		tt.Frame()
	}
	hover()
	flowShot(t, tt, "sets-hover")
	mustClick(t, tt, "设为默认，融合按钮先打开它")
	if ns := a.fuseRoleSet(fuseRoleDefault); ns == nil || ns.Name != "写代码" {
		t.Fatal("应设为默认")
	}
	hover()
	mustClick(t, tt, "取消默认")
	if a.fuseRoleSet(fuseRoleDefault) != nil {
		t.Fatal("应取消默认")
	}
	hover()
	mustClick(t, tt, "更新成现在的窗口")
	if changed() || len(at().Set.Members) != 3 || a.hudText != "已更新组合「写代码」" {
		t.Fatal("应存成现在的三扇", len(at().Set.Members), a.hudText)
	}
	a.hudUndo()
	if len(at().Set.Members) != 2 || !changed() {
		t.Fatal("撤销更新应回到存着的两扇")
	}

	tt.Frame()
	hover()
	mustClick(t, tt, "还原成存的样子")
	if f := a.fuse; f == nil || !slices.Equal(fuseIDs(f), []uint32{7, 8}) || changed() || a.hudAct == nil || a.hudText != "已还原「写代码」" {
		t.Fatal("应还原成存着的两扇", a.hudText)
	}
	a.hudActNow()
	if f := a.fuse; f == nil || !slices.Equal(fuseIDs(f), []uint32{7, 8, 9}) || f.named != "写代码" {
		t.Fatal("撤销还原应回到三扇", fuseIDs(a.fuse))
	}

	// 菜单里再选一次同一份 = 还原；没改动时只提示。
	a.fuseOpenNamed(at())
	if !slices.Equal(fuseIDs(a.fuse), []uint32{7, 8}) {
		t.Fatal("再选一次应还原", fuseIDs(a.fuse))
	}
	a.hudText = ""
	a.fuseOpenNamed(at())
	if a.hudText != "已经是这个组合" {
		t.Fatal("没改动时只提示", a.hudText)
	}
}

// 宽度差一两个百分点不算改动，换了顺序、拆了横排算。
func TestFuseSameWindows(t *testing.T) {
	mk := func(share float64, order ...string) *fuseSet {
		s := testNamedSet("", order...).Set
		s.Split = fuseSavedSplit{Left: 0, Right: 1, Ratio: share}
		return &s
	}
	base := mk(.5, "Cursor", "Ghostty")
	moved := mk(.51, "Cursor", "Ghostty")
	moved.Active = 1
	if !base.sameWindows(moved) {
		t.Fatal("取整的误差、当前选中不算")
	}
	if base.sameWindows(mk(.6, "Cursor", "Ghostty")) || base.sameWindows(mk(.5, "Ghostty", "Cursor")) {
		t.Fatal("调了宽度、换了顺序应算改动")
	}
	apart := mk(.5, "Cursor", "Ghostty")
	apart.Split = fuseSavedSplit{}
	if base.sameWindows(apart) {
		t.Fatal("拆了横排应算改动")
	}
}
