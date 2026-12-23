package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/store"
)

// 切换数据目录（同 Tauri 设置 → 数据 → 数据目录）与定期自动备份（同 Tauri lib/autoBackup.ts）。
// 默认目录（dataDir）里放指针文件 toskr-datadir.txt 指向自定义目录；诊断日志始终写默认目录。
// 切换流程：选文件夹 → 预检（空目录 = 迁移当前数据过去并核对；已有 Toskr 数据 = 直接加载）→ 写指针 → 重启。
// 原目录的数据不删。指针指向的目录启动时不可用（外置盘没挂载等）时退回默认目录并持续提示。

const dataDirPointer = "toskr-datadir.txt"

var defaultDir = dataDir // 测试替换成临时目录，免得写到真实的默认目录

// activeDataDir 读指针：没有指针用默认目录；指针指向的目录不可用时用默认目录并返回 missing。
func activeDataDir() (dir, missing string) { return resolveDataDir(defaultDir(), released()) }

// legacyPointerPath：旧版的数据目录指针（com.toskr.app/toskr-datadir.txt）。测试替换。
var legacyPointerPath = func() string { return filepath.Join(filepath.Dir(releaseDataDir()), dataDirPointer) }

// inheritedDataDir：正式版还没有自己的指针、默认目录里也还没有数据时，沿用旧版用户自定义的数据目录——
// 数据放在它下面的 v1 子目录（与旧版文件分开，理由同 dataDir）。之后在设置里换目录会写自己的指针；
// 换回默认目录后默认目录里有了数据，这里就不再生效。
func inheritedDataDir(def string) string {
	if _, err := os.Stat(filepath.Join(def, store.DataFile)); err == nil {
		return ""
	}
	raw, err := os.ReadFile(legacyPointerPath())
	p := strings.TrimSpace(string(raw))
	if err != nil || p == "" || !filepath.IsAbs(p) {
		return ""
	}
	sub := filepath.Join(p, "v1")
	if fi, err := os.Stat(p); err == nil && fi.IsDir() {
		_ = os.MkdirAll(sub, 0o700) // 旧目录在：建好子目录；不在（外置盘没挂载）则按「不可用」处理
	}
	return sub
}

func resolveDataDir(def string, inherit bool) (dir, missing string) {
	raw, err := os.ReadFile(filepath.Join(def, dataDirPointer))
	p := strings.TrimSpace(string(raw))
	if (err != nil || p == "") && inherit {
		p = inheritedDataDir(def)
	}
	if p == "" {
		return def, ""
	}
	if fi, err := os.Stat(p); err != nil || !fi.IsDir() || !filepath.IsAbs(p) {
		return def, p
	}
	return p, ""
}

// setDataDirPointer：dir 为空或就是默认目录时删除指针。
func setDataDirPointer(dir string) error {
	def := defaultDir()
	path := filepath.Join(def, dataDirPointer)
	if dir == "" || filepath.Clean(dir) == filepath.Clean(def) {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(dir+"\n"), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// dirPlan 是待确认的目录切换（设置窗主线程读写）。
type dirPlan struct {
	target string
	load   bool // true = 加载目标已有数据；false = 把当前数据迁移过去
	info   store.DirInfo
}

// planDataDir 预检目标目录，给出可执行的计划或拒绝原因。
func (a *app) planDataDir(target string) (*dirPlan, error) {
	target = filepath.Clean(target)
	if filepath.Clean(a.store.Dir()) == target {
		return nil, errors.New(tr("已经在使用这个目录"))
	}
	if store.SameOrNested(a.store.Dir(), target) {
		return nil, errors.New(tr("新目录不能在当前数据目录里面（或反过来）"))
	}
	info, err := store.InspectDir(target, a.store.Key())
	if err != nil {
		return nil, err
	}
	if info.Stray {
		return nil, errors.New(tr("该目录里有 media 文件夹但没有数据文件，请换一个空文件夹"))
	}
	return &dirPlan{target: target, load: info.HasData, info: info}, nil
}

// applyDataDir 执行计划：迁移（复制 + 核对）→ 写指针 → 重启。任一步失败都不写指针，继续用当前目录。
func (a *app) applyDataDir(p *dirPlan) error {
	if !p.load {
		info, err := a.store.CopyTo(p.target)
		if err != nil {
			return fmt.Errorf(tr("迁移失败，仍使用当前目录：%v"), err)
		}
		diag.Push("数据目录迁移完成 笔记=%d 任务=%d 媒体=%d → %s", info.Notes, info.Tasks, info.Media, p.target)
	} else if err := a.store.Flush(); err != nil {
		return err
	}
	if err := setDataDirPointer(p.target); err != nil {
		return err
	}
	diag.Push("数据目录切换到 %s（%s），重启生效", p.target, map[bool]string{true: "加载已有数据", false: "迁移"}[p.load])
	return nil
}

func dirInfoLine(i store.DirInfo) string {
	s := fmt.Sprintf(tr("笔记 %d · 任务 %d · 媒体 %d"), i.Notes, i.Tasks, i.Media)
	if !i.ModAt.IsZero() {
		s += fmt.Sprintf(tr(" · 最后写入 %s"), clockText(i.ModAt, "2006-01-02 15:04"))
	}
	return s
}

func (a *app) pickDataDir() {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: a.settingsWin, Title: tr("选择数据目录"), Directory: true,
		CreateDirectories: true, ButtonLabel: tr("选择"), Message: tr("选一个空文件夹迁移当前数据，或选已有 Toskr Native 数据的文件夹直接加载")})
	if err != nil || len(paths) == 0 {
		return
	}
	a.previewDataDir(paths[0])
}

