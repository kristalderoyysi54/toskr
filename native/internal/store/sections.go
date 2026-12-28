package store

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/toskr/native/internal/codehl"
)

// Section 是笔记分组。inbox / clipboard 为系统分组（ID 稳定，不可删）。
type Section struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Color         string `json:"color,omitempty"`
	Collapsed     bool   `json:"collapsed,omitempty"`
	KeepAfterSend bool   `json:"keepAfterSend,omitempty"` // 发送后不标记完成（提示词库等）
	Sort          string `json:"sort,omitempty"`          // 组内未完成卡的顺序："" 手动 | SortSent 发送最多 | SortRecent 最近发送
	SortBySent    bool   `json:"sortBySent,omitempty"`    // 旧字段（11-12 迭代版短暂使用）：加载时并入 Sort
	Blur          bool   `json:"blur,omitempty"`          // 默认模糊：组内卡片一律按模糊显示（卡片自己的设置不变，移出该组即恢复）
}

const TaskInbox = "task-inbox"

// 分组排序方式（Section.Sort）。同值时保持手动顺序。
const (
	SortSent   = "sent"   // 发送次数从多到少
	SortRecent = "recent" // 上次发送时间从近到远，没发过的排后
)

func (s *Store) ensureDefaults() {
	s.mu.Lock()
	defer s.mu.Unlock()
	has := func(list []Section, id string) bool {
		return slices.ContainsFunc(list, func(x Section) bool { return x.ID == id })
	}
	if !has(s.sections, SectionInbox) {
		s.sections = slices.Insert(s.sections, 0, Section{ID: SectionInbox, Name: "收件箱"})
	}
	if !has(s.sections, SectionClipboard) {
		s.sections = append(s.sections, Section{ID: SectionClipboard, Name: "剪贴板"})
	}
	if !has(s.taskSections, TaskInbox) {
		s.taskSections = slices.Insert(s.taskSections, 0, Section{ID: TaskInbox, Name: "收集箱"})
	}
	for i := range s.sections {
		if s.sections[i].SortBySent {
			s.sections[i].Sort, s.sections[i].SortBySent = SortSent, false
		}
	}
	if !s.sendCounted {
		s.backfillSendCounts()
		s.sendCounted = true // 随下一次落盘写进数据文件；落盘前重开会再回填一次，结果相同
	}
}

// backfillSendCounts：加发送次数字段之前的数据只回填一次——按发送历史（最近 200 轮）补上次数为 0 的卡。
// 只做一次是为了让「清零发送次数」持久：否则下次启动又会按历史补回来。
func (s *Store) backfillSendCounts() {
	counts := map[string]int{}
	for _, d := range s.deliveries {
		if d.Status == "sent" {
			for _, id := range d.SourceIDs {
				counts[id]++
			}
		}
	}
	for i := range s.notes {
		if s.notes[i].SendCount == 0 {
			s.notes[i].SendCount = counts[s.notes[i].ID]
		}
	}
}

func IsSystemSection(id string) bool { return id == SectionInbox || id == SectionClipboard }

func (s *Store) Sections() []Section {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.sections)
}

// AddSection 新建分组（放在剪贴板之前），返回 ID。
func (s *Store) AddSection(name string) string {
	id, _ := s.AddSectionForApp(name, "")
	return id
}

// AddSectionForApp 在同一次变更中新建笔记分组，并在指定应用时绑定它。
func (s *Store) AddSectionForApp(name, bundle string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", nil
	}
	var id string
	err := s.mutate(func() bool {
		id = "sec-" + newID()
		at := slices.IndexFunc(s.sections, func(x Section) bool { return x.ID == SectionClipboard })
		if at < 0 {
			at = len(s.sections)
		}
		s.sections = slices.Insert(s.sections, at, Section{ID: id, Name: name})
		if bundle != "" {
			s.setFusionFolderLocked(bundle, id)
		}
		return true
	})
	return id, err
}

// SetFusionFolder 用空 ID 解除当前应用的绑定。
func (s *Store) SetFusionFolder(bundle, id string) error {
	return s.mutate(func() bool {
		s.setFusionFolderLocked(bundle, id)
		return true
	})
}

