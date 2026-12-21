package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

func fuseNamedNames(a *app) []string {
	var out []string
	for _, ns := range a.fuseNamedSets() {
		out = append(out, ns.Name)
	}
	return out
}

// 存、覆盖、改名、删除（可撤销）都落到文件：清掉缓存像重新启动一样从文件读回来。标题只进命名组合，不进上次融合。
func TestFuseNamedSetsFile(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.patchSettings(func(s *store.Settings) { s.FuseTourSeen = true })
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
	a.fuseEnterTarget()
	if !a.fuseSaveNamed("写代码", map[uint32]string{8: "toskr — zsh"}) || a.fuse.named != "写代码" {
		t.Fatal("应存下并记为当前组合")
	}
	a.fuseDetachCur() // 只剩 Cursor
	if !a.fuseSaveNamed("审 PR", nil) || a.fuseSaveNamed("写代码", nil) && len(a.fuseNamedSets()) != 2 {
		t.Fatalf("同名覆盖不新增：%v", fuseNamedNames(a))
	}
	a.namedSets = nil
	if got := fuseNamedNames(a); !slices.Equal(got, []string{"写代码", "审 PR"}) || len(a.fuseNamedSets()[0].Set.Members) != 1 {
		t.Fatalf("覆盖应留在原位置、换成现在的窗口：%v", got)
	}
	if issue := a.fuseRenameNamed("审 PR", "写代码"); issue == "" {
		t.Fatal("改成别的组合的名字应被拦下")
	}
	if issue := a.fuseRenameNamed("审 PR", " 看日志 "); issue != "" {
		t.Fatal(issue)
	}
	a.fuseDeleteNamed("写代码")
	a.namedSets = nil
	if got := fuseNamedNames(a); !slices.Equal(got, []string{"看日志"}) || a.fuse.named != "" || a.hudUndo == nil {
		t.Fatalf("删除后：%v 当前=%q", got, a.fuse.named)
	}
	a.hudUndo()
	a.namedSets = nil
	if got := fuseNamedNames(a); !slices.Equal(got, []string{"写代码", "看日志"}) {
		t.Fatalf("撤销删除应放回原位：%v", got)
	}
	a.fuseExit("测试")
	raw, _ := os.ReadFile(fuseSetsPath())
	last, _ := os.ReadFile(fuseSetPath())
	if !strings.Contains(string(raw), "main.go") || strings.Contains(string(last), "main.go") || strings.Contains(string(raw), "PID") {
		t.Fatalf("标题只记在命名组合里：%s | %s", raw, last)
	}
	a.fuseDeleteNamed("写代码")
	a.fuseDeleteNamed("看日志")
	if _, err := os.Stat(fuseSetsPath()); !os.IsNotExist(err) {
		t.Fatal("删光后删掉文件")
	}
}

// 坏的一项只略过它，不丢整份。
func TestFuseNamedSetsSkipBad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "fusion-sets.json")
	raw := `[{"Name":"好","Set":{"Members":[{"Bundle":"a","App":"A"}]}},{"Name":"","Set":{"Members":[{"Bundle":"a"}]}},{"Name":"空应用","Set":{"Members":[{"Bundle":""}]}},null]`
	if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	if got := fuseReadSets(path); len(got) != 1 || got[0].Name != "好" {
		t.Fatalf("只留好的一项：%v", got)
	}
}

