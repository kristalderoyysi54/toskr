package store

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"time"
)

// 笔记以前的样子：正文被换掉时，把原来的内容另存一份。一张卡一个文件（history/<编号的哈希>.sealed），和数据文件用同一把密钥。
// 不放进数据文件：那份每改一次就整份重写，旧正文会一直跟着写。
// 剪贴、秘文和图片卡不记。卡从「最近删除」清除时一起删。

const (
	HistoryMax  = 10                  // 每张最多留几份
	HistoryKeep = 30 * 24 * time.Hour // 被换掉多久以后清掉

	historyDir   = "history"
	historyGrace = 24 * time.Hour // 卡刚没了的先留着：撤销删除、撤销合并会把它放回来
)

// 这一版是怎么来的；空 = 最早那一版。
const (
	WhyEdit    = "edit"
	WhyAI      = "ai"
	WhyMerge   = "merge"
	WhyRestore = "restore"
	WhyOther   = "other" // 加图、处理这类不存版本的改动
)

// Version 是一张卡某一刻的内容。
type Version struct {
	ID   string    `json:"id"`
	At   time.Time `json:"at"` // 写成的时间
	Why  string    `json:"why,omitempty"`
	Kept time.Time `json:"kept,omitzero"` // 被换掉的时间；现在这一版没有
	Note Note      `json:"note"`          // 只有内容，见 versionOf
}

type noteHistory struct {
	ID  string    `json:"id"`
	Old []Version `json:"old"` // 从旧到新
	At  time.Time `json:"at"`  // 现在这一版：写成的时间、怎么来的、内容指纹
	Why string    `json:"why,omitempty"`
	Sum string    `json:"sum"`
}

func versioned(n Note) bool {
	return n.Section != SectionClipboard && n.Kind != "secret" && n.Kind != "image"
}

func versionOf(n Note) Note {
	return Note{Title: n.Title, Text: n.Text, HTML: n.HTML, Kind: n.Kind, CodeLang: n.CodeLang, MergedFrom: n.MergedFrom,
		URL: n.URL, LinkTitle: n.LinkTitle, LinkIcon: n.LinkIcon, Blocks: n.Blocks,
		ImageFile: n.ImageFile, ImageW: n.ImageW, ImageH: n.ImageH, Attachments: n.Attachments, ImageAlts: n.ImageAlts}
}

// contentSum：标题、正文、图片的指纹。
func contentSum(n Note) string {
	b, _ := json.Marshal(struct {
		Title, Text, Image string
		Blocks             []ContentBlock    `json:",omitempty"`
		Attachments        []string          `json:",omitempty"`
		Alts               map[string]string `json:",omitempty"`
	}{n.Title, n.Text, n.ImageFile, n.Blocks, n.Attachments, n.ImageAlts})
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:8])
}

// settle 让记录对上内容 n。和最后一份旧的一样，说明那次改动撤销了，退回那一份；哪边都对不上，说明又被不存版本的操作改过。
func (h *noteHistory) settle(n Note) {
	sum, last := contentSum(n), len(h.Old)-1
	if last >= 0 && contentSum(h.Old[last].Note) == sum {
		h.At, h.Why, h.Sum, h.Old = h.Old[last].At, h.Old[last].Why, sum, h.Old[:last]
		return
	}
	if h.Sum == sum {
		return
	}
	h.At, h.Why, h.Sum = n.UpdatedAt, WhyOther, sum
	if h.At.IsZero() {
		h.At = n.CreatedAt
	}
	if last < 0 {
		h.Why = ""
	} else if kept := h.Old[last].Kept; h.At.Before(kept) {
		h.At = kept
	}
}

func (h *noteHistory) prune(now time.Time) {
	h.Old = slices.DeleteFunc(h.Old, func(v Version) bool { return now.Sub(v.Kept) >= HistoryKeep })
	h.Old = h.Old[max(0, len(h.Old)-HistoryMax):]
}

var historyFile = regexp.MustCompile(`^[0-9a-f]{32}\.sealed$`)

// historyName：编号可能来自别处的备份，不直接当文件名。
func historyName(id string) string {
	sum := sha256.Sum256([]byte(id))
	return hex.EncodeToString(sum[:16]) + ".sealed"
}

func (s *Store) historyPath(name string) string { return filepath.Join(s.dir, historyDir, name) }

