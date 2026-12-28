package store

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"
)

const (
	RecoveryKeep   = 8
	recoveryPrefix = "pre-launch-"
)

// sealRecovery：恢复点先 gzip 再加密（数据 JSON 压缩后约为原来的几分之一；8 份恢复点原先占 20MB 上下）。
func sealRecovery(key, plain []byte) ([]byte, error) { return sealZipped(key, PurposeRecovery, plain) }

func sealZipped(key []byte, p Purpose, plain []byte) ([]byte, error) {
	var buf bytes.Buffer
	zw, _ := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if _, err := zw.Write(plain); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return Seal(key, p, buf.Bytes())
}

// openRecovery：解密恢复点；按 gzip 文件头识别压缩过的，此前未压缩的旧恢复点（明文 JSON 以 { 开头）照旧读。
func openRecovery(key, raw []byte) ([]byte, error) { return openZipped(key, PurposeRecovery, raw) }

func openZipped(key []byte, p Purpose, raw []byte) ([]byte, error) {
	plain, err := Open(key, p, raw)
	if err != nil || len(plain) < 2 || plain[0] != 0x1f || plain[1] != 0x8b {
		return plain, err
	}
	zr, err := gzip.NewReader(bytes.NewReader(plain))
	if err != nil {
		return nil, ErrCorrupt
	}
	out, err := io.ReadAll(io.LimitReader(zr, 1<<30))
	if err != nil {
		return nil, ErrCorrupt
	}
	return out, nil
}

// Manifest 记录备份的条数与明文哈希（哈希按明文计：重新加密不影响等价性判断）。
type Manifest struct {
	Format    string            `json:"format"`
	CreatedAt time.Time         `json:"createdAt"`
	Counts    map[string]int    `json:"counts"`
	DataSHA   string            `json:"dataSha256"`
	Media     map[string]string `json:"media"`          // 文件名 → 明文 sha256
	Keys      *backupKeys       `json:"keys,omitempty"` // 设了备份密码才有
}

func counts(sn snapshot) map[string]int {
	return map[string]int{"notes": len(sn.Notes), "sections": len(sn.Sections), "tasks": len(sn.Tasks),
		"bills": len(sn.Bills), "secrets": len(sn.Secrets)}
}