func (s *Store) setFusionFolderLocked(bundle, id string) {
	folders := maps.Clone(s.settings.FusionFolders)
	if id == "" {
		delete(folders, bundle)
	} else {
		if folders == nil {
			folders = make(map[string]string)
		}
		folders[bundle] = id
	}
	s.settings.FusionFolders = folders
}

func (s *Store) UpdateSection(sec Section) error {
	return s.mutate(func() bool {
		i := slices.IndexFunc(s.sections, func(x Section) bool { return x.ID == sec.ID })
		if i < 0 || strings.TrimSpace(sec.Name) == "" {
			return false
		}
		s.sections[i] = sec
		return true
	})
}

// DeleteSection 删除自定义分组，组内笔记移回收件箱（不丢数据）；分组设了默认模糊时把模糊写到每张卡上，免得变成明文。
// 返回撤销用的函数：分组回到原位，还在收件箱里的卡各回原组。
func (s *Store) DeleteSection(id string) (undo func(), ok bool) {
	if IsSystemSection(id) {
		return nil, false
	}
	var sec Section
	var pos int
	moved := map[string]bool{} // 卡片 → 模糊是不是这次加上的
	_ = s.mutate(func() bool {
		pos = slices.IndexFunc(s.sections, func(x Section) bool { return x.ID == id })
		if pos < 0 {
			return false
		}
		sec = s.sections[pos]
		s.sections = slices.Delete(s.sections, pos, pos+1)
		for k := range s.notes {
			if n := &s.notes[k]; n.Section == id {
				moved[n.ID] = sec.Blur && !n.Blur
				n.Section, n.Blur = SectionInbox, n.Blur || sec.Blur
			}
		}
		for k := range s.trash {
			if n := &s.trash[k]; n.Section == id {
				n.Blur = n.Blur || sec.Blur
			}
		}
		ok = true
		return true
	})
	if !ok {
		return nil, false
	}
	return func() {
		_ = s.mutate(func() bool {
			if slices.ContainsFunc(s.sections, func(x Section) bool { return x.ID == id }) {
				return false
			}
			s.sections = slices.Insert(s.sections, min(pos, len(s.sections)), sec)
			for k := range s.notes {
				n := &s.notes[k]
				if blurred, in := moved[n.ID]; in && n.Section == SectionInbox {
					n.Section, n.Blur = id, n.Blur && !blurred
				}
			}
			return true
		})
	}, true
}

func (s *Store) MoveSection(id string, delta int) error {
	return s.mutate(func() bool {
		i := slices.IndexFunc(s.sections, func(x Section) bool { return x.ID == id })
		j := i + delta
		// 剪贴板分组在笔记页不可见：相邻交换跳过它，否则「上移/下移」看不出变化（同 Tauri moveSection）
		for j >= 0 && j < len(s.sections) && s.sections[j].ID == SectionClipboard {
			j += delta
		}
		if i < 0 || j < 0 || j >= len(s.sections) {
			return false
		}
		s.sections[i], s.sections[j] = s.sections[j], s.sections[i]
		return true
	})
}

// ReorderSection 把 activeID 移到 overID 的位置（同 Tauri reorderSections / dnd-kit arrayMove）。
func (s *Store) ReorderSection(activeID, overID string) error {
	return s.mutate(func() bool {
		i := slices.IndexFunc(s.sections, func(x Section) bool { return x.ID == activeID })
		j := slices.IndexFunc(s.sections, func(x Section) bool { return x.ID == overID })
		if i < 0 || j < 0 || i == j {
			return false
		}
		sec := s.sections[i]
		s.sections = slices.Insert(slices.Delete(s.sections, i, i+1), j, sec)
		return true
	})
}

func (s *Store) section(id string) (Section, bool) {
	i := slices.IndexFunc(s.sections, func(x Section) bool { return x.ID == id })
	if i < 0 {
		return Section{}, false
	}
	return s.sections[i], true
}

// SetDone 切换完成态。
func (s *Store) SetDone(id string, done bool) error {
	return s.mutate(func() bool {
		i := s.index(id)
		if i < 0 || s.notes[i].Done == done {
			return false
		}
		s.notes[i].Done = done
		return true
	})
}

