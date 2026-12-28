package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// addBox：把数据目录换成临时的，命令写完不等人来收。
func addBox(t *testing.T) string {
	t.Helper()
	home, wait := t.TempDir(), dropWait
	old := dropHome
	dropHome, dropWait = func() string { return home }, 0
	t.Cleanup(func() { dropHome, dropWait = old, wait })
	return home
}

// add 跑一次命令，返回退出码、标准输出和报错。
func add(in string, args ...string) (int, string, string) {
	var out, bad strings.Builder
	code := runAdd(args, strings.NewReader(in), &out, &bad)
	return code, out.String(), bad.String()
}

func dropFiles(t *testing.T) []string {
	t.Helper()
	fs, err := filepath.Glob(filepath.Join(dropDir(), "*"))
	if err != nil {
		t.Fatal(err)
	}
	return fs
}

// 静4：命令写出的文件只有本人能读，内容照原样；输出写明几条几行。
func TestAddWrites(t *testing.T) {
	addBox(t)
	code, out, bad := add("第一行\n第二行 <b>&\n\n", "--title", " 银行回调\n梳理 ", "--from=Claude Code")
	if code != 0 || bad != "" || !strings.Contains(out, "1 条，2 行") {
		t.Fatalf("code=%d out=%q err=%q", code, out, bad)
	}
	fs := dropFiles(t)
	if len(fs) != 1 {
		t.Fatalf("应有一个文件，得到 %v", fs)
	}
	for _, p := range []struct {
		path string
		perm os.FileMode
	}{{dropDir(), 0o700}, {fs[0], 0o600}} {
		fi, err := os.Stat(p.path)
		if err != nil || fi.Mode().Perm() != p.perm {
			t.Fatalf("%s 权限 %v（%v），应为 %v", p.path, fi.Mode().Perm(), err, p.perm)
		}
	}
	d, err := readDrop(fs[0])
	if err != nil || d.Title != "银行回调 梳理" || d.From != "Claude Code" || d.Text != "第一行\n第二行 <b>&" {
		t.Fatalf("%+v %v", d, err)
	}
}

// 静4：写之前先查，报错写明原因和下一步；--dry-run 只说会写什么。
func TestAddRefuses(t *testing.T) {
	home := addBox(t)
	for _, x := range []struct {
		name, in string
		args     []string
		code     int
		want     []string
	}{
		{"没有内容", " \n", nil, 1, []string{"没有收到内容", "< "}},
		{"不是文字", "\xff\xfe\x00", nil, 1, []string{"UTF-8"}},
		{"有空字节", "ab\x00cd", nil, 1, []string{"UTF-8"}},
		{"太大", strings.Repeat("a", dropMax+1), nil, 1, []string{"1 MB", "拆成几条"}},
		{"不认识的参数", "x", []string{"--send"}, 2, []string{"-send", "--title"}},
		{"多余的参数", "x", []string{"notes.md"}, 2, []string{"notes.md", "< "}},
	} {
		code, out, bad := add(x.in, x.args...)
		if code != x.code || out != "" {
			t.Errorf("%s: code=%d out=%q", x.name, code, out)
		}
		for _, w := range x.want {
			if !strings.Contains(bad, w) {
				t.Errorf("%s: 报错里没有 %q：%s", x.name, w, bad)
			}
		}
	}
	if fs := dropFiles(t); len(fs) != 0 {
		t.Fatalf("出错时不该写文件：%v", fs)
	}
	code, out, _ := add("一\n二\n三", "--title", "三行", "--dry-run")
	if code != 0 || !strings.Contains(out, "三行") || !strings.Contains(out, "3 行") || !strings.Contains(out, "没有写入") || len(dropFiles(t)) != 0 {
		t.Fatalf("预演: code=%d out=%q files=%v", code, out, dropFiles(t))
	}
	if code, out, _ = add("", "--help"); code != 0 || !strings.Contains(out, "--dry-run") {
		t.Fatalf("帮助: code=%d out=%q", code, out)
	}

	for i := range dropWaiting {
		if code, _, bad := add(fmt.Sprint("第", i)); code != 0 {
			t.Fatalf("第 %d 条: %s", i, bad)
		}
	}
	if code, _, bad := add("再来一条"); code != 1 || !strings.Contains(bad, "50 条") || len(dropFiles(t)) != dropWaiting {
		t.Fatalf("等着的太多: code=%d err=%q files=%d", code, bad, len(dropFiles(t)))
	}

	_ = os.RemoveAll(home)
	if code, _, bad := add("x"); code != 1 || !strings.Contains(bad, "打开一次") {
		t.Fatalf("还没用过 Toskr: code=%d err=%q", code, bad)
	}
	if _, err := os.Stat(home); err == nil {
		t.Fatal("没用过 Toskr 时不该替它建数据目录")
	}
	_ = os.MkdirAll(home, 0o500) // 沙盒里写不进去
	if code, _, bad := add("x"); code != 1 || !strings.Contains(bad, "沙盒") {
		t.Fatalf("写不进去: code=%d err=%q", code, bad)
	}
}

