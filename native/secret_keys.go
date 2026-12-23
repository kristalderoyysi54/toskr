package main

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 秘文的共享密钥：添加（设置页、秘文页、解不开的卡片共用）、查看、改名称和备注。

type secretKeyUI struct {
	cardFor     string // 哪张解不开的卡片正在添加密钥，加完自动解它
	show, edit  string // 设置里展开「查看」「改名称和备注」的密钥
	label, note string
}

// addSecretKey 用草稿（newKeyLabel / newKeyPass / newKeyNote）添加一把；没填密钥返回 false。
func (a *app) addSecretKey() bool {
	if strings.TrimSpace(a.newKeyPass) == "" {
		a.showHUD("warn", tr("密钥不能为空"))
		return false
	}
	key := store.SecretKey{ID: fmt.Sprintf("k%d", time.Now().UnixNano()), Label: strings.TrimSpace(a.newKeyLabel),
		Passphrase: a.newKeyPass, Note: strings.TrimSpace(a.newKeyNote), CreatedAt: time.Now()}
	a.patchSettings(func(x *store.Settings) {
		x.SecretKeys = append(slices.Clone(x.SecretKeys), key)
		if x.SecretDefaultKeyID == "" {
			x.SecretDefaultKeyID = key.ID
		}
	})
	a.newKeyLabel, a.newKeyPass, a.newKeyNote = "", "", ""
	return true
}

func (a *app) patchSecretKey(id string, fn func(*store.SecretKey)) {
	a.patchSettings(func(x *store.Settings) {
		x.SecretKeys = slices.Clone(x.SecretKeys)
		for i := range x.SecretKeys {
			if x.SecretKeys[i].ID == id {
				fn(&x.SecretKeys[i])
			}
		}
	})
}

// secretKeyForm：秘文页里的添加表单。title 为空时（卡片里）不写标题、带「取消」。
func (a *app) secretKeyForm(c *ui.Context, k tokens, title string) {
	add := func() {
		if !a.addSecretKey() {
			return
		}
		id := a.secretUI.cardFor
		a.secretUI.cardFor = ""
		if i := slices.IndexFunc(a.secrets, func(s store.Secret) bool { return s.ID == id }); i >= 0 {
			a.openSecretCard(a.secrets[i], a.store.Settings())
			return
		}
		a.showHUD("ok", trAs("共享密钥已添加", "Shared key added"))
	}
	field := func(v *string, ph string, secret bool) {
		ui.Row(c).FillWidth().Height(30).Padding(0, 8).Radius(rr(8)).Border(1, k.inputBorder).AlignItems(ui.Center).Children(func() {
			in := ui.TextInputBase(c, v).Grow(1).Font(fontSans).FontSize(12).FixedLineHeight(17).TextColor(k.fg).PlaceholderColor(k.muted).Placeholder(ph).Label(ph)
			if secret {
				in.Password()
			}
			in.OnTextKey(func(key ui.TextKey) bool {
				switch key.Key {
				case ui.KeyEnter:
					*v = key.Text()
					add()
					return true
				case ui.KeyEscape:
					if title == "" {
						a.secretUI.cardFor = ""
						return true
					}
				}
				return false
			})
		})
	}
	ui.Column(c).Gap(6).Key("skey-form").Children(func() {
		if title != "" {
			text(c, title, 13, 18, 600, k.fg)
			text(c, trAs("两边填同一个密钥，才能互相解开", "Both sides enter the same key to read each other"), 11, 16, 400, k.muted).Wrap().Margin(-4, 0, 2, 0)
		}
		field(&a.newKeyLabel, trAs("给谁", "Who it's for"), false)
		field(&a.newKeyPass, trAs("共享密钥", "Shared key"), true)
		ui.Row(c).Margin(2, 0, 0, 0).Gap(10).AlignItems(ui.Center).Justify(ui.End).Children(func() {
			if title == "" && linkButton(c, k, "skey-cancel", tr("取消")) {
				a.secretUI.cardFor = ""
				a.newKeyLabel, a.newKeyPass = "", ""
			}
			if primaryButton(c, k, "skey-add", tr("添加")) {
				add()
			}
		})
	})
}

