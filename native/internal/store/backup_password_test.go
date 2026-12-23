package store

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

var otherKey = bytes.Repeat([]byte{9}, 32)

// 设了备份密码的备份：本机不用问密码，另一把数据密钥（新电脑、钥匙串重置）凭密码打开，图片也在。
func TestBackupPasswordOpensElsewhere(t *testing.T) {
	src, _ := OpenDir(t.TempDir(), key)
	img, _ := src.SaveImage([]byte("img"))
	_, _, _ = src.Add(Note{Section: SectionInbox, Text: "带走的笔记", ImageFile: img})
	plainPath := filepath.Join(t.TempDir(), "plain.toskr-backup")
	if man, err := src.ExportBackup(plainPath); err != nil || man.Format != backupFormat {
		t.Fatal("没设密码时格式不变，旧版也能打开", man.Format, err)
	}
	if err := src.SetBackupPassword("correct horse"); err != nil || !src.HasBackupPassword() {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "pw.toskr-backup")
	if _, err := src.ExportBackup(path); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(path)
	local, _ := os.ReadFile(filepath.Join(src.Dir(), backupKeyFile))
	if bytes.Contains(raw, []byte("correct horse")) || bytes.Contains(local, []byte("correct horse")) || !Sealed(local) {
		t.Fatal("密码不能明文落盘")
	}
	if _, err := src.InspectBackup(path); err != nil {
		t.Fatal("本机打开不该要密码", err)
	}

	dst, _ := OpenDir(t.TempDir(), otherKey)
	if _, err := dst.InspectBackup(plainPath); !errors.Is(err, ErrBackupOtherMac) {
		t.Fatal("没设密码的备份在别的电脑上应说清楚打不开", err)
	}
	if _, err := dst.InspectBackup(path); !errors.Is(err, ErrBackupPassword) {
		t.Fatal("应要密码", err)
	}
	if _, err := dst.InspectBackupWith(path, "wrong"); !errors.Is(err, ErrBackupWrongPassword) {
		t.Fatal(err)
	}
	p, err := dst.InspectBackupWith(path, "correct horse")
	if err != nil || p.MissingMedia != 0 {
		t.Fatal(p, err)
	}
	if err := dst.ReplaceFromBackup(p, false); err != nil {
		t.Fatal(err)
	}
	if got, err := dst.LoadImage(img); err != nil || string(got) != "img" || dst.Section(SectionInbox)[0].Text != "带走的笔记" {
		t.Fatal("笔记和图片应都带过来", err)
	}

	// 换密码不影响旧备份；不用密码以后回到旧格式。
	_ = src.SetBackupPassword("another one")
	if _, err := dst.InspectBackupWith(path, "correct horse"); err != nil {
		t.Fatal("旧备份仍用旧密码", err)
	}
	_ = src.SetBackupPassword("")
	if man, err := src.ExportBackup(path); err != nil || man.Keys != nil || src.HasBackupPassword() {
		t.Fatal(man, err)
	}
}

// 密码文件坏了：导出要报错，不能悄悄写成没密码的；换数据目录、整库换密钥时密码跟着过去。
func TestBackupPasswordFollowsData(t *testing.T) {
	s, _ := OpenDir(t.TempDir(), key)
	_, _, _ = s.Add(Note{Section: SectionInbox, Text: "x"})
	_ = s.SetBackupPassword("correct horse")
	out := filepath.Join(t.TempDir(), "b.toskr-backup")

	moved := filepath.Join(t.TempDir(), "moved")
	_ = os.MkdirAll(moved, 0o700)
	if _, err := s.CopyTo(moved); err != nil {
		t.Fatal(err)
	}
	rekeyed := filepath.Join(t.TempDir(), "v1")
	if _, err := s.RekeyTo(rekeyed, otherKey); err != nil {
		t.Fatal(err)
	}
	third, _ := OpenDir(t.TempDir(), bytes.Repeat([]byte{7}, 32))
	for dir, k := range map[string][]byte{moved: key, rekeyed: otherKey} {
		x, err := OpenDir(dir, k)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := x.ExportBackup(out); err != nil {
			t.Fatal(err)
		}
		if _, err := third.InspectBackupWith(out, "correct horse"); err != nil {
			t.Fatal("密码应跟着数据走", dir, err)
		}
	}

	_ = os.WriteFile(filepath.Join(s.Dir(), backupKeyFile), []byte("坏了"), 0o600)
	if _, err := s.ExportBackup(out); !errors.Is(err, errBackupKeyLost) {
		t.Fatal("应报错", err)
	}
}

