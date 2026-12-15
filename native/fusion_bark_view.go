package main

import (
	"context"
	"errors"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/toskr/native/internal/store"
)

// 本机共用一台设备。页面只留服务名和摘要，保存后清空输入，后台发送时重新读取并比对。
func (a *app) fuseLoadBark() {
	d := &a.bark
	if d.busy {
		return
	}
	d.busy = true
	fuseAsync(func() {
		b, err := readBarkTarget()
		a.onMain(func() {
			d.busy, d.loaded = false, true
			if err == nil {
				d.host, d.id = b.host, b.id()
			} else if !errors.Is(err, mygo.ErrSecretNotFound) {
				d.status = barkFailed(trAs("无法读取 Bark 钥匙串", "Cannot read Bark from Keychain"))
			}
			a.barkRepaint()
		})
	})
}

func (a *app) fuseSaveBark(remove bool) {
	d := &a.bark
	target, ok := parseBarkTarget(d.input)
	if !remove && !ok {
		d.status = barkFailed(trAs("请粘贴设备密钥或 HTTPS 推送地址", "Paste a device key or HTTPS push URL"))
		return
	}
	d.busy = true
	d.status = fuseBarkStatus{}
	previous := d.host
	d.host = ""
	if f := a.fuse; f != nil {
		f.tools.stopBark()
	}
	a.fuseToolsRepaint()
	fuseAsync(func() {
		var err error
		if remove {
			err = barkVault.Delete(barkKeychainItem)
		} else {
			err = barkVault.Set(barkKeychainItem, []byte(target.address()))
		}
		a.onMain(func() {
			d.busy = false
			if err != nil && !(remove && errors.Is(err, mygo.ErrSecretNotFound)) {
				d.host = previous
				d.status = barkFailed(trAs("钥匙串更新失败，请重试", "Keychain update failed"))
			} else {
				d.resetForm()
				d.loaded = true
				if remove {
					d.host, d.id = "", [32]byte{}
					a.showHUD("info", trAs("已移除本机 Bark 设备", "Bark device removed"))
				} else {
					d.host, d.id = target.host, target.id()
					a.showHUD("ok", trAs("Bark 设备已存入钥匙串", "Bark saved in Keychain"))
				}
			}
			a.barkRepaint()
		})
	})
}

func (a *app) fuseTestBark() {
	d := &a.bark
	id := d.id
	d.busy = true
	d.status = fuseBarkStatus{text: trAs("正在发送测试推送…", "Sending test push…")}
	fuseAsync(func() {
		result := sendBark(context.Background(), id, "Toskr", trAs("Bark 测试通知", "Bark test notification"))
		a.onMain(func() {
			d.busy, d.status = false, result
			a.barkRepaint()
		})
	})
}

func (a *app) barkRepaint() {
	if a.settingsWin != nil {
		a.settingsWin.Invalidate()
	}
	a.fuseToolsRepaint()
}