// 同一应用两个窗口：按存时的标题认出各是哪个，直接接入、不弹选窗；标题认不出时退回让用户选。
func TestFuseNamedTitleMatch(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.patchSettings(func(s *store.Settings) { s.FuseTourSeen = true })
	h.wins[7].win.Title = "notes — main.go"
	h.add(macos.Win{ID: 20, PID: 42, App: "Cursor", Bundle: "com.example.cursor", Title: "toskr — app.go", Frame: fuseWinB})
	cursor := fuseMember{"com.example.cursor", "Cursor", ""}
	ns := &fuseNamedSet{Name: "两个编辑器", Titles: []string{"toskr — readme.md", "notes — todo.md"}, Set: fuseSet{Members: []fuseMember{cursor, cursor}, Active: 1}}
	a.fuseOpenNamed(ns)
	f := a.fuse
	if a.batch != nil || f == nil || !slices.Equal(fuseIDs(f), []uint32{20, 7}) || f.cur.ID != 7 || f.named != "两个编辑器" {
		t.Fatalf("应按标题直接接入：batch=%v ids=%v", a.batch != nil, fuseIDs(f))
	}
	a.fuseExit("测试")

	ns.Titles = []string{"别的项目", "别的项目"}
	a.fuseOpenNamed(ns)
	if a.fuse != nil || a.batch == nil || len(a.batch.choices) != 2 {
		t.Fatal("认不出时让用户选这两个窗口")
	}
	a.fuseDismissBatch()

	ns.Titles = []string{"toskr — readme.md", ""} // 认出一个：剩下一个成员一个窗口就是它
	a.fuseOpenNamed(ns)
	if a.batch != nil || a.fuse == nil || !slices.Equal(fuseIDs(a.fuse), []uint32{20, 7}) {
		t.Fatal("认出一个后剩下的一对一应直接接入")
	}
}

// 融合开着时切换：先放回现在的窗口再打开那份；有发送在进行时整个不动。
func TestFuseNamedSwitch(t *testing.T) {
	a, _, h, _ := fuseTestApp(t)
	a.patchSettings(func(s *store.Settings) { s.FuseTourSeen = true })
	fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
	ghostty := &fuseNamedSet{Name: "终端", Set: fuseSet{Members: []fuseMember{{"com.example.ghostty", "Ghostty", ""}}}}
	a.target = macos.FrontApp{PID: 42, BundleID: "com.example.cursor", Name: "Cursor"}
	a.fuseEnterTarget()
	a.deliverBusy = true
	a.fuseOpenNamed(ghostty)
	if a.fuse == nil || !a.fuse.has(7) || a.fuse.has(8) {
		t.Fatal("有发送在进行：不能拆掉现在的融合")
	}
	a.deliverBusy = false
	a.fuseOpenNamed(ghostty)
	if f := a.fuse; f == nil || !slices.Equal(fuseIDs(f), []uint32{8}) || f.named != "终端" || h.wins[7].win.Frame != fuseTestOrigin {
		t.Fatalf("应放回 Cursor、打开终端组合：%v", a.fuse != nil)
	}
	a.hudText = ""
	a.fuseOpenNamed(ghostty)
	if a.hudText == "" || !slices.Equal(fuseIDs(a.fuse), []uint32{8}) {
		t.Fatal("已经是这个组合：只提示")
	}
}

