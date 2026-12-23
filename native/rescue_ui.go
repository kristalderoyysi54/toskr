package main

import (
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/egoist/mygo"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/store"
)

// 启动时打不开数据的出路。此时还没有 app，确认窗是唯一的界面。
// 三种原因各给一个主按钮：文件坏了 → 恢复点；没读到密钥 → 重试；密钥没了 → 带密码的备份。
// 旧文件怎么留着见 store/rescue.go。

type rescue struct {
	dir    string
	why    error
	key    []byte            // 密钥没读到时为空
	point  store.RescuePoint // 能打开的最近一个恢复点
	reopen func(old string)  // 重新走一遍启动
}

var ( // 测试替换
	rescueMain = mygo.RunOnMain // 等当前这帧画完、窗口关掉再做
	rescueKey  = dataKey
	rescueQuit = func() { mygo.App.Quit() }
	rescueShow = func(path string) { _ = exec.Command("/usr/bin/open", "-R", path).Start() }
	rescueFile = func() string {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Title: tr("选择备份"),
			Filters: []mygo.FileFilter{{Name: tr("Toskr 备份"), Extensions: []string{"toskr-backup"}}}})
		if err != nil || len(paths) == 0 {
			return ""
		}
		return paths[0]
	}
)

// newRescue：认得的原因才给出路，其余返回 nil（照旧弹系统提示）。
func newRescue(dir string, key []byte, why error) *rescue {
	var refused keyRefused
	switch {
	case errors.Is(why, store.ErrCorrupt):
		return &rescue{dir: dir, key: key, why: why, point: store.FindRescuePoint(dir, key)}
	case errors.Is(why, errKeyMissing), errors.As(why, &refused):
		return &rescue{dir: dir, why: why}
	}
	return nil
}

// ask 弹出确认窗。problem：上一步没做成的原因，写在按钮上面。
func (r *rescue) ask(problem string) {
	quit := trAs("退出", "Quit")
	show := confirmLink{label: trAs("在访达中显示", "Show in Finder"), run: func() { rescueShow(filepath.Join(r.dir, store.DataFile)) }, stay: true}
	pick := confirmLink{label: trAs("选备份文件…", "Choose a backup…"), run: func() { rescueMain(r.pickBackup) }}
	over := confirmLink{label: trAs("重新开始，旧文件保留", "Start over, keep old files"), run: func() { rescueMain(r.askStartOver) }}
	s := confirmSpec{icon: "triangle-alert", cancel: quit, err: problem}
	yes := func() { rescueMain(r.pickBackup) }
	switch {
	case errors.Is(r.why, store.ErrCorrupt) && r.point.Path != "":
		s.title = trAs("数据文件坏了", "The data file is damaged")
		s.body = trAs("可能是写入时断了电，或同步盘只同步了一部分。可以退回最近的恢复点。", "It may have been cut off while saving or syncing. You can go back to the latest restore point.")
		s.facts = []confirmFact{
			{label: trAs("恢复点", "Saved"), value: dayClock(recoveryTime(r.point.Path), time.Now())},
			{label: tr("内容"), value: fmt.Sprintf(trAs("%d 条笔记", "%d notes"), r.point.Notes)},
		}
		s.note = trAs("坏文件会移到旁边的文件夹，不删除。", "The damaged file is moved to a folder next to it, not deleted.")
		s.ok = trAs("用最近的恢复点打开", "Open the latest restore point")
		s.links = []confirmLink{pick, show}
		s.try = func() string {
			old, err := store.RescueFromPoint(r.dir, r.key, r.point, time.Now())
			if err != nil {
				diag.Push("启动: 用恢复点重建失败: %v", err)
				return tr("恢复失败：") + errText(err)
			}
			diag.Push("启动: 已用恢复点 %s 重建，旧文件在 %s", filepath.Base(r.point.Path), filepath.Base(old))
			yes = func() { rescueMain(func() { r.reopen(old) }) }
			return ""
		}
	case errors.Is(r.why, store.ErrCorrupt):
		s.title = trAs("数据文件打不开", "The data file can't be opened")
		s.body = trAs("文件坏了，或者不是用这台电脑的密钥加密的。这里也没有能用的恢复点。", "It's damaged, or was encrypted with another Mac's key. No restore point here can be used.")
		s.ok = trAs("用备份恢复…", "Restore from a backup…")
		s.links = []confirmLink{over, show}
	case errors.Is(r.why, errKeyMissing):
		s.icon, s.title = "key-round", trAs("这台电脑的密钥不在了", "This Mac's data key is gone")
		s.body = trAs("数据和恢复点都用它加密，没有它都打不开。设过密码的备份还能用。", "Your data and restore points are encrypted with it and can't be opened. A backup with a password still works.")
		s.ok = trAs("用带密码的备份恢复…", "Restore from a backup with a password…")
		s.links = []confirmLink{over, show}
	default:
		s.icon, s.title = "lock", trAs("没读到数据密钥", "Couldn't read the data key")
		s.body = fmt.Sprintf(trAs("钥匙串锁着，或没有允许 %s 读取。重试时，在系统弹出的窗口里选「始终允许」。", "Keychain is locked or didn't allow %s. Try again and click Always Allow when macOS asks."), appName())
		s.note = trAs("数据没有动过。", "Your data hasn't been touched.")
		s.ok = tr("重试")
		s.links = []confirmLink{show}
		yes = func() { rescueMain(func() { r.reopen("") }) }
	}
	openSheet(s, func(ok bool) {
		if ok {
			yes()
			return
		}
		diag.Push("启动: 用户选择退出")
		rescueQuit()
	})
}

