package main

import (
	"os"
	"os/exec"
	"path/filepath"

	"github.com/egoist/mygo/ui"
)

// localOCRRow：设置 › 窗口与外观 › 融合 › 规则 的「离线文字识别」。没装时一个下载按钮，下载中显示进度，装好后是开关。
// 置信度阈值不在界面上出现：存的值和默认 0.80 照旧生效（fusionOCRPrefs.Threshold）。
func (a *app) localOCRRow(c *ui.Context, k tokens, s settingsTokens) setRow {
	m := &a.localOCR
	row := setRow{title: trAs("离线文字识别", "Offline text recognition"), icon: "scan-text", hint: trAs("图片只在本机处理", "Images stay on this Mac"), control: func() {
		switch {
		case m.cancel != nil && m.percent < 100:
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				text(c, itoa(m.percent)+"%", 12, 17, 500, k.muted).SingleLine()
				if linkButton(c, k, "cancel-pp", tr("取消")) {
					m.cancel()
				}
			})
		case m.cancel != nil: // 下载完在加载模型，片刻即好
		case !m.installed:
			if button(c, s, trAs("下载 · 11 MB", "Download · 11 MB")) {
				a.loadLocalOCR(true)
			}
		default:
			on := m.Enabled
			if toggle(c, s, &on) {
				if on {
					a.loadLocalOCR(false)
				} else {
					p := m.fusionOCRPrefs
					p.Enabled = false
					a.saveLocalOCR(p)
				}
			}
		}
	}}
	row.reveal = &m.jump
	if m.problem != "" && m.cancel == nil {
		row.hint, row.below = "", warnLines(c, k, []string{m.problem})
	}
	return row
}

func (a *app) localOCRFiles(c *ui.Context, k tokens, s settingsTokens) setSection {
	m := &a.localOCR
	return setSection{title: trAs("模型管理", "Model management"), advanced: true, rows: []setRow{
		{title: trAs("模型文件夹", "Model folder"), hint: trAs("仅移除本机模型，不影响已保存的规则", "Removing this model keeps all rules intact."), tip: filepath.Join(m.dir, ppFolder), hidden: !m.installed, control: func() {
			if m.cancel != nil {
				return
			}
			ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
				if m.confirm {
					if linkButton(c, k, "keep-pp", tr("取消")) {
						m.confirm = false
					}
					if button(c, s, trAs("确认移除", "Confirm removal")) {
						a.removeLocalOCR()
					}
				} else {
					if linkButton(c, k, "remove-pp", trAs("移除模型", "Remove model")) {
						m.confirm = true
					}
					if button(c, s, trAs("在访达中显示", "Show in Finder")) {
						_ = exec.Command("/usr/bin/open", "-R", filepath.Join(m.dir, ppFolder)).Start()
					}
				}
			})
		}},
	}}
}

func (a *app) removeLocalOCR() {
	m := &a.localOCR
	if !m.installed || m.cancel != nil || !m.confirm {
		return
	}
	p := m.fusionOCRPrefs
	p.Enabled = false
	if !a.saveLocalOCR(p) {
		return
	}
	pack := filepath.Join(m.dir, ppFolder)
	// 仅移除应用安装的文件。若用户另外放了文件，保留它们和父目录。
	root, err := os.OpenRoot(pack)
	if err != nil && !os.IsNotExist(err) {
		a.showHUD("warn", trAs("未能打开模型目录", "Cannot open model folder"))
		return
	}
	if root != nil {
		defer root.Close()
		for _, file := range ppFiles {
			if err := root.Remove(file.name); err != nil && !os.IsNotExist(err) {
				a.showHUD("warn", trAs("未能移除模型文件", "Could not remove model files"))
				return
			}
			for dir := filepath.Dir(file.name); dir != "."; dir = filepath.Dir(dir) {
				_ = root.Remove(dir)
			}
		}
		_ = os.Remove(pack)
	}
	m.installed, m.problem = false, ""
	a.showHUD("ok", trAs("已移除模型，改用系统识别", "Model removed. Using system recognition."))
}