// addKeyForCard：解不开的卡片点「添加密钥」。一把都没有时表单在页顶，不在卡片里再放一份。
func (a *app) addKeyForCard(id string) {
	a.secretUI.cardFor = id
	a.newKeyLabel, a.newKeyPass, a.newKeyNote = "", "", ""
}

// openSecretsFor：从气泡过来，翻到秘文页并展开那张卡的添加表单。
func (a *app) openSecretsFor(id string) {
	a.switchPage(pageNotes)
	a.noteSub, a.query = subSecret, ""
	a.reload()
	a.addKeyForCard(id)
	if a.panel != nil {
		a.showPanel()
	}
}

// secretKeyRow：设置里的一把共享密钥，操作收在「⋯」里。
func (a *app) secretKeyRow(c *ui.Context, k tokens, s settingsTokens, st store.Settings, key store.SecretKey) setRow {
	hint := tr("创建于 ") + key.CreatedAt.Format("2006-01-02")
	if key.Note != "" {
		hint = key.Note + " · " + hint
	}
	if key.ID == st.SecretDefaultKeyID {
		hint = tr("默认 · ") + hint
	}
	name := cmpOr(key.Label, tr("未命名密钥"))
	u := &a.secretUI
	row := setRow{title: name, hint: hint, control: func() {
		a.iconButtonElement(c, k, "ellipsis", 28, 16, name+tr("：")+tr("更多")).Menu(func(m *ui.Menu) {
			show := trAs("显示密钥", "Show key")
			if u.show == key.ID {
				show = trAs("收起密钥", "Hide key")
			}
			if m.Item(show).Chosen() {
				if u.show == key.ID {
					u.show = ""
				} else {
					u.show, u.edit = key.ID, ""
				}
			}
			if m.Item(trAs("复制密钥", "Copy key")).Chosen() {
				a.copySecretKey(key)
			}
			if m.Item(trAs("改名称和备注", "Edit name and note")).Chosen() {
				u.edit, u.show, u.label, u.note = key.ID, "", key.Label, key.Note
			}
			if key.ID != st.SecretDefaultKeyID && m.Item(tr("设为默认")).Chosen() {
				a.patchSettings(func(x *store.Settings) { x.SecretDefaultKeyID = key.ID })
			}
			m.Separator()
			if m.Item(tr("删除")).Chosen() {
				a.confirmRemoveSecretKey(key)
			}
		})
	}}
	switch key.ID {
	case u.show:
		row.foldBelow, row.below = true, func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				hold := ui.Row(c).Height(28).Padding(0, 10).Gap(6).Radius(rr(10)).Border(1, s.btnBorder).Background(s.btn).AlignItems(ui.Center).Shrink(0).
					Key("skey-hold").Role(ui.RoleButton).Label(trAs("按住查看", "Hold to view"))
				shown := strings.Repeat("•", 12)
				if hold.Pressed() {
					shown = key.Passphrase
				}
				hold.Children(func() {
					licon(c, "eye", 13, s.btnFg)
					text(c, trAs("按住查看", "Hold to view"), 12, 17, 500, s.btnFg).SingleLine()
				})
				text(c, shown, 12, 18, 500, k.fg).Font(fontMono).Wrap().Grow(1).Basis(0)
			})
		}
	case u.edit:
		row.foldBelow, row.below = true, func() {
			ui.Row(c).Wrap().Gap(6).AlignItems(ui.Center).Children(func() {
				textField(c, k, s, &u.label, 160, tr("给谁 / 场景"), false)
				textField(c, k, s, &u.note, 220, tr("备注（可选）"), false)
				if button(c, s, "保存") {
					a.patchSecretKey(key.ID, func(x *store.SecretKey) { x.Label, x.Note = strings.TrimSpace(u.label), strings.TrimSpace(u.note) })
					u.edit = ""
				}
				if linkButton(c, k, "skey-edit-cancel", tr("取消")) {
					u.edit = ""
				}
			})
		}
	}
	return row
}

func (a *app) copySecretKey(key store.SecretKey) {
	a.copyPrivate(key.Passphrase)
	a.showHUD("ok", trAs("密钥已复制，不进剪贴历史", "Key copied; kept out of clipboard history"))
}
