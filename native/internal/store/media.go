package store

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"time"
)

var mediaName = regexp.MustCompile(`^[0-9a-f]{32}\.png$`)

func (s *Store) mediaDir() string { return filepath.Join(s.dir, "media") }

// SaveImage 按内容哈希存图片（同一张图永远同名，天然去重），磁盘上加密。
func (s *Store) SaveImage(png []byte) (string, error) {
	sum := sha256.Sum256(png)
	name := hex.EncodeToString(sum[:16]) + ".png"
	path := filepath.Join(s.mediaDir(), name)
	if _, err := os.Stat(path); err == nil {
		now := time.Now() // 同一张图再存一次：刷新修改时间，免得刚存进来就被 GCMedia 当作过了宽限期的孤儿删掉
		_ = os.Chtimes(path, now, now)
		return name, nil
	}
	if err := os.MkdirAll(s.mediaDir(), 0o700); err != nil {
		return "", err
	}
	sealed, err := Seal(s.key, PurposeMedia, png)
	if err != nil {
		return "", err
	}
	return name, atomicWrite(path, sealed)
}

func (s *Store) LoadImage(name string) ([]byte, error) {
	if !mediaName.MatchString(name) {
		return nil, errors.New("非法媒体文件名")
	}
	raw, err := os.ReadFile(filepath.Join(s.mediaDir(), name))
	if err != nil {
		return nil, err
	}
	return Open(s.key, PurposeMedia, raw)
}

// MediaStats：笔记与账单引用的媒体数、带图笔记数，以及其中文件已不在磁盘上的引用数（诊断用）。
func (s *Store) MediaStats() (refs, notes, missing int) {
	s.mu.Lock()
	used := map[string]bool{}
	for _, n := range s.notes {
		fs := n.MediaFiles()
		if len(fs) > 0 {
			notes++
		}
		for _, f := range fs {
			used[f] = true
		}
	}
	for _, b := range s.bills {
		if b.IconFile != "" {
			used[b.IconFile] = true
		}
	}
	for _, m := range s.messages { // IM 消息里的图片
		for _, f := range m.Images {
			used[f] = true
		}
		for _, x := range m.Context {
			for _, f := range x.Images {
				used[f] = true
			}
		}
	}
	s.mu.Unlock()
	for f := range used {
		if _, err := os.Stat(filepath.Join(s.mediaDir(), f)); err != nil {
			missing++
		}
	}
	return len(used), notes, missing
}

// mediaGCGrace：没被引用的媒体文件要放过这么久才回收。图片在入库前就已落盘——输入区里还没提交的粘贴 / 拖入图片
// （只在内存里）、剪贴协程里富文本逐张下载期间、撤销气泡还没点的删除——这些时候文件「暂时没被引用」但马上要用。
const mediaGCGrace = 24 * time.Hour

// mediaRefs：数据里引用的全部媒体文件（笔记的主图 / 附件 / 内容块、账单图标、IM 消息图片），按出现顺序去重。
// 回收、备份、健康检查共用这一份口径——此前备份与健康检查只认笔记主图，附件与图文块里的图不进备份。
func mediaRefs(notes []Note, bills []Bill, msgs []Message) []string {
	var out []string
	seen := map[string]bool{}
	add := func(f string) {
		if f != "" && !seen[f] {
			seen[f] = true
			out = append(out, f)
		}
	}
	for _, n := range notes {
		for _, f := range n.MediaFiles() {
			add(f)
		}
	}
	for _, b := range bills {
		add(b.IconFile)
	}
	for _, m := range msgs {
		for _, f := range m.Images {
			add(f)
		}
		for _, x := range m.Context {
			for _, f := range x.Images {
				add(f)
			}
		}
	}
	return out
}

// GCMedia 删除笔记、笔记以前的版本和恢复点都不再引用的媒体文件，返回删除数量。
func (s *Store) GCMedia() int {
	s.mu.Lock()
	if s.held != nil { // 只读时不删文件（删文件不经修改闸门）
		s.mu.Unlock()
		return 0
	}
	used := map[string]bool{}
	for _, f := range mediaRefs(slices.Concat(s.notes, s.trash), s.bills, s.messages) {
		used[f] = true
	}
	s.mu.Unlock()
	if !s.addRecoveryMedia(used) || !s.addHistoryMedia(used) {
		return 0
	}
	entries, _ := os.ReadDir(s.mediaDir())
	removed := 0
	for _, e := range entries {
		if mediaName.MatchString(e.Name()) && !used[e.Name()] {
			if info, err := e.Info(); err != nil || time.Since(info.ModTime()) < mediaGCGrace {
				continue
			}
			if os.Remove(filepath.Join(s.mediaDir(), e.Name())) == nil {
				removed++
			}
		}
	}
	return removed
}