// ExportBackup 写 .toskr-backup（zip）：manifest.json + data.sealed + media/*.sealed，有以前的版本时另加 history.sealed。
// 设了备份密码的用这份备份自己的密钥（backup_password.go），没设的用本机数据密钥，只能在本机打开。
func (s *Store) ExportBackup(path string) (Manifest, error) {
	if err := s.Flush(); err != nil {
		return Manifest{}, err
	}
	s.mu.Lock()
	sn := s.snapshotLocked()
	s.mu.Unlock()
	sn.Trash = nil // 备份会带到别处：删掉的卡不进去
	plain, err := json.Marshal(sn)
	if err != nil {
		return Manifest{}, err
	}
	sum := sha256.Sum256(plain)
	man := Manifest{Format: backupFormat, CreatedAt: time.Now(), Counts: counts(sn), DataSHA: hex.EncodeToString(sum[:]), Media: map[string]string{}}
	key, keys, err := s.newBackupKeys()
	if err != nil {
		return Manifest{}, err
	}
	if keys != nil {
		man.Format, man.Keys = backupFormatPassword, keys
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	sealed, err := Seal(key, PurposeBackup, plain)
	if err != nil {
		return Manifest{}, err
	}
	if err := writeZip(zw, "data.sealed", sealed); err != nil {
		return Manifest{}, err
	}
	files, hist := mediaRefs(sn.Notes, sn.Bills, sn.Messages), s.historyOf(sn.Notes)
	for _, h := range hist {
		files = append(files, h.mediaFiles()...)
	}
	if len(hist) > 0 {
		plain, err := json.Marshal(hist)
		if err != nil {
			return Manifest{}, err
		}
		sealed, err := sealZipped(key, PurposeHistory, plain)
		if err != nil {
			return Manifest{}, err
		}
		if err := writeZip(zw, backupHistory, sealed); err != nil {
			return Manifest{}, err
		}
	}
	for _, f := range files {
		if man.Media[f] != "" {
			continue
		}
		img, err := s.LoadImage(f)
		if err != nil {
			continue // 缺失媒体只在健康检查里报告，不阻断备份
		}
		h := sha256.Sum256(img)
		man.Media[f] = hex.EncodeToString(h[:])
		ms, _ := Seal(key, PurposeBackup, img)
		if err := writeZip(zw, "media/"+f+".sealed", ms); err != nil {
			return Manifest{}, err
		}
	}
	mj, _ := json.MarshalIndent(man, "", "  ")
	if err := writeZip(zw, "manifest.json", mj); err != nil {
		return Manifest{}, err
	}
	if err := zw.Close(); err != nil {
		return Manifest{}, err
	}
	return man, atomicWrite(path, buf.Bytes())
}

func writeZip(zw *zip.Writer, name string, data []byte) error {
	w, err := zw.Create(name)
	if err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}

// Preview 是导入预检结果。
type Preview struct {
	Manifest     Manifest
	New, Overlap int // 备份里本机没有的笔记数 / 双方都有的笔记数
	MissingMedia int
	snap         snapshot
	media        map[string][]byte
	hist         []noteHistory
}

// InspectBackup 校验备份（认证解密 + 明文哈希 + 媒体哈希）并给出合并预览，不改任何数据。
// 设了密码又不能用本机密钥打开时返回 ErrBackupPassword，带上密码再调 InspectBackupWith。
func (s *Store) InspectBackup(path string) (*Preview, error) { return s.InspectBackupWith(path, "") }

func (s *Store) InspectBackupWith(path, password string) (*Preview, error) {
	raw, err := readFileCapped(path)
	if err != nil {
		return nil, err
	}
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		if b := bytes.TrimSpace(raw); len(b) > 0 && b[0] == '{' { // 不是 zip：按 Tauri 旧 JSON 备份认
			return s.inspectLegacyJSON(b)
		}
		return nil, errors.New("不是有效的备份文件")
	}
	// 只读备份格式里的几类条目，并按总量设上限：内容都是加密过的、几乎不可压缩，解压后远超文件本身大小的只能是解压炸弹
	// （此前所有条目都在认证前整读进内存，一个塞满全零条目的小文件就能把内存打满）。zip 读取时会核对声明的解压大小
	files := map[string][]byte{}
	budget := 2*uint64(len(raw)) + 16<<20
	for _, f := range zr.File {
		if f.Name != "manifest.json" && f.Name != "data.sealed" && f.Name != backupHistory && !(strings.HasPrefix(f.Name, "media/") && strings.HasSuffix(f.Name, ".sealed")) {
			continue
		}
		if f.UncompressedSize64 > 256<<20 {
			return nil, errors.New("备份内单个文件过大")
		}
		if f.UncompressedSize64 > budget {
			return nil, errors.New("备份解压后的大小异常")
		}
		budget -= f.UncompressedSize64
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		b, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return nil, err
		}
		files[f.Name] = b
	}
	var man Manifest
	if err := json.Unmarshal(files["manifest.json"], &man); err != nil || !strings.HasPrefix(man.Format, "toskr-native-backup/") {
		return nil, errors.New("备份清单缺失或格式不支持")
	}
	key, err := s.backupKey(man, password)
	if err != nil {
		return nil, err
	}
	plain, err := Open(key, PurposeBackup, files["data.sealed"])
	if err != nil {
		if man.Keys == nil {
			return nil, ErrBackupOtherMac
		}
		return nil, err
	}
	if sum := sha256.Sum256(plain); hex.EncodeToString(sum[:]) != man.DataSHA {
		return nil, errors.New("备份数据与清单哈希不一致")
	}
	p := &Preview{Manifest: man, media: map[string][]byte{}}
	if err := json.Unmarshal(plain, &p.snap); err != nil {
		return nil, ErrCorrupt
	}
	for name, want := range man.Media {
		mb, err := Open(key, PurposeBackup, files["media/"+name+".sealed"])
		if h := sha256.Sum256(mb); err != nil || hex.EncodeToString(h[:]) != want {
			p.MissingMedia++
			continue
		}
		p.media[name] = mb
	}
	if plain, err := openZipped(key, PurposeHistory, files[backupHistory]); err == nil { // 没有或读不出：只是少了以前的版本
		_ = json.Unmarshal(plain, &p.hist)
	}
	s.mu.Lock()
	for _, n := range p.snap.Notes {
		if s.index(n.ID) >= 0 {
			p.Overlap++
		} else {
			p.New++
		}
	}
	s.mu.Unlock()
	return p, nil
}