// ClearDone 清理分组内已完成项，返回被清掉的项（供撤销）。
func (s *Store) ClearDone(section string) []Note {
	var removed []Note
	_ = s.mutate(func() bool {
		s.notes = slices.DeleteFunc(s.notes, func(n Note) bool {
			if n.Section == section && n.Done {
				removed = append(removed, n)
				return true
			}
			return false
		})
		return len(removed) > 0
	})
	return removed
}

// RestoreMany 把撤销的若干项放回分组顶部（保持原相对顺序）。
func (s *Store) RestoreMany(notes []Note) error {
	return s.mutate(func() bool {
		var add []Note
		for _, n := range notes {
			if s.index(n.ID) < 0 {
				add = append(add, n)
			}
		}
		s.notes = slices.Concat(add, s.notes)
		s.untrash()
		return len(add) > 0
	})
}

// mergedContent 同 Tauri mergeNotes 的内容合成：sources 按捕获先后（列表底→顶）；各卡内容块保持原序拼接，
// 图片卡的自动占位文字剔除，有文字的来源之间空一行；标签合并去重。纯图片合并为图片卡，正文为「图片 N 张」。
func mergedContent(sources []Note, sep string) Note {
	var parts [][]ContentBlock
	textSources, lastText := 0, -1
	var tags []string
	var alts map[string]string
	for i, n := range sources {
		caption := strings.TrimSpace(n.Text)
		keepText := n.Kind != "image" || (caption != "" && !imagePlaceholder.MatchString(caption))
		var bs []ContentBlock
		if n.Blocks != nil {
			for _, b := range n.Blocks {
				if keepText || b.Type == "image" {
					bs = append(bs, b)
				}
			}
		} else {
			if keepText && n.Text != "" {
				bs = append(bs, ContentBlock{Type: "text", Text: n.Text})
			}
			for _, b := range n.ContentBlocks() {
				if b.Type == "image" {
					bs = append(bs, b)
				}
			}
		}
		if slices.ContainsFunc(bs, func(b ContentBlock) bool { return b.Type != "image" }) {
			textSources++
			lastText = i
		}
		parts = append(parts, bs)
		for _, t := range n.Tags {
			if !slices.Contains(tags, t) {
				tags = append(tags, t)
			}
		}
		for f, alt := range n.ImageAlts { // 图片说明随图带进合并卡
			if alts == nil {
				alts = map[string]string{}
			}
			if _, ok := alts[f]; !ok {
				alts[f] = alt
			}
		}
	}
	var blocks []ContentBlock
	for i, bs := range parts {
		blocks = append(blocks, bs...)
		if i != lastText && lastText >= 0 && slices.ContainsFunc(bs, func(b ContentBlock) bool { return b.Type != "image" }) {
			blocks = append(blocks, ContentBlock{Type: "text", Text: sep})
		}
	}
	var out Note
	out.Tags, out.ImageAlts = tags, alts
	var imgs []ContentBlock
	for _, b := range blocks {
		if b.Type == "image" && b.File != "" && !slices.ContainsFunc(imgs, func(x ContentBlock) bool { return x.File == b.File }) {
			imgs = append(imgs, b)
		}
	}
	if len(imgs) > 0 {
		out.ImageFile, out.ImageW, out.ImageH = imgs[0].File, imgs[0].Width, imgs[0].Height
		for _, b := range imgs[1:] {
			out.Attachments = append(out.Attachments, b.File)
		}
	}
	if textSources == 0 { // 纯图片：图片卡 + 占位正文（图片由主图 / 附件投影，不另写块）
		out.Kind, out.Text = "image", fmt.Sprintf("图片 %d 张", len(imgs))
		return out
	}
	out.Text = TextFromBlocks(blocks)
	if len(imgs) > 0 {
		out.Blocks = blocks // 图文混排：块是权威顺序
	}
	out.CodeLang = codehl.Detect(out.Text)
	return out
}

