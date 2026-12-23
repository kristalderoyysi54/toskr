package main

import (
	"errors"
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/store"
)

// 备份密码与整份恢复的确认窗（设置 › 数据与备份）。密码怎么用见 store/backup_password.go。

const backupPassMin = 8

var (
	openSheet = openConfirm // 测试替换

	backupSavePath = func(a *app) string { // 测试替换
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{Parent: a.settingsWin, Title: tr("导出备份"),
			DefaultPath: "Toskr-" + time.Now().Format("20060102-1504") + ".toskr-backup",
			Filters:     []mygo.FileFilter{{Name: tr("Toskr 备份"), Extensions: []string{"toskr-backup"}}}})
		if err != nil {
			return ""
		}
		return path
	}
)

func passField(c *ui.Context, k tokens, v *string, label string) ui.Element {
	return formInput(c, k, v, label).Password().Label(label)
}

// askBackupPassword：设置（或更改）备份密码。export = 点「导出…」时还没设，设完接着导出，也可以不设直接导出。
func (a *app) askBackupPassword(export bool) {
	had := a.store.HasBackupPassword()
	var pw, again string
	s := confirmSpec{icon: "key-round", title: trAs("设个备份密码", "Set a backup password"),
		body: trAs("换了电脑，用它打开备份。自动备份也会用上。", "Use it to open backups on another Mac. Automatic backups use it too."),
		note: trAs("忘了就打不开，Toskr 不保存这个密码。", "Toskr doesn't store it. If you forget it, the backup can't be opened."),
		ok:   trAs("设置密码", "Set password")}
	switch {
	case export:
		s.ok = trAs("设置密码并导出", "Set password and export")
		s.link, s.onLink = trAs("只在本机用，直接导出", "Only for this Mac, export now"), a.exportBackup
	case had:
		s.title = trAs("更改备份密码", "Change backup password")
		s.note = trAs("以前的备份仍用旧密码打开。", "Earlier backups still open with the old password.") + s.note
		s.link, s.onLink = trAs("以后不用密码", "Stop using a password"), func() {
			if err := a.store.SetBackupPassword(""); err != nil {
				a.showHUD("warn", errText(err))
				return
			}
			a.showHUD("ok", trAs("以后的备份只能在本机打开", "New backups open on this Mac only"))
		}
	}
	s.form = func(c *ui.Context, k tokens) (changed, submit bool) {
		one := passField(c, k, &pw, trAs("密码", "Password")).AutoFocus()
		two := passField(c, k, &again, trAs("再输一次", "Repeat password"))
		return one.Changed() || two.Changed(), one.Submitted() || two.Submitted()
	}
	s.try = func() string {
		switch {
		case utf8.RuneCountInString(pw) < backupPassMin:
			return fmt.Sprintf(trAs("至少 %d 个字符", "Use at least %d characters"), backupPassMin)
		case pw != again:
			return trAs("两次输入的不一样", "The passwords don't match")
		}
		if err := a.store.SetBackupPassword(pw); err != nil {
			return errText(err)
		}
		return ""
	}
	openSheet(s, func(ok bool) {
		pw, again = "", ""
		switch {
		case ok && export:
			a.exportBackup()
		case ok:
			a.showHUD("ok", trAs("备份密码已设置，以后的备份都会用上", "Backup password set for new backups"))
		}
	})
}

// exportBackup：选位置并导出。等确认窗收起后再弹存储面板。
func (a *app) exportBackup() {
	a.onMain(func() {
		path := backupSavePath(a)
		if path == "" {
			return
		}
		man, err := a.store.ExportBackup(path)
		if err != nil {
			a.showHUD("warn", tr("导出失败：")+errText(err))
			return
		}
		a.showHUD("ok", trn("已导出：笔记 %d · 图片 %d", man.Counts["notes"], len(man.Media)))
	})
}

// openBackup：校验选中的备份。设了密码又不能用本机密钥打开的，先问密码，输错就地重试。
func (a *app) openBackup(path string) {
	inspect := func(pw string) (*store.Preview, error) { return a.store.InspectBackupWith(path, pw) }
	p, err := inspect("")
	if !errors.Is(err, store.ErrBackupPassword) {
		if err != nil {
			a.showHUD("warn", tr("备份无法使用：")+errText(err))
			return
		}
		importPreview = p
		return
	}
	askOpenPassword(trAs("这份备份来自别的电脑，或本机的钥匙串重置过。", "This backup is from another Mac, or this Mac's Keychain was reset."), inspect, func(p *store.Preview) {
		if p != nil {
			importPreview = p
		}
		a.invalidateAll()
	})
}