func (a *app) previewDataDir(target string) {
	p, err := a.planDataDir(target)
	if err != nil {
		a.showHUD("warn", tr("不能切换到该目录：")+errText(err))
		return
	}
	a.dirPlan = p
}

// dataDirRows：数据目录行 + 预检结果行 + 启动时自定义目录不可用的提示。
func (a *app) dataDirRows(c *ui.Context, k tokens, s settingsTokens) []setRow {
	cur := a.store.Dir()
	custom := filepath.Clean(cur) != filepath.Clean(defaultDir())
	hint := shortHome(cur)
	if custom {
		hint += tr("（自定义）")
	}
	rows := []setRow{{title: tr("数据目录"), hint: hint, tip: cur, control: func() {
		ui.Row(c).Gap(6).Children(func() {
			if custom && button(c, s, "恢复默认") {
				a.previewDataDir(defaultDir())
			}
			if button(c, s, "更改…") {
				a.pickDataDir()
			}
		})
	}}}
	if a.dataDirMissing != "" {
		rows = append(rows, setRow{title: tr("自定义数据目录不可用"),
			hint: fmt.Sprintf(tr("%s 未找到（外置盘没接上？），本次只读打开默认目录；接上后点「重试」"), a.dataDirMissing), control: func() {
				ui.Row(c).Gap(6).Children(func() {
					if button(c, s, "改用默认目录") {
						a.useDefaultDir()
					}
					if button(c, s, "重试") {
						a.restartApp()
					}
				})
			}})
	}
	if p := a.dirPlan; p != nil {
		title, hint, act := tr("迁移当前数据到新目录"), tr("空目录：复制当前数据过去并逐条核对，然后重启使用新目录；原目录数据保留"), "迁移并重启"
		if p.load {
			title, hint, act = tr("加载该目录已有的数据"), tr("目标已有 Toskr Native 数据：")+dirInfoLine(p.info)+tr("。当前目录数据保留，可随时切回"), "加载并重启"
		}
		rows = append(rows, setRow{title: title, hint: p.target + " · " + hint, control: func() {
			ui.Row(c).Gap(6).Children(func() {
				if button(c, s, "取消") {
					a.dirPlan = nil
				}
				if button(c, s, act) {
					a.dirPlan = nil
					if err := a.applyDataDir(p); err != nil {
						a.showHUD("warn", errText(err))
						return
					}
					a.restartApp()
				}
			})
		}})
	}
	return rows
}

// ---- 定期自动备份 ----

func defaultAutoBackupDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Documents", appName()+" 自动备份")
}

func (a *app) autoBackupDir() string {
	return cmpOr(a.store.Settings().AutoBackupDir, defaultAutoBackupDir())
}

var (
	autoBackupRunning atomic.Bool
	backupFailAt      atomic.Int64 // 上次失败（UnixNano，0 = 无）：6 小时内不再自动重试
)

