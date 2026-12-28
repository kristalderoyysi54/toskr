package main

import (
	"regexp"
	"strings"

	"github.com/toskr/native/internal/diag"
)

// 点「toskr://task/<编号>」「toskr://note/<编号>」打开 Toskr 并定位过去。
// 网页也能发起这种链接：只打开，不写入、不发送；多带了东西的一律不理。

// linkScheme：地址的名字。两种身份各用各的，免得点一条提醒时被另一个接走；和安装包声明的一致（mygo.json、release-native.sh）。
func linkScheme() string {
	if released() {
		return "toskr"
	}
	return "toskr-native"
}

// taskLink 写进「提醒事项」，也是和任务对账的关联键。正式版的不能改：旧版写过的提醒靠它对上。
func taskLink(id string) string { return linkScheme() + "://task/" + id }

// linkedTask 从提醒的地址里取任务编号。两种身份写的都认：迭代期的数据交接给正式版后，列表里的还是原来的地址。
func linkedTask(url string) string {
	for _, scheme := range []string{"toskr", "toskr-native"} {
		if id, ok := strings.CutPrefix(url, scheme+"://task/"); ok {
			return id
		}
	}
	return ""
}

var linkPath = regexp.MustCompile(`^(task|note)/([0-9A-Za-z-]{1,64})$`)

// openLink：认不出的只记一行日志，不出气泡（网页可以一直发）。
func (a *app) openLink(raw string) {
	rest, ok := strings.CutPrefix(raw, linkScheme()+"://")
	m := linkPath.FindStringSubmatch(rest)
	if !ok || m == nil {
		diag.Push("链接: 认不出，没有打开（%d 字节）", len(raw))
		return
	}
	diag.Push("链接: 打开 %s", m[1])
	a.openItem(m[1], m[2])
}

// openItem 打开面板，定位到一条任务或笔记（kind：task / note）；找不到说一声。
func (a *app) openItem(kind, id string) {
	note, isNote := a.store.Note(id)
	_, isTask := a.taskByID(id)
	if kind == "task" && !isTask || kind == "note" && !isNote {
		diag.Push("定位: %s 已经不在了", kind)
		gone := tr("这条任务已经不在了")
		if kind == "note" {
			gone = tr("这条笔记已经不在了")
		}
		a.showHUD("info", gone)
		return
	}
	if a.panel != nil {
		a.showPanel()
	}
	if kind == "note" {
		a.focusNote(note)
		return
	}
	if a.taskOpen == id { // 正在改这一条：先存下，重新展开会把没存的字冲掉
		a.commitTaskEdit()
	}
	a.focusTask(id)
}