func (s *Store) readHistory(name string) (noteHistory, error) {
	var h noteHistory
	raw, err := os.ReadFile(s.historyPath(name))
	if err != nil {
		return h, err
	}
	plain, err := openZipped(s.key, PurposeHistory, raw)
	if err != nil || json.Unmarshal(plain, &h) != nil {
		return noteHistory{}, ErrCorrupt
	}
	return h, nil
}

// writeHistory 整份写回，一份旧的都没有时删掉文件。
func (s *Store) writeHistory(h noteHistory) error {
	path := s.historyPath(historyName(h.ID))
	if len(h.Old) == 0 {
		if err := os.Remove(path); !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	plain, err := json.Marshal(h)
	if err != nil {
		return err
	}
	sealed, err := sealZipped(s.key, PurposeHistory, plain)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return atomicWrite(path, sealed)
}

// KeepVersion：卡 id 的内容刚被换掉，把换掉之前的 before 记成一版，why 是这次怎么改的。
// 合并出来的卡是新编号，接着 before 那张的记录往下记。
func (s *Store) KeepVersion(id string, before Note, why string, now time.Time) error {
	s.mu.Lock()
	err, i := s.blockedLocked(), s.index(id)
	var cur Note
	if i >= 0 {
		cur = s.notes[i]
	}
	s.mu.Unlock()
	if err != nil || i < 0 || !versioned(cur) || contentSum(cur) == contentSum(before) {
		return err
	}
	s.histMu.Lock()
	defer s.histMu.Unlock()
	h, err := s.readHistory(historyName(before.ID))
	if err != nil && !errors.Is(err, os.ErrNotExist) && err != ErrCorrupt { // 一时读不到：写下去会盖掉原来那些
		return err
	}
	vid := newID()
	if i := len(h.Old) - 1; i >= 0 && contentSum(h.Old[i].Note) == contentSum(before) {
		vid = h.Old[i].ID // 同一次编辑里又存一回（自动保存过，现在结束编辑）：编号不变，正看着这一版的界面还找得到它
	}
	h.settle(before)
	h.Old = append(h.Old, Version{ID: vid, At: h.At, Why: h.Why, Kept: now, Note: versionOf(before)})
	h.ID, h.At, h.Why, h.Sum = id, now, why, contentSum(cur)
	h.prune(now)
	return s.writeHistory(h)
}

// History 从新到旧列出一张卡的各版，第一个是现在的内容；没有以前的版本时为空。
func (s *Store) History(id string, now time.Time) []Version {
	cur, ok := s.Note(id)
	if !ok || !versioned(cur) {
		return nil
	}
	s.histMu.Lock()
	h, err := s.readHistory(historyName(id))
	s.histMu.Unlock()
	if err != nil {
		return nil
	}
	h.settle(cur)
	h.prune(now)
	if len(h.Old) == 0 {
		return nil
	}
	out := append(h.Old, Version{At: h.At, Why: h.Why, Note: versionOf(cur)})
	slices.Reverse(out)
	return out
}

// RestoreVersion 把卡换回以前的一版，换掉的内容也记成一版。prev 是换掉的内容，撤销时交给 PutContent。
func (s *Store) RestoreVersion(id, version string, now time.Time) (prev Note, err error) {
	vs := s.History(id, now)
	i := slices.IndexFunc(vs, func(v Version) bool { return v.ID != "" && v.ID == version })
	prev, ok := s.Note(id)
	if i < 0 || !ok {
		return prev, errors.New("这一版已经不在了")
	}
	prev = cloneContent(prev)
	if err = s.PutContent(id, vs[i].Note); err != nil {
		return prev, err
	}
	if err = s.KeepVersion(id, prev, WhyRestore, now); err != nil { // 现在的内容没存下来就不换
		_ = s.PutContent(id, prev)
	}
	return prev, err
}

// PutContent 把卡的标题、正文和图片换成 v 的。
func (s *Store) PutContent(id string, v Note) error {
	return s.mutate(func() bool {
		i := s.index(id)
		if i < 0 {
			return false
		}
		n := &s.notes[i]
		n.Title, n.Text, n.HTML, n.Kind, n.CodeLang, n.MergedFrom = v.Title, v.Text, v.HTML, v.Kind, v.CodeLang, v.MergedFrom
		n.URL, n.LinkTitle, n.LinkIcon, n.Blocks = v.URL, v.LinkTitle, v.LinkIcon, v.Blocks
		n.ImageFile, n.ImageW, n.ImageH, n.Attachments, n.ImageAlts = v.ImageFile, v.ImageW, v.ImageH, v.Attachments, v.ImageAlts
		n.UpdatedAt = time.Now()
		return true
	})
}

// ClearHistory 删掉一张卡以前的版本，返回放回来的函数。
func (s *Store) ClearHistory(id string) (undo func()) {
	path := s.historyPath(historyName(id))
	raw, err := os.ReadFile(path)
	s.dropHistory([]string{id})
	return func() {
		s.histMu.Lock()
		defer s.histMu.Unlock()
		if _, now := os.Stat(path); err == nil && errors.Is(now, os.ErrNotExist) { // 之后又记过新的就不盖
			_ = atomicWrite(path, raw)
		}
	}
}

func (s *Store) dropHistory(ids []string) {
	s.histMu.Lock()
	defer s.histMu.Unlock()
	for _, id := range ids {
		_ = os.Remove(s.historyPath(historyName(id)))
	}
}

// PruneHistory 清掉过期的版本，和卡已经不在了的记录。
func (s *Store) PruneHistory(now time.Time) {
	s.mu.Lock()
	if s.blockedLocked() != nil {
		s.mu.Unlock()
		return
	}
	live := map[string]bool{}
	for _, n := range slices.Concat(s.notes, s.trash) {
		if n.Section != SectionClipboard {
			live[historyName(n.ID)] = true
		}
	}
	s.mu.Unlock()
	s.histMu.Lock()
	defer s.histMu.Unlock()
	for _, name := range s.historyNames() {
		if !live[name] {
			if fi, err := os.Stat(s.historyPath(name)); err == nil && now.Sub(fi.ModTime()) >= historyGrace {
				_ = os.Remove(s.historyPath(name))
			}
			continue
		}
		h, err := s.readHistory(name)
		if err != nil {
			continue
		}
		had := len(h.Old)
		if h.prune(now); len(h.Old) < had {
			_ = s.writeHistory(h)
		}
	}
}

func (s *Store) historyNames() []string {
	entries, _ := os.ReadDir(filepath.Join(s.dir, historyDir))
	var out []string
	for _, e := range entries {
		if historyFile.MatchString(e.Name()) {
			out = append(out, e.Name())
		}
	}
	return out
}

// —— 跟着数据走：备份、换密钥、并入另一份 ——

const backupHistory = "history.sealed" // 备份里各卡以前的版本合成一份；旧版应用不认识，会跳过

func (h noteHistory) mediaFiles() (out []string) {
	for _, v := range h.Old {
		out = append(out, v.Note.MediaFiles()...)
	}
	return
}

// historyOf：这些卡以前的版本；没有的、读不出的跳过。
func (s *Store) historyOf(notes []Note) (out []noteHistory) {
	s.histMu.Lock()
	defer s.histMu.Unlock()
	have := map[string]bool{}
	for _, name := range s.historyNames() {
		have[name] = true
	}
	for _, n := range notes {
		if name := historyName(n.ID); have[name] {
			if h, err := s.readHistory(name); err == nil {
				out = append(out, h)
			}
		}
	}
	return
}

// takeHistory 并进别处带来的版本：同一版只留一份，现在这一版怎么来的以带来的为准（卡的内容也是一起带来的）。
func (s *Store) takeHistory(in []noteHistory, now time.Time) error {
	s.histMu.Lock()
	defer s.histMu.Unlock()
	for _, h := range in {
		cur, err := s.readHistory(historyName(h.ID))
		if err != nil && !errors.Is(err, os.ErrNotExist) && err != ErrCorrupt {
			return err
		}
		old := slices.Clone(h.Old)
		for _, v := range cur.Old {
			if !slices.ContainsFunc(old, func(x Version) bool { return x.ID == v.ID }) {
				old = append(old, v)
			}
		}
		slices.SortStableFunc(old, func(x, y Version) int { return x.Kept.Compare(y.Kept) })
		h.Old = old
		if h.prune(now); len(h.Old) == 0 {
			continue
		}
		if err := s.writeHistory(h); err != nil {
			return err
		}
	}
	return nil
}

// addHistoryMedia 把以前的版本用到的图片并进 used。有文件一时读不到就返回 false：弄不清它要哪些图，这一轮不回收。
func (s *Store) addHistoryMedia(used map[string]bool) bool {
	s.histMu.Lock()
	defer s.histMu.Unlock()
	for _, name := range s.historyNames() {
		h, err := s.readHistory(name)
		if err != nil && err != ErrCorrupt && !errors.Is(err, os.ErrNotExist) {
			return false
		}
		for _, f := range h.mediaFiles() {
			used[f] = true
		}
	}
	return true
}
