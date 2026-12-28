package store

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

var histAt = time.Date(2026, 12, 25, 14, 2, 0, 0, time.Local)

// edit：换掉正文并存下原来的，同详情窗结束编辑。
func edit(t *testing.T, s *Store, id, text, why string, now time.Time) {
	t.Helper()
	before, ok := s.Note(id)
	if !ok {
		t.Fatal("没有这张卡")
	}
	if err := errors.Join(s.Update(id, text), s.KeepVersion(id, before, why, now)); err != nil {
		t.Fatal(err)
	}
}

func shown(vs []Version) (out []string) {
	for _, v := range vs {
		out = append(out, v.Why+":"+v.Note.Text)
	}
	return
}

func wantHistory(t *testing.T, s *Store, id string, now time.Time, want ...string) []Version {
	t.Helper()
	vs := s.History(id, now)
	if got := shown(vs); !slices.Equal(got, want) {
		t.Fatalf("版本 %q，应为 %q", got, want)
	}
	return vs
}

func historyFiles(dir string) []string {
	fs, _ := filepath.Glob(filepath.Join(dir, historyDir, "*"))
	return fs
}

// 改一次存一份：从新到旧是现在、上一版、最早那一版，各带自己的时间和来由。落盘的是密文，文件名看不出是哪张卡。
func TestHistoryKeepsVersions(t *testing.T) {
	s, dir := open(t)
	n, _, _ := s.Add(Note{Section: SectionInbox, Title: "标题", Text: "第一版"})
	wantHistory(t, s, n.ID, histAt)
	edit(t, s, n.ID, "第二版", WhyEdit, histAt)
	edit(t, s, n.ID, "第三版", WhyAI, histAt.Add(time.Hour))
	now := histAt.Add(2 * time.Hour)
	vs := wantHistory(t, s, n.ID, now, "ai:第三版", "edit:第二版", ":第一版")
	if vs[2].Note.Title != "标题" || !vs[2].At.Equal(n.CreatedAt) || !vs[1].At.Equal(histAt) || !vs[0].At.Equal(histAt.Add(time.Hour)) {
		t.Fatalf("时间和标题 %+v", vs)
	}
	fs := historyFiles(dir)
	if len(fs) != 1 || strings.Contains(fs[0], n.ID) {
		t.Fatal("一张卡一个文件，文件名不带编号", fs)
	}
	raw, _ := os.ReadFile(fs[0])
	if _, err := Open(key, PurposeData, raw); !Sealed(raw) || bytes.Contains(raw, []byte("第一版")) || err == nil {
		t.Fatal("应加密，且用途和数据文件分开")
	}
	_ = s.Flush()
	re, _ := OpenDir(dir, key)
	wantHistory(t, re, n.ID, now, "ai:第三版", "edit:第二版", ":第一版")
}

// 撤销之后退回那一版，不多出来；编辑中先存过一次，结束时再存不重复；没存版本的改动，下一次存时一起留下。
func TestHistorySettles(t *testing.T) {
	s, _ := open(t)
	n, _, _ := s.Add(Note{Section: SectionInbox, Text: "甲"})
	edit(t, s, n.ID, "乙", WhyEdit, histAt)
	s.RestoreContent(n) // 点了撤销
	wantHistory(t, s, n.ID, histAt)

	_ = s.Update(n.ID, "乙的一半") // 编辑中自动保存
	_ = s.KeepVersion(n.ID, n, WhyEdit, histAt)
	first := s.History(n.ID, histAt)[1].ID
	_ = s.Update(n.ID, "乙")
	_ = s.KeepVersion(n.ID, n, WhyEdit, histAt)
	if vs := wantHistory(t, s, n.ID, histAt, "edit:乙", ":甲"); vs[1].ID != first {
		t.Fatal("同一版编号不能变：界面正停在这一版上")
	}

	_ = s.Update(n.ID, "乙，处理过")
	wantHistory(t, s, n.ID, histAt, "other:乙，处理过", ":甲")
	edit(t, s, n.ID, "丙", WhyEdit, histAt)
	wantHistory(t, s, n.ID, histAt, "edit:丙", "other:乙，处理过", ":甲")

	_ = s.SetTags(n.ID, []string{"标签"}) // 标签不算内容
	if err := s.KeepVersion(n.ID, mustNote(t, s, n.ID), WhyEdit, histAt); err != nil {
		t.Fatal(err)
	}
	wantHistory(t, s, n.ID, histAt, "edit:丙", "other:乙，处理过", ":甲")
}

func mustNote(t *testing.T, s *Store, id string) Note {
	t.Helper()
	n, ok := s.Note(id)
	if !ok {
		t.Fatal("没有这张卡", id)
	}
	return n
}

