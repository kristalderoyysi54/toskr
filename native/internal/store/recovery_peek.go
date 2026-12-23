package store

import (
	"encoding/json"
	"os"
	"strings"
)

// RecoveryInfo：恢复到某个恢复点会怎样——那份有多少内容，和现在比哪些会回来、哪些会消失。
type RecoveryInfo struct {
	Notes, Clips, Tasks int // 那份里的条数（笔记不含剪贴板记录）
	Back, Gone          int // 笔记和任务：恢复后会回来 / 会消失的条数
	Changed             int // 两边都有、内容不同：会退回当时的内容
	BackTop, GoneTop    []RecoveryItem
}

// RecoveryItem 是列给用户看的一条。
type RecoveryItem struct {
	Note *Note // 空 = 任务
	Task string
}

const recoveryTop = 5

// PeekRecoveryPoint 解开一个恢复点，和当前数据比（只读）。
func (s *Store) PeekRecoveryPoint(path string) (info RecoveryInfo, err error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return info, err
	}
	plain, err := openRecovery(s.key, raw)
	if err != nil {
		return info, err
	}
	var sn snapshot
	if err := json.Unmarshal(plain, &sn); err != nil {
		return info, ErrCorrupt
	}
	now := map[string]string{} // 「n」+ 笔记 ID / 「t」+ 任务 ID → 内容
	for _, n := range s.Notes() {
		if n.Section != SectionClipboard {
			now["n"+n.ID] = n.Title + "\x00" + n.Text
		}
	}
	for _, t := range s.Tasks() {
		now["t"+t.ID] = t.Text
	}
	then := map[string]bool{}
	see := func(key, content string, it func() RecoveryItem) {
		then[key] = true
		cur, ok := now[key]
		switch {
		case !ok:
			if info.Back++; len(info.BackTop) < recoveryTop {
				info.BackTop = append(info.BackTop, it())
			}
		case cur != content:
			info.Changed++
		}
	}
	for _, n := range sn.Notes {
		if n.Section == SectionClipboard {
			info.Clips++
			continue
		}
		info.Notes++
		see("n"+n.ID, n.Title+"\x00"+n.Text, func() RecoveryItem { return RecoveryItem{Note: &n} })
	}
	info.Tasks = len(sn.Tasks)
	for _, t := range sn.Tasks {
		see("t"+t.ID, t.Text, func() RecoveryItem { return RecoveryItem{Task: t.Text} })
	}
	gone := func(key string, it func() RecoveryItem) {
		if !then[key] {
			if info.Gone++; len(info.GoneTop) < recoveryTop {
				info.GoneTop = append(info.GoneTop, it())
			}
		}
	}
	for _, n := range s.Notes() {
		if n.Section != SectionClipboard {
			gone("n"+n.ID, func() RecoveryItem { return RecoveryItem{Note: &n} })
		}
	}
	for _, t := range s.Tasks() {
		gone("t"+t.ID, func() RecoveryItem { return RecoveryItem{Task: strings.TrimSpace(t.Text)} })
	}
	return info, nil
}
