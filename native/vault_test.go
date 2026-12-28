package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// vaultBox：选文件夹、确认、打开都换成记录下来的假的。picks 依次作答。
type vaultBox struct {
	picks  []string
	asked  []string // 每次选文件夹时说的「原来那个」
	sure   bool
	sheets []confirmSpec
	opened [][]string
}

func stubVault(t *testing.T, picks ...string) *vaultBox {
	t.Helper()
	b := &vaultBox{picks: picks, sure: true}
	p, c, o := vaultPick, confirmAsk, vaultOpen
	t.Cleanup(func() { vaultPick, confirmAsk, vaultOpen = p, c, o })
	vaultPick = func(missing string) string {
		b.asked = append(b.asked, missing)
		if len(b.picks) == 0 {
			return ""
		}
		out := b.picks[0]
		b.picks = b.picks[1:]
		return out
	}
	confirmAsk = func(s confirmSpec) bool { b.sheets = append(b.sheets, s); return b.sure }
	vaultOpen = func(args ...string) { b.opened = append(b.opened, args) }
	return b
}

func mdFiles(t *testing.T, dir string) []string {
	t.Helper()
	fs, _ := filepath.Glob(filepath.Join(dir, "*"))
	for i := range fs {
		fs[i] = filepath.Base(fs[i])
	}
	return fs
}

// moreMenu 点开批量条「发送 N 张」右边的 ▾，返回菜单各项。
func moreMenu(t *testing.T, tt *ui.Tester) []string {
	t.Helper()
	r, ok := tt.Find("已选 2")
	if !ok {
		t.Fatalf("没有批量条：%v", tt.Texts())
	}
	for x := float32(356); x > r.X+r.W; x -= 4 { // ▾ 在这一条的最右边
		tt.ClickAt(x, r.Y+r.H/2)
		if m := tt.Menu(); slices.Contains(m, "复制为列表") {
			return m
		}
	}
	t.Fatalf("批量条在 %v，右边没有菜单", r)
	return nil
}

