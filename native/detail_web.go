package main

import (
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/store"
)

// webItem：收进来时存了网页格式的卡，「处理」菜单第一项是照它把标题、列表、表格、代码块写回来。
func (a *app) webItem(m *ui.Menu, n store.Note) {
	bs := a.webBlocks(n)
	if bs == nil {
		return
	}
	if m.Item(tr("还原网页格式")).Chosen() {
		if store.HasMixedContent(n.Blocks) {
			_, _ = a.store.SetBlocks(n.ID, bs)
		} else {
			_ = a.store.Update(n.ID, bs[0].Text)
		}
		a.showHUDUndo("ok", tr("已处理 · ")+tr("还原网页格式"), func() { a.store.RestoreContent(n) })
	}
	m.Separator()
}

// webBlocks：照网页格式写成的内容块，没有可还原的返回 nil。改过正文的卡，网页格式已经清掉了。菜单开着时每帧都问，记住结果。
func (a *app) webBlocks(n store.Note) []store.ContentBlock {
	if n.HTML == "" {
		return nil
	}
	d := a.detail
	if d.webSrc == n.HTML {
		return d.web
	}
	d.webSrc, d.web = n.HTML, nil
	var imgs, out []store.ContentBlock
	for _, b := range n.Blocks {
		if b.Type == "image" {
			imgs = append(imgs, b)
		}
	}
	for _, b := range core.WebMarkdown(n.HTML, n.Text, n.SourceURL, len(imgs) > 0) {
		switch {
		case !b.Image: // 收进来时还原过化名，这里照做
			out = append(out, store.ContentBlock{Type: "text", Text: a.captureRestoreAliases(b.Text)})
		case len(imgs) == 0: // 有图没存下来，对不上位置
			return nil
		default:
			out, imgs = append(out, imgs[0]), imgs[1:]
		}
	}
	if len(imgs) == 0 && store.TextFromBlocks(out) != n.Text {
		d.web = out
	}
	return d.web
}