// Merge 同 Tauri mergeNotes 笔记分支：合并卡留在最上面那张的位置与身份（新 ID），其余卡消费掉；
// 内容按列表底→顶（捕获先后）合成，asGiven 时按 ids 的先后；图片一并带上。originals 按存储顺序，供 Unmerge 原样放回。
func (s *Store) Merge(ids []string, sep string, asGiven bool) (Note, []Note, bool) {
	var merged Note
	var originals []Note
	ok := false
	_ = s.mutate(func() bool {
		if len(ids) < 2 {
			return false
		}
		pick := map[string]bool{}
		for _, id := range ids {
			pick[id] = true
		}
		first := -1
		for i, n := range s.notes {
			if pick[n.ID] {
				if first < 0 {
					first = i
				}
				originals = append(originals, n)
			}
		}
		if len(originals) < 2 {
			originals = nil
			return false
		}
		src := mergeOrder(slices.Clone(originals), ids, asGiven)
		c := mergedContent(src, sep)
		merged = originals[0]
		merged.ID, merged.Done, merged.HTML, merged.UpdatedAt = newID(), false, "", time.Now()
		merged.Text, merged.Kind, merged.Blocks, merged.CodeLang, merged.Tags = c.Text, c.Kind, c.Blocks, c.CodeLang, c.Tags
		merged.ImageFile, merged.ImageW, merged.ImageH, merged.Attachments, merged.ImageAlts = c.ImageFile, c.ImageW, c.ImageH, c.Attachments, c.ImageAlts
		merged.URL, merged.LinkTitle, merged.LinkIcon = "", "", ""
		merged.MergedFrom = len(src)
		s.notes[first] = merged
		drop := map[string]bool{}
		for _, o := range originals[1:] {
			drop[o.ID] = true
		}
		s.notes = slices.DeleteFunc(s.notes, func(n Note) bool { return drop[n.ID] })
		ok = true
		return true
	})
	return merged, originals, ok
}

// MergeDomainsMixed：剪贴卡与笔记混选（同 Tauri mergeDomainsMixed，两种合并语义不能混用）。
func MergeDomainsMixed(notes []Note) bool {
	clips := 0
	for _, n := range notes {
		if n.Section == SectionClipboard {
			clips++
		}
	}
	return clips > 0 && clips < len(notes)
}

// mergeOrder：合成的先后。src 是存储顺序；asGiven 时按 ids，否则反过来（列表底→顶 = 捕获先后）。
func mergeOrder(src []Note, ids []string, asGiven bool) []Note {
	if asGiven {
		slices.SortStableFunc(src, func(x, y Note) int { return slices.Index(ids, x.ID) - slices.Index(ids, y.ID) })
	} else {
		slices.Reverse(src)
	}
	return src
}

// MergeClipsAsNew：剪贴板域是历史记录，合并不消费原卡——拼成一张新组合卡置顶（同 Tauri mergeNotes 剪贴分支），先后同 Merge。
func (s *Store) MergeClipsAsNew(ids []string, sep string, asGiven bool) (Note, bool) {
	var combo Note
	ok := false
	_ = s.mutate(func() bool {
		pick := map[string]bool{}
		for _, id := range ids {
			pick[id] = true
		}
		var src []Note
		for _, n := range s.notes {
			if pick[n.ID] {
				if n.Section != SectionClipboard {
					return false
				}
				src = append(src, n)
			}
		}
		if len(src) < 2 {
			return false
		}
		c := mergedContent(mergeOrder(src, ids, asGiven), sep) // 图片一并带上；纯图片合成组合图卡（同 Tauri）
		combo = Note{ID: newID(), Section: SectionClipboard, Text: c.Text, Kind: c.Kind, Blocks: c.Blocks, CodeLang: c.CodeLang, Tags: c.Tags,
			ImageFile: c.ImageFile, ImageW: c.ImageW, ImageH: c.ImageH, Attachments: c.Attachments, ImageAlts: c.ImageAlts, CreatedAt: time.Now(), MergedFrom: len(src)}
		s.notes = slices.Concat([]Note{combo}, s.notes)
		ok = true
		return true
	})
	return combo, ok
}

// Unmerge 撤销合并：删掉合并项并放回原项。
func (s *Store) Unmerge(merged Note, originals []Note) error {
	return s.mutate(func() bool {
		i := s.index(merged.ID)
		if i < 0 {
			return false
		}
		s.notes = slices.Concat(s.notes[:i], originals, s.notes[i+1:])
		return true
	})
}