// runAutoBackup：到期（或 manual）时写一份加密完整备份并清理旧份；在调用方 goroutine 上执行。
func (a *app) runAutoBackup(manual bool, now time.Time) {
	if !manual && a.store.Held() != nil { // 只读打开的是默认目录的旧数据：不当作备份写出去
		return
	}
	st := a.store.Settings()
	var lastFail time.Time
	if v := backupFailAt.Load(); v != 0 {
		lastFail = time.Unix(0, v)
	}
	if !manual && !store.AutoBackupDue(st, now, lastFail) {
		return
	}
	if !autoBackupRunning.CompareAndSwap(false, true) {
		return
	}
	defer autoBackupRunning.Store(false)
	dir := a.autoBackupDir()
	onUI := func(fn func()) {
		if a.panel != nil {
			a.panel.Update(fn)
		} else {
			fn()
		}
	}
	fail := func(err error) {
		backupFailAt.Store(now.UnixNano())
		diag.Push("自动备份失败: %v", err)
		onUI(func() {
			a.backup.why = backupWhy(err)
			a.showHUDForce("warn", tr("自动备份失败：")+a.backup.why)
			a.redrawSettings()
		})
	}
	if !filepath.IsAbs(dir) {
		fail(errors.New(tr("备份目录必须是绝对路径")))
		return
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		fail(err)
		return
	}
	man, err := a.store.ExportBackup(filepath.Join(dir, store.AutoBackupName(now)))
	if err != nil {
		fail(err)
		return
	}
	pruned, _ := store.PruneAutoBackups(dir, st.BackupKeep())
	backupFailAt.Store(0)
	cur := a.store.Settings()
	cur.AutoBackupAt = now
	_ = a.store.SetSettings(cur)
	diag.Push("自动备份完成 笔记=%d 媒体=%d 清理旧备份=%d 目录=%s", man.Counts["notes"], len(man.Media), pruned, dir)
	names, _ := store.AutoBackups(dir)
	onUI(func() {
		a.backup = backupState{dir: dir, n: len(names)}
		a.redrawSettings()
	})
	if manual {
		msg := fmt.Sprintf(tr("已备份 %d 条笔记、%d 个媒体"), man.Counts["notes"], len(man.Media))
		if pruned > 0 {
			msg += fmt.Sprintf(tr("，清理旧备份 %d 份"), pruned)
		}
		onUI(func() { a.showHUD("ok", msg) })
	}
}

// backupState：自动备份那一行要写的情况。失败原因只在内存里：重启 2 分钟后会重新跑一次。
type backupState struct {
	why string // 最近一次失败的原因，空 = 没失败
	dir string // n 是哪个目录里的
	n   int    // 那里有几份
}

const backupStaleDays = 3 // 这么多天没备份成，左栏出琥珀小点

func backupWhy(err error) string {
	switch {
	case errors.Is(err, os.ErrPermission):
		return trAs("没有写入权限", "No permission to write there")
	case errors.Is(err, syscall.ENOSPC):
		return trAs("磁盘空间不够", "Not enough disk space")
	case errors.Is(err, syscall.EROFS):
		return trAs("那里只能读、不能写", "That location is read-only")
	case errors.Is(err, os.ErrNotExist), errors.Is(err, syscall.ENOTDIR):
		return trAs("找不到备份位置", "Backup location not found")
	}
	return errText(err)
}

// backupStale：备份一直失败，且超过 3 天没成功（或从没成功过）；返回悬停说明，空 = 没事。
func (a *app) backupStale() string {
	st := a.store.Settings()
	if st.AutoBackupOff || a.backup.why == "" || !st.AutoBackupAt.IsZero() && a.clock().Sub(st.AutoBackupAt) < backupStaleDays*24*time.Hour {
		return ""
	}
	return trAs("自动备份一直没成功", "Automatic backup keeps failing")
}

// countBackups：备份位置里有几份，放后台数（可能在外置盘或网盘上）。
func (a *app) countBackups() {
	dir := a.autoBackupDir()
	if a.backup.dir == dir {
		return
	}
	a.backup.dir, a.backup.n = dir, 0
	go func() {
		names, _ := store.AutoBackups(dir)
		a.onMain(func() {
			if a.backup.dir == dir {
				a.backup.n = len(names)
				a.redrawSettings()
			}
		})
	}()
}

