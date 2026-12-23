package store

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// 删掉的笔记留 7 天能恢复；剪贴记录不进；恢复、撤销都会从名单去掉；图片跟着留到清除；备份里不带。
func TestTrash(t *testing.T) {
	s, dir := open(t)
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, time.Local)
	img, err := s.SaveImage([]byte("图"))
	if err != nil {
		t.Fatal(err)
	}
	sec := s.AddSection("项目")
	add := func(n Note) Note { n, _, _ = s.Add(n); return n }
	pic := add(Note{Section: sec, Text: "图片", Kind: "image", ImageFile: img})
	txt := add(Note{Section: SectionInbox, Text: "删掉的字"})
	clip := add(Note{Section: SectionClipboard, Text: "剪贴"})
	var gone []Note
	for _, id := range []string{pic.ID, txt.ID, clip.ID} {
		n, _, _ := s.Delete(id)
		gone = append(gone, n)
	}
	s.Trash(gone, now)
	if got := s.Trashed(); len(got) != 2 || got[0].ID != txt.ID || len(s.Notes()) != 0 {
		t.Fatalf("%+v", got)
	}
	old := now.AddDate(0, 0, -3)
	_ = os.Chtimes(filepath.Join(dir, "media", img), old, old)
	if s.GCMedia() != 0 {
		t.Fatal("还在最近删除里，图不该被回收")
	}
	bak := filepath.Join(t.TempDir(), "x.toskr-backup")
	if _, err := s.ExportBackup(bak); err != nil {
		t.Fatal(err)
	}
	p, err := s.InspectBackup(bak)
	if err != nil || len(p.snap.Trash) != 0 {
		t.Fatal("备份不该带删掉的卡")
	}
	_ = s.Flush()
	if re, err := OpenDir(dir, s.key); err != nil || len(re.Trashed()) != 2 {
		t.Fatal("重开后还在", err)
	}

	_, _ = s.DeleteSection(sec)
	if n, ok := s.Untrash(pic.ID); !ok || n.Section != SectionInbox || !n.DeletedAt.IsZero() || len(s.Trashed()) != 1 {
		t.Fatalf("分组没了放进收件箱 %+v", n)
	}
	_ = s.Restore(gone[1], 0)
	if len(s.Trashed()) != 0 {
		t.Fatal("撤销后不该还在名单里")
	}
	n, _, _ := s.Delete(pic.ID)
	s.Trash([]Note{n}, now)
	if s.PurgeTrash(nil, now.Add(TrashKeep-time.Second)) != 0 || s.PurgeTrash(nil, now.Add(TrashKeep)) != 1 {
		t.Fatal("满 7 天才清")
	}
	if s.GCMedia() != 1 {
		t.Fatal("清除后图片可以回收")
	}
}