// 每张最多 10 份，被换掉满 30 天的不再列出，整理时从盘上清掉。
func TestHistoryLimits(t *testing.T) {
	s, dir := open(t)
	n, _, _ := s.Add(Note{Section: SectionInbox, Text: "0"})
	for i := 1; i <= 12; i++ {
		edit(t, s, n.ID, fmt.Sprint(i), WhyEdit, histAt.Add(time.Duration(i)*time.Hour))
	}
	vs := s.History(n.ID, histAt.Add(13*time.Hour))
	if len(vs) != HistoryMax+1 || vs[0].Note.Text != "12" || vs[HistoryMax].Note.Text != "2" {
		t.Fatalf("%q", shown(vs))
	}
	late := histAt.Add(HistoryKeep + 11*time.Hour) // 前 11 次换掉的都满 30 天了
	wantHistory(t, s, n.ID, late, "edit:12", "edit:11")
	if s.PruneHistory(late); len(historyFiles(dir)) != 1 {
		t.Fatal("还剩一份，文件要留着")
	}
	if s.PruneHistory(late.Add(time.Hour)); len(historyFiles(dir)) != 0 {
		t.Fatal("都过期了，文件应删掉")
	}
}

// 剪贴、秘文、图片卡不记；只读时不写。
func TestHistoryOnlyNotes(t *testing.T) {
	s, dir := open(t)
	for _, n := range []Note{{Section: SectionClipboard, Text: "剪贴"}, {Section: SectionInbox, Kind: "secret", Text: "秘文"}, {Section: SectionInbox, Kind: "image", ImageFile: "x", Text: "图"}} {
		n, _, _ = s.Add(n)
		edit(t, s, n.ID, "改过", WhyEdit, histAt)
	}
	n, _, _ := s.Add(Note{Section: SectionInbox, Text: "笔记"})
	before := mustNote(t, s, n.ID)
	_ = s.Update(n.ID, "改过的笔记")
	s.SetHold(ErrDirMissing)
	if err := s.KeepVersion(n.ID, before, WhyEdit, histAt); !errors.Is(err, ErrDirMissing) {
		t.Fatal("只读时应拒绝", err)
	}
	if fs := historyFiles(dir); len(fs) != 0 {
		t.Fatal(fs)
	}
}