// ImportBackup 合并导入：先写恢复点；备份作历史基线，本机同 ID 记录优先，只补本机没有的。
func (s *Store) ImportBackup(p *Preview) (added int, err error) {
	if _, err := s.WriteRecoveryPoint("pre-import", time.Now()); err != nil {
		return 0, fmt.Errorf("恢复点写入失败，已中止导入：%w", err)
	}
	for _, img := range p.media {
		if _, err := s.SaveImage(img); err != nil {
			return 0, err
		}
	}
	fresh := slices.DeleteFunc(slices.Clone(p.hist), func(h noteHistory) bool { _, ok := s.Note(h.ID); return ok })
	if err := s.takeHistory(fresh, time.Now()); err != nil {
		return 0, err
	}
	err = s.mutate(func() bool {
		var dummy int
		if p.Manifest.Format == TauriSnapshotFormat { // 保险档：分组名称 / 颜色以历史为准，笔记取较新一侧
			mergeSnapshotNotes(&s.notes, p.snap.Notes, &added)
			upsertSections(&s.sections, p.snap.Sections)
		} else {
			mergeByID(&s.notes, p.snap.Notes, func(n Note) string { return n.ID }, &added)
			mergeByID(&s.sections, p.snap.Sections, func(x Section) string { return x.ID }, &dummy)
		}
		mergeByID(&s.tasks, p.snap.Tasks, func(x Task) string { return x.ID }, &dummy)
		mergeByID(&s.taskSections, p.snap.TaskSections, func(x Section) string { return x.ID }, &dummy)
		mergeByID(&s.bills, p.snap.Bills, func(x Bill) string { return x.ID }, &dummy)
		mergeByID(&s.secrets, p.snap.Secrets, func(x Secret) string { return x.ID }, &dummy)
		mergeByID(&s.deliveries, p.snap.Deliveries, func(x Delivery) string { return x.ID }, &dummy)
		mergeByID(&s.messages, p.snap.Messages, func(x Message) string { return x.ID }, &dummy)
		s.untrash()
		sortMessages(s.messages)
		return true
	})
	if err == nil {
		err = s.Flush()
	}
	return added, err
}

func mergeByID[T any](cur *[]T, hist []T, id func(T) string, added *int) {
	have := map[string]bool{}
	for _, x := range *cur {
		have[id(x)] = true
	}
	for _, x := range hist {
		if !have[id(x)] {
			*cur = append(*cur, x)
			*added++
		}
	}
}

// WriteRecoveryPoint 把当前已落盘的数据另存为恢复点（与上一份内容相同则跳过），保留最近 8 份。
func (s *Store) WriteRecoveryPoint(tag string, now time.Time) (string, error) {
	raw, err := os.ReadFile(filepath.Join(s.dir, DataFile))
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	plain := raw
	if Sealed(raw) {
		if plain, err = Open(s.key, PurposeData, raw); err != nil {
			return "", err
		}
	}
	dir := filepath.Join(s.dir, "recovery")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	existing := s.RecoveryPoints()
	if n := len(existing); n > 0 {
		if prev, err := os.ReadFile(existing[n-1]); err == nil {
			if old, err := openRecovery(s.key, prev); err == nil && bytes.Equal(old, plain) {
				return "", nil
			}
		}
	}
	sealed, err := sealRecovery(s.key, plain)
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, fmt.Sprintf("%s%013d-%s.bak", recoveryPrefix, now.UnixMilli(), tag))
	if err := atomicWrite(path, sealed); err != nil {
		return "", err
	}
	if refs, err := snapshotMedia(plain); err == nil { // 写不成也没关系：回收前会补
		_ = atomicWrite(path+recoveryMediaExt, []byte(strings.Join(refs, "\n")))
	}
	all := append(existing, path)
	for len(all) > RecoveryKeep {
		_ = os.Remove(all[0])
		_ = os.Remove(all[0] + recoveryMediaExt)
		all = all[1:]
	}
	return path, nil
}

// recoveryMediaExt：恢复点旁边的图片清单（一行一个媒体文件名）。恢复点只存数据，图还在媒体库里，
// 回收时按清单留着，恢复回来才不缺图。
const recoveryMediaExt = ".media"

func snapshotMedia(plain []byte) ([]string, error) {
	var sn snapshot
	if err := json.Unmarshal(plain, &sn); err != nil {
		return nil, ErrCorrupt
	}
	return mediaRefs(slices.Concat(sn.Notes, sn.Trash), sn.Bills, sn.Messages), nil
}