// 静4：收进收件箱、文件删掉、气泡写来源和标题、能撤销；从头到尾没有往外发东西。
func TestDropTaken(t *testing.T) {
	addBox(t)
	a, _ := testApp(t, "原有的")
	sys := &recSys{}
	a.sys = sys
	add("结论：没有丢单。\n第二行", "--title", "银行回调梳理", "--from", "Claude Code")
	a.takeDrops(a.now())
	n := noteByText(a, "结论：没有丢单。\n第二行")
	if n.Section != store.SectionInbox || n.Title != "银行回调梳理" || n.SourceApp != "命令行 · Claude Code" || n.BundleID != "" {
		t.Fatalf("%+v", n)
	}
	if fs := dropFiles(t); len(fs) != 0 {
		t.Fatalf("收完要删掉：%v", fs)
	}
	if got := hudTitle(a.hudKind, a.hudText, 1); got != "已收进 · Claude Code" || a.hudSub != "银行回调梳理" || a.hudTarget != n.ID {
		t.Fatalf("气泡 %q / %q", got, a.hudSub)
	}
	if len(sys.sent()) != 0 {
		t.Fatalf("不该发送：%v", sys.sent())
	}
	a.undoLast()
	if noteByText(a, n.Text).ID != "" || noteByText(a, "原有的").ID == "" {
		t.Fatal("撤销只去掉收进来的那条")
	}

	// 收进来又改过的，撤销时留着
	add("第二份")
	a.takeDrops(a.now())
	n = noteByText(a, "第二份")
	if n.SourceApp != "命令行" || a.hudText != "已收进 · 命令行" || a.hudSub != "第二份" {
		t.Fatalf("没报名字: %q %q %q", n.SourceApp, a.hudText, a.hudSub)
	}
	_ = a.store.Update(n.ID, "第二份，改过")
	a.undoLast()
	if noteByText(a, "第二份，改过").ID == "" {
		t.Fatal("改过的不该删")
	}

	// 已经有一条一样的
	add("原有的", "--title", "别的标题")
	a.takeDrops(a.now())
	if a.hudKind != "duplicate" || len(dropFiles(t)) != 0 {
		t.Fatalf("重复: kind=%q files=%v", a.hudKind, dropFiles(t))
	}
}