// 静5：右键「存进笔记库」——第一次选文件夹并记住，气泡写去处和文件名，「打开」露出那个文件；之后不再问。
func TestVaultFirstTime(t *testing.T) {
	a, tt := testApp(t, "登录 401 结论", "第二条")
	dir := filepath.Join(t.TempDir(), "收件")
	_ = os.Mkdir(dir, 0o755)
	b := stubVault(t, "", dir)
	save := func(text string) {
		tt.Frame()
		if err := tt.RightClick(text); err != nil {
			t.Fatal(err)
		}
		if err := tt.ChooseMenuItem("转换与导出", "存进笔记库"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	save("登录 401 结论")
	if a.hudKind != "" || len(mdFiles(t, dir)) != 0 {
		t.Fatalf("没选文件夹就什么也不做：%q", a.hudKind)
	}
	save("登录 401 结论")
	if a.store.Settings().VaultDir != dir || !slices.Equal(mdFiles(t, dir), []string{"登录 401 结论.md"}) {
		t.Fatalf("dir=%q files=%v", a.store.Settings().VaultDir, mdFiles(t, dir))
	}
	if a.hudText != "已存进「收件」" || a.hudSub != "登录 401 结论.md" || len(b.sheets) != 0 {
		t.Fatalf("气泡 %q / %q，确认 %d 次", a.hudText, a.hudSub, len(b.sheets))
	}
	hud := ui.NewTester(a.hudView, hudW, hudH+28)
	hud.Frame()
	mustClick(t, hud, "打开")
	if want := []string{"-R", filepath.Join(dir, "登录 401 结论.md")}; len(b.opened) != 1 || !slices.Equal(b.opened[0], want) {
		t.Fatalf("打开了 %q", b.opened)
	}
	save("第二条")
	if len(b.asked) != 2 || len(mdFiles(t, dir)) != 2 {
		t.Fatalf("选过就不再问：问了 %d 次", len(b.asked))
	}
	_ = os.RemoveAll(dir) // 文件夹被删了 / 外置盘没接：说明原因，重新选
	save("第二条")
	if len(b.asked) != 3 || b.asked[2] != dir {
		t.Fatalf("文件夹不在了要重新选：%q", b.asked)
	}
}

// 静5：批量条的 ▾ 里排在「检查后发送…」和「导出笔记包…」之间；几张一起存，副行写条数和图片数；在 Obsidian 库里就用它打开。
func TestVaultBatch(t *testing.T) {
	a, tt := testApp(t, "一", "二", "三")
	root := t.TempDir()
	dir := filepath.Join(root, "收件")
	_ = os.MkdirAll(filepath.Join(root, ".obsidian"), 0o755)
	_ = os.Mkdir(dir, 0o755)
	a.patchSettings(func(s *store.Settings) { s.VaultDir = dir })
	b := stubVault(t)
	img, _ := a.store.SaveImage(pngBytes(t, 8, 6))
	n, _, _ := a.store.Add(store.Note{Section: store.SectionInbox, Kind: "image", Title: "错误码 & 说明", Text: "图片 8×6", ImageFile: img, ImageW: 8, ImageH: 6})
	tt.Frame()
	a.chosen.Add(n.ID)
	a.chosen.Add(noteByText(a, "二").ID)
	tt.Frame()
	m := moreMenu(t, tt)
	i := slices.Index(m, "存进笔记库")
	if i < 1 || m[i-1] != "检查后发送…" || m[i+1] != "导出笔记包…" {
		t.Fatalf("位置不对 %s", strings.Join(m, "|"))
	}
	if err := tt.ChooseMenuItem("存进笔记库"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.hudSub != "2 条，1 张图" || len(mdFiles(t, dir)) != 3 {
		t.Fatalf("副行 %q，文件 %v", a.hudSub, mdFiles(t, dir))
	}
	shotHUD(t, a, "vault-hud")
	a.hudActNow()
	if want := "obsidian://open?path="; len(b.opened) != 1 || !strings.HasPrefix(b.opened[0][0], want) || !strings.Contains(b.opened[0][0], "%20%26%20") || strings.Contains(b.opened[0][0], "+") {
		t.Fatalf("打开 %q", b.opened)
	}
}

// 静5：模糊的、带密钥的先确认，写明几条、去哪；不同意就不写。写不进去时说原因，可以换文件夹。
func TestVaultAsksFirst(t *testing.T) {
	a, _ := testApp(t, "普通的", "OPENAI_API_KEY=sk-proj-abcdefghijklmnopqrstuvwxyz0123456789ABCDEFGH", "要模糊的")
	dir := t.TempDir()
	a.patchSettings(func(s *store.Settings) { s.VaultDir = dir })
	_ = a.store.SetBlur(noteByText(a, "要模糊的").ID, true)
	b := stubVault(t)
	b.sure = false
	a.saveToVault(a.store.Notes())
	if len(b.sheets) != 1 || len(mdFiles(t, dir)) != 0 || a.hudKind != "" {
		t.Fatalf("不同意就不写：确认 %d 次，文件 %v", len(b.sheets), mdFiles(t, dir))
	}
	if s := b.sheets[0].String(); !strings.Contains(s, "模糊的：1 条") || !strings.Contains(s, "带密钥的：1 条") || !strings.Contains(s, shortHome(dir)) {
		t.Fatalf("确认窗：\n%s", s)
	}
	b.sure = true
	a.saveToVault(a.store.Notes())
	if len(mdFiles(t, dir)) != 3 {
		t.Fatalf("同意后 %v", mdFiles(t, dir))
	}
	a.saveToVault([]store.Note{noteByText(a, "普通的")})
	if len(b.sheets) != 2 {
		t.Fatal("普通的不用问")
	}
	_ = os.Chmod(dir, 0o500)
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	other := t.TempDir()
	b.picks = []string{other}
	a.saveToVault([]store.Note{noteByText(a, "普通的")})
	if a.hudKind != "warn" || a.hudSub != "没有写这个文件夹的权限" || a.hudActLabel != "换个文件夹" {
		t.Fatalf("写不进去：%q %q %q", a.hudKind, a.hudSub, a.hudActLabel)
	}
	shotHUD(t, a, "vault-hud-failed")
	a.hudActNow()
	if a.store.Settings().VaultDir != other || len(mdFiles(t, other)) != 1 {
		t.Fatalf("换文件夹后接着存：%q %v", a.store.Settings().VaultDir, mdFiles(t, other))
	}
}

// 静5 出图：设置行、确认窗。
func TestVaultShots(t *testing.T) {
	a, _ := testApp(t)
	a.openSettingsState()
	set := ui.NewTester(a.settingsView, 1040, 900)
	a.setJump = "数据与备份"
	set.Frame()
	shotLD(t, a, set, "vault-settings")
	home, _ := os.UserHomeDir()
	a.patchSettings(func(s *store.Settings) { s.VaultDir = filepath.Join(home, "Documents/Obsidian/收件") })
	set.Frame()
	if !set.HasText("~/Documents/Obsidian/收件") || !set.HasText("更改…") {
		t.Fatalf("设置行：%v", set.Texts())
	}
	shotLD(t, a, set, "vault-settings-set")
	cw := &confirmWin{spec: vaultAsk(filepath.Join(home, "Documents/Obsidian/收件"), 1, 2)}
	ask := ui.NewTester(func(c *ui.Context) { confirmView(c, cw) }, confirmW, 260)
	shotLD(t, a, ask, "vault-ask")
}