// pickBackupDir：选备份位置；上次失败过就马上在新位置备份一次。
func (a *app) pickBackupDir() {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: a.settingsWin, Title: tr("选择备份位置"), Directory: true, CreateDirectories: true})
	if err != nil || len(paths) == 0 {
		return
	}
	cur := a.store.Settings()
	cur.AutoBackupDir = paths[0]
	_ = a.store.SetSettings(cur)
	if a.backup.why != "" {
		go a.runAutoBackup(true, time.Now())
	}
}

// backupStatusRow：备份正常 / 失败 + 原因，一直写着，不只靠那几秒的气泡。
func (a *app) backupStatusRow(c *ui.Context, k tokens, s settingsTokens, st store.Settings) setRow {
	now := a.clock()
	r := setRow{title: tr("尚未备份"), hint: tr("启动 2 分钟后自动执行")}
	act := tr("立即备份")
	if !st.AutoBackupAt.IsZero() {
		r.title, r.dot, r.hint = trAs("备份正常", "Backed up"), "ok", shortDay(st.AutoBackupAt, now)
		if a.backup.n > 0 {
			r.hint += trn(" · 共 %d 份", a.backup.n)
		}
	}
	failed := a.backup.why != ""
	if failed {
		r.title, r.dot, r.hint, act = trAs("备份失败", "Backup failed"), "bad", a.backup.why, tr("重试")
		if !st.AutoBackupAt.IsZero() {
			r.hint += fmt.Sprintf(trAs(" · 上次成功是 %s", " · Last backup %s"), shortDay(st.AutoBackupAt, now))
		}
	}
	r.control = func() {
		a.countBackups()
		busy := autoBackupRunning.Load()
		if busy {
			act = tr("备份中…")
		}
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			if failed && linkButton(c, k, "backup-move", trAs("换位置…", "Change location…")) {
				a.pickBackupDir()
			}
			if button(c, s, act) && !busy {
				go a.runAutoBackup(true, time.Now())
			}
		})
	}
	return r
}

func (a *app) autoBackupRows(c *ui.Context, k tokens, s settingsTokens) []setRow {
	st := a.store.Settings()
	on := !st.AutoBackupOff
	hint := tr("每天一次，只能在本机恢复")
	if a.store.HasBackupPassword() {
		hint = trAs("每天一次，用备份密码可以在别的电脑恢复", "Once a day. Opens on another Mac with your backup password.")
	}
	rows := []setRow{{title: tr("定期自动备份"), hint: hint, control: func() {
		if toggle(c, s, &on) {
			cur := a.store.Settings()
			cur.AutoBackupOff = !on
			_ = a.store.SetSettings(cur)
		}
	}}}
	if !on {
		return rows
	}
	rows = append(rows,
		a.backupStatusRow(c, k, s, st),
		setRow{title: tr("备份位置"), hint: shortHome(a.autoBackupDir()), tip: a.autoBackupDir(), control: func() {
			ui.Row(c).Gap(6).Children(func() {
				if st.AutoBackupDir != "" && button(c, s, "恢复默认") {
					cur := a.store.Settings()
					cur.AutoBackupDir = ""
					_ = a.store.SetSettings(cur)
				}
				if button(c, s, "选择…") {
					a.pickBackupDir()
				}
			})
		}},
		setRow{title: tr("保留份数"), control: func() {
			opts := make([][2]string, len(store.AutoBackupKeepOptions))
			for i, n := range store.AutoBackupKeepOptions {
				opts[i] = [2]string{itoa(n), trn("%d 份", n)}
			}
			if v, ok := miniSegmented(c, k, itoa(st.BackupKeep()), opts); ok {
				cur := a.store.Settings()
				fmt.Sscan(v, &cur.AutoBackupKeep)
				_ = a.store.SetSettings(cur)
			}
		}},
	)
	return rows
}

// useDefaultDir：自定义目录没接上时，用户明确改用默认目录——清掉指针、解除只读（此后的修改存在默认目录）。
func (a *app) useDefaultDir() {
	if err := setDataDirPointer(""); err != nil {
		a.showHUD("warn", errText(err))
		return
	}
	a.dataDirMissing = ""
	a.store.SetHold(nil)
	a.ensureSecretFrom()
	diag.Push("数据目录: 改用默认目录，解除只读")
	a.showHUD("ok", tr("已改用默认目录，可以正常保存"))
}
