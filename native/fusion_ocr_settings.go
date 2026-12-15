package main

import (
	"os"
	"os/exec"
	"path/filepath"

	"github.com/egoist/mygo/ui"
)

func (a *app) localOCRSection(c *ui.Context, k tokens, s settingsTokens) setSection {
	m := &a.localOCR
	badge := trAs("未安装", "Not installed")
	hint := trAs("10.8 MB · 识别框内短文本，下载后可离线使用", "10.8 MB · Read short text in selected areas offline")
	switch {
	case m.cancel != nil && m.percent < 100:
		badge = trAs("下载中", "Downloading")
		hint = itoa(m.percent) + "% · 10.8 MB"
	case m.cancel != nil:
		badge = "Core ML"
		hint = trAs("正在准备模型，期间使用 Apple Vision", "Preparing the model. Apple Vision is active.")
	case m.problem != "":
		badge = trAs("不可用", "Unavailable")
		hint = m.problem
	case m.reader != nil && m.Enabled:
		badge = trAs("已启用", "Enabled")
		hint = trAs("Core ML · 识别框内短文本，复杂布局交给 Apple Vision", "Core ML for short text. Apple Vision for complex layouts.")
	case m.installed:
		badge = trAs("已安装", "Installed")
		hint = trAs("当前使用 Apple Vision · 模型保留在本机", "Using Apple Vision. Model stored on this Mac.")
	}
	return setSection{title: trAs("本地文字识别", "Local OCR"), rows: []setRow{
		{title: "PP-OCRv6 Small", hint: hint, icon: "scan-text", badge: badge, warn: m.problem != "", control: func() {
			switch {
			case m.cancel != nil:
				if m.percent < 100 && linkButton(c, k, "cancel-pp", tr("取消")) {
					m.cancel()
				}
			case !m.installed:
				if button(c, s, trAs("下载并启用", "Download & enable")) {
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
		}},
		{title: trAs("置信度阈值", "Confidence threshold"), hint: trAs("任一行低于阈值时，改用 Apple Vision 识别整块选区", "If any line falls below this score, Apple Vision reads the selection."), hidden: !m.installed || m.cancel != nil, control: func() {
			i := map[int]int{90: 1, 95: 2}[m.Threshold]
			if segmented(c, k, &i, "0.80", "0.90", "0.95") {
				p := m.fusionOCRPrefs
				p.Threshold = []int{80, 90, 95}[i]
				a.saveLocalOCR(p)
			}
		}},
	}, footer: trAs("仅用于融合监听。优先读取辅助功能文字，图片在本机处理。", "Fusion only. Accessibility text comes first. Images stay on this Mac.")}
}

func (a *app) localOCRFiles(c *ui.Context, k tokens, s settingsTokens) setSection {
	m := &a.localOCR
	hint := trAs("仅移除本机模型，不影响已保存的规则", "Removing this model keeps all rules intact.")
	if !m.installed {
		hint = trAs("模型未安装 · Apple Vision 可直接使用", "Model not installed. Apple Vision is available.")
	}
	return setSection{title: trAs("模型管理", "Model management"), advanced: true, rows: []setRow{
		{title: trAs("模型文件夹", "Model folder"), hint: hint, tip: filepath.Join(m.dir, ppFolder), control: func() {
			if !m.installed || m.cancel != nil {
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
	a.showHUD("ok", trAs("模型已移除，使用 Apple Vision", "Model removed. Using Apple Vision."))
}
