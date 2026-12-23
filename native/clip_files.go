package main

import (
	"bytes"
	"errors"
	"fmt"
	"image/png"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/diag"
)

// addClipFiles：复制文件入剪贴页。全是图片：每张一张图片卡，标题用文件名；其余：收成一条，正文是完整路径（每行一个）。
// 读不了的图片（没给目录授权、文件坏、太大）退回只存路径，这一次复制只提醒一回。
func (a *app) addClipFiles(ev core.ClipEvent) {
	files := ev.Files
	ev.Files = nil
	add := func(e core.ClipEvent) {
		if _, err := a.addClip(e); err != nil {
			diag.Push("剪贴板: 入库失败 %v", err)
		}
	}
	allImages := !slices.ContainsFunc(files, func(p string) bool { return !isImagePath(p) })
	if ev.PNG != nil && allImages && len(files) == 1 { // 聊天软件等复制图片时附带自己目录里的缓存文件：直接用它给的位图，不去读别的应用的目录
		add(ev)
		return
	}
	ev.PNG, ev.W, ev.H = nil, 0, 0
	denied := false
	if allImages {
		var left []string
		for _, p := range slices.Backward(files) { // 新的在最上面：倒着收，列表里的顺序就和访达一致
			raw, err := readImageFile(p)
			cfg, bad := png.DecodeConfig(bytes.NewReader(raw))
			if err != nil || bad != nil {
				denied = denied || errors.Is(err, fs.ErrPermission)
				left = append([]string{p}, left...)
				continue
			}
			e := ev
			e.PNG, e.W, e.H, e.Title = raw, cfg.Width, cfg.Height, filepath.Base(p)
			add(e)
		}
		if files = left; len(files) == 0 {
			return
		}
		msg := trn("%d 张图片读不了，已存成文件路径", len(files))
		if denied {
			msg = tr("没有读取这个文件夹的权限，图片先存成路径。到 系统设置 › 隐私与安全性 › 文件与文件夹 允许 Toskr")
		}
		a.onMain(func() { a.showHUD("warn", msg) })
	}
	diag.Push("剪贴板: 收文件路径 ×%d 来自 %s", len(files), ev.Source.Name)
	ev.Text = strings.Join(files, "\n")
	if name := filepath.Base(files[0]); len(files) > 1 {
		ev.Title = fmt.Sprintf(trAs("%s 等 %d 个文件", "%s and more (%d files)"), name, len(files))
	} else if _, _, ok := clipPath(files[0]); !ok { // 路径里有空格时认不出路径样式：用标题写文件名
		ev.Title = name
	}
	add(ev)
}