// MoveToAt 把 id 移到 section 的第 pos 位（跨组拖拽；pos 超出则放到组尾）。
func (s *Store) MoveToAt(id, section string, pos int) error {
	return s.mutate(func() bool {
		i := s.index(id)
		if i < 0 {
			return false
		}
		n := s.notes[i]
		n.Section = section
		s.notes = slices.Delete(s.notes, i, i+1)
		var idx []int
		for k, o := range s.notes {
			if o.Section == section {
				idx = append(idx, k)
			}
		}
		at := 0
		switch {
		case pos >= 0 && pos < len(idx):
			at = idx[pos]
		case len(idx) > 0:
			at = idx[len(idx)-1] + 1
		}
		s.notes = slices.Insert(s.notes, at, n)
		return true
	})
}

// PruneClipboard 清理超过 days 天的未保留剪贴板项，返回清掉的数量。
func (s *Store) PruneClipboard(days int, perApp map[string]int, now func() int64) int {
	if days <= 0 && len(perApp) == 0 {
		return 0
	}
	removed := 0
	_ = s.mutate(func() bool {
		saved := map[string]bool{} // 已收下且内容页那份还在的剪贴卡：不清理（那份被删了就照常清理）
		for _, n := range s.notes {
			if n.SavedTo != "" && s.index(n.SavedTo) >= 0 {
				saved[n.ID] = true
			}
		}
		s.notes = slices.DeleteFunc(s.notes, func(n Note) bool {
			limit, ok := perApp[ClipSourceKey(n)] // 来源单独设定优先，其余跟随全局（全局永久时只清有单独设定的来源）
			if !ok {
				limit = days
			}
			if limit > 0 && n.Section == SectionClipboard && !n.Kept && !saved[n.ID] && n.CreatedAt.Unix() < now()-int64(limit)*86400 {
				removed++
				return true
			}
			return false
		})
		return removed > 0
	})
	return removed
}

// ClipSourceKey 同 Tauri clipSourceKey：bundle id 优先，其次应用名。
func ClipSourceKey(n Note) string {
	if n.BundleID != "" {
		return n.BundleID
	}
	return n.SourceApp
}

// SetCreatedAt 改写创建时间（数据导入与视觉对照测试用）。
func (s *Store) SetCreatedAt(id string, at time.Time) error {
	return s.mutate(func() bool {
		i := s.index(id)
		if i < 0 {
			return false
		}
		s.notes[i].CreatedAt = at
		return true
	})
}

// BumpClip：重复复制 = 再次使用（同 Tauri addClipNote duplicate）——刷新时间与来源，卡片已由 Add 提到最前。
func (s *Store) BumpClip(id string, at time.Time, app, bundle, srcURL, srcTitle string) error {
	return s.mutate(func() bool {
		i := s.index(id)
		if i < 0 {
			return false
		}
		n := &s.notes[i]
		n.CreatedAt = at
		if app != "" {
			n.SourceApp, n.BundleID = app, bundle
			n.SourceURL, n.SourceTitle = srcURL, srcTitle // 出处跟着最近一次复制走
		}
		return true
	})
}

// MoveNoteBefore 把笔记移到 beforeID 之前（可跨分组，归入目标所在分组）。
func (s *Store) MoveNoteBefore(id, beforeID string) error {
	if id == beforeID {
		return nil
	}
	s.mu.Lock()
	bi := s.index(beforeID)
	if bi < 0 {
		s.mu.Unlock()
		return nil
	}
	sec := s.notes[bi].Section
	pos := 0
	for _, o := range s.notes[:bi] {
		if o.Section == sec && o.ID != id {
			pos++
		}
	}
	s.mu.Unlock()
	return s.MoveToAt(id, sec, pos)
}