// askOpenPassword：问备份密码，打开了交给 done；取消则交 nil。
func askOpenPassword(body string, inspect func(pw string) (*store.Preview, error), done func(*store.Preview)) {
	var pw string
	var got *store.Preview
	openSheet(confirmSpec{icon: "lock", title: trAs("输入备份密码", "Enter the backup password"), body: body,
		ok: trAs("打开备份", "Open backup"),
		form: func(c *ui.Context, k tokens) (changed, submit bool) {
			in := passField(c, k, &pw, trAs("密码", "Password")).AutoFocus()
			return in.Changed(), in.Submitted()
		},
		try: func() string {
			p, err := inspect(pw)
			switch {
			case errors.Is(err, store.ErrBackupPassword):
				return trAs("请输入密码", "Enter the password")
			case errors.Is(err, store.ErrBackupWrongPassword):
				return trAs("密码不对，再试一次", "Wrong password. Try again.")
			case err != nil:
				return tr("备份无法使用：") + errText(err)
			}
			got = p
			return ""
		}}, func(bool) { pw = ""; done(got) })
}

// askReplaceBackup：整份恢复前确认，可以同时带回模板、化名、共享密钥和规则（本机还没有这些时默认勾上）。
func (a *app) askReplaceBackup(p *store.Preview) {
	own := p.HasOwnContent() && !a.store.HasOwnContent()
	n := p.Manifest.Counts
	s := confirmSpec{icon: "database", danger: true, title: trAs("用备份替换本机数据？", "Replace this Mac's data with the backup?"),
		body: trAs("笔记、任务、订阅、秘文和消息换成备份里的，其他设置不变。", "Notes, tasks, subscriptions, secrets and messages are replaced. Other settings stay."),
		facts: []confirmFact{
			{label: trAs("备份时间", "Backup"), value: clockText(p.Manifest.CreatedAt, "2006-01-02 15:04")},
			{label: tr("内容"), value: trn("笔记 %d · 任务 %d · 账单 %d · 秘文 %d", n["notes"], n["tasks"], n["bills"], n["secrets"])},
		},
		note: trAs("恢复前会先存一个恢复点，可以退回。", "A restore point is saved first, so you can go back."),
		ok:   tr("整份恢复")}
	if p.HasOwnContent() {
		s.form = func(c *ui.Context, k tokens) (changed, submit bool) {
			ui.Column(c).FillWidth().Children(func() {
				if fuseCheckLine(c, k, "own", trAs("同时带回模板、化名、共享密钥和规则", "Also bring back templates, aliases, shared keys and rules"), own) {
					own = !own
				}
				text(c, trAs("本机已有的保留，主题和快捷键不动", "Keeps what's here. Theme and shortcuts don't change."), 11, 16, 400, k.muted).Padding(0, 0, 0, 23)
			})
			return false, false
		}
	}
	openSheet(s, func(ok bool) {
		if !ok {
			return
		}
		importPreview = nil
		if err := a.store.ReplaceFromBackup(p, own); err != nil {
			a.showHUD("warn", tr("恢复失败：")+errText(err))
			return
		}
		diag.Push("数据: 整份恢复 笔记=%d 带回自建内容=%v", n["notes"], own)
		msg := trAs("已换成备份里的笔记、任务、订阅和秘文", "Notes, tasks, subscriptions and secrets restored")
		if own {
			msg = trAs("已换成备份里的数据，模板、化名、密钥和规则也带回来了", "Data restored, along with templates, aliases, keys and rules")
		}
		a.showHUD("ok", msg)
		a.recovery = a.store.RecoveryPoints()
		a.reload()
		a.invalidateAll()
	})
}

func (a *app) backupPasswordRow(c *ui.Context, k tokens, s settingsTokens) setRow {
	row := setRow{title: trAs("备份密码", "Backup password")}
	if !a.store.HasBackupPassword() {
		row.hint = trAs("没设密码的备份只能在这台电脑打开", "Without one, backups open on this Mac only")
		row.control = func() {
			if button(c, s, trAs("设置…", "Set…")) {
				a.askBackupPassword(false)
			}
		}
		return row
	}
	row.hint = trAs("在别的电脑上打开备份时要输入", "Needed to open backups on another Mac")
	row.control = func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			grantedPill(c, k, trAs("已设置", "Set"))
			if linkButton(c, k, "backup-pass", trAs("更改密码…", "Change password…")) {
				a.askBackupPassword(false)
			}
		})
	}
	return row
}
