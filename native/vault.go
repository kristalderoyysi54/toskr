package main

import (
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 存进笔记库：长期要留的笔记写成用户自己文件夹（Obsidian 等）里的普通文件，一张卡一个 .md（写法见 store/vault.go）。
// 只写出，不读回、不同步。

var ( // 测试替换
	vaultPick = func(missing string) string { // 选文件夹；missing：原来那个不在了。阻塞，后台调用
		msg := tr("以后存进笔记库的都写到这里。用 Obsidian 的话，选库里的一个文件夹。")
		if missing != "" {
			msg = fmt.Sprintf(tr("原来的「%s」不在了，重新选一个。"), filepath.Base(missing))
		}
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Title: tr("选择笔记库文件夹"), Directory: true, CreateDirectories: true, ButtonLabel: tr("选择"), Message: msg})
		if err != nil || len(paths) == 0 {
			return ""
		}
		return paths[0]
	}
	vaultOpen = func(args ...string) { _ = exec.Command("/usr/bin/open", args...).Start() }
)

// saveToVault：右键和批量条的「存进笔记库」。第一次（或文件夹不在了）先选文件夹；模糊的、带密钥的先确认，写出去就没有加密了。
func (a *app) saveToVault(notes []store.Note) {
	if len(notes) == 0 {
		return
	}
	dir, blur, secret := a.store.Settings().VaultDir, 0, 0
	for _, n := range notes {
		if a.withBlur(n).Blur {
			blur++
		}
		if heldSecret(n, a.scanRules()) {
			secret++
		}
	}
	pfGo(func() { // 选文件夹、确认都会停住等用户
		if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
			if dir = vaultPick(dir); dir == "" {
				return
			}
			a.onMain(func() { a.patchSettings(func(s *store.Settings) { s.VaultDir = dir }) })
		}
		if blur+secret > 0 && !confirmAsk(vaultAsk(dir, blur, secret)) {
			return
		}
		paths, imgs, err := a.store.SaveToVault(dir, notes)
		a.onMain(func() {
			if err != nil {
				a.showHUD("warn", tr("没存进笔记库"))
				a.hudSub = errText(err)
				a.hudOfferAction(tr("换个文件夹"), "folder-open", func() {
					a.patchSettings(func(s *store.Settings) { s.VaultDir = "" })
					a.saveToVault(notes)
				})
				return
			}
			a.showHUD("ok", fmt.Sprintf(tr("已存进「%s」"), preview(filepath.Base(dir), 8)))
			sub := filepath.Base(paths[0])
			if len(paths) > 1 {
				sub = trn("%d 条", len(paths))
			}
			if imgs > 0 {
				sub += tr("，") + trn("%d 张图", imgs)
			}
			a.hudOfferInline(tr("打开"), sub, func() { vaultOpen(vaultTarget(paths[0])...) })
		})
	})
}

func vaultAsk(dir string, blur, secret int) confirmSpec {
	s := confirmSpec{icon: "shield-alert", danger: true, title: tr("存成没有加密的文件？"),
		body:  tr("写进笔记库的是普通文件，能打开这个文件夹的人和同步软件都看得到。"),
		facts: []confirmFact{{label: tr("文件夹"), value: shortHome(dir)}}, ok: tr("照样存")}
	if blur > 0 {
		s.facts = append(s.facts, confirmFact{label: tr("模糊的"), value: trn("%d 条", blur)})
	}
	if secret > 0 {
		s.facts = append(s.facts, confirmFact{label: tr("带密钥的"), value: trn("%d 条", secret)})
	}
	return s
}

// vaultTarget：「打开」交给系统的参数。文件夹属于 Obsidian 库就在 Obsidian 里打开那一篇，不是就在访达里露出来。
func vaultTarget(path string) []string {
	for d := filepath.Dir(path); d != filepath.Dir(d); d = filepath.Dir(d) {
		if fi, err := os.Stat(filepath.Join(d, ".obsidian")); err == nil && fi.IsDir() {
			return []string{"obsidian://open?path=" + strings.ReplaceAll(url.QueryEscape(path), "+", "%20")}
		}
	}
	return []string{"-R", path}
}

// vaultSection：设置 →「数据与备份」里的一组。
func (a *app) vaultSection(c *ui.Context, s settingsTokens) setSection {
	dir := a.store.Settings().VaultDir
	r := setRow{title: tr("存进笔记库的文件夹"), hint: tr("还没选，第一次存的时候会问"),
		tip: tr("右键笔记 → 转换与导出 → 存进笔记库。一张卡写成一个 .md，图片放在旁边。写出去的是没有加密的普通文件，之后在两边改都不会互相影响。")}
	act := "选择…"
	if dir != "" {
		r.hint, r.tip, act = shortHome(dir), dir+"\n"+r.tip, "更改…"
	}
	r.control = func() {
		if button(c, s, act) {
			go func() {
				if p := vaultPick(""); p != "" {
					a.onMain(func() { a.patchSettings(func(x *store.Settings) { x.VaultDir = p }) })
				}
			}()
		}
	}
	return setSection{title: tr("笔记库"), rows: []setRow{r}}
}