func (r *rescue) pickBackup() {
	path := rescueFile()
	if path == "" {
		r.ask("")
		return
	}
	inspect := func(pw string) (*store.Preview, error) { return store.InspectBackupFor(r.key, path, pw) }
	p, err := inspect("")
	switch {
	case errors.Is(err, store.ErrBackupPassword):
		askOpenPassword(filepath.Base(path), inspect, func(p *store.Preview) {
			rescueMain(func() {
				if p == nil {
					r.ask("")
					return
				}
				r.rebuild(p)
			})
		})
	case errors.Is(err, store.ErrBackupOtherMac) && r.key == nil:
		r.ask(trAs("这份备份没设密码，要用原来的密钥才能打开。", "This backup has no password, so it needs the original key."))
	case err != nil:
		r.ask(tr("备份无法使用：") + errText(err))
	default:
		r.rebuild(p)
	}
}

func (r *rescue) askStartOver() {
	openSheet(confirmSpec{icon: "triangle-alert", danger: true, title: trAs("从空白重新开始？", "Start over with nothing?"),
		body: trAs("旧文件移到旁边的文件夹，不删除。以后找回了密钥或备份，还能用。", "Old files are moved to a folder next to the new ones, not deleted. You can still use them if you find the key or a backup."),
		ok:   trAs("重新开始", "Start over")}, func(ok bool) {
		rescueMain(func() {
			if !ok {
				r.ask("")
				return
			}
			r.rebuild(nil)
		})
	})
}

// rebuild 用备份重建，p 为 nil 则从空白开始。
func (r *rescue) rebuild(p *store.Preview) {
	fail := func(err error) {
		diag.Push("启动: 重建数据失败: %v", err)
		r.ask(tr("恢复失败：") + errText(err))
	}
	if r.key == nil {
		key, err := rescueKey(true)
		if err != nil {
			fail(err)
			return
		}
		r.key = key
	}
	old, err := store.RescueFromBackup(r.dir, r.key, p, r.point.Path == "", time.Now())
	if err != nil {
		fail(err)
		return
	}
	diag.Push("启动: 已重建数据（用备份=%v），旧文件在 %s", p != nil, filepath.Base(old))
	r.reopen(old)
}

// rescued：救回来以后告诉用户旧文件在哪。
func (a *app) rescued(old string) {
	a.showHUDForce("ok", trAs("数据打开了，旧文件留着没删", "Your data is open. Old files were kept."))
	a.hudOfferAction(trAs("在访达中显示", "Show in Finder"), "folder-open", func() { rescueShow(old) })
}