// 静4：Toskr 开着时，命令等到文件被收走才说「已放进收件箱」；没人收就说等下次打开。
func TestAddWaitsForToskr(t *testing.T) {
	addBox(t)
	a, _ := testApp(t)
	if _, out, _ := add("没人来收"); !strings.Contains(out, "等 Toskr 来收") {
		t.Fatalf("没开着: %q", out)
	}
	dropWait = 5 * time.Second
	done := make(chan struct{})
	go func() {
		defer close(done)
		for range 400 { // 第一条已经在那里：等到第二条也收走
			a.takeDrops(time.Now())
			if len(a.store.Notes()) == 2 {
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
	}()
	code, out, bad := add("一\n二\n三")
	<-done
	if code != 0 || out != "已放进收件箱（1 条，3 行）\n" || bad != "" {
		t.Fatalf("code=%d out=%q err=%q", code, out, bad)
	}
}

// 静4：几条一起到只出一个气泡，撤销一次全撤；一分钟最多收 20 条，多的下一分钟再收。
func TestDropBatch(t *testing.T) {
	addBox(t)
	a, _ := testApp(t)
	for i := range dropPerMin + 3 {
		add(fmt.Sprintf("第 %d 份", i), "--from", "Codex")
	}
	now := a.now()
	a.takeDrops(now)
	a.takeDrops(now.Add(30 * time.Second))
	if got := len(a.store.Notes()); got != dropPerMin || len(dropFiles(t)) != 3 {
		t.Fatalf("一分钟内收了 %d 条，还剩 %d 个文件", got, len(dropFiles(t)))
	}
	if a.hudText != fmt.Sprintf("已收进 %d 条", dropPerMin) || a.hudSub != "Codex" {
		t.Fatalf("气泡 %q / %q", a.hudText, a.hudSub)
	}
	if first := a.store.Notes()[len(a.store.Notes())-1]; first.Text != "第 0 份" {
		t.Fatalf("先放的先收，最底下应是第 0 份，得到 %q", first.Text)
	}
	a.undoLast()
	if got := len(a.store.Notes()); got != 0 {
		t.Fatalf("撤销后还剩 %d 条", got)
	}
	a.takeDrops(now.Add(61 * time.Second))
	if got := len(a.store.Notes()); got != 3 || len(dropFiles(t)) != 0 {
		t.Fatalf("下一分钟收了 %d 条，还剩 %d 个文件", got, len(dropFiles(t)))
	}
}

// 静4：不是命令写的（链接、别人能读、太大、格式不对、管道）一律不收，删掉；链接指向的文件不动。
func TestDropRefuses(t *testing.T) {
	home := addBox(t)
	a, _ := testApp(t)
	add("好的一份")
	good := `{"text":"%s"}`
	secret := filepath.Join(home, "别处的文件.json")
	put := func(name, body string, perm os.FileMode) string {
		p := filepath.Join(dropDir(), name)
		if err := errors.Join(os.WriteFile(p, []byte(body), perm), os.Chmod(p, perm)); err != nil {
			t.Fatal(err)
		}
		return p
	}
	if err := errors.Join(os.WriteFile(secret, []byte(fmt.Sprintf(good, "别处")), 0o600), os.Symlink(secret, filepath.Join(dropDir(), "1.json")),
		syscall.Mkfifo(filepath.Join(dropDir(), "2.json"), 0o600)); err != nil {
		t.Fatal(err)
	}
	put("3.json", fmt.Sprintf(good, "谁都能读"), 0o644)
	put("4.json", fmt.Sprintf(good, strings.Repeat("大", dropMax)), 0o600)
	put("5.json", "不是 JSON", 0o600)
	put("6.json", `{"title":"没有正文"}`, 0o600)
	put("7.json", "{\"text\":\"\xff\xfe\"}", 0o600)
	fresh := put(".刚开始写.tmp", "半个", 0o600)
	stale := put(".很久以前.tmp", "半个", 0o600)
	_ = os.Chtimes(stale, time.Now().Add(-time.Hour), time.Now().Add(-time.Hour))
	_ = os.Mkdir(filepath.Join(dropDir(), "8.json"), 0o700)

	a.takeDrops(a.now())
	texts := []string{}
	for _, n := range a.store.Notes() {
		texts = append(texts, n.Text)
	}
	if !slices.Equal(texts, []string{"好的一份"}) {
		t.Fatalf("收了 %q", texts)
	}
	left, _ := os.ReadDir(dropDir())
	names := []string{}
	for _, e := range left {
		names = append(names, e.Name())
	}
	if !slices.Equal(names, []string{filepath.Base(fresh), "8.json"}) {
		t.Fatalf("留下 %q：正在写的和文件夹不动，其余删掉", names)
	}
	if _, err := os.Stat(secret); err != nil {
		t.Fatal("链接指向的文件不该动")
	}
}

// 静4：数据暂时只读时文件留着，能写了再收，也不反复弹提示。
func TestDropWaitsWhenReadOnly(t *testing.T) {
	addBox(t)
	a, _ := testApp(t)
	hits := 0
	a.store.OnError = func(error) { hits++ }
	add("等一等")
	a.store.SetHold(store.ErrDirMissing)
	a.takeDrops(a.now())
	if len(dropFiles(t)) != 1 || len(a.store.Notes()) != 0 || hits != 0 {
		t.Fatalf("files=%v notes=%d 提示=%d", dropFiles(t), len(a.store.Notes()), hits)
	}
	a.store.SetHold(nil)
	a.takeDrops(a.now())
	if len(dropFiles(t)) != 0 || len(a.store.Notes()) != 1 {
		t.Fatal("能写了就收")
	}
}

// 静4：隐身模式不弹气泡，⌘Z 照样能撤；正在截图时先攒着，截完再出。
func TestDropQuietly(t *testing.T) {
	addBox(t)
	a, _ := testApp(t)
	a.patchSettings(func(s *store.Settings) { s.Stealth = true })
	add("隐身时来的", "--from", "Codex")
	a.takeDrops(a.now())
	if a.hudKind != "" || a.hudSub != "" || len(a.store.Notes()) != 1 {
		t.Fatalf("隐身时 kind=%q sub=%q", a.hudKind, a.hudSub)
	}
	a.undoLast()
	if len(a.store.Notes()) != 0 {
		t.Fatal("隐身时也能撤")
	}
	a.patchSettings(func(s *store.Settings) { s.Stealth = false })
	a.hudKind = ""
	a.shot = &shotSession{}
	add("截图时来的一")
	a.takeDrops(a.now())
	add("截图时来的二")
	a.takeDrops(a.now())
	if a.hudKind != "" {
		t.Fatalf("正在截图时弹了 %q", a.hudKind)
	}
	a.shot = nil
	a.raiseDue()
	if a.hudText != "已收进 2 条" {
		t.Fatalf("截完图 %q", a.hudText)
	}
}

// 静4：设置里那段话带着这个应用自己的完整路径，按隐私内容复制；浅深出图。
func TestDropSettingsRow(t *testing.T) {
	a, _ := testApp(t)
	sys := &recSys{}
	a.sys = sys
	say := dropPrompt("/Applications/Toskr Native.app/Contents/MacOS/Toskr Native")
	for _, w := range []string{"'/Applications/Toskr Native.app/Contents/MacOS/Toskr Native' add", "--title", "--from", "--dry-run", "密钥"} {
		if !strings.Contains(say, w) {
			t.Errorf("那段话里没有 %q：\n%s", w, say)
		}
	}
	a.openSettingsState()
	tt := ui.NewTester(a.settingsView, 1040, 1100)
	a.setJump = "AI 智能"
	tt.Frame()
	settled(tt, false)
	mustClick(t, tt, "复制这段话")
	if got := sys.sent(); len(got) != 1 || !strings.Contains(got[0], " add --title") {
		t.Fatalf("复制了 %q", got)
	}
	shotLD(t, a, tt, "drop-settings")
}

// 静4 出图：气泡（一条、几条）和列表里的卡片。
func TestDropShots(t *testing.T) {
	addBox(t)
	a, tt := testApp(t, "原有的一条")
	add("结论：没有丢单，三笔延迟都在对账窗口内补回。\n\n1. 回调超时 3 次\n2. 对账补单 3 笔", "--title", "银行回调超时的排查结论", "--from", "Claude Code")
	a.takeDrops(a.now())
	shotHUD(t, a, "drop-one")
	shotLD(t, a, tt, "drop-card")
	add("甲", "--from", "Codex")
	add("乙", "--from", "Claude Code")
	a.takeDrops(a.now())
	shotHUD(t, a, "drop-many")
}
