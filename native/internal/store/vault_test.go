package store

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func vaultFiles(t *testing.T, dir string) []string {
	t.Helper()
	es, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range es {
		out = append(out, e.Name())
	}
	return out
}

func readAll(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// 静5：一张卡一个 .md，开头写时间、来源、标签，正文原样；同名加序号，不碰已有的文件。
func TestSaveToVault(t *testing.T) {
	s, _ := OpenDir(t.TempDir(), bytes.Repeat([]byte{1}, 32))
	dir := t.TempDir()
	at := time.Date(2026, 12, 25, 18, 20, 0, 0, time.Local)
	mine := filepath.Join(dir, "登录 401 结论.md")
	if err := os.WriteFile(mine, []byte("我自己写的"), 0o644); err != nil {
		t.Fatal(err)
	}
	body := "# 结论\n\n- 令牌过期\n- 见 `auth.go`\n"
	paths, imgs, err := s.SaveToVault(dir, []Note{
		{Title: "登录 401 结论", Text: body, SourceApp: "Claude", SourceURL: `https://a.com/?q=1&b="2"`, Tags: []string{"登录", "两个 词"}, CreatedAt: at},
		{Text: "func main() {}\n", CodeLang: "go", CreatedAt: at},
	})
	if err != nil || imgs != 0 {
		t.Fatal(imgs, err)
	}
	if want := []string{filepath.Join(dir, "登录 401 结论 2.md"), filepath.Join(dir, "func main() {}.md")}; !slices.Equal(paths, want) {
		t.Fatalf("写到了 %q", paths)
	}
	if readAll(t, mine) != "我自己写的" {
		t.Fatal("已有的文件不能动")
	}
	want := "---\ncreated: 2026-12-25T18:20:00\nsource: \"Claude\"\nurl: \"https://a.com/?q=1&b=\\\"2\\\"\"\ntags:\n  - \"登录\"\n  - \"两个-词\"\n---\n\n" + body
	if got := readAll(t, paths[0]); got != want {
		t.Fatalf("内容不对：\n%s\n应为\n%s", got, want)
	}
	if got := readAll(t, paths[1]); !strings.HasSuffix(got, "---\n\n```go\nfunc main() {}\n```\n") {
		t.Fatalf("代码卡：\n%s", got)
	}
}

// 静5：图片取出原图放在旁边，正文按位置引用；附件里的图也带上；几张图各有编号。
func TestSaveToVaultImages(t *testing.T) {
	s, _ := OpenDir(t.TempDir(), bytes.Repeat([]byte{1}, 32))
	one, _ := s.SaveImage([]byte("第一张的原始字节"))
	two, _ := s.SaveImage([]byte("第二张"))
	at := time.Date(2026, 12, 25, 18, 20, 0, 0, time.Local)
	dir := t.TempDir()
	paths, imgs, err := s.SaveToVault(dir, []Note{
		{Title: "错误码", Blocks: []ContentBlock{{Type: "text", Text: "前"}, {Type: "image", File: one, Alt: "对照表"}, {Type: "text", Text: "后"}}, CreatedAt: at},
		{Kind: "image", Text: "图片 30×20", ImageFile: one, Attachments: []string{two}, CreatedAt: at},
		{Kind: "image", Text: "图片 30×20", ImageFile: one, CreatedAt: at},
	})
	if err != nil || imgs != 4 {
		t.Fatal(imgs, err)
	}
	want := []string{"图片 2026-12-25 18.20 2.md", "图片 2026-12-25 18.20 2.png", "图片 2026-12-25 18.20-1.png", "图片 2026-12-25 18.20-2.png", "图片 2026-12-25 18.20.md", "错误码.md", "错误码.png"}
	got := vaultFiles(t, dir)
	slices.Sort(want)
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Fatalf("得到 %q\n应为 %q", got, want)
	}
	if readAll(t, filepath.Join(dir, "错误码.png")) != "第一张的原始字节" {
		t.Fatal("要写原图")
	}
	if got := readAll(t, paths[0]); !strings.HasSuffix(got, "\n前\n\n![对照表](%E9%94%99%E8%AF%AF%E7%A0%81.png)\n\n后\n") {
		t.Fatalf("图文次序：\n%s", got)
	}
}

// 静5：有一张图取不出来，整批都不写；剪贴历史和秘文不收。
func TestSaveToVaultAllOrNothing(t *testing.T) {
	s, _ := OpenDir(t.TempDir(), bytes.Repeat([]byte{1}, 32))
	dir := t.TempDir()
	gone := strings.Repeat("a", 32) + ".png"
	for name, ns := range map[string][]Note{
		"缺图": {{Text: "好的"}, {Kind: "image", ImageFile: gone}},
		"剪贴": {{Text: "好的"}, {Text: "复制过的", Section: SectionClipboard}},
		"秘文": {{Text: "好的"}, {Text: "x", Kind: "secret"}},
	} {
		if _, _, err := s.SaveToVault(dir, ns); err == nil {
			t.Errorf("%s：应报错", name)
		}
		if fs := vaultFiles(t, dir); len(fs) != 0 {
			t.Errorf("%s：不该留下 %q", name, fs)
		}
	}
	if _, _, err := s.SaveToVault(filepath.Join(dir, "没有这个文件夹"), []Note{{Text: "x"}}); err == nil {
		t.Fatal("文件夹不在应报错")
	}
	// 写到一半失败：第二张写不进去时，第一张也撤掉
	old := vaultWrite
	t.Cleanup(func() { vaultWrite = old })
	n := 0
	vaultWrite = func(path string, data []byte) error {
		if n++; n == 3 {
			return os.ErrPermission
		}
		return old(path, data)
	}
	img, _ := s.SaveImage([]byte("图"))
	if _, _, err := s.SaveToVault(dir, []Note{{Text: "一"}, {Kind: "image", Title: "二", ImageFile: img}}); err == nil || len(vaultFiles(t, dir)) != 0 {
		t.Fatalf("err=%v 留下 %q", err, vaultFiles(t, dir))
	}
}

// 静5：标题里不能进文件名的字符去掉；太长截短，原标题写在开头。
func TestVaultName(t *testing.T) {
	at := time.Date(2026, 12, 25, 18, 20, 0, 0, time.Local)
	for _, x := range []struct {
		n    Note
		want string
	}{
		{Note{Title: `a/b: c*?"<>|#[[x]]^`}, "a b c x"},
		{Note{Title: "..隐藏. "}, "隐藏"},
		{Note{Text: "## 小标题\n正文"}, "小标题"},
		{Note{Text: "- 第一项\n- 第二项"}, "第一项"},
		{Note{Text: "https://a.com/b?c=1", Kind: "link", LinkTitle: "网页标题"}, "网页标题"},
		{Note{Text: "???"}, "笔记 2026-12-25 18.20"},
		{Note{Kind: "image", Text: "截图 30×20"}, "截图 2026-12-25 18.20"},
		{Note{Title: strings.Repeat("长", 80)}, strings.Repeat("长", 60)},
	} {
		x.n.CreatedAt = at
		if got := vaultName(x.n); got != x.want {
			t.Errorf("%+v → %q，应为 %q", x.n, got, x.want)
		}
	}
	s, _ := OpenDir(t.TempDir(), bytes.Repeat([]byte{1}, 32))
	dir := t.TempDir()
	paths, _, err := s.SaveToVault(dir, []Note{{Title: "a/b", Text: "x", CreatedAt: at}})
	if err != nil || !strings.Contains(readAll(t, paths[0]), "\ntitle: \"a/b\"\n") {
		t.Fatalf("名字和标题不一样时要写原标题 %v", err)
	}
}