// 恢复把标题、正文、图片一起换回去，换掉的那份也留着；撤销后像没恢复过。
func TestHistoryRestore(t *testing.T) {
	s, _ := open(t)
	img, _ := s.SaveImage([]byte("图"))
	n, _, _ := s.Add(Note{Section: SectionInbox, Title: "旧标题", Text: "前\n[图片]\n后", Tags: []string{"留着"},
		Blocks: []ContentBlock{{Type: "text", Text: "前"}, {Type: "image", File: img}, {Type: "text", Text: "后"}}})
	before := mustNote(t, s, n.ID)
	_, _ = s.SetBlocks(n.ID, []ContentBlock{{Type: "text", Text: "只剩字"}})
	_ = s.SetTitle(n.ID, "新标题")
	_ = s.KeepVersion(n.ID, before, WhyEdit, histAt)
	vs := s.History(n.ID, histAt)
	if len(vs) != 2 {
		t.Fatalf("%q", shown(vs))
	}
	if _, err := s.RestoreVersion(n.ID, "没有这一版", histAt); err == nil {
		t.Fatal("找不到这一版应报错")
	}
	prev, err := s.RestoreVersion(n.ID, vs[1].ID, histAt.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	got := mustNote(t, s, n.ID)
	if got.Title != "旧标题" || got.Text != before.Text || !slices.Equal(got.Blocks, before.Blocks) || !slices.Equal(got.Tags, []string{"留着"}) {
		t.Fatalf("%+v", got)
	}
	after := wantHistory(t, s, n.ID, histAt.Add(time.Minute), "restore:"+before.Text, "edit:只剩字", ":"+before.Text)
	if after[1].Note.Title != "新标题" {
		t.Fatal("换掉的标题也要留着")
	}
	if err := s.PutContent(n.ID, prev); err != nil {
		t.Fatal(err)
	}
	if got := mustNote(t, s, n.ID); got.Title != "新标题" || got.Text != "只剩字" {
		t.Fatalf("撤销 %+v", got)
	}
	wantHistory(t, s, n.ID, histAt.Add(time.Minute), "edit:只剩字", ":"+before.Text)
}

// 合并出来的卡接着最上面那张的记录往下记；撤销合并后，原来那张的记录还在。
func TestHistoryMerge(t *testing.T) {
	s, _ := open(t)
	low, _, _ := s.Add(Note{Section: SectionInbox, Text: "下面"})
	top, _, _ := s.Add(Note{Section: SectionInbox, Text: "上面 0"})
	edit(t, s, top.ID, "上面", WhyEdit, histAt)
	merged, was, ok := s.Merge([]string{top.ID, low.ID}, "\n\n", false)
	if !ok {
		t.Fatal("没合并成")
	}
	if err := s.KeepVersion(merged.ID, was[0], WhyMerge, histAt.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	wantHistory(t, s, merged.ID, histAt.Add(time.Minute), "merge:下面\n\n上面", "edit:上面", ":上面 0")
	_ = s.Unmerge(merged, was)
	wantHistory(t, s, top.ID, histAt.Add(time.Minute), "edit:上面", ":上面 0")
}

// 删进「最近删除」时留着，清除时一起删；卡已经不在的，满一天清掉。单独清掉一张的版本可以放回来。
func TestHistoryGoesWithCard(t *testing.T) {
	s, dir := open(t)
	n, _, _ := s.Add(Note{Section: SectionInbox, Text: "甲"})
	edit(t, s, n.ID, "乙", WhyEdit, histAt)
	undo := s.ClearHistory(n.ID)
	if wantHistory(t, s, n.ID, histAt); len(historyFiles(dir)) != 0 {
		t.Fatal("清掉后不该还有文件")
	}
	undo()
	wantHistory(t, s, n.ID, histAt, "edit:乙", ":甲")

	gone, _, _ := s.Delete(n.ID)
	s.Trash([]Note{gone}, histAt)
	old := histAt.Add(-48 * time.Hour)
	_ = os.Chtimes(historyFiles(dir)[0], old, old)
	if s.PruneHistory(histAt); len(historyFiles(dir)) != 1 {
		t.Fatal("还能恢复的卡，版本要留着")
	}
	_, _ = s.Untrash(n.ID)
	wantHistory(t, s, n.ID, histAt, "edit:乙", ":甲")
	gone, _, _ = s.Delete(n.ID)
	s.Trash([]Note{gone}, histAt)
	if s.PurgeTrash([]string{n.ID}, histAt); len(historyFiles(dir)) != 0 {
		t.Fatal("清除卡片时版本要一起删")
	}

	n, _, _ = s.Add(Note{Section: SectionInbox, Text: "丙"})
	edit(t, s, n.ID, "丁", WhyEdit, histAt)
	_, _, _ = s.Delete(n.ID) // 没进最近删除
	f := historyFiles(dir)[0]
	_ = os.Chtimes(f, histAt, histAt)
	if s.PruneHistory(histAt.Add(23 * time.Hour)); len(historyFiles(dir)) != 1 {
		t.Fatal("刚没了的先留着，可能要撤销")
	}
	if s.PruneHistory(histAt.Add(24 * time.Hour)); len(historyFiles(dir)) != 0 {
		t.Fatal("卡已经不在了，应清掉")
	}
}

// 以前的版本里用到的图片不回收，也不算多余；这一版清掉后才回收。
func TestHistoryHoldsImages(t *testing.T) {
	s, dir := open(t)
	img, _ := s.SaveImage([]byte("图"))
	n, _, _ := s.Add(Note{Section: SectionInbox, Text: "前", Blocks: []ContentBlock{{Type: "text", Text: "前"}, {Type: "image", File: img}}})
	before := mustNote(t, s, n.ID)
	_, _ = s.SetBlocks(n.ID, []ContentBlock{{Type: "text", Text: "没图了"}})
	_ = s.KeepVersion(n.ID, before, WhyEdit, time.Now())
	old := time.Now().AddDate(0, 0, -3)
	_ = os.Chtimes(filepath.Join(dir, "media", img), old, old)
	if s.GCMedia() != 0 || s.CheckHealth().OrphanMedia != 0 {
		t.Fatal("以前的版本还要用这张图")
	}
	s.ClearHistory(n.ID)
	if s.GCMedia() != 1 {
		t.Fatal("没人用了，应回收")
	}
}

// 换数据目录、换密钥、并入另一份、导出再导入，都带着以前的版本和里面的图片；备份里不带已删除的卡的。
func TestHistoryTravels(t *testing.T) {
	s, _ := open(t)
	img, _ := s.SaveImage([]byte("旧图"))
	n, _, _ := s.Add(Note{Section: SectionInbox, Text: "甲", Blocks: []ContentBlock{{Type: "text", Text: "甲"}, {Type: "image", File: img}}})
	before := mustNote(t, s, n.ID)
	_, _ = s.SetBlocks(n.ID, []ContentBlock{{Type: "text", Text: "乙"}})
	now := time.Now()
	_ = s.KeepVersion(n.ID, before, WhyEdit, now)
	bin, _, _ := s.Add(Note{Section: SectionInbox, Text: "删掉的"})
	edit(t, s, bin.ID, "删掉的，改过", WhyEdit, now)
	gone, _, _ := s.Delete(bin.ID)
	s.Trash([]Note{gone}, now)
	_ = s.Flush()

	check := func(name string, x *Store) {
		t.Helper()
		vs := x.History(n.ID, now)
		if got := shown(vs); !slices.Equal(got, []string{"edit:乙", ":" + before.Text}) {
			t.Fatalf("%s：版本没带过去 %q", name, got)
		}
		if raw, err := x.LoadImage(img); err != nil || string(raw) != "旧图" {
			t.Fatalf("%s：旧版本里的图没带过去 %v", name, err)
		}
	}
	other := bytes.Repeat([]byte{9}, 32)

	to := t.TempDir()
	if _, err := s.CopyTo(to); err != nil {
		t.Fatal(err)
	}
	x, _ := OpenDir(to, key)
	check("换目录", x)

	to = filepath.Join(t.TempDir(), "v1")
	if _, err := s.RekeyTo(to, other); err != nil {
		t.Fatal(err)
	}
	x, _ = OpenDir(to, other)
	check("换密钥", x)

	to = t.TempDir()
	x, _ = OpenDir(to, other)
	_, _, _ = x.Add(Note{Section: SectionInbox, Text: "原来就有"})
	_ = x.Flush()
	if _, err := s.MergeInto(to, other, true); err != nil {
		t.Fatal(err)
	}
	x, _ = OpenDir(to, other)
	check("并入", x)

	_ = s.SetBackupPassword("correct horse")
	bak := filepath.Join(t.TempDir(), "b.toskr-backup")
	if _, err := s.ExportBackup(bak); err != nil {
		t.Fatal(err)
	}
	x, _ = OpenDir(t.TempDir(), other)
	p, err := x.InspectBackupWith(bak, "correct horse")
	if err != nil {
		t.Fatal(err)
	}
	if len(p.hist) != 1 {
		t.Fatalf("备份里只该有 1 张卡的版本，有 %d", len(p.hist))
	}
	if _, err := x.ImportBackup(p); err != nil {
		t.Fatal(err)
	}
	check("导入备份", x)

	edit(t, x, n.ID, "本机后来改的", WhyEdit, now)
	if _, err := x.ImportBackup(p); err != nil { // 本机已有的卡以本机为准
		t.Fatal(err)
	}
	wantHistory(t, x, n.ID, now, "edit:本机后来改的", "edit:乙", ":"+before.Text)

	x, _ = OpenDir(t.TempDir(), other)
	if err := x.ReplaceFromBackup(p, false); err != nil {
		t.Fatal(err)
	}
	check("整份恢复", x)

	dir, _, _ := brokenDir(t)
	if err := os.MkdirAll(filepath.Join(dir, historyDir), 0o700); err != nil {
		t.Fatal(err)
	}
	stray := filepath.Join(historyDir, historyName("别的卡"))
	_ = os.WriteFile(filepath.Join(dir, stray), []byte("旧密钥的"), 0o600)
	away, err := RescueFromBackup(dir, other, p, true, rescueAt)
	if err != nil {
		t.Fatal(err)
	}
	x, _ = OpenDir(dir, other)
	check("重建", x)
	if _, err := os.Stat(filepath.Join(away, stray)); err != nil {
		t.Fatal("旧密钥的版本应和旧数据放在一起", err)
	}
}

// 解不开的文件不挡后面的：重新开始记。一时读不到的不能当成没有，否则会盖掉原来的。
func TestHistoryBadFile(t *testing.T) {
	s, dir := open(t)
	n, _, _ := s.Add(Note{Section: SectionInbox, Text: "甲"})
	edit(t, s, n.ID, "乙", WhyEdit, histAt)
	f := historyFiles(dir)[0]
	_ = os.WriteFile(f, []byte("坏了"), 0o600)
	wantHistory(t, s, n.ID, histAt)
	edit(t, s, n.ID, "丙", WhyEdit, histAt)
	wantHistory(t, s, n.ID, histAt, "edit:丙", ":乙")

	_ = os.Chmod(f, 0)
	defer os.Chmod(f, 0o600)
	before := mustNote(t, s, n.ID)
	_ = s.Update(n.ID, "丁")
	if s.KeepVersion(n.ID, before, WhyEdit, histAt) == nil {
		t.Fatal("读不到时应报错，不写")
	}
	if s.GCMedia() != 0 {
		t.Fatal("弄不清要哪些图，这一轮不回收")
	}
	_ = os.Chmod(f, 0o600)
	wantHistory(t, s, n.ID, histAt, "other:丁", ":乙")
}
