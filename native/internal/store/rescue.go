package store

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"time"
)

// 数据打不开时重建数据目录：先在旁边备好新的一份并读回核对，再换上去。
// 旧文件一律移进 old-data-<时间>/，不删；中途失败就放回原处。

// RescuePoint 是一个能用现有密钥打开的恢复点。
type RescuePoint struct {
	Path  string
	Notes int // 不含剪贴板记录
	plain []byte
}

// FindRescuePoint 从新到旧找第一个打得开的恢复点；都打不开时 Path 为空。
func FindRescuePoint(dir string, key []byte) RescuePoint {
	points := (&Store{dir: dir}).RecoveryPoints()
	for _, p := range slices.Backward(points) {
		raw, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		plain, err := openRecovery(key, raw)
		if err != nil {
			continue
		}
		var sn snapshot
		if json.Unmarshal(plain, &sn) != nil {
			continue
		}
		out := RescuePoint{Path: p, plain: plain}
		for _, n := range sn.Notes {
			if n.Section != SectionClipboard {
				out.Notes++
			}
		}
		return out
	}
	return RescuePoint{}
}

// RescueFromPoint 用恢复点换掉打不开的数据文件。图片和其他恢复点用的是同一把密钥，留在原处。
// 内容原样写回（不经本版本的结构）：恢复点若由更新版本写入，打开后照旧是只读，不会丢字段。
func RescueFromPoint(dir string, key []byte, p RescuePoint, now time.Time) (old string, err error) {
	return swapData(dir, key, false, now, func(stage string) error {
		sealed, err := Seal(key, PurposeData, p.plain)
		if err != nil {
			return err
		}
		return atomicWrite(filepath.Join(stage, DataFile), sealed)
	})
}

// RescueFromBackup 用备份重建，p 为 nil 则从空白开始。原来的设置已经读不出来，所以连设置一起用备份里的。
// all = true：旧的图片、恢复点、以前的版本和备份密码也移走——它们用的是原来的密钥，留下只会读不出，还会被当成过期的删掉。
func RescueFromBackup(dir string, key []byte, p *Preview, all bool, now time.Time) (old string, err error) {
	return swapData(dir, key, all, now, func(stage string) error {
		s, err := OpenDir(stage, key)
		if err != nil {
			return err
		}
		if p != nil {
			for _, img := range p.media {
				if _, err := s.SaveImage(img); err != nil {
					return err
				}
			}
			if err := s.takeHistory(p.hist, now); err != nil {
				return err
			}
		}
		if err := s.mutate(func() bool {
			if p != nil {
				sn := p.snap
				s.notes, s.sections, s.tasks, s.taskSections = sn.Notes, sn.Sections, sn.Tasks, sn.TaskSections
				s.bills, s.secrets, s.deliveries, s.outcomes = sn.Bills, sn.Secrets, sn.Deliveries, sn.Outcomes
				s.messages, s.messagesGone, s.sendCounted, s.trash = sn.Messages, sn.MessagesGone, sn.SendCounted, sn.Trash
				s.settings = mergeSettings(sn.Settings)
				mergeOwnContent(&s.settings, sn.Settings)
				s.settings.WelcomeTourSeen = true
				s.settings.AIKeyHost = "" // 备份可能来自别的电脑，这里的密钥是哪家的说不准：重新填一次
			}
			s.settings.TauriMigration = "done" // 不再自动接续旧版：会把很久以前的数据并进来
			return true
		}); err != nil {
			return err
		}
		s.ensureDefaults()
		return s.Flush()
	})
}

func swapData(dir string, key []byte, all bool, now time.Time, fill func(stage string) error) (old string, err error) {
	stage, err := os.MkdirTemp(dir, "new-data-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(stage)
	if err = fill(stage); err != nil {
		return "", err
	}
	if info, err := InspectDir(stage, key); err != nil || !info.HasData {
		return "", errors.Join(errors.New("新的数据文件没能写好"), err)
	}
	away := filepath.Join(dir, "old-data-"+now.Format("20060102-150405"))
	if err = os.Mkdir(away, 0o700); err != nil {
		return "", err
	}
	data, kept := filepath.Join(dir, DataFile), filepath.Join(away, DataFile)
	var moved []string
	defer func() {
		if err == nil {
			return
		}
		for _, name := range moved {
			_ = os.Rename(filepath.Join(away, name), filepath.Join(dir, name))
		}
		_ = os.Remove(kept) // 原文件还在 dir 里，这只是它的另一个名字
		_ = os.Remove(away)
	}()
	// 旧数据文件先多留一个名字，再用新的一步盖上：任何时候断电，dir 里都有一份数据文件，不会被当成全新安装
	if err = os.Link(data, kept); err != nil {
		if err = copyFile(data, kept); err != nil { // 外置盘的格式可能不支持硬链接
			return "", err
		}
	}
	if all {
		for _, name := range []string{"media", "recovery", historyDir, backupKeyFile} {
			if err = os.Rename(filepath.Join(dir, name), filepath.Join(away, name)); err == nil {
				moved = append(moved, name)
			} else if !errors.Is(err, os.ErrNotExist) {
				return "", err
			}
		}
	}
	for _, sub := range []string{"media", historyDir} {
		files, _ := os.ReadDir(filepath.Join(stage, sub))
		if len(files) > 0 {
			if err = os.MkdirAll(filepath.Join(dir, sub), 0o700); err != nil {
				return "", err
			}
		}
		for _, f := range files {
			to := filepath.Join(dir, sub, f.Name())
			if _, no := os.Stat(to); no == nil && sub == historyDir { // 密钥没换：本机那份比备份里的全
				continue
			}
			if err = os.Rename(filepath.Join(stage, sub, f.Name()), to); err != nil {
				return "", err
			}
		}
	}
	if err = os.Rename(filepath.Join(stage, DataFile), data); err != nil {
		return "", err
	}
	return away, nil
}

// InspectBackupFor 在数据目录打不开时校验备份。key 可以为空（钥匙串里没有密钥），那就只能打开设了密码的。
func InspectBackupFor(key []byte, path, password string) (*Preview, error) {
	return (&Store{key: key}).InspectBackupWith(path, password)
}