// 整份恢复可以带回自建内容：本机已有的保留，主题和快捷键不动；不勾就和以前一样。
func TestReplaceFromBackupOwnContent(t *testing.T) {
	src, _ := OpenDir(t.TempDir(), key)
	st := src.Settings()
	st.Theme, st.PanelHotkey = "dark", "Ctrl+Alt+R"
	st.PromptGroups = []PromptGroup{{ID: "g1", Name: "组"}}
	st.PromptSnippets = []PromptSnippet{{ID: "p1", Label: "润色", Text: "备份里的"}, {ID: "p2", Label: "翻译"}}
	st.AliasEntities = []AliasEntity{{ID: "a1", OriginalText: "张三", Placeholder: "[人_01]"}, {ID: "a2", OriginalText: "李四", Placeholder: "[人_02]"}}
	st.AliasCategories = []AliasCategory{{Code: "PROJ", Label: "项目"}}
	st.AliasNext = map[string]int{"PERSON": 3}
	st.SecretKeys, st.SecretDefaultKeyID = []SecretKey{{ID: "k1", Label: "共享", Passphrase: "p"}}, "k1"
	st.AIActions = []AIAction{{ID: "act", Label: "总结"}}
	st.FileRules = []FileRule{{Bundle: "com.a", Kind: "text", Section: SectionInbox}}
	st.MessageRules = []MessageRule{{ID: "m1", Name: "关注"}}
	_ = src.SetSettings(st)
	path := filepath.Join(t.TempDir(), "b.toskr-backup")
	if _, err := src.ExportBackup(path); err != nil {
		t.Fatal(err)
	}

	dst, _ := OpenDir(t.TempDir(), key)
	p, err := dst.InspectBackup(path)
	if err != nil || !p.HasOwnContent() || dst.HasOwnContent() {
		t.Fatal(err)
	}
	if err := dst.ReplaceFromBackup(p, false); err != nil || dst.HasOwnContent() {
		t.Fatal("不勾时设置不动", err)
	}
	cur := dst.Settings()
	cur.PromptSnippets = []PromptSnippet{{ID: "p1", Label: "润色", Text: "本机改过的"}}
	cur.AliasEntities = []AliasEntity{{ID: "b1", OriginalText: "王五", Placeholder: "[人_01]"}}
	cur.AliasNext = map[string]int{"PERSON": 2}
	theme, hotkey := cur.Theme, cur.PanelHotkey
	_ = dst.SetSettings(cur)
	if err := dst.ReplaceFromBackup(p, true); err != nil {
		t.Fatal(err)
	}
	got := dst.Settings()
	if got.Theme != theme || got.PanelHotkey != hotkey {
		t.Fatal("主题和快捷键不该变")
	}
	if len(got.PromptSnippets) != 2 || got.PromptSnippets[0].Text != "本机改过的" {
		t.Fatal("本机已有的模板应保留", got.PromptSnippets)
	}
	if len(got.AliasEntities) != 2 || got.AliasEntities[0].OriginalText != "王五" || got.AliasEntities[1].ID != "a2" || got.AliasNext["PERSON"] != 3 {
		t.Fatal("占位符被本机占用的不带，编号取大的", got.AliasEntities, got.AliasNext)
	}
	if len(got.PromptGroups) != 1 || len(got.AliasCategories) != 1 || len(got.SecretKeys) != 1 || got.SecretDefaultKeyID != "k1" ||
		len(got.AIActions) != 1 || len(got.FileRules) != 1 || len(got.MessageRules) != 1 {
		t.Fatal("自建内容没带全", got)
	}
}
