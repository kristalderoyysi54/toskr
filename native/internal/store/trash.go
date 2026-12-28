package store

import (
	"slices"
	"time"
)

// 最近删除：用户删掉的笔记另放一份名单，留 7 天，可以恢复。不在 s.notes 里，读笔记的地方不用管它。
// 剪贴记录和秘文不进：删它们多半就是不想留。

const TrashKeep = 7 * 24 * time.Hour

// Trash 把刚删掉的笔记记进「最近删除」。
func (s *Store) Trash(notes []Note, now time.Time) {
	_ = s.mutate(func() bool {
		n := len(s.trash)
		for _, x := range notes {
			if x.Section == SectionClipboard || x.Kind == "secret" || s.index(x.ID) >= 0 {
				continue
			}
			x.DeletedAt = now
			s.trash = append(s.trash, x)
		}
		return len(s.trash) > n
	})
}

// Trashed：最近删除，最后删的在前。
func (s *Store) Trashed() []Note {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := slices.Clone(s.trash)
	slices.Reverse(out)
	return out
}

// untrash：已经放回列表的从「最近删除」里去掉（撤销、恢复、导入都会放回）。
func (s *Store) untrash() {
	s.trash = slices.DeleteFunc(s.trash, func(n Note) bool { return s.index(n.ID) >= 0 })
	for i := range s.notes {
		s.notes[i].DeletedAt = time.Time{}
	}
}

// Untrash 把卡恢复到原来分组的顶部；原分组没了就放进收件箱。
func (s *Store) Untrash(id string) (n Note, ok bool) {
	_ = s.mutate(func() bool {
		i := slices.IndexFunc(s.trash, func(n Note) bool { return n.ID == id })
		if i < 0 {
			return false
		}
		n, ok = s.trash[i], true
		n.DeletedAt = time.Time{}
		if !slices.ContainsFunc(s.sections, func(x Section) bool { return x.ID == n.Section }) {
			n.Section = SectionInbox
		}
		s.notes = slices.Insert(s.notes, 0, n)
		s.untrash()
		return true
	})
	return n, ok
}

// PurgeTrash 立即清除这几张（ids 为空则只清到期的），返回清掉几张。以前的版本一起删，图片由 GCMedia 回收。
func (s *Store) PurgeTrash(ids []string, now time.Time) int {
	var gone []string
	_ = s.mutate(func() bool {
		s.trash = slices.DeleteFunc(s.trash, func(x Note) bool {
			if !slices.Contains(ids, x.ID) && now.Sub(x.DeletedAt) < TrashKeep {
				return false
			}
			gone = append(gone, x.ID)
			return true
		})
		return len(gone) > 0
	})
	s.dropHistory(gone)
	return len(gone)
}