func (a *app) barkSection(c *ui.Context, k tokens, s settingsTokens) setSection {
	return setSection{title: trAs("远程提醒", "Remote alerts"), rows: []setRow{{
		title: trAs("Bark 手机推送", "Bark push"), icon: "send",
		hint: trAs("本机共用一台设备，密钥保存在钥匙串。在「命中后执行 → 通知」中开启推送。", "One device per Mac. The key stays in Keychain. Enable push under On match → Notify."),
		below: func() {
			d := &a.bark
			if !d.loaded && !d.busy && a.panel != nil {
				a.fuseLoadBark()
			}
			row := ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Center)
			row.Children(func() {
				switch {
				case d.busy:
					if d.status.text == "" {
						text(c, trAs("正在核对设备…", "Checking device…"), 12, 17, 450, k.muted)
					}
				case d.removing:
					text(c, trAs("移除后，本机所有规则都将停止推送。", "Removing this device stops all pushes on this Mac."), 12, 17, 500, k.amberText).Grow(1).Basis(0).Wrap()
					if linkButton(c, k, "cancel-remove-bark", tr("取消")) {
						d.resetForm()
					}
					if button(c, s, trAs("确认移除", "Remove device")) {
						a.fuseSaveBark(true)
					}
				case d.host == "" || d.changing:
					ph := trAs("粘贴 Bark 推送地址或设备密钥", "Paste a Bark URL or key")
					ui.Column(c).Grow(1).Basis(0).Children(func() {
						if formInput(c, k, &d.input, ph).Password().Label(ph).Changed() {
							d.status = fuseBarkStatus{}
						}
					})
					if !d.changing && d.status.failed && linkButton(c, k, "read-bark", trAs("重新读取", "Reload")) {
						d.resetForm()
						a.fuseLoadBark()
					}
					if d.changing && linkButton(c, k, "cancel-bark", tr("取消")) {
						d.resetForm()
					}
					if primaryButton(c, k, "save-bark", trAs("保存设备", "Save device")) {
						a.fuseSaveBark(false)
					}
				default:
					licon(c, "circle-check", 14, k.ok)
					host := text(c, d.host, 12, 17, 500, k.fg).Grow(1).Basis(0).SingleLine()
					if textW(c, d.host, 12, 500) > 220 {
						tipOf(c, host, d.host)
					}
					if button(c, s, trAs("测试推送", "Test push")) {
						a.fuseTestBark()
					}
					if linkButton(c, k, "change-bark", trAs("更换", "Change")) {
						d.resetForm()
						d.changing = true
					}
					if linkButton(c, k, "remove-bark", trAs("移除设备", "Remove device")) {
						d.resetForm()
						d.removing = true
					}
				}
			})
			if d.jump {
				row.ScrollIntoView()
				d.jump = false
			}
			if b, ok := parseBarkTarget(d.input); ok && !d.busy && d.status.text == "" {
				tipOf(c, text(c, trAs("推送服务 · ", "Server · ")+b.host, 11, 16, 450, k.muted).SingleLine(), b.host)
			}
			d.status.view(c, k)
		},
	}}}
}

func (s fuseBarkStatus) view(c *ui.Context, k tokens) {
	if s.text == "" {
		return
	}
	col := k.muted
	if s.failed {
		col = k.amberText
	}
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(5).Children(func() {
		licon(c, "send", 12, col)
		text(c, s.text, 11, 16, 500, col).Grow(1).Basis(0).Wrap()
	})
}

func (a *app) fuseBarkEditor(c *ui.Context, k tokens, r *store.FusionRule) {
	t := &a.fuse.tools
	d := &a.bark
	ui.Column(c).FillWidth().Gap(6).Key("bark-device").Children(func() {
		if r.Action != "" {
			ui.Box(c).FillWidth().Height(1).Background(k.inputBorder)
		}
		ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
			title := trAs("Bark 手机推送", "Bark push")
			label := ui.Row(c).Grow(1).Gap(6).AlignItems(ui.Center).Role(ui.RoleButton).Label(title).Key("bark-switch")
			label.Children(func() {
				text(c, title, 12, 17, 550, k.fg)
				if r.Action != "" {
					text(c, trAs("同时通知", "Also notify"), 11, 16, 450, k.muted)
				}
			})
			changed := toggle(c, stok(c), &r.Bark)
			if label.Clicked() {
				r.Bark = !r.Bark
				changed = true
			}
			if changed {
				t.feedback = ""
				t.bark.resetForm()
				t.bark.open = r.Bark || r.Action == ""
				t.bark.reveal = r.Bark
			}
		})
		if !r.Bark {
			if r.Action == "" {
				fuseTip(c, k, trAs("关闭时仅在右栏提醒。", "When off, alerts stay in the sidebar."))
			}
			return
		}
		ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
			name, link := d.host, trAs("设备设置", "Device settings")
			icon, col := "circle-check", k.ok
			if name == "" {
				icon, col = "circle-alert", k.amberText
				name, link = trAs("未配置设备", "No device"), trAs("去设置", "Set up")
				if d.busy {
					name = trAs("正在核对设备…", "Checking device…")
				}
			}
			licon(c, icon, 13, col)
			host := text(c, name, 12, 17, 450, k.muted).Grow(1).Basis(0).SingleLine()
			if textW(c, name, 12, 450) > 140 {
				tipOf(c, host, name)
			}
			if fuseAreaLink(c, k, "bark-settings", "settings-2", link) {
				t.feedback = ""
				d.jump = true
				a.setJump = "融合"
				a.openSettings()
			}
		})
		if !r.BarkOptions.Results {
			ph := trAs("提醒语（选填），例如 构建完成", "Optional message, e.g. Build ready")
			if formInput(c, k, &r.BarkText, ph).Label(ph).Changed() {
				t.feedback = ""
			}
		}
		hint := t.barkOptionsView(c, k, r)
		if t.bark.reveal {
			hint.ScrollIntoView()
			t.bark.reveal = false
		}
	})
}

