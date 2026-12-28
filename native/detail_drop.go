package main

import (
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/store"
)

// 拖进详情编辑器：面板卡片正文是原生拖出源（doneText 的 DragData），同时带 cardTextDrag——本进程内拖到详情窗能拿到
// 整张卡（含图片）；外部应用拖来的纯文字也收。落点按指针算到字：悬停时在落点画插入光标，松手插在那里；
// 落在当前选区内则替换选区。阅读态（不在编辑）拖进来按「添加到打开的卡片」处理。

type cardTextDrag struct{ ids []string }

// cardDrag：详情窗收的本进程拖动——卡面正文（cardTextDrag）与笔记页整行（noteDrag）。
type cardDrag interface{ cardIDs() []string }

func (d cardTextDrag) cardIDs() []string { return d.ids }

func (d noteDrag) cardIDs() []string {
	if liveApp == nil {
		return []string{d.id}
	}
	n, ok := liveApp.store.Note(d.id)
	if !ok {
		return nil
	}
	return noteIDs(liveApp.clipMoveTargets(n)) // 放进正文：按点选的先后
}

var detailDropOpts = transfer.DropOptions{Formats: []transfer.Format{transfer.Text}}

// dropHover：一次拖入编辑器的悬停状态。orig 是拖进来时编辑器原有选区（落在它里面 = 替换它）；idx 为当前落点。
type dropHover struct {
	on    bool
	key   string // 哪个编辑器（纯文字卡 "-1" / 图文卡文字块下标）
	orig  [2]int
	idx   int
	moved bool // 真实光标已被挪到落点（离开时要还原 orig）
}

func inRange(r [2]int, i int) bool {
	lo, hi := min(r[0], r[1]), max(r[0], r[1])
	return lo >= 0 && lo < hi && i >= lo && i <= hi
}

// dropIntoDraft：拖放落在编辑器 idx 处——落点在拖入前的选区 orig 里就替换它，否则插在落点（光标随后落在插入内容之后）。
func (a *app) dropIntoDraft(n store.Note, notes []store.Note, idx int, orig [2]int, block int) {
	incoming, imgs, sources := cardIncoming(notes, n.ID)
	if sources == 0 {
		a.showHUD("warn", tr("不能把卡片内容添加到自身"))
		return
	}
	if incoming == "" && len(imgs) == 0 {
		return
	}
	rng := [2]int{idx, idx}
	if inRange(orig, idx) {
		rng = orig
	}
	d := a.detail
	d.autoCaret = false
	if block >= 0 {
		d.blkActive, d.blkRange, d.blkSet = block+1, rng, [3]int{}
	} else {
		d.editSel, d.editRange = [2]int{-1, -1}, rng
	}
	a.insertWithUndo(n.ID, incoming, imgs, rng[0] != rng[1])
}

// dropCaret：悬停落点的插入光标（2pt 主色竖线），画在编辑器同一坐标系的覆盖层里。
func dropCaret(c *ui.Context, r ui.Rect) {
	ui.Box(c).Absolute().Left(r.X-1).Top(r.Y).Size(2, max(r.H, 16)).Radius(1).Background(stok(c).primary).PassThrough().Key("drop-caret")
}