// addRecoveryMedia 把各恢复点引用的图片并进 used；没有清单的（旧版写的）解开一次补上。
// 有恢复点一时读不到就返回 false：弄不清它要哪些图，这一轮不回收。解不开的恢复点本来就恢复不了，不管它。
func (s *Store) addRecoveryMedia(used map[string]bool) bool {
	for _, p := range s.RecoveryPoints() {
		list, err := os.ReadFile(p + recoveryMediaExt)
		if err != nil {
			raw, err := os.ReadFile(p)
			if err != nil {
				return false
			}
			plain, err := openRecovery(s.key, raw)
			if err != nil {
				continue
			}
			refs, err := snapshotMedia(plain)
			if err != nil {
				continue
			}
			list = []byte(strings.Join(refs, "\n"))
			_ = atomicWrite(p+recoveryMediaExt, list)
		}
		for f := range strings.SplitSeq(string(list), "\n") {
			used[f] = true
		}
	}
	return true
}

// CompactRecoveryPoints：把此前未压缩的恢复点就地改存为压缩格式（内容不变，文件名不变），返回省下的字节数。
// 启动时在后台调一次；读不开的文件原样不动。
func (s *Store) CompactRecoveryPoints() (saved int64) {
	for _, p := range s.RecoveryPoints() {
		raw, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		plain, err := Open(s.key, PurposeRecovery, raw)
		if err != nil || len(plain) < 2 || plain[0] == 0x1f && plain[1] == 0x8b {
			continue
		}
		sealed, err := sealRecovery(s.key, plain)
		if err != nil || len(sealed) >= len(raw) {
			continue
		}
		if atomicWrite(p, sealed) == nil {
			saved += int64(len(raw) - len(sealed))
		}
	}
	return saved
}

func (s *Store) RecoveryPoints() []string {
	matches, _ := filepath.Glob(filepath.Join(s.dir, "recovery", recoveryPrefix+"*.bak"))
	sort.Strings(matches)
	return matches
}

// RestoreRecoveryPoint 用恢复点替换当前数据（先把当前数据再存一个恢复点）。
func (s *Store) RestoreRecoveryPoint(path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	plain, err := openRecovery(s.key, raw)
	if err != nil {
		return err
	}
	var sn snapshot
	if err := json.Unmarshal(plain, &sn); err != nil {
		return ErrCorrupt
	}
	if err := s.Flush(); err != nil {
		return err
	}
	if _, err := s.WriteRecoveryPoint("pre-restore", time.Now()); err != nil {
		return err
	}
	if err := s.mutate(func() bool {
		host := s.settings.AIKeyHost // 密钥在钥匙串里，不跟着恢复点回到过去
		s.notes, s.settings = sn.Notes, mergeSettings(sn.Settings)
		s.settings.AIKeyHost = host
		s.sections, s.tasks, s.taskSections, s.bills, s.secrets = sn.Sections, sn.Tasks, sn.TaskSections, sn.Bills, sn.Secrets
		s.deliveries, s.outcomes = sn.Deliveries, sn.Outcomes
		s.messages, s.messagesGone, s.sendCounted, s.trash = sn.Messages, sn.MessagesGone, sn.SendCounted, sn.Trash
		return true
	}); err != nil {
		return err
	}
	s.ensureDefaults()
	return s.Flush()
}

// Health 是数据健康检查：只报告，不自动删改。
type Health struct {
	Notes, MissingMedia, OrphanMedia, OrphanSectionRefs int
}

func (s *Store) CheckHealth() Health {
	s.mu.Lock()
	notes := slices.Clone(s.notes)
	refs := mediaRefs(slices.Concat(s.notes, s.trash), s.bills, s.messages)
	secs := map[string]bool{}
	for _, x := range s.sections {
		secs[x.ID] = true
	}
	s.mu.Unlock()
	h := Health{Notes: len(notes)}
	for _, n := range notes {
		if !secs[n.Section] {
			h.OrphanSectionRefs++
		}
	}
	used := map[string]bool{}
	for _, f := range refs {
		used[f] = true
		if _, err := os.Stat(filepath.Join(s.mediaDir(), f)); err != nil {
			h.MissingMedia++
		}
	}
	s.addRecoveryMedia(used)
	s.addHistoryMedia(used)
	entries, _ := os.ReadDir(s.mediaDir())
	for _, e := range entries {
		if mediaName.MatchString(e.Name()) && !used[e.Name()] {
			h.OrphanMedia++
		}
	}
	return h
}