func (t *fuseTools) barkOptionsView(c *ui.Context, k tokens, r *store.FusionRule) ui.Element {
	d, o := &t.bark, &r.BarkOptions
	mode := trAs("命中时", "Match")
	if o.Results {
		mode = trAs("按结果", "Result")
	}
	title := trAs("推送策略", "Delivery")
	row := ui.Row(c).FillWidth().Height(24).AlignItems(ui.Center).Gap(5).Role(ui.RoleButton).Label(title).Key("bark-options")
	row.Children(func() {
		licon(c, "settings-2", 13, k.muted)
		text(c, title, 12, 17, 500, k.fg).Grow(1)
		summary := trAs("冷却 ", "Gap ") + barkDuration(barkInterval(*o))
		switch o.Frequency {
		case "first":
			summary = trAs("仅首次", "First")
		case "every":
			summary = trAs("每次", "Every")
		case "digest":
			summary = trAs("汇总 ", "Digest ") + barkDuration(barkInterval(*o))
		}
		if o.IdleSeconds > 0 {
			summary += " · " + trAs("空闲 ", "Idle ") + barkDuration(o.IdleSeconds)
		}
		if o.Seconds < 0 {
			summary = trAs("请检查间隔", "Invalid interval")
		}
		text(c, mode+" · "+summary, 11, 16, 450, k.muted).SingleLine()
		icon := "chevron-right"
		if d.expanded {
			icon = "chevron-down"
		}
		licon(c, icon, 12, k.muted)
	})
	if row.Clicked() {
		d.expanded = !d.expanded
		d.reveal = d.expanded
	}
	if !d.expanded {
		return row
	}
	fields := ui.Column(c).FillWidth().Gap(6)
	fields.Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
			lbl := trAs("离开电脑才推送", "Only when idle")
			on := o.IdleSeconds > 0
			b := text(c, lbl, 12, 17, 500, k.fg).Grow(1).Role(ui.RoleButton).Label(lbl)
			if toggle(c, stok(c), &on) || b.Clicked() {
				if o.IdleSeconds == 0 {
					o.IdleSeconds = 60
					d.reveal = true
				} else {
					o.IdleSeconds = 0
				}
			}
		})
		if o.IdleSeconds > 0 {
			ui.Row(c).AlignItems(ui.Center).Gap(4).Children(func() {
				text(c, trAs("键鼠空闲", "Idle for"), 11, 16, 450, k.muted).Grow(1)
				for i, sec := range []int{30, 60, 300, 600} {
					label := []string{trAs("30 秒", "30s"), trAs("1 分钟", "1m"), trAs("5 分钟", "5m"), trAs("10 分钟", "10m")}[i]
					if optionChip(c, k, "idle-"+itoa(sec), label, sec == o.IdleSeconds) {
						o.IdleSeconds = sec
					}
				}
			})
		}
		ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
			text(c, trAs("通知时机", "Notify"), 12, 17, 500, k.fg).Grow(1)
			for i, name := range []string{trAs("命中时", "On match"), trAs("按结果", "On result")} {
				if optionChip(c, k, "bark-trigger-"+itoa(i), name, o.Results == (i == 1)) {
					o.Results = i == 1
					t.feedback = ""
					d.reveal = true
				}
			}
		})
		if o.Results {
			whole := len(t.plan) > 1 && t.planIndex() == 0
			scope := trAs("动作结束后通知，留空的结果不推送。", "After the action. Blank messages are skipped.")
			if whole {
				scope = trAs("整条流程结束后通知，留空的结果不推送。", "After the entire flow. Blank messages are skipped.")
			}
			if fuseWebAction(r.Action) && !r.Confirm && !whole {
				scope = trAs("成功只代表操作已执行。留空不推送。", "Success means action performed. Blank skips.")
			}
			text(c, scope, 11, 16, 400, k.muted).Wrap()
			for i, v := range []*string{&o.Success, &o.Failure, &o.Timeout} {
				if i == 2 && !whole && t.planIndex() <= 0 && !(fuseNeedsTarget(r.Action) && (r.WaitSeconds > 0 || r.Confirm)) {
					continue
				}
				label := []string{trAs("成功", "Success"), trAs("失败", "Failure"), trAs("超时", "Timeout")}[i]
				ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
					licon(c, []string{"circle-check", "circle-alert", "clock"}[i], 13, []ui.Color{k.ok, k.danger, k.muted}[i])
					text(c, label, 11, 16, 500, k.fg)
					ui.Column(c).Basis(0).Grow(1).Children(func() {
						if formInput(c, k, v, trAs("留空不推送", "Leave blank to skip")).Label(label + trAs("提醒语", " message")).Changed() {
							t.feedback = ""
						}
					})
				})
			}
		}
		ui.Box(c).FillWidth().Height(1).Background(k.inputBorder)
		ui.Row(c).FillWidth().Gap(4).AlignItems(ui.Center).Children(func() {
			text(c, trAs("频率", "Rate"), 12, 17, 500, k.fg).Grow(1)
			for i, id := range []string{"first", "every", "", "digest"} {
				label := []string{trAs("首次", "First"), trAs("每次", "Every"), trAs("冷却", "Gap"), trAs("汇总", "Digest")}[i]
				if optionChip(c, k, "bark-rate-"+id, label, o.Frequency == id) {
					o.Frequency = id
					t.feedback = ""
					d.reveal = true
				}
			}
		})
		switch o.Frequency {
		case "first":
			fuseTip(c, k, trAs("本次监听只推一次，重新启用后重置。", "Once until you restart this rule."))
		case "every":
			fuseTip(c, k, trAs("每次触发都推送，同批命中合并为一条。", "One notification per batch of matches."))
		default:
			ui.Row(c).FillWidth().Gap(5).AlignItems(ui.Center).Children(func() {
				title := trAs("两次推送至少间隔", "Minimum interval")
				if o.Frequency == "digest" {
					title = trAs("首次触发后汇总", "Collect matches for")
				}
				text(c, title, 11, 16, 450, k.muted).Grow(1)
				ui.Column(c).Width(66).Children(func() {
					if d.interval == "" && o.Seconds > 0 {
						d.interval = itoa(o.Seconds)
					}
					if formInput(c, k, &d.interval, "60").Label(trAs("推送间隔秒数", "Interval in seconds")).Changed() {
						o.Seconds = fuseParseSeconds(d.interval)
						t.feedback = ""
					}
				})
				fuseTip(c, k, trAs("秒", "s"))
			})
			if !validFuseWait(o.Seconds) {
				text(c, fuseWaitIssue(), 11, 16, 450, k.amberText).Wrap()
			}
		}
		text(c, trAs("仅发送应用名、提醒语和汇总次数。", "Only the app, message and summary counts are sent."), 11, 16, 400, k.muted).Wrap()
	})
	return fields
}