// MoveClipsToNotes 把剪贴卡移进笔记分组（同 Tauri moveClipsToNotes：剪贴「固定不清理」与笔记「常用」语义不同，
// 一并清掉 keep / done）。移到目标组顶部，按传入顺序。返回撤销函数：把这些卡按原样放回原位置。
func (s *Store) MoveClipsToNotes(ids []string, section string) (undo func(), moved int) {
	type orig struct {
		n   Note
		pos int
	}
	var before []orig
	_ = s.mutate(func() bool {
		var picked []Note
		for _, id := range ids {
			if i := s.index(id); i >= 0 && s.notes[i].Section == SectionClipboard {
				before = append(before, orig{s.notes[i], i})
				n := s.notes[i]
				n.Section, n.Kept, n.Done = section, false, false
				picked = append(picked, n)
			}
		}
		if len(picked) == 0 {
			return false
		}
		s.notes = slices.DeleteFunc(s.notes, func(n Note) bool {
			return slices.ContainsFunc(picked, func(p Note) bool { return p.ID == n.ID })
		})
		at := slices.IndexFunc(s.notes, func(n Note) bool { return n.Section == section })
		if at < 0 {
			at = len(s.notes)
		}
		s.notes = slices.Insert(s.notes, at, picked...)
		return true
	})
	slices.SortFunc(before, func(a, b orig) int { return a.pos - b.pos })
	return func() {
		_ = s.mutate(func() bool {
			s.notes = slices.DeleteFunc(s.notes, func(n Note) bool {
				return slices.ContainsFunc(before, func(o orig) bool { return o.n.ID == n.ID })
			})
			for _, o := range before {
				s.notes = slices.Insert(s.notes, min(o.pos, len(s.notes)), o.n)
			}
			return true
		})
	}, len(before)
}

// ClearSectionNotes 同 ClearSection，返回被清掉的卡（撤销时交给 RestoreMany 放回）。
func (s *Store) ClearSectionNotes(section string) []Note {
	var removed []Note
	_ = s.mutate(func() bool {
		s.notes = slices.DeleteFunc(s.notes, func(n Note) bool {
			if n.Section == section && !n.Kept {
				removed = append(removed, n)
				return true
			}
			return false
		})
		return len(removed) > 0
	})
	return removed
}

// KeepClips 是剪贴卡「收下」：把剪贴卡复制一份到 section（收件箱或分组，排在该组最前），原卡留在剪贴页并记下 SavedTo
// （剪贴页显示绿色分组小标、不再按保留时长清理）。已收下过的卡跳过。返回撤销函数与新建的副本。
func (s *Store) KeepClips(ids []string, section string) (undo func(), copies []Note) {
	now := time.Now()
	_ = s.mutate(func() bool {
		for _, id := range ids {
			i := s.index(id)
			if i < 0 || s.notes[i].Section != SectionClipboard || (s.notes[i].SavedTo != "" && s.index(s.notes[i].SavedTo) >= 0) {
				continue // 已收下（那份还在）的跳过；那份被删了可以重新收下
			}
			n := s.notes[i]
			n.ID, n.Section, n.Kept, n.Done, n.SavedTo = newID(), section, false, false, ""
			n.SentAt, n.SendCount, n.UpdatedAt = time.Time{}, 0, now
			s.notes[i].SavedTo = n.ID
			copies = append(copies, n)
		}
		if len(copies) == 0 {
			return false
		}
		at := slices.IndexFunc(s.notes, func(n Note) bool { return n.Section == section })
		if at < 0 {
			at = len(s.notes)
		}
		s.notes = slices.Insert(s.notes, at, copies...)
		return true
	})
	return func() {
		_ = s.mutate(func() bool {
			for _, c := range copies {
				if i := s.index(c.ID); i >= 0 {
					s.notes = slices.Delete(s.notes, i, i+1)
				}
				for i := range s.notes {
					if s.notes[i].SavedTo == c.ID {
						s.notes[i].SavedTo = ""
					}
				}
			}
			return len(copies) > 0
		})
	}, copies
}

// SavedSection：已收下的剪贴卡，其副本现在所在的分组；副本被删了返回 ""（剪贴页按未收下显示）。
func (s *Store) SavedSection(n Note) string {
	if n.SavedTo == "" {
		return ""
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if i := s.index(n.SavedTo); i >= 0 {
		return s.notes[i].Section
	}
	return ""
}