// 从融合选项菜单存为组合、再从菜单打开：走用户点的那条路；浅深色截图目检。
func TestFuseNamedMenuFlow(t *testing.T) {
	a, tt, h, _ := fuseTestApp(t)
	a.patchSettings(func(s *store.Settings) { s.FuseTourSeen = true })
	a.fuseEnterTarget()
	fuseAddWin(a, h, 8, 43, "Ghostty", fuseWinB)
	a.fuseEnterTarget()
	a.fuseSetOpen(true)
	tt.Frame()
	mustClick(t, tt, "融合选项")
	if err := tt.ChooseMenuItem("存为组合…"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.fuseNaming == nil || !tt.HasText("存为组合") {
		t.Fatalf("应打开存为组合页：%v", tt.Texts())
	}
	mustClick(t, tt, "保存组合")
	if !tt.HasText("请输入组合名称") || len(a.fuseNamedSets()) != 0 {
		t.Fatal("空名字应提示、不保存")
	}
	tt.Type("写代码")
	tt.Frame()
	if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
		a.namedSets = []*fuseNamedSet{{Name: "审 PR", Set: fuseSet{Members: []fuseMember{{"com.example.cursor", "Cursor", ""}}}}}
		tt.SetSize(330, 426)
		for _, dark := range []bool{false, true} {
			settled(tt, dark)
			save(t, filepath.Join(dir, "fuse-sets-save-"+map[bool]string{false: "light", true: "dark"}[dark]+".png"), tt.Image())
		}
		tt.SetSize(360, 720)
		settled(tt, false)
		a.namedSets = nil
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if got := fuseNamedNames(a); !slices.Equal(got, []string{"写代码"}) || a.fuseNaming != nil || a.fuse.named != "写代码" {
		t.Fatalf("回车保存并关页：%v", got)
	}
	a.fuseExit("测试")
	tt.Frame()
	mustClick(t, tt, "融合选项")
	if err := tt.ChooseMenuItem("打开组合", "写代码"); err != nil {
		t.Fatalf("没开融合时菜单里应能打开组合：%v", err)
	}
	tt.Frame()
	if f := a.fuse; f == nil || len(f.slots) != 2 || f.named != "写代码" {
		t.Fatal("应打开写代码组合的两个窗口")
	}
	a.fuseExit("测试")
	tt.Frame()
	mustClick(t, tt, "融合选项")
	if err := tt.ChooseMenuItem("打开组合", "管理组合…"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("窗口组合") || !tt.HasText("写代码") {
		t.Fatalf("管理页列出已存的组合：%v", tt.Texts())
	}
	if dir := os.Getenv("TOSKR_SHOT_DIR"); dir != "" {
		tt.SetSize(330, 426)
		for _, dark := range []bool{false, true} {
			settled(tt, dark)
			save(t, filepath.Join(dir, "fuse-sets-manage-"+map[bool]string{false: "light", true: "dark"}[dark]+".png"), tt.Image())
		}
		tt.SetSize(360, 720)
		settled(tt, false)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.fuseNaming != nil {
		t.Fatal("Esc 关掉组合页")
	}
}

// 用途记在组合身上：改名、同名覆盖、重新读文件都不断；一种用途只派一份；删了能撤销，期间派给别人的不抢回来。
func TestFuseNamedRole(t *testing.T) {
	a, _, _, _ := fuseTestApp(t)
	a.patchSettings(func(s *store.Settings) { s.FuseTourSeen = true })
	a.fuseEnterTarget()
	a.fuseSaveNamed("写代码", nil)
	a.fuseSaveNamed("看日志", nil)
	name := func(role string) string {
		a.namedSets = nil
		if s := a.fuseRoleSet(role); s != nil {
			return s.Name
		}
		return ""
	}
	a.fuseAssignRole(fuseRoleWork, "写代码")
	if issue := a.fuseRenameNamed("写代码", "上班"); issue != "" || name(fuseRoleWork) != "上班" {
		t.Fatal("改名不该断开", issue, name(fuseRoleWork))
	}
	a.fuseSaveNamed("上班", nil)
	if name(fuseRoleWork) != "上班" {
		t.Fatal("同名覆盖不该断开")
	}
	a.fuseAssignRole(fuseRoleWork, "看日志")
	if name(fuseRoleWork) != "看日志" || len(a.fuseNamedSets()[0].Roles) != 0 {
		t.Fatal("一种用途只派一份")
	}
	a.fuseDeleteNamed("看日志")
	undo := a.hudUndo
	if name(fuseRoleWork) != "" {
		t.Fatal("删了就没有了")
	}
	a.fuseAssignRole(fuseRoleWork, "上班")
	undo()
	if name(fuseRoleWork) != "上班" || len(a.fuseNamedSets()) != 2 {
		t.Fatal("撤销删除不该抢回用途", fuseNamedNames(a))
	}
	a.fuseAssignRole(fuseRoleWork, "")
	if name(fuseRoleWork) != "" || a.fuseRoleSet("") != nil {
		t.Fatal("应能取消")
	}
	a.fuseAssignRole(fuseRoleWork, "上班")
	a.fuseAssignRole(fuseRoleFlow, "上班")
	if name(fuseRoleWork) != "上班" || name(fuseRoleFlow) != "上班" {
		t.Fatal("一份组合应能兼任两种用途", name(fuseRoleWork), name(fuseRoleFlow))
	}
	a.fuseAssignRole(fuseRoleFlow, "看日志")
	if name(fuseRoleWork) != "上班" || name(fuseRoleFlow) != "看日志" {
		t.Fatal("改派一种用途不该动另一种", name(fuseRoleWork), name(fuseRoleFlow))
	}
}

// 旧版应用不认识用途，重写 fusion-sets.json 时会丢掉它：用途另存一份，绑定不断。改名、删除、取消都同步；只有组合里记着的（旧数据）接过来。
func TestFuseRolesFile(t *testing.T) {
	a, _, _, _ := fuseTestApp(t)
	a.patchSettings(func(s *store.Settings) { s.FuseTourSeen = true })
	a.fuseEnterTarget()
	a.fuseSaveNamed("上班", nil)
	a.fuseSaveNamed("写代码", nil)
	if fileThere(fuseRolesPath()) {
		t.Fatal("没派过用途时不用这份文件")
	}
	a.fuseAssignRole(fuseRoleWork, "上班")
	a.fuseAssignRole(fuseRoleFlow, "上班")
	reload := func() (work, flow string) {
		a.namedSets = nil
		name := func(role string) string {
			if s := a.fuseRoleSet(role); s != nil {
				return s.Name
			}
			return ""
		}
		return name(fuseRoleWork), name(fuseRoleFlow)
	}
	oldApp := func(edit func([]map[string]any) []map[string]any) { // 旧版读进来再写回去：不认识的字段没了
		t.Helper()
		raw, err := os.ReadFile(fuseSetsPath())
		var sets []map[string]any
		if err != nil || json.Unmarshal(raw, &sets) != nil {
			t.Fatal(err)
		}
		for _, s := range sets {
			delete(s, "Roles")
		}
		raw, _ = json.Marshal(edit(sets))
		if err := os.WriteFile(fuseSetsPath(), raw, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	same := func(s []map[string]any) []map[string]any { return s }
	oldApp(same)
	if w, f := reload(); w != "上班" || f != "上班" {
		t.Fatal("旧版重写后绑定应还在", w, f)
	}
	if issue := a.fuseRenameNamed("上班", "工位"); issue != "" {
		t.Fatal(issue)
	}
	a.fuseAssignRole(fuseRoleFlow, "写代码")
	oldApp(same)
	if w, f := reload(); w != "工位" || f != "写代码" {
		t.Fatal("改名、改派后旧版再重写，绑定应还在", w, f)
	}
	a.fuseDeleteNamed("工位")
	undo := a.hudUndo
	oldApp(same)
	if w, f := reload(); w != "" || f != "写代码" {
		t.Fatal("删掉的不该还绑着", w, f)
	}
	undo()
	oldApp(same)
	if w, _ := reload(); w != "工位" {
		t.Fatal("撤销删除应连用途一起回来", w)
	}
	oldApp(func(s []map[string]any) []map[string]any { return s[1:] }) // 在旧版里删掉了「工位」
	if w, f := reload(); w != "" || f != "写代码" {
		t.Fatal("组合没了就当没派", w, f)
	}
	a.fuseAssignRole(fuseRoleFlow, "")
	if w, f := reload(); w != "" || f != "" || fileThere(fuseRolesPath()) {
		t.Fatal("取消后不该再有", w, f)
	}

	a.fuseAssignRole(fuseRoleWork, "写代码") // 只有组合里记着用途（还没有单独那份）
	_ = os.Remove(fuseRolesPath())
	if w, _ := reload(); w != "写代码" || !fileThere(fuseRolesPath()) {
		t.Fatal("应接过来并补上单独那份", w)
	}
	_ = os.WriteFile(fuseRolesPath(), []byte("{坏的"), 0o600)
	if w, _ := reload(); w != "写代码" {
		t.Fatal("单独那份坏了就照组合里的", w)
	}

	_ = os.Mkdir(fuseSetsPath()+".tmp", 0o700) // 组合写不成：两份都不变
	if a.fuseAssignRole(fuseRoleWork, "") || a.hudKind != "warn" {
		t.Fatal("没写成要说")
	}
	if w, _ := reload(); w != "写代码" {
		t.Fatal("没写成就不该改用途", w)
	}
}
