package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/macos"

	"github.com/toskr/native/internal/store"
)

// ---- A5 在剪贴行上直接「不再记录这个应用」/ 暂停记录 ----

// clipRecordMenu：剪贴行右键的固定附加项（不进可定制菜单）。
func (a *app) clipRecordMenu(m *ui.Menu, n store.Note) {
	st := a.store.Settings()
	if n.BundleID != "" && !slices.Contains(st.ClipExcludedApps, n.BundleID) {
		label := cmpOr(n.SourceApp, n.BundleID)
		if m.Item(fmt.Sprintf(tr("不再记录「%s」"), label)).Chosen() {
			a.excludeClipApp(n.BundleID, label)
		}
	}
	if st.ClipboardWatch && !a.now().Before(st.ClipPauseUntil) {
		if m.Item(tr("暂停记录 30 分钟")).Chosen() {
			a.pauseClipboard(30)
			a.showHUDUndo("ok", tr("已暂停记录剪贴板")+" · "+pauseLabel(30), func() { a.pauseClipboard(0) })
		}
	}
}

// excludeClipApp：把应用加进「剪贴忽略」（只停剪贴收集，不影响双击划词），现有记录保留；气泡可撤销。
func (a *app) excludeClipApp(bundle, label string) {
	set := func(list []string) {
		a.patchSettings(func(x *store.Settings) { x.ClipExcludedApps = list })
		a.setClipExcluded = strings.Join(list, "\n") // 设置窗编辑态同步，免得保存时覆盖回去
	}
	prev := slices.Clone(a.store.Settings().ClipExcludedApps)
	set(append(slices.Clone(prev), bundle))
	a.showHUDUndo("ok", fmt.Sprintf(tr("已不再收集来自「%s」的复制，现有记录保留"), label), func() { set(prev) })
}

func init() {
	for k, v := range map[string]string{
		"不再记录「%s」":   "Stop recording “%s”",
		"暂停记录 30 分钟": "Pause recording for 30 min",
	} {
		if _, ok := en[k]; !ok {
			en[k] = v
		}
	}
}

// ---- A1 复制时记下出处 ----

// clipSourceOf：剪贴的出处。网页：剪贴板带的来源地址（Chromium 系）优先，其次焦点窗口的 AXDocument（Safari），标题取窗口标题；
// 其余应用：只记焦点窗口标题（如「store.go — toskr」「产品需求群」），与应用名相同的不记。只读 AX，不新增权限。
func clipSourceOf(sys any, front macos.FrontApp, pasteURL string) (u, title string) {
	if isWebURL(pasteURL) {
		u = pasteURL
	}
	r, ok := sys.(interface{ WindowDocument(int32) (string, string) })
	if !ok || front.PID == 0 {
		return u, ""
	}
	t, doc := r.WindowDocument(front.PID)
	if u == "" && isWebURL(doc) {
		u = doc
	}
	if t = strings.TrimSpace(t); t == front.Name {
		t = ""
	}
	return u, clipRunes(t, 120)
}

// clipSourceLabel：行上元数据里的出处（不可点）：网页写站点，其余写窗口标题。图片的网页写在第二行（imagePageLine）。
func clipSourceLabel(n store.Note) string {
	if n.Kind == "link" || n.Kind == "image" && n.SourceURL != "" {
		return ""
	}
	if n.SourceURL != "" {
		return sourceHost(n.SourceURL)
	}
	return preview(n.SourceTitle, 18)
}

// cpSource：侧边速览里的出处行——网页「↗ 标题 · 站点」可点开原页；其余应用只写窗口标题。
func (a *app) cpSource(c *ui.Context, k tokens, n store.Note) {
	if n.Kind == "link" || (n.SourceURL == "" && n.SourceTitle == "") {
		return
	}
	ui.Row(c).Padding(6, 12, 0, 43).Gap(4).AlignItems(ui.Center).Children(func() {
		if n.SourceURL == "" {
			licon(c, "app-window", 11, k.muted).Shrink(0)
			text(c, n.SourceTitle, 11, 16, 400, k.muted).SingleLine().Shrink(1)
			return
		}
		label := sourceHost(n.SourceURL)
		if t := strings.TrimSpace(n.SourceTitle); t != "" {
			label = preview(t, 28) + " · " + label
		}
		if footLinkButton(c, k, "cp-src-"+n.ID, "external-link", label, n.SourceURL, k.muted) && isWebURL(n.SourceURL) {
			c.OpenURL(n.SourceURL)
		}
	})
}
