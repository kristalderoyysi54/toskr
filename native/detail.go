package main

import (
	"bytes"
	"fmt"
	"image/png"
	"math"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 详情窗按 Tauri TextPreviewView 复刻（560×540，隐藏标题栏，系统红绿灯在 12,13）：
// 顶部 128 高的灰蓝渐变 → 标题行（来源 · 创建时间 · 字数 + 钉住）→ 标签行 → 正文（左右 20，上下 64）
// → 底部操作坞（选词 / 原文 / 处理 / 复制 / 编辑 + 分体「发送到 目标」）。
// 正文渲染只覆盖常用 Markdown 块（段落、有序/无序列表、标题、代码块）；块级图文混排未移植。

type detailState struct {
	text                string // 正文草稿（编辑器绑定；阅读态等于卡片原文）
	id                  string
	edit, raw, pick     bool
	pinned              bool
	pickAnchor, pickEnd int // 选词区间（段下标，-1 未选）
	tagDraft            string
	tagOn               bool
	refsOpen            bool
	full                ui.ImageSource
	enter               bool              // 正文待播进场（每次打开一条内容）
	enterDelay          time.Duration     // 进场推迟多久（窗口从卡片长出来时等它展开过半）
	leavingAt           time.Time         // 开始缩回卡片的时刻（正文淡出，shrinkDetail）
	left                readMark          // 开始缩回时读到哪（detail_resume.go）：窗口缩小后正文会重排
	opened              bool              // 画过第一帧
	back                readMark          // 这次打开回到的地方（max = 0：没有，或者已经滚开）
	backAt              readMark          // 按 back 对齐到了哪、当时正文多长
	readSel             []ui.SelectedText // 阅读态的划词选区（上一帧）
	mdSegs              map[uint64]mdSeg  // 阅读态各段显示的字对应原文哪里
	tick                tickRun           // 连着点勾选框（detail_tick.go）
	overTick            bool              // 上一帧指针在勾选框上：快速点两下不算双击正文
	editSel             [2]int            // 进编辑时要落的选区（rune 偏移，-1 = 无）
	dblFrames           int               // 双击正文后再等几帧进编辑（等选词结果落进 readSel）
	editRange           [2]int            // 编辑器当前选区（上一帧，rune 偏移）
	blkSeen             bool              // 块编辑器已过进编辑那帧（之后光标变化才把外层滚到光标处）
	bodyView            ui.Rect           // 本帧正文滚动区视口（窗口坐标，上一帧布局）
	bodyInset           [2]float32        // 视口顶部被标题栏、底部被编辑坞压住的高度
	title               string            // 编辑态标题草稿（同 Tauri draftTitle）
	origin              *store.Note       // 进编辑前的卡：「已保存」的撤销恢复到这里（中途的静默保存不算）
	seen                editDraft         // 上一帧的草稿：停手一会儿就静默保存
	keyAt               time.Time         // 上一次用 ↑↓ 滚正文 / 换卡的时刻
	keyTo               float32           // 这一次要滚到哪里
	titleFocus          bool              // 上一帧标题框持有窗内焦点（窗口失焦也算）：面板里「添加到光标处」进标题而不是正文
	titleRange          [2]int            // 标题框选区（rune 偏移）；titleSet 时为待落下的光标
	titleSet            bool              // titleRange 待落到标题框（插入后一帧）
	img                 int               // 多图时当前第几张（主图 + 附件 + 内容块里的图）
	imgW, imgH          int               // 当前图原始尺寸
	view                zoomView          // 看图层缩放 / 平移（0 值 = 适配）
	pan                 *[4]float32       // 拖拽平移中：按下点 + 按下时的平移
	hi                  ui.ImageSource    // 放大时按需载入的高分辨率版（full 最宽 detailFullW）
	hiFile              string            // hi 对应的文件（"" = 未载入）
	hiLoading           bool
	ground              ui.Color        // 停在融合里跟着旁边应用的底色（detailGround）；透明 = 用配色方案的
	rim                 fuseTints       // 这一帧四边的颜色（noteRim）：停在融合里时外框照着画
	imgSized            bool            // 窗口按图片尺寸开（图片卡）：关窗不记尺寸
	galleryBack         *mygo.Rectangle // 图文卡看图时放大前的窗口位置与尺寸
	chromeHidden        bool            // 无界剧场（同 Tauri chromeOn）：标题栏 / 标签行 / 操作坞收起中
	chromeHold          bool            // 操作坞下拉菜单打开后保持 chrome，直到光标重新进窗（菜单选择下一帧才送达）
	chromeOver          bool            // 上一帧光标在窗内
	altEdit             bool            // 看图层：正在给当前这张图写说明
	altDraft            string
	fullFile            string // a.detail.full 对应的文件（图被替换 / 撤销后据此重载）
	gallery             bool   // 图文 / 多图卡里点开某张图：窗内看图（同 Tauri quickLook 图片预览），Esc / 返回回到正文
	blkActive           int    // 图文卡编辑：当前文字块下标 + 1（划词工具条作用的块，0 = 无）
	blkRange            [2]int // 当前文字块的选区（块内 rune 偏移）
	blkSet              [3]int // 待落到块编辑器的选区 {块下标+1, lo, hi}（工具条改写后 / 进编辑定位）
	imgSel              int    // 编辑态图文卡选中的图片块：块下标 + 1（0 = 无，同 Tauri EditableRichImageBlock selected）
	imgNote             bool   // 图片文字备注编辑中
	pickPara            bool   // 选词粒度：段（同 Tauri pickGranularity）
	linkOn              bool   // 选中工具条的链接地址输入（⌘K）
	linkDraft           string
	aliasOn             bool    // 选中工具条「加入化名词典」浮层（阅读 / 选词态）
	aliasText           string  // 词条原文（可改）
	aliasCat            string  // 化名类别
	popSel              [2]int  // 浮层打开时的选区：选区变了就收起（同 Tauri 换选区重置）
	readGen             int     // 阅读区代次：+1 让可选文字容器重建，清掉划选（mygo 无清除选区接口）
	sel                 selGeom // 选区与窗口的几何（划词工具条贴着选区上方 / 下方）
	barHover            bool    // 上一帧指针在划词工具条上（按住鼠标点它的按钮时不收起）
	segSrc              string  // 选词分块缓存（系统分词每帧跑太贵）：原文 + 粒度
	segPara             bool
	// 阅读辅助（detail_find.go）：文内查找、标题大纲、阅读进度
	scroll             ui.ScrollState
	findOn, findFocus  bool
	findJump           bool // 待把当前命中滚进视口
	findQuery          string
	findAuto           bool // 从搜索结果打开时自动带出来的：没点进查找框之前，阅读态的键照常
	findCur, findTotal int
	heads              []mdHead
	review             *aiReview // AI 改写核对（ai_review.go）
	fanOpen            bool      // 「同时发到…」选目标浮层（fanout.go）
	compare            string    // 并排对比某组多目标发送的回复（组编号；空 = 不在对比）
	segs               []pickSeg
	blocks             []store.ContentBlock // 图文混排卡编辑态的内容块草稿（nil = 按纯文本编辑）
	blank              bool                 // 本次是新建的「新笔记」占位卡：关窗时一字未改就删掉（同 Tauri note-discard-blank）
	virt               *store.Note          // 只读合并预览（同 Tauri openNoteBatchDetail readOnly）：不在库里，只读、不可编辑 / 发送
	subtitle           string               // 只读预览的副标题（来源张数 · 发送记录不保存正文）
	tagsOpen           bool                 // 标签行展开中：标题栏只有一行，标签行默认收起，由「#N」钮开关（主题自绘标题栏时常驻，不看它）
	readH              float32              // 阅读态正文上一帧的高度：能力卡据此判断「正文 + 卡」一屏放不放得下（detail_caps.go）
	tagsH              float32              // 标签行上一帧的高度：标签多了会折行，正文 / 查找栏 / 大纲按多出的高度下移（detailTagsExtra）

	gripDown bool // 停在融合里时左上角的把手上一帧是否按着（按下的那一帧开始拖，fusion_stash.go）

	codeX map[string]*ui.ScrollState // 各代码块横着滚到哪里（detail_code.go）

	// 以前的版本（detail_past.go）
	past   *pastView       // 正在看
	pastVs []store.Version // 上次读到的各版，pastOf 是读的时候卡里的内容；pastOK = 读过、之后没存过新的
	pastOf store.Note
	pastOK bool

	ed        *draftEd   // 正文的编辑框（detail_draft.go），进编辑时新建
	editRaw   bool       // 编辑时看「原文」（只记在这扇窗里）；默认边写边排版（detail_live.go）
	editPlain bool       // 代码卡、网址卡：编辑时没有「排版」
	findEdit  bool       // 查找栏是编辑时打开的，带「替换为」那一行（detail_replace.go）
	bodyLag   float32    // 查找栏刚打开，正文还要往下让多少
	eds       []*draftEd // 图文卡：每段文字一个编辑框（detail_draft.go）
	tie       draftTie   // 图文卡：一次改了几段的那一步
	replace   string     // 替换成什么
	hold      placeHold  // 进出编辑正在换（detail_place.go）
	autoCaret bool       // 光标是进编辑时自动放在最上面那一段的，还没动过

	// 「还原网页格式」（detail_web.go）：web 是照 webSrc 写的内容块，nil = 没有可还原的
	webSrc string
	web    []store.ContentBlock
}

// detailNote：当前详情窗显示的内容；只读合并预览取 virt，其余按 id 从库里取。
func (a *app) detailNote() (store.Note, bool) {
	if v := a.detail.virt; v != nil {
		return *v, true
	}
	return a.store.Note(a.detail.id)
}

// 多详情窗（同 Tauri detailWindows.ts，📌 固定并存）：每扇窗一份 detailPane，状态（含正文草稿）归它自己。
// a.detail 只是指向当前窗那份的指针：渲染 / 获得焦点时换指针，不拷贝——输入框记住的绑定地址（&a.detail.text 等）
// 因此恒落在各自窗的状态上，帧外的打字 / 输入法回调不会写进别的窗。
type detailPane struct {
	st     *detailState
	win    *mygo.Window
	docked bool // 窗口是停进融合的样子（fuseDetailWin.Dock 设、Undock 清；融合关掉后关窗回调仍按它判断）
}

// usePane：把 p 换成当前详情窗。
func (a *app) usePane(p *detailPane) {
	if a.curPane == p {
		return
	}
	if a.curPane != nil {
		a.curPane.win = a.detailWin
	}
	if p.st == nil {
		p.st = &detailState{}
	}
	a.curPane = p
	a.detail, a.detailWin = p.st, p.win
}

// paneView：详情窗 p 的界面。画前换成 p 的状态，画完停回最近获得焦点的窗：面板里「添加到卡片」、HUD 撤销等
// 帧外操作读 a.detail，要落到用户正在用的那扇窗，而不是最后画过一帧的窗。
func (a *app) paneView(p *detailPane) func(*ui.Context) {
	return func(c *ui.Context) {
		a.usePane(p)
		a.detailView(c)
		a.parkKeyPane()
	}
}

// otherPane：多扇详情窗并存时，当前画的这扇不是用户最近操作的那扇——它保留选区但不出划词工具条、选区转灰。
func (a *app) otherPane() bool {
	return len(a.panes) > 1 && a.keyPane != nil && a.curPane != a.keyPane
}

// keyPaneMarked：多扇并存时给最近操作的那扇窗顶缘画强调线，看得出键盘与划词落在哪扇。
func (a *app) keyPaneMarked() bool {
	return len(a.panes) > 1 && a.keyPane != nil && a.curPane == a.keyPane
}

func (a *app) parkKeyPane() {
	if p := a.keyPane; p != nil && slices.Contains(a.panes, p) {
		a.usePane(p)
	}
}

// pickPane 同 Tauri pickDetailWindowLabel：同卡复用 > 未固定的窗 > 新窗。
func (a *app) pickPane(id string) (p *detailPane, same bool) {
	if a.curPane != nil {
		a.curPane.win = a.detailWin
	}
	for _, x := range a.panes {
		if x.st.id == id {
			return x, true
		}
	}
	for _, x := range a.panes {
		if !x.st.pinned && a.fuseOwnSlot(x) == nil { // 停在融合里的那扇不换内容：换内容要重建窗口，融合里记的窗口号就失效了
			return x, false
		}
	}
	p = &detailPane{st: &detailState{}}
	a.panes = append(a.panes, p)
	return p, false
}

// detailFrame 同 Tauri window.rs 详情窗定位：首次按面板所在屏工作区定尺寸（半屏宽 480–640、七成高 400–680），
// 之后沿用用户拖过的尺寸；居中在面板所在屏。
func (a *app) detailFrame() (w, h, x, y int) {
	wa := a.detailWorkArea()
	if a.detailSize[0] > 0 {
		w, h = a.detailSize[0], a.detailSize[1]
	} else {
		w = min(max(wa.Width/2, 480), 640, wa.Width-24)
		h = min(max(wa.Height*7/10, 400), 680, wa.Height-24)
	}
	return w, h, wa.X + (wa.Width-w)/2, wa.Y + (wa.Height-h)/2
}

// openDetail：打开笔记详情。融合开着时停进融合当一扇（用户 2026-12-16），停不进去（融合正忙、放满了）照常开独立窗口。
func (a *app) openDetail(n store.Note) { a.openDetailIn(n, a.fuse != nil) }

// openDetailSolo：在独立窗口打开（右键菜单「在独立窗口打开」，融合开着时也不停进去）。
func (a *app) openDetailSolo(n store.Note) { a.openDetailIn(n, false) }

func (a *app) openDetailIn(n store.Note, dock bool) { a.openDetailThen(n, dock, nil) }

// openDetailThen：同 openDetailIn，另在窗口停进融合（或停不进、开成独立窗口）之后告诉 then。
func (a *app) openDetailThen(n store.Note, dock bool, then func(docked bool)) {
	if dock && a.fuseNoteSlot(n.ID) == nil { // 融合正忙（在摆窗口、在铺满）：等它停下再开，不弹成独立窗口
		a.fuseOwnSoon(func() { a.openDetailNow(n, dock, then) })
		return
	}
	a.openDetailNow(n, dock, then)
}

func (a *app) openDetailNow(n store.Note, dock bool, then func(docked bool)) {
	if then == nil {
		then = func(bool) {}
	}
	a.kbDrop()
	diag.Push("详情: 打开 %s 屏幕=%v", n.ID, a.detailWorkArea())
	a.detailAway = false
	p, same := a.pickPane(n.ID)
	a.usePane(p)
	a.keyPane = p // 打开 / 复用的窗随即取焦
	if s := a.fuseOwnSlot(p); same && s != nil {
		a.fuseShowOwn(s) // 已经停在融合里：换到它；暂存着的放回舞台
		then(true)
		return
	}
	if same && a.detailWin != nil {
		a.cancelShrink(a.detailWin) // 正在缩回这一条：停下、原样留着
		a.armDetailChrome(p, a.detailWin)
		a.detailWin.Show()
		a.detailWin.Focus()
		then(false)
		return
	}
	a.leaveDetail()
	if a.detailWin != nil {
		a.rememberDetailSize(a.detailWin)
		a.detailWin.Destroy() // 每次重建：位图随窗口释放
	}
	*a.detail = detailState{id: n.ID, pickAnchor: -1, pickEnd: -1, enter: true, editSel: [2]int{-1, -1}, title: n.Title}
	a.detail.text = n.Text
	a.findFromSearch(n)
	w, h, x, y := a.detailFrame()
	var col mygo.Rectangle
	if dock {
		if col, dock = a.fuseOwnTarget(); !dock {
			a.fuseOwnMiss(a.fuseOwnBlock(), ownMissSolo())
		}
	}
	if n.Kind == "image" { // 同 Tauri 图片预览窗：按图片原始尺寸开窗（不放大，最大到工作区 90%），不沿用文字详情窗的尺寸
		a.detailImageAt(n, 0)
		a.detail.imgSized = true
		r := imageWindowFrame(a.detailWorkArea(), a.detail.imgW, a.detail.imgH, imageChrome(n))
		w, h, x, y = r.Width, r.Height, r.X, r.Y
	}
	opts := mygo.WindowOptions{
		Title: preview(n.Text, 24), Width: w, Height: h, X: x, Y: y, MinWidth: detailMinW, MinHeight: detailMinH, Hidden: true,
		AlwaysOnTop:   true, // 同 Tauri window.rs always_on_top：面板置顶时详情窗不能被它压住（曾 Space 打开了却在面板后面看不见）
		TitleBarStyle: mygo.TitleBarHidden, TrafficLightPosition: &mygo.Point{X: 12, Y: 13},
		Vibrancy: vibrancyFor(a.store.Settings().Glass), Transparent: true,
		Content: ui.View(a.paneView(p)),
	}
	// 标题栏由主题自绘（关闭 / 缩放 / 收起框）时不要系统红绿灯
	opts.HideWindowButtons = theme().SquareWindows()
	if dock { // 停进融合：直接开在它在舞台上的那一栏，普通层级
		opts.AlwaysOnTop = false
		opts.X, opts.Y, opts.Width, opts.Height = col.X, col.Y, col.Width, col.Height
	} else if len(a.panes) > 1 { // 并存的新窗错开 28pt，不整块压住已固定的窗
		for _, x := range a.panes {
			if x != p && x.win != nil {
				wx, wy := x.win.Position()
				opts.X, opts.Y = wx+28, wy+28
			}
		}
	}
	win := mygo.NewWindow(opts)
	if opts.HideWindowButtons { // 直角窗，标题栏与三个框由主题自绘
		macos.MakeSquare(win.NativeHandle())
	}
	if !dock {
		win.SetVisibleOnAllWorkspaces(true) // 同 Tauri visible_on_all_workspaces：全屏 Space 上也能看
	}
	a.detailWin = win
	win.OnFocus(func() { // 双击剪贴卡追加等外部操作落到最近获得焦点的窗；回到详情窗 = 恢复「添加到卡片」
		a.usePane(p)
		a.keyPane = p
		a.fuseNoteKey(p)
		a.detailAway = false
		for _, x := range a.panes { // 别的详情窗收起划词工具条、选区转灰、去掉焦点线
			if x != p && x.win != nil {
				x.win.Invalidate()
			}
		}
	})
	win.OnClose(func(e *mygo.CloseEvent) {
		if p.win != win && a.detailWin != win {
			return // 已被换成新窗（Destroy 旧窗）
		}
		if !p.docked && a.shrinkDetail(p, win) { // 先缩回卡片，缩完自己再关一次（detail_grow.go）。停在融合里的直接关，其余几扇等分补上
			e.PreventDefault()
			return
		}
		a.usePane(p)
		if s := a.fuseOwnSlot(p); s != nil {
			a.fuseOwnGone(s)
		}
		if !p.docked { // 停着的窗口是舞台上一栏的大小，不是用户定的详情窗尺寸
			a.rememberDetailSize(win) // 记住用户拖过的尺寸，下次打开沿用（同 Tauri TEXT_PREVIEW_SIZED）
		}
		a.leaveDetail()
		a.discardBlankDraft()
		a.detailWin, a.detail.id = nil, ""
		a.panes = slices.DeleteFunc(a.panes, func(x *detailPane) bool { return x == p })
		a.trimMemorySoon() // 详情窗全关后清掉内嵌大图
		a.curPane = nil
		if a.keyPane == p {
			a.keyPane = nil
		}
		if len(a.panes) > 0 {
			a.usePane(a.panes[len(a.panes)-1])
		}
		for _, x := range a.panes { // 只剩一扇时焦点线 / 灰选区撤掉
			if x.win != nil {
				x.win.Invalidate()
			}
		}
	})
	a.armDetailChrome(p, win)
	if dock {
		a.dockDetail(p, win, n, then)
		return
	}
	defer then(false)
	from, grow := a.detailGrowFrom(n.ID)
	if grow {
		a.detail.enterDelay = detailGrowSpan / 2 // 正文等窗口长开过半再淡入，不在半路的小窗里重排给人看
		win.SetBounds(from)
	}
	win.Show()
	win.Focus()
	if grow {
		a.growDetail(win, from, mygo.Rectangle{X: opts.X, Y: opts.Y, Width: opts.Width, Height: opts.Height})
	}
}

func (a *app) saveDetail() {
	a.syncDraft()
	if a.detail.id != "" && a.detail.edit && a.detail.blocks != nil {
		_, _ = a.store.SetBlocks(a.detail.id, a.detail.blocks)
		if n, ok := a.store.Note(a.detail.id); ok && n.Title != strings.TrimSpace(a.detail.title) {
			_ = a.store.SetTitle(n.ID, a.detail.title)
		}
	} else if a.detail.id != "" && a.detail.edit && strings.TrimSpace(a.detail.text) != "" {
		if n, ok := a.store.Note(a.detail.id); ok && lf(n.Text) != a.detail.text { // 只有换行写法不同，不算改过
			_ = a.store.Update(a.detail.id, a.detail.text)
		}
		if n, ok := a.store.Note(a.detail.id); ok && n.Title != strings.TrimSpace(a.detail.title) {
			_ = a.store.SetTitle(n.ID, a.detail.title)
		}
	}
	if a.detail.id != "" && a.detail.imgNote {
		a.saveImageNote()
	}
}

// detailImageAt 载入第 i 张图（同 Tauri ImagePreviewView 多图：主图 + 附件 + 内容块里的图）。
func (a *app) detailImageAt(n store.Note, i int) {
	if a.detail.altEdit { // 翻页前把当前这张的说明存掉
		a.commitImageAlt(n)
	}
	files := a.detailFiles(n)
	if len(files) == 0 {
		return
	}
	i = max(0, min(i, len(files)-1))
	a.detail.img, a.detail.full, a.detail.imgW, a.detail.imgH, a.detail.fullFile = i, nil, 0, 0, files[i]
	a.detail.view, a.detail.pan = fitView, nil // 翻页复位（同 Tauri [gen, idx] → FIT_VIEW）
	a.detail.hi, a.detail.hiFile = nil, ""
	if raw, err := a.store.LoadImage(files[i]); err == nil {
		if src, err := png.Decode(bytes.NewReader(raw)); err == nil {
			a.detail.full = scaledBitmap(src, detailFullW)
			a.detail.imgW, a.detail.imgH = src.Bounds().Dx(), src.Bounds().Dy()
		}
	}
}

var shotCaption = regexp.MustCompile(`^(图片|Image) \d+×\d+$`)

// imageNoteText：图片卡的文字备注；截图默认标题「图片 W×H」视为没有备注。
func imageNoteText(n store.Note) string {
	if shotCaption.MatchString(strings.TrimSpace(n.Text)) {
		return ""
	}
	return n.Text
}

// noteSendText：这张卡发送时贴出去的文字——图片卡是文字备注（「图片 W×H」这类占位标题不算），其余是正文；没有文字时 ok = false。
// 化名、隐私检查、预检预览和投递都用它：看到的、查过的和发出去的是同一份。
func noteSendText(n store.Note) (s string, ok bool) {
	if n.Kind == "image" {
		if t := strings.TrimSpace(imageNoteText(n)); t == "" || store.IsImagePlaceholder(t) {
			return "", false
		}
	}
	return n.Text, true
}

// sendTexts：这几张卡发送时贴出去的各段文字。
func sendTexts(notes []store.Note) []string {
	var out []string
	for _, n := range notes {
		if s, ok := noteSendText(n); ok {
			out = append(out, s)
		}
	}
	return out
}

// saveImageNote：保存图片文字备注；清空时回到默认标题，卡面不至于空白。
func (a *app) saveImageNote() {
	n, ok := a.store.Note(a.detail.id)
	a.detail.imgNote = false
	if !ok {
		return
	}
	t := strings.TrimSpace(a.detail.text)
	if t == "" { // 清空 = 清除备注；卡面回到默认标题（imageNoteText 视为无备注）
		t = fmt.Sprintf(tr("图片 %d×%d"), n.ImageW, n.ImageH)
	}
	if t == n.Text || shotCaption.MatchString(t) && imageNoteText(n) == "" { // 本来就没备注、清空仍是没备注：不算修改
		return
	}
	_ = a.store.Update(n.ID, t)
	prev := n.Text
	a.showHUDUndo("ok", tr("已保存"), func() { _ = a.store.Update(n.ID, prev) }) // 同 Tauri 经主面板保存的可撤销「已保存」
}

func (a *app) detailView(c *ui.Context) {
	a.applyZoom(c)
	if v := a.detailLeaveFade(c); v < 1 { // 缩回卡片：正文先淡出，窗口外框接着缩（shrinkDetail）
		c.Root().Opacity(v)
	}
	registerFonts()
	a.detailGround(c) // 换深浅要在第一次取颜色之前
	k, s := tok(c), stok(c)
	if g := a.detail.ground; g.A != 0 {
		k.muted = inkOn(k.muted, k.fg, g) // 应用的颜色上，次要文字照方案的灰会看不清
		s.bg = c.Root().AnimateColor("ground", g, fuseTintFade)
	}
	n, ok := a.detailNote()
	if !ok {
		c.Root().Background(s.bg)
		a.noteRim(c, s.bg, ui.Transparent)
		ui.Column(c).Fill().Center().Children(func() { text(c, tr("这条内容已被删除"), 12, 17, 400, k.muted) })
		return
	}
	bg := s.bg
	// 停在融合里：整扇一个平底色（旁边应用的颜色，没有就是配色方案的底色），外框照着它画（noteRim），和外框连成一块——
	// 没有晕光、焦点细线和窗口阴影（用户 2026-12-27）
	docked := a.paneDocked()
	// 原生模糊材质透出（Tauri 关闭玻璃时为不透明底）；整窗不透明的主题强制实底。停在融合里时也是实底：
	// 背后只有融合的底板，透出来的只是它的颜色，还让外框照着画的颜色（noteRim）对不上
	if c.Vibrancy() && !k.th.Opaque() && !docked {
		bg = bg.Alpha(0.72)
	}
	c.Root().Background(bg)
	if a.detail.compare != "" { // 回复对比占整窗
		a.noteRim(c, s.bg, ui.Transparent)
		a.compareView(c, k)
		return
	}
	if a.detail.past != nil && a.pastPane(c, k, s, n) { // 看以前的版本，也占整窗
		return
	}
	a.syncDraft()
	a.resumeRead(n)
	a.detailKeys(c, n)
	if (n.Kind == "image" && a.detail.virt == nil) || a.detail.gallery {
		a.noteRim(c, s.bg, ui.Transparent)
		a.detailImageView(c, k, s, n)
		return
	}
	if d := a.detail; d.tagsOpen && len(n.Tags) == 0 && !d.tagOn {
		d.tagsOpen = false // 没有标签也不在输入：空的标签行自己收起（标题栏「#」钮就是添加入口）
	}
	root := ui.Box(c).Fill()
	if a.otherPane() { // 非焦点窗的选区（阅读 / 编辑 / 标题）同 macOS 非活动窗转灰
		root.SelectionColor(k.fg.Alpha(0.15))
	}
	a.detail.sel.win, a.detail.sel.ok, a.detail.sel.floor, a.detail.sel.pickBot = root.Bounds(), false, 0, 0
	a.detail.sel.let = selLet{}
	root.Children(func() {
		glow, rim := false, ui.Transparent       // rim：顶部晕光最浓处的颜色，记给融合外框（noteRim）
		if over, ok := k.th.DetailFrame(c); ok { // 主题自绘窗框：不画顶部晕光，窗框压在内容之上
			defer over()
		} else if !docked {
			glow, rim = true, a.detailAccent(n).Alpha(detailGlowA)
			ui.Box(c).Absolute().Top(0).Left(0).Right(0).Height(detailGlowH).PassThrough(). // 纯装饰：不挡正文首行的点击 / 划选（选词首行键帽曾点不动）
													LinearGradient(ui.LinearGradient{From: rim, To: ui.Transparent, Angle: 180})
		}
		a.noteRim(c, s.bg, rim)
		a.detailBody(c, k, s, n)
		// 同 Tauri：顶部 40pt 常驻拖动区（标题栏收起时也能拖窗）；正文从 64 开始，不挡首行
		ui.Box(c).Absolute().Top(0).Left(0).Right(0).Height(40).DragWindow().Key("detail-drag")
		_, _, over := root.PointerPosition()
		a.detailChromeTrack(over)
		hdrH := a.detail.sel.hdr.H // 上一帧标题栏连同标签行的高度（渐隐底先于标题栏创建，量不到本帧的）
		a.detail.sel.hdr = ui.Rect{}
		chrome := a.detailChromeVisible()
		if chrome || a.detailHeadPinned() { // 停在融合里标题栏一直在，底部操作坞照旧光标进窗才出
			// 同 Tauri chromeVisible：贴缘唤出——淡入 + 微移（duration-overlay），收起时淡出
			fade := ui.ElementTransition{Duration: 180 * time.Millisecond, Ease: easeStandard, Colors: true, Enter: &ui.Motion{Y: -4}, Exit: &ui.Motion{Y: -4}}
			a.detailTopEdge(c, s, n, hdrH, glow, fade)
			hdr := ui.Column(c).Absolute().Top(0).Left(0).Right(0).Key("detail-chrome-top").Transition(fade)
			a.detail.sel.hdr = hdr.Bounds()
			hdr.Children(func() {
				a.detailHeader(c, k, n)
				if a.detailTagsShown(k) {
					a.detailTags(c, k, s, n)
				}
			})
		}
		if chrome {
			fade := ui.ElementTransition{Duration: 180 * time.Millisecond, Ease: easeStandard, Colors: true, Enter: &ui.Motion{Y: 6}, Exit: &ui.Motion{Y: 6}}
			// 坞底同 Tauri .detail-bottom-dock::before：自上而下由透明渐到窗口底色（65% 处实），正文滚到坞下不再和按钮叠字；
			// 容器本身同 pointer-events-none 透传点击，只有按钮接收
			ui.Row(c).Absolute().Left(0).Right(0).Bottom(0).Padding(40, 16, 12, 16).Gap(4).Justify(ui.Center).AlignItems(ui.Center).PassThrough().
				LinearGradient(ui.LinearGradient{From: bg.Alpha(0), To: bg, Angle: 180, Start: 0, End: 0.65}).Key("detail-chrome-dock").Transition(fade).
				Children(func() { a.detailDock(c, k, s, n) })
		}
		if a.detail.findOn && a.detail.findEdit != a.detail.edit { // 进出编辑时收起
			a.closeDetailFind()
		}
		if a.detailFindable(n) {
			a.detailProgress(c, k)
			a.detailOutline(c, k)
			a.detailBackTop(c, k, n)
			a.detailFindBar(c, k)
		} else if a.draftFindable() {
			a.detailFindBar(c, k)
		} else if a.detail.findOn {
			a.closeDetailFind()
		}
		a.fanoutPicker(c, k, n)
		a.detailThumbStrip(c, k, n) // 同 Tauri：非混排图文卡的缩略条常显在正文与操作坞之间（z 高于坞）
		// 多窗并存：最近操作的那扇顶缘一条主色细线（避开圆角），切窗时淡入淡出。停在融合里的不画
		if a.keyPaneMarked() && !docked {
			ui.Box(c).Absolute().Top(0).Left(14).Right(14).Height(2).Radius(1).Background(s.primary).PassThrough().
				Key("detail-key-mark").Transition(ui.ElementTransition{Duration: 160 * time.Millisecond, Ease: easeStandard, Enter: &ui.Motion{}, Exit: &ui.Motion{}})
		}
		a.detailSelectionBar(c, k, n)
		if k.th.SquareWindows() && a.detailOnStage() { // 主题自绘的标题栏放不进把手：放在它下面、标签那一行的右端。关闭用主题的关闭框
			ui.Row(c).Absolute().Top(24).Right(8).Height(22).Gap(2).AlignItems(ui.Center).Key("detail-grip-row").Children(func() {
				a.detailStashBtn(c, k, a.curPane)
				a.detailGrip(c, k, a.curPane)
			})
		}
	})
}

// detailOnStage：停在融合里（不是暂存着）。系统按钮已藏起，标题栏上有把手、暂存、关闭。
func (a *app) detailOnStage() bool {
	s := a.fuseOwnSlot(a.curPane)
	return s != nil && slices.Contains(a.fuse.slots, s)
}

// paneDocked：这一扇停在融合里。
func (a *app) paneDocked() bool { return a.curPane != nil && a.curPane.docked }

// detailHeadPinned：用停靠的那种标题栏（detailDockedHeader）。主题自绘标题栏时照主题的。
func (a *app) detailHeadPinned() bool { return !theme().SquareWindows() && a.detailOnStage() }

const (
	detailGlowH, detailGlowA = 102.4, 0.26 // 顶部晕光：高度与最浓处的不透明度

	topEdgeFade = 20 // 渐隐底：从标题栏 / 标签行下缘再往下渐隐这么长
	topEdgeRamp = 8  // 正文滚过这么多才到全浓度（刚滚一点时不突然冒出来）
)

// detailTopEdge：正文滚到标题栏 / 标签行下面时垫在它们底下的一层（用户 2026-11-26 选定）——窗口底色，下缘渐隐，
// 标题、标签不再和滚上来的正文叠字。没滚动时不画；过渡 tr 同标题栏，随它一起淡入淡出。
// h = 标题栏连同标签行的高度；glow = 窗口顶部画了晕光（底色要带上同一处的晕光，不然一滚动顶部就变色）。
// 不用 glass 插件的背景模糊：毛玻璃窗的底色是半透明的，模糊层叠上去会把这一带变成不透明的灰块。
func (a *app) detailTopEdge(c *ui.Context, s settingsTokens, n store.Note, h float32, glow bool, tr ui.ElementTransition) {
	if h <= 0 {
		return
	}
	cover := s.bg
	if a.detail.editShown() && !a.paneDocked() { // 编辑态正文区多一层浅主色底（detailBody）
		cover = s.primary.Alpha(0.04).Over(cover)
	}
	total, acc := h+topEdgeFade, a.detailAccent(n)
	at := func(y, t float32) ui.GradientStop { // y 处的底色（带上该处的晕光），浓度 t
		col := cover
		if glow && y < detailGlowH {
			col = acc.Alpha(detailGlowA * (1 - y/detailGlowH)).Over(cover)
		}
		return ui.GradientStop{Color: col.Alpha(t), At: y / total}
	}
	stops := []ui.GradientStop{at(0, 1)}
	if glow && h > detailGlowH { // 标签折了好几行：晕光在垫层中途就到头了
		stops = append(stops, at(detailGlowH, 1))
	}
	stops = append(stops, at(h, 1))
	for _, u := range []float32{0.25, 0.5, 0.75, 1} { // 下缘按 smoothstep 渐隐：直线渐变的两头各会出一道棱
		stops = append(stops, at(h+topEdgeFade*u, 1-u*u*(3-2*u)))
	}
	// 不透明度跟着滚动量走，为 0 时不绘制。元素常在：免得每次从顶上开始滚都重播一遍进场过渡
	edge := ui.Box(c).Absolute().Top(0).Left(0).Right(0).Height(total).PassThrough().
		LinearGradient(ui.LinearGradient{Angle: 180, Stops: stops}).
		Opacity(min(max(a.detail.scroll.Y, 0)/topEdgeRamp, 1)).Key("detail-top-edge").Transition(tr)
	if a.detail.edit && !a.paneDocked() { // 编辑态那一圈描边：左右让出来，上缘那一行会有正文从底下滚过，盖住后补画
		line := s.primary.Alpha(0.25).Over(cover)
		if glow { // 没滚动时晕光压在描边上：按同样的先后配色，滚动前后这条线不变色
			line = acc.Alpha(detailGlowA * (1 - 0.5/detailGlowH)).Over(line)
		}
		edge.Left(1).Right(1).BorderWidth(1, 0, 0, 0).BorderColor(line)
	}
}

// detailChromeTrack 同 Tauri 无界剧场：光标进窗即唤出，离窗立即收起；打开窗口时先显示，光标不在窗内 2.5s 后收起。
func (a *app) detailChromeTrack(over bool) {
	d := a.detail
	switch {
	case over:
		if !d.chromeOver { // 光标重新进窗：菜单已了结，解除保持
			d.chromeHold = false
		}
		d.chromeHidden = false
	case d.chromeOver: // 刚离窗
		d.chromeHidden = true
	}
	d.chromeOver = over
}

// detailChromeVisible：编辑 / 选词 / 标签输入 / 图片说明期间常显（有操作要落地）。
func (a *app) detailChromeVisible() bool {
	d := a.detail
	if theme().DetailChromePinned() {
		return true
	}
	return !d.chromeHidden || d.chromeHold || d.edit || d.pick || d.tagOn || d.altEdit || d.refsOpen
}

// holdDetailChrome：chrome 里的原生下拉菜单（发送 / 存入分组）构建时调用。菜单常向窗外展开，选完时光标在窗外；
// 选择要在下一帧送到挂菜单的那枚按钮上，chrome 若因「离窗」先收起，选择就丢了（「同时发到…」点了没反应）。
// 菜单打开起保持 chrome，光标重新进窗后解除。「处理」是窗内弹层（PopoverMenuButton），光标不会离窗，不需要也不能调：
// 它的构建函数弹层用过后逐帧执行，会让 chrome 再也收不起来。
func (a *app) holdDetailChrome() { a.detail.chromeHold = true }

// armDetailChrome：打开详情时显示 chrome，2.5s 后光标仍不在窗内就收起（键盘唤出的情形）。
func (a *app) armDetailChrome(p *detailPane, win *mygo.Window) {
	a.detail.chromeHidden, a.detail.chromeOver = false, false
	id := a.detail.id
	time.AfterFunc(2500*time.Millisecond, func() {
		win.Update(func() {
			if a.detailWin != win { // 窗已关 / 已重建
				if p.win != win {
					return
				}
				a.usePane(p)
			}
			if a.detail.id == id && !a.detail.chromeOver {
				a.detail.chromeHidden = true
			}
			a.parkKeyPane()
		})
	})
}

func (a *app) detailKeys(c *ui.Context, n store.Note) {
	ro := a.detail.virt != nil
	if a.reviewKeys(c, n) { // AI 核对中：⌘⏎ / Esc 归它
		return
	}
	if c.Shortcut(ui.Cmd, ui.KeyS) && a.detail.edit { // ⌘S 保留为保存的别名
		a.commitDetailEdit(n)
	}
	if c.Shortcut(ui.Cmd, ui.KeyEnter) && !ro {
		switch {
		case a.detail.imgNote: // 备注编辑中 ⌘⏎ 是保存（同 Tauri）
			a.saveImageNote()
		case a.detail.edit: // 编辑态 ⌘⏎ 只保存不发送（同 Tauri TextPreviewView save）
			a.commitDetailEdit(n)
		default:
			a.sendDetail(n)
		}
	}
	if c.Shortcut(ui.Cmd, ui.KeyF) { // ⌘F 文内查找（再按一次回到输入框），编辑时还能替换
		if a.detailFindable(n) {
			a.openDetailFind()
		} else if a.draftFindable() {
			a.openDraftFind()
		}
	}
	a.autosaveDetail()
	reading := !a.detail.edit && !a.detail.imgNote && !a.detail.tagOn && !a.detail.altEdit && (!a.detail.findOn || a.detail.findAuto)
	if reading && c.Shortcut(ui.Cmd, ui.KeyZ) { // 同 Tauri 查看态 ⌘Z：执行 HUD 的撤销
		a.undoLast()
	}
	if c.Shortcut(ui.Cmd, ui.KeyW) { // ⌘W 关窗（关窗时保存）
		a.closeDetailWin()
	}
	if a.detail.gallery && !a.detail.altEdit && c.Shortcut(0, ui.KeySpace) { // 看图层：空格同 Esc 回到正文（同 Tauri 预览窗空格关）
		a.exitGallery()
	} else if reading && !a.detail.pick && !a.detailDocked() && c.Shortcut(0, ui.KeySpace) { // 同 Tauri Quick Look 习惯：查看态空格关窗（停在融合里的不关）
		a.closeDetailWin()
	}
	if (n.Kind == "image" || a.detail.gallery) && !a.detail.imgNote && !a.detail.altEdit {
		if files := a.detailFiles(n); len(files) > 1 {
			if c.Shortcut(0, ui.KeyLeft) && a.detail.img > 0 {
				a.detailImageAt(n, a.detail.img-1)
			}
			if c.Shortcut(0, ui.KeyRight) && a.detail.img < len(files)-1 {
				a.detailImageAt(n, a.detail.img+1)
			}
		}
	}
	if reading && !a.detail.pick && !a.detail.gallery && !a.detail.refsOpen && !a.detail.fanOpen && a.detail.compare == "" && !ro &&
		(n.Kind != "image" || a.detail.view == zoomView{} || a.detail.view == fitView) { // 放大看图时不接管
		if c.Shortcut(0, ui.KeyDown) {
			a.detailStep(c.Now(), n, 1)
		}
		if c.Shortcut(0, ui.KeyUp) {
			a.detailStep(c.Now(), n, -1)
		}
	}
	if !a.detail.edit && !a.detail.imgNote && !a.detail.altEdit && !ro && c.Shortcut(ui.Cmd, ui.KeyV) { // 阅读态 ⌘V：把剪贴板图片加进当前卡；编辑时不能登记，登记了编辑框就收不到
		a.pasteIntoDetail(n, "")
	}
	if c.Shortcut(0, ui.KeyW) && !a.detail.edit && !a.detail.altEdit && !a.detail.gallery && (!a.detail.findOn || a.detail.findAuto) && n.Kind != "image" && !ro { // W 切换选词模式（同 Tauri）
		a.detail.pick, a.detail.pickAnchor, a.detail.pickEnd = !a.detail.pick, -1, -1
	}
	if reading && !a.detail.gallery && !a.detail.refsOpen && !a.detail.fanOpen && n.Kind != "image" && !ro && c.Shortcut(0, ui.KeyE) { // E 进编辑
		a.enterDetailEdit(n)
	}
	imgView := (n.Kind == "image" && a.detail.virt == nil) || a.detail.gallery
	if imgView && !a.detail.imgNote && !a.detail.altEdit {
		// 看图层：⌘+ / ⌘− 以窗口中心缩放，⌘0 适配窗口
		switch {
		case c.Shortcut(ui.Cmd, ui.KeyEqual):
			a.zoomStep(zoomKeyStep)
		case c.Shortcut(ui.Cmd, ui.KeyMinus):
			a.zoomStep(1 / zoomKeyStep)
		case c.Shortcut(ui.Cmd, ui.Key0):
			a.detail.view, a.detail.pan = fitView, nil
		}
	}
	// ⌘+ / ⌘− 调字号（10–24），⌘0 复位 12，写回设置（看图层里是缩放）
	if !imgView {
		st := a.store.Settings()
		size, def := &st.DetailFontSize, 12
		if a.msgView() { // 消息放大阅读单独记字号（默认 14，长告警读起来不费劲）
			size, def = &st.MessageFontSize, 14
		}
		fs := *size
		switch {
		case c.Shortcut(ui.Cmd, ui.KeyEqual):
			fs = min(24, fs+1)
		case c.Shortcut(ui.Cmd, ui.KeyMinus):
			fs = max(10, fs-1)
		case c.Shortcut(ui.Cmd, ui.Key0):
			fs = def
		}
		if fs != *size {
			*size = fs
			_ = a.store.SetSettings(st)
		}
	}
	if c.Shortcut(0, ui.KeyEscape) {
		switch {
		case a.detail.refsOpen:
			a.detail.refsOpen = false
		case a.detail.altEdit: // 图片说明：Esc 保存并退出（同图片备注条）
			a.commitImageAlt(n)
		case a.detail.gallery: // 看图层先退回正文（编辑草稿原样保留）
			a.exitGallery()
		case a.detail.imgNote: // Esc 保存并退出（同 Tauri）
			a.saveImageNote()
		case a.detail.findEdit: // 编辑时先关查找栏
			a.closeDetailFind()
		case a.detail.edit: // 同 Tauri exitEditing：保存并退出；草稿清空了才算放弃
			if a.detailDraftEmpty(n) {
				a.finishDetailEdit()
				n, _ = a.store.Note(n.ID)
				a.detail.text, a.detail.title = n.Text, n.Title
			} else {
				a.commitDetailEdit(n)
			}
		case a.detail.tagOn:
			a.detail.tagOn, a.detail.tagDraft = false, ""
		case a.detail.fanOpen: // 「同时发到」浮层先关
			a.detail.fanOpen = false
		case len(a.detail.readSel) > 0: // 划着词：先收起工具条、清掉选区，再按才关窗
			a.clearReadSel()
		case a.detail.findOn: // 查找栏先关
			a.closeDetailFind()
		case a.detail.pick && a.detail.pickAnchor >= 0: // 逐层退：先清选中的词，再退选词模式，再关窗
			a.detail.pickAnchor, a.detail.pickEnd = -1, -1
		case a.detail.pick:
			a.detail.pick = false
		case a.detailDocked(): // 停在融合里的是并排的一扇，不随 Esc 关掉（关它用 ⌘W）
		default:
			a.closeDetailWin()
		}
	}
}

// detailAccent 同 Tauri accent = headerColor ?? icon.color ?? 中性灰：卡片通栏同款取色——分组色优先（剪贴卡不取），
// 关掉「卡片彩色通栏」时定死中性灰；没有分组色时用来源应用图标主色。只用于顶部晕光。
func (a *app) detailAccent(n store.Note) ui.Color {
	neutral := hexColor("#7c8494")
	if a.store.Settings().CardTintOff {
		return neutral
	}
	if n.Section != store.SectionClipboard {
		for _, s := range a.store.Sections() {
			if s.ID == n.Section && s.Color != "" {
				return hexColor(s.Color)
			}
		}
	}
	if c, ok := a.appIconColor(n.BundleID); ok {
		return c
	}
	return neutral
}

// detailSourceAndSave 同 Tauri 标题栏右端：来源应用图标（20pt 圆角 5）+ 剪贴卡「存入笔记分组」（点开即选分组）。
func (a *app) detailSourceAndSave(c *ui.Context, k tokens, n store.Note) {
	if img := a.appIcon(n.BundleID); img != nil {
		tip := n.SourceApp
		tipOf(c, ui.Box(c).Size(20, 20).Radius(5).Clip().Shrink(0).Key("detail-src-icon"), cmpOr(tip, n.BundleID)).Label(tr("来自 ") + cmpOr(tip, n.BundleID)).
			Children(func() { ui.Image(c, img).Size(20, 20) })
	}
	a.detailSaveToNotes(c, k, n)
	a.detailRuleChip(c, k, n, a.detailRules(n))
}

// detailCanSave：还没收下的剪贴卡才给「存入笔记分组」入口（只读合并预览不给）。
func (a *app) detailCanSave(n store.Note) bool {
	return n.Section == store.SectionClipboard && n.SavedTo == "" && a.detail.virt == nil
}

// detailSaveToNotes：剪贴卡「存入笔记分组」（点开即选分组）。
func (a *app) detailSaveToNotes(c *ui.Context, k tokens, n store.Note) {
	if !a.detailCanSave(n) {
		return
	}
	b := ghostIconButton(c, k, "detail-save-notes", "folder-input", tr("存入笔记分组"), 22, 14, false, true)
	b.Menu(func(m *ui.Menu) {
		a.holdDetailChrome()
		m.Item(tr("存入笔记分组")).Disabled(true)
		for _, s := range a.store.Sections() {
			if s.ID == store.SectionClipboard {
				continue
			}
			if m.Item(sectionName(s)).Chosen() {
				a.moveClipsTo([]store.Note{n}, s.ID) // 收下：副本进该分组，原卡留在剪贴页（用户 2026-11-17 定）
			}
		}
	})
}

func (a *app) detailHeader(c *ui.Context, k tokens, n store.Note) {
	if k.th.DetailHeader(a, c, k, n) {
		return
	}
	if a.detailHeadPinned() {
		a.detailDockedHeader(c, k, n)
		return
	}
	// 极简居中（用户 2026-11-25 选定）：只有一行。居中「标题 · 来源 · 创建时间」，右端「存入分组 · 标签钮 · 固定」；
	// 具体时间与字数在悬停提示里，标签行默认收起（detailTagChip）。左右两格等宽，中间那段才落在窗口正中。
	rules := a.detailRules(n)
	side := max(a.detailToolsW(c, n, rules), 52) // 左格同时是系统红绿灯的占位
	title, src, when, hint := a.detailHeadline(n)
	if when != "" {
		when = " · " + when
	}
	ui.Row(c).Height(38).Padding(8, 12).Gap(8).AlignItems(ui.Center).DragWindow().Children(func() {
		ui.Box(c).Width(side).Shrink(0)
		tipOf(c, ui.Row(c).Grow(1).Basis(0).Justify(ui.Center).AlignItems(ui.Center).Key("detail-meta"), hint).Children(func() {
			a.detailEditingMark(c, k)
			// 放不下时的让位顺序：先截标题，再截来源，时间不截。
			if title == "" {
				text(c, src, 11, 16, 400, k.muted).SingleLine().Shrink(1)
			} else {
				// 来源不参与收缩、直接定上限：和标题一起按比例收缩的话，系数再悬殊它也会被压掉零点几个点，照样出省略号。
				// 上限 = 标题用剩的宽度，标题很长时两者各占一半。
				ww, _ := c.Size()
				room := ww - 2*12 - 2*8 - 2*side - textW(c, when, 11, 400) // 中间那格里标题 + 来源能用的宽度
				text(c, title, 11, 16, 500, k.fg).SingleLine().Shrink(1)
				text(c, " · "+src, 11, 16, 400, k.muted).SingleLine().Shrink(0).MaxWidth(max(room-textW(c, title, 11, 500), room/2, 0))
			}
			if when != "" {
				text(c, when, 11, 16, 400, k.muted).NoWrap().Shrink(0)
			}
		})
		ui.Row(c).Width(side).Shrink(0).Gap(4).Justify(ui.End).AlignItems(ui.Center).Children(func() { a.detailTools(c, k, n, rules) })
	})
}

// detailDockedHeader：停在融合里的标题栏（用户 2026-12-27 选定，参考 Dia 侧栏）：把手和「标题 / 来源 · 时间」靠左，
// 工具、暂存、关闭靠右，一直显示。台上有几条笔记时，不是最近操作的那条标题变浅。
func (a *app) detailDockedHeader(c *ui.Context, k tokens, n store.Note) {
	const pad, gap, grip = 10, 6, 18
	rules := a.detailRules(n)
	head, src, when, hint := a.detailHeadline(n)
	rest := src
	if head == "" {
		head, rest = src, ""
	}
	if when != "" {
		rest = strings.TrimPrefix(rest+" · "+when, " · ")
	}
	ink := k.fg
	if a.detailDimmed() {
		ink = k.muted
	}
	ui.Row(c).Height(38).Padding(8, pad).Gap(gap).AlignItems(ui.Center).DragWindow().Children(func() {
		a.detailGrip(c, k, a.curPane)
		meta := tipOf(c, ui.Row(c).Grow(1).Basis(0).AlignItems(ui.Center).Clip().Key("detail-meta"), hint)
		ink = meta.AnimateColor("ink", ink, tweenControl)
		meta.Children(func() {
			a.detailEditingMark(c, k)
			text(c, head, 12, 17, 500, ink).SingleLine().Shrink(1)
			if rest == "" {
				return
			}
			// 放不下时先截来源，再截标题：标题用剩的宽度给来源，剩得太少就不画
			ww, _ := c.Size()
			room := ww - 2*pad - grip - 2*gap - a.detailToolsW(c, n, rules) - a.detailDockBtnsW() - 4 - textW(c, head, 12, 500)
			if a.detail.edit {
				room -= 60
			}
			if room >= 36 {
				text(c, " / "+rest, 12, 17, 400, k.muted).SingleLine().Shrink(0).MaxWidth(room)
			}
		})
		ui.Row(c).Shrink(0).Gap(4).AlignItems(ui.Center).Children(func() {
			a.detailTools(c, k, n, rules)
			a.detailDockBtns(c, k, a.curPane)
		})
	})
}

// detailDimmed：台上还有别的笔记，而且最近操作的是那一条（暂存着的、独立窗口不算）。
func (a *app) detailDimmed() bool {
	if !a.otherPane() || a.fuse == nil {
		return false
	}
	s := a.fuseOwnSlot(a.keyPane)
	return s != nil && a.fuse.onStage(s)
}

// detailHeadline：标题栏上的标题、来源、创建时间和悬停提示。编辑时不给标题：在正文上方的输入框里改，标题栏不再放一份旧的。
func (a *app) detailHeadline(n store.Note) (title, src, when, hint string) {
	title = strings.TrimSpace(n.Title)
	if a.detail.edit {
		title = ""
	}
	src = a.detail.subtitle // 只读预览：副标题整段当来源，没有时间
	var tip []string
	if a.detail.virt == nil {
		src, when = cmpOr(n.SourceApp, tr("笔记")), ago(n.CreatedAt, a.now())
		tip = append(tip, src, tr("创建 ")+clockText(n.CreatedAt, "2006-01-02 15:04"))
	}
	if n.UpdatedAt.After(n.CreatedAt) {
		tip = append(tip, tr("改于 ")+clockText(n.UpdatedAt, "2006-01-02 15:04"))
	}
	tip = append(tip, trn("%d 字符 · %d 词 · %d 行", utf8.RuneCountInString(n.Text), wordCount(n.Text), strings.Count(n.Text, "\n")+1))
	hint = strings.Join(tip, " · ")
	if title != "" { // 标题、来源在标题栏里可能被截，提示里给全文
		hint = title + "\n" + hint
	}
	return
}

// detailEditingMark 同 Tauri 编辑态指示：一枚呼吸主色点 + 小字「编辑中」。
func (a *app) detailEditingMark(c *ui.Context, k tokens) {
	if !a.detail.edit {
		return
	}
	p := a.onGround(k, stok(c).primary)
	ui.Row(c).Gap(6).Margin(0, 8, 0, 0).AlignItems(ui.Center).Shrink(0).Children(func() {
		still := reduceMotion(c)
		ui.Box(c).Size(6, 6).Draw(func(pt *ui.Painter, r ui.Rect) { // animate-pulse；只重画这个点，不重建整扇窗
			ink := p
			if !still {
				pt.After(50 * time.Millisecond)
				ink = p.Alpha(1 - 0.5*ui.Bounce(easePulse)(float32(pt.Now().UnixMilli()%2000)/2000))
			}
			pt.Shadow(r, 3, 0, 0, 8, 1, ink)
			pt.Fill(r, ink, 3)
		})
		text(c, tr("编辑中"), 10, 14, 500, p)
	})
}

// detailToolsW：detailTools 那一排多宽。
func (a *app) detailToolsW(c *ui.Context, n store.Note, rules []store.FusionRule) float32 {
	w := float32(22) // 固定钮
	if len(rules) > 0 {
		w += detailRuleWidth(c, len(rules)) + 4
	}
	if a.detail.virt == nil {
		w += 28 + 4 // 标签钮（「#N」胶囊 28；没有标签时是 22 的图标钮，按宽的留）
	}
	if a.detailCanSave(n) {
		w += 22 + 4
	}
	if a.detailHasPast(n) {
		w += 22 + 4
	}
	return w
}

// detailTools：标题栏右端的一排——存入分组、引用它的规则、以前的版本、标签、固定。
func (a *app) detailTools(c *ui.Context, k tokens, n store.Note, rules []store.FusionRule) {
	a.detailSaveToNotes(c, k, n)
	a.detailRuleChip(c, k, n, rules)
	a.detailPastBtn(c, k, n)
	a.detailTagChip(c, k, n)
	pinned, pinTip, togglePin := a.detailPin(n.ID, true)
	pin := tipOf(c, ui.Box(c).Size(22, 22).Radius(rr(8)).Center().Shrink(0), pinTip).Role(ui.RoleButton).Label(pinTip)
	col := k.muted
	if pinned {
		pin.Background(k.track)
		col = k.fg
	} else if pin.Hovered() {
		pin.Background(k.track)
	}
	pin.Children(func() {
		if pinned {
			liconFilled(c, "pin", 14, col)
		} else {
			licon(c, "pin", 14, col)
		}
	})
	if pin.Clicked() {
		togglePin()
	}
}

// detailTagChip：标题栏右端的标签钮——有标签时是「#N」小胶囊（悬停列出全部），没有时是一枚「#」图标钮；点它展开 / 收起标签行。
func (a *app) detailTagChip(c *ui.Context, k tokens, n store.Note) {
	d := a.detail
	if d.virt != nil {
		return
	}
	var chip ui.Element
	if len(n.Tags) == 0 {
		chip = ghostIconButton(c, k, "detail-tags", "hash", tr("添加标签"), 22, 13, false, true)
	} else {
		chip = tipOf(c, ui.Row(c).MinWidth(28).Height(20).Padding(0, 6).Radius(10).Justify(ui.Center).AlignItems(ui.Center).Shrink(0).Key("detail-tags"),
			"#"+strings.Join(n.Tags, "  #")).Role(ui.RoleButton).Label(tr("标签"))
		bg, col := k.track, k.muted
		if d.tagsOpen || chip.Hovered() {
			bg, col = k.fg.Alpha(0.1), k.fg
		}
		fadeColor(chip, "bg", bg, tweenControl)
		chip.Children(func() { text(c, "#"+itoa(len(n.Tags)), 11, 16, 400, col).FontFeatures("tnum").SingleLine() })
	}
	if !chip.Clicked() {
		return
	}
	if d.tagsOpen { // 收起：没回车的草稿照常存成标签（同点别处）
		a.addDetailTag(n.ID, d.tagDraft)
		d.tagDraft, d.tagOn = "", false
	} else if len(n.Tags) == 0 {
		d.tagOn = true // 还没有标签：展开即进输入
	}
	d.tagsOpen = !d.tagsOpen
}

// detailTagsShown：标签行在不在。标题栏只有一行时默认收起，由「#N」钮展开；主题自绘标题栏（没有那枚钮）时常驻。
func (a *app) detailTagsShown(k tokens) bool {
	return a.detail.virt == nil && (a.detail.tagsOpen || k.th.SquareWindows())
}

// detailTagsExtra：标签行折行后比一行多出的高度（没折行 / 没显示时是 0）。正文、查找栏、大纲都下移这么多。
func (a *app) detailTagsExtra(k tokens) float32 {
	if !a.detailTagsShown(k) {
		return 0
	}
	return max(a.detail.tagsH-28, 0)
}

// detailBodyTop：正文上边距。标题栏 38，正文从 44 起；标签行（每行 24）/ 查找栏（30）出现时再让出位置，不压首行。
func (a *app) detailBodyTop(k tokens) float32 {
	top, extra := float32(44), a.detailTagsExtra(k)
	if a.detailTagsShown(k) || k.th.SquareWindows() { // 主题自绘的标题栏沿用原来的高度
		top = 64 + extra
	}
	if a.detail.findOn {
		top = max(top, 78+extra)
	}
	if a.detail.findEdit { // 「替换为」那一行
		top += 36
	}
	return top
}

func (a *app) detailTags(c *ui.Context, k tokens, s settingsTokens, n store.Note) {
	// 一行放不下就折行：胶囊不压窄、字不折（原来单行硬挤，8 个标签时字被折成两行）。行高变了正文跟着让位，要再画一帧。
	row := ui.Row(c).MinHeight(28).Padding(4, 12).Gap(4).Wrap().AlignItems(ui.Center).Key("detail-tagrow")
	if h := row.Bounds().H; h > 0 && h != a.detail.tagsH {
		a.detail.tagsH = h
		c.Invalidate()
	}
	row.Children(func() {
		for _, tag := range n.Tags {
			chip := ui.Row(c).Height(20).Padding(2, 6).Gap(2).Radius(10).Background(k.track).AlignItems(ui.Center).Key("tag-" + tag)
			chip.Children(func() {
				text(c, "#"+tag, 11, 16, 400, k.muted).SingleLine()
				if ghostIconButton(c, k, "tagx-"+tag, "x", tr("移除标签"), 14, 10, true, chip.Hovered()).Clicked() {
					_ = a.store.SetTags(n.ID, slices.DeleteFunc(slices.Clone(n.Tags), func(t string) bool { return t == tag }))
				}
			})
		}
		if a.detail.tagOn {
			box := ui.Row(c).Width(110).Height(20).Padding(0, 6).Radius(10).Border(1, s.inputBorder).AlignItems(ui.Center).Shrink(0)
			if box.PressedOutside() { // 点详情窗别处：没回车的文字也存成标签并收起（不再每帧抢回焦点）
				a.addDetailTag(n.ID, a.detail.tagDraft)
				a.detail.tagDraft, a.detail.tagOn = "", false
				box.Hidden(true)
				c.Invalidate()
				return
			}
			box.Children(func() {
				ui.TextInputBase(c, &a.detail.tagDraft).Grow(1).Font(fontSans).FontSize(11).FixedLineHeight(16).TextColor(k.fg).
					PlaceholderColor(k.muted).Placeholder(tr("标签，回车添加")).Focus().OnTextKey(func(key ui.TextKey) bool {
					switch key.Key {
					case ui.KeyEnter:
						if !a.addDetailTag(n.ID, key.Text()) { // 同 Tauri commitTagDraft：空回车收起输入
							a.detail.tagDraft, a.detail.tagOn = "", false
							return true
						}
						a.detail.tagDraft = "" // 同 Tauri：回车后保持输入框，方便连续添加
						return true
					case ui.KeyEscape:
						a.detail.tagDraft, a.detail.tagOn = "", false
						return true
					}
					return false
				})
			})
			return
		}
		if len(n.Tags) >= store.TagMaxCount { // 同 Tauri：到上限隐藏「＋ 标签」
			return
		}
		add := ui.Row(c).Height(20).Padding(2, 6).Radius(10).AlignItems(ui.Center).Shrink(0)
		if add.Hovered() {
			add.Background(k.track)
		}
		add.Children(func() { text(c, tr("＋ 标签"), 11, 16, 400, k.muted.Alpha(0.7)) })
		if add.Clicked() {
			a.detail.tagOn = true
		}
	})
}

// addDetailTag 把输入框里的文字加成标签（去掉前导 #），空串返回 false。按存储里的最新标签追加，
// 同一帧先点了别的标签「×」也不会被旧快照写回。
func (a *app) addDetailTag(id, raw string) bool {
	t := strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(raw), "#"))
	if t == "" {
		return false
	}
	if cur, ok := a.store.Note(id); ok {
		_ = a.store.SetTags(id, append(slices.Clone(cur.Tags), t)) // SetTags 去重、限 8 个、截长
	}
	return true
}

func (a *app) detailBody(c *ui.Context, k tokens, s settingsTokens, n store.Note) {
	d := a.detail
	landed := d.hold.done
	if landed { // 两边对齐了：换过去
		d.scroll.Y -= d.hold.dy
		d.keyTo, d.hold = d.scroll.Y, placeHold{}
	}
	sc := ui.Scroll(c).Fill().Scrollbars(false).TrackScroll(&a.detail.scroll)
	// 编辑态一圈内嵌描边 + 浅蓝底（同 Tauri editing && bg-primary/[0.04] ring-inset ring-primary/25）。
	// 停在融合里不罩：整扇和旁边的应用一个颜色，标题栏里有「编辑中」（用户 2026-12-28）
	if d.editShown() && !a.paneDocked() {
		sc.Background(s.primary.Alpha(0.04)).InsetShadow(0, 0, 0, 1, s.primary.Alpha(0.25))
	}
	if files := sc.DroppedFiles(); len(files) > 0 && a.detail.virt == nil { // 拖入图片文件：追加进当前卡（同 Tauri 详情窗拖入；只读合并预览不收）
		a.dropIntoDetail(n, files)
	}
	if sc.FileDragOver() && a.detail.virt == nil {
		sc.InsetShadow(0, 0, 0, 2, s.primary.Alpha(0.5))
	}
	sc.Children(func() {
		bottom := float32(84)
		if a.detailStripShown(n) {
			bottom += 68 // 给常显缩略条让位
		}
		body := ui.Column(c)
		top := a.detailBodyTop(k)
		a.detail.bodyView, a.detail.bodyInset = sc.Bounds(), [2]float32{top, bottom}
		// 标签行 / 查找栏出现时正文顺滑让位
		if landed {
			body.Jump("top", top)
		}
		now := d.hold.top
		if !d.hold.on {
			now = body.AnimateTo("top", top, tweenOverlay)
		}
		a.detail.bodyLag = top - now
		body.Padding(now, 20, bottom, 20)
		inAnim := springSnappy
		if a.detail.enter { // 正文进场：opacity 0 → 1、y 6 → 0，springSnappy（Tauri motion.div key=gen）
			body.Jump("in", 0)
			a.detail.enter = false
			inAnim.Delay, a.detail.enterDelay = a.detail.enterDelay, 0
		}
		in := body.AnimateTo("in", 1, inAnim)
		body.Opacity(min(in, 1)).Translate(0, 6*(1-in))
		body.Children(func() {
			review := !d.edit && a.activeReview(n) != nil
			if n.Kind == "image" || review || !d.edit && d.pick {
				d.hold = placeHold{}
			}
			edit, hold := d.edit, d.hold.on
			side := func(key string, shown bool, build func()) ui.Element {
				el := ui.Column(c).Key(key).IgnoreInput(hold && !edit)
				if !shown { // 还没换过去：藏着排版（detail_place.go）
					el.Absolute().Left(20).Right(20).Top(top + d.hold.dy).Opacity(unseen)
				}
				el.Children(build)
				return el
			}
			switch {
			case n.Kind == "image":
				// 图片卡的文字在备注条里编辑
			case review:
				a.reviewView(c, k, n, a.detail.review)
			case !edit && d.pick:
				a.pickView(c, k, s, n.Text)
			default:
				var hidden ui.Element
				if edit || hold {
					if el := side("side-edit", edit != hold, func() { a.editBody(c, k, n) }); edit {
						hidden = el
					}
				}
				if !edit || hold {
					if el := side("side-read", edit == hold, func() { a.readBody(c, k, n, sc, top, bottom) }); !edit {
						hidden = el
					}
				}
				if hold {
					a.alignPlace(c, n, hidden, top, bottom)
				}
			}
		})
	})
}

// editBody：编辑态的正文：标题和编辑框。
func (a *app) editBody(c *ui.Context, k tokens, n store.Note) {
	titleRow := ui.Row(c).Margin(0, 0, 8, 0).Padding(0, 0, 8, 0).BorderWidth(0, 0, 1, 0).BorderColor(k.inputBorder.Alpha(0.5))
	if r := titleRow.Bounds(); r.H > 0 { // 划词工具条不盖标题输入框
		a.detail.sel.floor = r.Y + r.H
	}
	titleRow.Children(func() {
		ti := ui.TextInputBase(c, &a.detail.title).Grow(1).Font(fontSans).FontSize(16).FixedLineHeight(22).FontWeight(600).TextColor(k.fg).
			PlaceholderColor(k.muted.Alpha(0.5)).Placeholder(tr("添加标题（可选）")).Label(tr("笔记标题"))
		if a.detail.titleSet { // 外部插入后：光标落在插入内容之后
			ti.Focus().SetTextSelection(a.detail.titleRange[0], a.detail.titleRange[1])
			a.detail.titleSet = false
		}
		// FocusWithin 不看窗口焦点：点面板按钮时详情窗已失焦，仍要知道光标原本在标题里
		if a.detail.titleFocus = ti.FocusWithin(); a.detail.titleFocus {
			a.detail.titleRange[0], a.detail.titleRange[1] = ti.TextSelection()
		}
	})
	if a.detail.blocks != nil {
		a.detailBlocksEdit(c, k, n)
	} else {
		a.draftBody(c, k, n)
	}
}

// readBody：阅读态的正文。sc 是外面的滚动区，top、bottom 是它上下被标题栏、操作坞压住的高度。
func (a *app) readBody(c *ui.Context, k tokens, n store.Note, sc ui.Element, top, bottom float32) {
	// 阅读态整块共用一个选区：划词后点「编辑」或双击正文，进编辑时选区落在原文同一处
	read := ui.Column(c).Padding(5.85, 0, 0, 0).Gap(5.85).Selectable().Key("detail-read" + itoa(a.detail.readGen))
	if v, ok := ui.Drop[cardDrag](read); ok && a.detail.virt == nil { // 阅读态拖卡片进来：同「添加到打开的卡片」（有划词选区则替换）
		var ns []store.Note
		for _, id := range v.cardIDs() {
			if x, ok := a.store.Note(id); ok {
				ns = append(ns, x)
			}
		}
		a.addToOpenCard(ns)
	}
	if _, over := ui.DragOver[cardDrag](read); over && a.detail.virt == nil {
		read.Radius(rr(8)).Background(stok(c).primary.Alpha(0.05)).InsetShadow(0, 0, 0, 1, stok(c).primary.Alpha(0.35))
	}
	sweepText(c, read, copyKey(n.ID))
	md := a.beginDetailMD(sc.Bounds())
	md.src = n.Text
	if a.detail.virt == nil {
		md.tick = func(at int) {
			if !a.detail.edit { // 正在换到编辑框：草稿已经有了
				a.tickTask(n.ID, at)
			}
		}
	}
	rfs := a.detailFS() // 代码卡和原文视图同样跟随字号
	finding := md.query != ""
	read.Children(func() {
		if finding && (isCode(n) || a.detail.raw) && !store.HasMixedContent(n.Blocks) {
			// 查找中的代码 / 原文：逐行成块（视觉同整段等宽文本），命中才能定位到行；代码着色暂让位给命中标记
			lines := ui.Column(c)
			lines.Children(func() {
				for i, line := range strings.Split(n.Text, "\n") {
					mdText(c.Key("fl-"+itoa(i)), k, cmpOr(line, " "), rfs, rfs*1.625, 400, true).Wrap()
				}
			})
			md.plain(lines, n.Text)
		} else if isCode(n) && !a.detail.raw { // 代码卡着色（同 Tauri 详情 highlightCode）
			md.plain(ui.RichText(c, codeSpans(k, n.Text, n.CodeLang, 0)...).Font(fontMono).FontSize(rfs).FixedLineHeight(rfs*1.625).Wrap(), n.Text)
		} else if a.detail.raw && store.HasMixedContent(n.Blocks) { // 图文卡「原文」：文字原样、图片保留原位
			a.detailBlocksRead(c, k, n, n.Blocks, rfs, true)
		} else if a.detail.raw {
			md.plain(text(c, n.Text, rfs, rfs*1.625, 400, k.fg).Font(fontMono).Wrap(), n.Text)
		} else if store.HasMixedContent(n.Blocks) { // 混排卡按块内嵌图片；非混排图文卡图片在底部缩略条（同 Tauri shownImages）
			a.detailRichRead(c, k, n, a.detailFS())
		} else {
			a.renderMarkdown(c, k, n.Text, a.detailFS())
		}
	})
	a.endDetailMD(c, md, sc.Bounds())
	a.detail.overTick = md.overTick
	// 可选文字在按下时就把双击拿去选词，DoubleClicked 收不到；在输入钩子里看点击数、不拦截，
	// 等选词落定（下下帧）再进编辑，编辑器里选中同一个词（同 Tauri 双击正文进编辑）
	read.HandleInput(func(ev ui.InputEvent) bool {
		if ev.Kind == ui.InputPointerDown && ev.Button == 0 && ev.Clicks == 2 && n.Kind != "image" && a.detail.virt == nil && !a.detail.overTick && !a.detail.edit {
			a.detail.dblFrames = 2
		}
		a.trackReadPointer(ev)
		return false
	})
	a.detail.readSel = read.SelectedTexts()
	a.followReadPointer(read)
	a.markReadSelection(read.Bounds(), a.detailFS())
	if a.detail.dblFrames > 0 {
		if a.detail.dblFrames--; a.detail.dblFrames == 0 {
			a.enterDetailEdit(n)
		}
		c.Invalidate()
	}
	if r := read.Bounds(); r.H > 0 && a.detail.virt == nil && sc.DoubleClicked() { // 双击正文下方的空白：在末尾接着写
		if _, y, _ := sc.PointerPosition(); sc.Bounds().Y+y > r.Y+r.H {
			a.clearReadSel()
			a.enterDetailEdit(n)
			a.caretToEnd()
		}
	}
	if r := read.Bounds(); r.H > 0 { // 可选文字容器重建（清划选）的那一帧量不到，沿用上次的高度
		a.detail.readH = r.H
	}
	if view := sc.Bounds(); a.detail.readH > 0 {
		a.detailCapsView(c, k, n, view.W-40, view.H-top-bottom-a.detail.readH)
	}
}

// ---- 选词：按词 / 标点切成可点的块，点两次定区间，复制 / 发送只作用于所选 ----

type pickSeg struct {
	text string
	word bool
}

// pickSegments：系统分词（macos.WordRanges，同 Tauri Intl.Segmenter("zh-Hans") 词粒度）；词之间的空白、标点为不可点的分隔，
// 换行单独成段。paraSegments：按段选取——非空行各成一段，换行为分隔。
func paraSegments(s string) []pickSeg {
	var out []pickSeg
	for i, line := range strings.Split(s, "\n") {
		if i > 0 {
			out = append(out, pickSeg{"\n", false})
		}
		if strings.TrimSpace(line) != "" {
			out = append(out, pickSeg{line, true})
		}
	}
	return out
}

func (a *app) segments(s string) []pickSeg {
	d := a.detail
	if d.segs != nil && d.segSrc == s && d.segPara == d.pickPara {
		return d.segs
	}
	if d.pickPara {
		d.segs = paraSegments(s)
	} else {
		d.segs = pickSegments(s)
	}
	d.segSrc, d.segPara = s, d.pickPara
	return d.segs
}

func pickSegments(s string) []pickSeg {
	var out []pickSeg
	gap := func(t string) { // 分隔：换行单独成段（排版换行用），其余原样保留（同 Tauri 词粒度保留原文标点）
		for i, part := range strings.Split(t, "\n") {
			if i > 0 {
				out = append(out, pickSeg{"\n", false})
			}
			// 开括号 / 开引号单独成段：「：（」这类混合分隔里，冒号随前一词、括号随后一词（pickGroups 避头尾）
			start, prevOpen := 0, false
			for j, r := range part {
				open := strings.ContainsRune(openingPunct, r)
				if j > start && open && !prevOpen {
					out = append(out, pickSeg{part[start:j], false})
					start = j
				}
				prevOpen = open
			}
			if start < len(part) {
				out = append(out, pickSeg{part[start:], false})
			}
		}
	}
	at := 0
	for _, r := range macos.WordRanges(s) {
		gap(s[at:r[0]])
		out = append(out, pickSeg{s[r[0]:r[1]], true})
		at = r[1]
	}
	gap(s[at:])
	return out
}

func (a *app) pickedText(src string) string {
	d := a.detail
	if d.pickAnchor < 0 {
		return ""
	}
	lo, hi := min(d.pickAnchor, d.pickEnd), max(d.pickAnchor, d.pickEnd)
	segs := a.segments(src)
	var b strings.Builder
	for i := lo; i <= hi && i < len(segs); i++ {
		b.WriteString(segs[i].text)
	}
	return strings.TrimSpace(b.String())
}

func (a *app) pickView(c *ui.Context, k tokens, s settingsTokens, src string) {
	d := a.detail
	lo, hi := min(d.pickAnchor, d.pickEnd), max(d.pickAnchor, d.pickEnd)
	hint := tr("点词块选中 · 再点另一块扩展范围 · 选好后底部工具条可发送或复制")
	label := tr("选词模式：点选词语，可再点另一词扩展范围")
	if d.pickPara {
		hint = tr("点段落选中 · 再点另一段扩展范围 · 选好后底部工具条可发送或复制")
		label = tr("选段模式：点选段落，可再点另一段扩展范围")
	}
	pickBox := ui.Column(c).Margin(5.85, 0, 0, 0).Label(label)
	if r := pickBox.Bounds(); r.H > 0 { // 选区上方放不下时工具条退到键帽区之下，不盖其他键帽
		a.detail.sel.pickBot = r.Y + r.H
	}
	pickBox.Children(func() {
		if d.pickAnchor < 0 { // 同 Tauri：只在还没选之前出现——选词模式最难懂的是「选完去哪操作」
			text(c, hint, 10, 14, 400, k.muted).Margin(0, 0, 8, 0).Wrap()
		}
		segs := a.segments(src)
		dim := a.otherPane()
		cell := func(i int) { // 一个分隔（标点 / 空白）或键帽
			seg := segs[i]
			on := d.pickAnchor >= 0 && i >= lo && i <= hi
			if !seg.word {
				switch {
				case seg.text == "\n":
					ui.Box(c).FillWidth().Height(0)
				case !d.pickPara: // 词粒度保留原文标点 / 空白（同 Tauri text-muted-foreground，区间内转主色）
					col := k.muted
					if on && !dim {
						col = s.primary
					}
					text(c, seg.text, 13, 29, 400, col).Font(fontMono)
				}
				return
			}
			// 键帽（同 Tauri 模板 B：浅底 + 细边 + 底边厚度，选中下沉转主色）
			b := ui.Box(c).Radius(7).Border(1, s.inputBorder.Alpha(0.5)).Background(k.track).Key("pk" + itoa(i))
			if d.pickPara {
				b.FillWidth().Padding(6, 10).Margin(4, 0, 4, 0)
			} else {
				b.Padding(1, 7).Margin(2, 3, 2, 3)
			}
			col := k.fg
			if on && dim { // 非焦点窗：选中键帽灰显，仍下沉
				b.Background(k.fg.Alpha(0.16)).Border(1, k.fg.Alpha(0.12)).Translate(0, 1.5)
			} else if on {
				b.Background(s.primary).Border(1, s.primary.Alpha(0.6)).Shadow(0, 1, 0, 0, gray(0, 0.45)).Translate(0, 1.5)
				col = gray(0.985, 1)
			} else {
				b.Shadow(0, 2.5, 0, 0, gray(0, 0.35))
				if b.Hovered() {
					b.Opacity(0.9)
				}
			}
			b.Children(func() {
				t := text(c, seg.text, 13, 21, 400, col).Font(fontMono)
				if d.pickPara {
					t.Wrap()
				}
			})
			if on { // 选中键帽的并集是工具条锚点（同 Tauri data-pick-selected）
				a.markSel(b.Bounds())
			}
			if b.Clicked() {
				d.pickAnchor, d.pickEnd = pickClick(d.pickAnchor, d.pickEnd, i)
			}
		}
		ui.Row(c).Wrap().AlignItems(ui.Center).Children(func() {
			for _, g := range pickGroups(segs, d.pickPara) {
				if len(g) == 1 {
					cell(g[0])
					continue
				}
				// 同浏览器避头尾：不在逗号句号前、开括号后折行——标点和相邻键帽同进退
				ui.Row(c).AlignItems(ui.Center).Shrink(0).Children(func() {
					for _, i := range g {
						cell(i)
					}
				})
			}
		})
	})
}

const openingPunct = "（(「『“‘《【[{<"

// pickGroups 把键帽与紧贴的标点编成不可拆的一组（下标保持 segments 的全局下标）：
// 不含空白的分隔并入前一个键帽（，。：@ · 等不落到行首）；纯开括号 / 开引号并入后一个键帽。段粒度不分组。
func pickGroups(segs []pickSeg, para bool) [][]int {
	var out [][]int
	opening := func(t string) bool { return strings.Trim(t, openingPunct) == "" }
	glue := func(t string) bool { return t != "\n" && strings.TrimSpace(t) == t && t != "" }
	for i := 0; i < len(segs); i++ {
		seg := segs[i]
		n := len(out)
		switch {
		case para:
			out = append(out, []int{i})
		case !seg.word && glue(seg.text) && opening(seg.text) && i+1 < len(segs) && segs[i+1].word:
			out = append(out, []int{i, i + 1}) // 开括号 + 后一词
			i++
		case !seg.word && glue(seg.text) && n > 0 && segs[out[n-1][len(out[n-1])-1]].word:
			out[n-1] = append(out[n-1], i) // 收尾标点并入前一词
		default:
			out = append(out, []int{i})
		}
	}
	return out
}

// pickClick 同 Tauri onPickToken：未选 → 选这一块；再点唯一选中的那块 → 取消；否则锚点不动、终点移到这一块。
func pickClick(anchor, end, i int) (int, int) {
	switch {
	case anchor < 0:
		return i, i
	case anchor == i && end == i:
		return -1, -1
	default:
		return anchor, i
	}
}

// ---- 操作坞 ----

// dockItem：阅读态操作坞里的一个次操作（发送钮之外的那些）。
type dockItem struct {
	icon, label, tip string
	active           bool
	keep             int                   // 一排放不下时先收 keep 小的（dockFit）
	click            func()                // 点按钮 / 选菜单项
	menu             func(m *ui.Menu)      // 下拉（「处理」）：坞上是窗内弹层，收进「⋯」后是子菜单
	mark             func(mi *ui.MenuItem) // 收进「⋯」后给菜单项补勾选、键位
	extra            func()                // 紧跟在按钮后面的附属控件（选词模式的「词 / 段」），随按钮显隐
	w                float32               // 按钮连同附属控件的宽度
	copies           string                // 复制按钮：点过变勾用的 key（copied.go）
}

// 次操作的保留级别：一排放不下时从小的收起。后两项是「正在进行」的状态，轮到它们之前发送钮先缩到只剩「发送」。
const (
	keepRaw = iota + 1 // 原文 / 渲染
	keepPick
	keepEdit
	keepProc
	keepLink // 打开链接：链接卡上它比「处理」「编辑」常用，和「复制」一起留到最后
	keepCopy
	keepBusy   // 取消 AI 请求
	keepPickOn // 开着的选词（连同「词 / 段」）
)

// 发送钮的四种写法，越往后越窄。
const (
	sendHint  = iota // 发送到 目标 ⌘⏎
	sendFull         // 发送到 目标
	sendFloor        // 发送到 目标…（目标名截短，不低于 ddockNameFloor）
	sendShort        // 发送
)

const (
	ddockPadX      = 16 // 坞左右内边距
	ddockGap       = 4  // 按钮间距；发送钮另有同样大的左外边距
	ddockMoreW     = 28 // 「⋯」钮
	ddockSendFixed = 80 // 发送钮除文字外的宽度：描边 2 + 内边距 32 + 图标 12 + 间距 6 + 下拉 28（Platinum 是 73，按宽的算）
	ddockNameFloor = 64 // 目标名最少留这么宽（约 5 个汉字 / 9 个字母），再窄就认不出是哪个应用
)

// textW：一段单行文字（界面字体）的宽度。
func textW(c *ui.Context, s string, size float32, weight int) float32 {
	w, _ := c.MeasureText(0, ui.Span{Text: s, Font: fontSans, Size: size, Weight: weight})
	return w
}

// dockButtonW：dockButton 画出来的宽度（内边距 24 + 图标 12 与间距 4 + 文字）。
func dockButtonW(c *ui.Context, icon, label string) float32 {
	w := 24 + textW(c, label, 12, 400)
	if icon != "" {
		w += 12 + 4
	}
	return w
}

// dockFit 决定操作坞一排放不下时谁让位。窗口最窄 380，而目标名、界面语言、选词模式都会把这一排撑宽——
// 原来全靠发送钮里的字收缩，380 宽时只剩「…⌘⏎」，下拉箭头被挤出窗外点不到。
// room = 坞内可用宽度；ws / keep = 各次操作的宽度与保留级别；send = 发送钮四种写法的宽度（下标 sendHint…sendShort）。
// 返回要收进「⋯」的项和发送钮的写法。顺序：去键位 → 目标名截到下限 → 次操作按 keep 从小到大收进「⋯」→
// 轮到进行中的项（keepBusy 起）之前，发送钮先缩成「发送」；进行中的项也收起后腾出了位置，目标名再放回来。
// 发送钮与下拉始终完整留在窗内。
func dockFit(room float32, ws []float32, keep []int, send [4]float32) (hide []bool, mode int) {
	hide = make([]bool, len(ws))
	fits := func(mode int) bool {
		total, n, more := send[mode]+ddockGap, 1, false
		for i, w := range ws {
			if hide[i] {
				more = true
				continue
			}
			total, n = total+w, n+1
		}
		if more {
			total, n = total+ddockMoreW, n+1
		}
		return total+float32(n-1)*ddockGap <= room
	}
	for mode = sendHint; mode <= sendFloor; mode++ {
		if fits(mode) {
			return hide, mode
		}
	}
	mode = sendFloor
	order := make([]int, len(ws))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(x, y int) int { return keep[x] - keep[y] })
	for _, i := range order {
		if keep[i] >= keepBusy && mode != sendShort {
			if mode = sendShort; fits(mode) {
				return hide, mode
			}
		}
		hide[i] = true
		if fits(sendFloor) {
			return hide, sendFloor
		}
		if fits(mode) {
			return hide, mode
		}
	}
	return hide, sendShort
}

func dockButton(c *ui.Context, k tokens, icon, label string, active bool) ui.Element {
	// 不收缩、不折行（同 Tauri whitespace-nowrap）：一排放不下时由 dockFit 决定谁让位（选词模式多了词/段切换，曾把「选词」挤成竖排）
	b := ui.Row(c).Height(29).Padding(6, 12).Gap(4).Radius(rr(10)).AlignItems(ui.Center).Shrink(0).Key("dock-" + label)
	col := k.muted
	if active {
		b.Background(k.track)
		col = k.fg
	} else if b.Hovered() {
		b.Background(k.track)
		col = k.fg
	}
	b.Children(func() {
		if icon == copiedIcon { // 刚复制完：字换成勾，宽度不变，旁边的钮不挪
			ui.Box(c).Width(textW(c, label, 12, 400)).Height(17).Center().Role(ui.RoleImage).Label(tr("已复制")).Children(func() { licon(c, icon, 14, col) })
			return
		}
		if icon != "" {
			licon(c, icon, 12, col)
		}
		text(c, label, 12, 17, 400, col).SingleLine()
	})
	return b
}

// sendFace：主按钮的底（发送、保存、全部采纳同一套）。返回底色、描边、字色和字重；主题有自己的推钮时用主题的。
func sendFace(k tokens, b ui.Element) (fill, border, fg ui.Color, weight int, pushed bool) {
	fill, fg, border = gray(1, 1), gray(0.145, 1), gray(0, 0.1)
	if k.dark {
		fill, fg, border = gray(0.92, 1), gray(0.205, 1), gray(1, 0.08)
	}
	b.Background(fill).Border(1, border)
	pfg, pw, pushed := k.th.PushButton(b)
	switch {
	case pushed:
		return fill, border, pfg, pw, true
	case k.dark:
		shade(b, k, shadeRest).InsetShadow(0, 1, 0, 0, gray(1, 0.7))
	default:
		shade(b, k, shadeRest)
	}
	return fill, border, fg, 500, false
}

// dockPrimary：操作坞的主按钮，样子同「发送」。label 末尾的键位写小一号。
func dockPrimary(c *ui.Context, k tokens, icon, label string) ui.Element {
	b := ui.Row(c).Height(32).Padding(0, 16).Gap(6).Radius(16).AlignItems(ui.Center).Shrink(0).Margin(0, 0, 0, ddockGap).
		Key("dock-" + label).Role(ui.RoleButton).Label(label)
	_, _, fg, weight, _ := sendFace(k, b)
	b.AnimatePose(ui.Pose{Scale: pressScale(b.Pressed(), 0.98)}, tweenControl)
	b.Children(func() {
		k.th.DefaultRing(c)
		if icon != "" {
			licon(c, icon, 12, fg)
		}
		main, hint := strings.CutSuffix(label, " ⌘⏎")
		text(c, main, 13, 18, weight, fg).SingleLine()
		if hint {
			text(c, "⌘⏎", 9, 18, 500, fg).Opacity(0.7)
		}
	})
	return b
}

func (a *app) detailDock(c *ui.Context, k tokens, s settingsTokens, n store.Note) {
	d := a.detail
	if rv := a.activeReview(n); rv != nil {
		a.reviewDock(c, k, n, rv)
		return
	}
	if d.edit { // 同 Tauri 编辑态坞：原文/渲染 · 处理 · 粘贴图片 · 保存 ⌘⏎；自动保存语义，没有「取消」；正文为空时保存置灰
		if !d.editPlain { // 边写边排版 ⇄ 看记号；同一个编辑框，光标和撤销都在
			label := tr("原文")
			if d.editRaw {
				label = trAs("排版", "Formatted")
			}
			if dockButton(c, k, "", label, false).KeepFocus().Clicked() {
				d.editRaw = !d.editRaw
			}
		}
		if d.blocks != nil || strings.TrimSpace(a.detail.text) != "" {
			a.editTextOpMenu(c, k, n)
		}
		img := tipOf(c, dockButton(c, k, "image-plus", "", false).Role(ui.RoleButton).Label(tr("粘贴图片（⌘V）")), tr("粘贴图片（⌘V）"))
		if img.Clicked() {
			imgs, _ := a.pasteImages()
			a.addImagesToDetail(n, imgs, tr("剪贴板里没有可用图片"))
		}
		b := dockPrimary(c, k, "", tr("保存 ⌘⏎"))
		if a.detailDraftEmpty(n) {
			tipOf(c, b.Opacity(0.5), tr("笔记内容不能为空"))
		}
		if b.Clicked() {
			a.commitDetailEdit(n)
		}
		return
	}
	if d.virt != nil { // 只读合并预览：只看不改不发（同 Tauri readOnly：writable=false 隐藏编辑 / 处理 / 发送）
		if n.Kind != "image" {
			rawLabel := tr("原文")
			if d.raw {
				rawLabel = tr("渲染")
			}
			if dockButton(c, k, "", rawLabel, false).Clicked() {
				d.raw = !d.raw
			}
		}
		if dockButton(c, k, copyIcon(c, copyKey(n.ID), ""), tr("复制"), false).Clicked() {
			copyBy(c, copyKey(n.ID), func() {
				if !a.copyNoteMedia(n) && n.Text != "" { // 合并预览含图：图文一起复制
					a.copyPrivate(n.Text)
					a.saidCopied(tr("已复制"))
				}
			})
		}
		return
	}
	hasText := strings.TrimSpace(n.Text) != ""
	var items []dockItem // 次操作，按坞上从左到右的顺序
	add := func(it dockItem) {
		it.w += dockButtonW(c, it.icon, it.label)
		items = append(items, it)
	}
	if n.Kind != "image" {
		if hasText {
			pick := dockItem{label: tr("选词"), tip: tr("选词模式：点选词/段，可发送或复制选中片段（W）"), active: d.pick, keep: keepPick,
				click: func() { d.pick, d.pickAnchor, d.pickEnd = !d.pick, -1, -1 },
				mark:  func(mi *ui.MenuItem) { mi.Checked(d.pick).Shortcut(0, ui.KeyW) }}
			if d.pick { // 选词开着：按钮连同「词 / 段」留在坞上，最后才收
				opts := [][2]string{{"word", "词"}, {"para", "段"}}
				segW := float32(4)
				for _, o := range opts {
					segW += 12 + textW(c, tr(o[1]), 10, 500)
				}
				pick.keep, pick.w = keepPickOn, ddockGap+segW
				pick.extra = func() {
					g := "word"
					if d.pickPara {
						g = "para"
					}
					ui.Row(c).Width(segW).Shrink(0).AlignItems(ui.Center).Children(func() {
						if v, ok := miniSegmented(c, k, g, opts); ok {
							d.pickPara, d.pickAnchor, d.pickEnd = v == "para", -1, -1
						}
					})
				}
			}
			add(pick)
		}
		// 同 Tauri：「原文 / 渲染」只给像 Markdown 的正文（非图文混排、非代码 / 链接、不在选词）；代码卡的着色 / 原文照旧可切
		if (looksLikeMarkdown(n.Text) && !store.HasMixedContent(n.Blocks) && !isCode(n) && n.Kind != "link" && !d.pick) || isCode(n) || d.raw {
			rawLabel := tr("原文")
			if d.raw {
				rawLabel = tr("渲染")
			}
			add(dockItem{label: rawLabel, keep: keepRaw, click: func() { d.raw = !d.raw }})
		}
		if u := noteURL(n); u != "" {
			add(dockItem{label: tr("打开链接"), keep: keepLink, click: func() { _ = exec.Command("/usr/bin/open", u).Start() }})
		}
		if a.aiBusy == n.ID && a.aiCancel != nil { // AI 改写进行中：可取消（同 Tauri 结果核对的「取消」）
			add(dockItem{icon: "x", label: tr("取消 AI 请求"), keep: keepBusy, click: a.cancelAI})
		}
		if hasText { // 没有文字时不给「处理」（同 Tauri textOpsAvailable）
			add(dockItem{icon: "wand-sparkles", label: tr("处理"), keep: keepProc, menu: func(m *ui.Menu) { a.detailTextOps(m, n) }})
		}
	}
	add(dockItem{label: tr("复制"), keep: keepCopy, copies: copyKey(n.ID), click: func() {
		txt := n.Text
		p := a.pickedText(n.Text)
		if d.pick && p != "" {
			txt = p
		} else if a.copyNoteMedia(n) {
			txt = ""
		}
		if txt != "" {
			a.copyPrivate(txt)
			a.saidCopied(tr("已复制"))
		}
	}})
	if n.Kind != "image" {
		editTip := trAs("编辑（E）", "Edit (E)")
		if store.HasMixedContent(n.Blocks) {
			editTip = trAs("编辑图文（E）", "Edit text and images (E)")
		}
		add(dockItem{label: tr("编辑"), tip: editTip, keep: keepEdit, click: func() { a.enterDetailEdit(n) },
			mark: func(mi *ui.MenuItem) { mi.Shortcut(0, ui.KeyE) }})
	}

	// 发送钮上的字：有目标时是「发送到 目标」，实在放不下才只留「发送」（目标名在悬停提示里）
	label, short := tr("发送"), ""
	if a.target.PID != 0 {
		label, short = tr("发送到 ")+a.target.Name, tr("发送")
	}
	if _, _, sel := a.detailSelection(n.Text); strings.TrimSpace(sel) != "" && n.Kind != "image" {
		label, short = tr("发送整卡"), "" // 同 Tauri：选中工具条的「发送选中」露面时，页脚改口「发送整卡」以示区别
	}
	// 一排放不下时谁让位（dockFit）。字宽按较粗的字重量：主题的推钮用 600，量宽了只是早一点让位，不会溢出
	sendW := func(s string) float32 { return max(textW(c, s, 13, 500), textW(c, s, 13, 600)) }
	full := sendW(label)
	floor, least := full, full
	if short != "" {
		floor, least = min(full, sendW(tr("发送到 "))+ddockNameFloor), sendW(short)
	}
	ws, keep := make([]float32, len(items)), make([]int, len(items))
	for i, it := range items {
		ws[i], keep[i] = it.w, it.keep
	}
	ww, _ := c.Size()
	hide, mode := dockFit(ww-2*ddockPadX, ws, keep,
		[4]float32{ddockSendFixed + full + 6 + textW(c, "⌘⏎", 9, 500), ddockSendFixed + full, ddockSendFixed + floor, ddockSendFixed + least})

	var more []dockItem
	for i, it := range items {
		if hide[i] {
			more = append(more, it)
			continue
		}
		b := dockButton(c, k, copyIcon(c, it.copies, it.icon), it.label, it.active)
		if it.tip != "" {
			tipOf(c, b, it.tip)
		}
		if it.menu != nil {
			b.PopoverMenuButton(it.menu)
		} else if b.Clicked() {
			copyBy(c, it.copies, it.click)
		}
		if it.extra != nil {
			it.extra()
		}
	}
	if len(more) > 0 { // 放不下的次操作：按坞上的顺序列在「⋯」里
		ghostIconButton(c, k, "dock-more", "ellipsis", tr("更多操作"), ddockMoreW, 14, false, true).Shrink(0).Menu(func(m *ui.Menu) {
			a.holdDetailChrome() // 菜单常向窗外展开：选完之前别让坞收起（同发送钮的下拉）
			for _, it := range more {
				if it.menu != nil {
					m.Submenu(it.label, it.menu)
					continue
				}
				mi := m.Item(it.label)
				if it.mark != nil {
					it.mark(mi)
				}
				if mi.Chosen() {
					it.click()
				}
			}
		})
	}

	// 分体发送钮：左「发送到 目标 ⌘⏎」，右下拉
	ui.Row(c).Margin(0, 0, 0, ddockGap).Children(func() {
		left := ui.Row(c).Height(32).Padding(0, 12, 0, 20).Gap(6).Radius(16, 0, 0, 16).AlignItems(ui.Center)
		fill, border, fg, weight, pushed := sendFace(k, left)
		if pushed { // 主题的默认动作推钮：左右内边距对称，下拉另成一钮
			left.Padding(0, 12)
		}
		if mode >= sendFloor { // 目标名可能被截 / 没显示：悬停给全称与键位
			tipOf(c, left, label+" ⌘⏎")
		}
		left.Children(func() {
			k.th.DefaultRing(c)
			licon(c, "send", 12, fg)
			switch mode {
			case sendFloor: // 目标名让位，但不低于下限
				text(c, label, 13, 18, weight, fg).SingleLine().MinWidth(min(textW(c, label, 13, weight), textW(c, tr("发送到 "), 13, weight)+ddockNameFloor))
			case sendShort:
				text(c, cmpOr(short, label), 13, 18, weight, fg).SingleLine().Shrink(0)
			default: // 放得下：不参与收缩（差零点几个点就会出省略号）
				text(c, label, 13, 18, weight, fg).SingleLine().Shrink(0)
			}
			if mode == sendHint {
				text(c, "⌘⏎", 9, 18, 500, fg).Opacity(0.7)
			}
		})
		sendMenu := func(m *ui.Menu) {
			a.holdDetailChrome()
			r, _ := a.resolution()
			// 发送方式（同 Tauri TextPreviewView）：仅本次换格式；代码卡与秘文保持原样，不提供去 Markdown
			m.Item(tr("发送方式")).Disabled(true)
			if m.Item(tr("原文发送")).Disabled(a.target.PID == 0).Chosen() {
				a.sendDetailMode(n, "plain")
			}
			if m.Item(tr("去 Markdown 后发送")).Disabled(a.target.PID == 0 || n.CodeLang != "" || n.Kind == "secret").Chosen() {
				a.sendDetailMode(n, "strip-markdown")
			}
			m.Separator()
			m.Item(tr("发送到…")).Disabled(true) // 同 Tauri：列出运行中的常规应用，选中即改为本次目标并发送
			apps := runningTargets()
			for _, app := range apps {
				if m.Item(app.Name).Chosen() {
					if a.adoptTarget(app) {
						a.sendDetail(n)
					} else {
						a.showHUD("warn", tr("该应用暂不可作为发送目标"))
					}
				}
			}
			if len(apps) == 0 {
				m.Item(tr("暂无其他可用应用")).Disabled(true)
			}
			if len(apps) >= 2 && a.detail.virt == nil {
				m.Separator()
				if m.Item(tr("同时发到…")).Chosen() { // 勾 2–3 个应用依次发送，回复可并排对比
					a.detail.fanOpen = true
				}
			}
			m.Separator()
			on := r.Profile.EnterPolicy != "never"
			if m.Item(tr("粘贴后回车")).Checked(on).Disabled(a.target.PID == 0).Chosen() { // 本次覆盖当前目标的方案规则
				a.setRule(func(o *store.RuleOverrides) { o.EnterPolicy = map[bool]string{true: "never", false: "allow"}[on] })
			}
			if m.Item(tr("仅复制，不发送")).Chosen() {
				a.copyPrivate(n.Text)
				a.showHUD("ok", tr("已复制"))
			}
		}
		if a.target.PID == 0 { // 同 Tauri：没有可用目标时点发送钮改为展开目标菜单（窗不关）
			left.Menu(sendMenu).Label(tr("发送：选择目标应用"))
		} else if left.Clicked() {
			a.sendDetail(n)
		}
		right := ui.Box(c).Size(28, 32).Radius(0, 16, 16, 0).Background(fill).Border(1, border).Center().Label(tr("更多发送选项"))
		if !k.th.PopupButton(c, right) {
			right.Children(func() { licon(c, "chevron-down", 12, fg) })
		}
		right.Menu(sendMenu)
	})
}

// detailTextOps：「处理」的菜单项——上段 AI 动作，下段本地文本处理（同 Tauri TEXT_OPS，作用于全文，可撤销）分四个子菜单。
// 坞上是窗内弹层；按钮收进「⋯」后是它的子菜单。
func (a *app) detailTextOps(m *ui.Menu, n store.Note) {
	run := func(label string, apply func(string) (string, error)) {
		prev := n                            // 撤销整卡还原
		if store.HasMixedContent(n.Blocks) { // 图文卡逐文字块处理，图片位置不变（同编辑态）
			bs, err := mapTextBlocks(n.Blocks, apply)
			if err != nil {
				a.showHUD("warn", tr("处理失败：")+errText(err))
				return
			}
			_, _ = a.store.SetBlocks(n.ID, bs)
			a.showHUDUndo("ok", tr("已处理 · ")+tr(label), func() { a.store.RestoreContent(prev) })
			return
		}
		out, err := apply(n.Text)
		if err != nil {
			a.showHUD("warn", tr("处理失败：")+errText(err))
			return
		}
		_ = a.store.Update(n.ID, out)
		a.showHUDUndo("ok", tr("已处理 · ")+tr(label), func() { a.store.RestoreContent(prev) })
	}
	a.webItem(m, n)
	termItem(m, n, n.Text, run)
	a.aiItems(m, func(act aiAction) { a.runAI(n, act) })
	textOpItems(m, run)
}

var runningTargets = macos.RegularApps // 测试替换

// adoptTarget 同 Tauri adopt_send_target：手动采信该应用为当前发送目标（身份锁定用内核启动时刻）。
func (a *app) adoptTarget(app macos.AppInfo) bool {
	if app.PID <= 0 || app.PID == a.sys.SelfPID() {
		return false
	}
	a.target = macos.FrontApp{PID: app.PID, BundleID: app.BundleID, Name: app.Name}
	a.targetStarted = app.StartedMs
	if a.targetStarted == 0 {
		a.targetStarted = macos.ProcessStartMs(app.PID)
	}
	return true
}

// sendDetailMode：详情窗「发送方式」——本次覆盖输出格式后照常发送（挂起时保留到确认 / 取消）。
func (a *app) sendDetailMode(n store.Note, mode string) {
	a.sendMode = mode
	a.sendDetail(n)
	if len(a.pending) == 0 && len(a.enterAsk) == 0 {
		a.sendMode = ""
	}
}

func (a *app) sendDetail(n store.Note) {
	if a.target.PID == 0 { // 同 Tauri：目标不可用时不关窗，改去选目标
		a.showHUD("warn", tr("没有发送目标：从发送钮右侧下拉「发送到…」选一个应用"))
		return
	}
	// 主发送钮 / ⌘⏎ 恒发整卡（同 Tauri send）；只发选中走选中工具条「发送选中」
	if a.detail.edit {
		if !a.commitDetailEdit(n) {
			return
		}
		n.Text = a.detail.text
	}
	a.send([]store.Note{n})
	if !a.detail.pinned && !a.detailDocked() { // 未固定的窗发送后关闭（同 Tauri：📌 固定才保持打开；片段发送同样；停在融合里的不关）
		a.closeDetailWin()
	}
}

// sendDetailFragment 同 Tauri sendSelection：只发选中文字（图片附件不随行），仍以本卡为来源；
// 没有目标时不发不关窗；未固定的窗发完关闭，与整卡发送一致。sn 是要套的模板（可空），套了就先进预检。
func (a *app) sendDetailFragment(n store.Note, frag string, sn *store.PromptSnippet) {
	if strings.TrimSpace(frag) == "" || a.detail.virt != nil {
		return
	}
	if a.target.PID == 0 {
		a.showHUD("warn", tr("没有发送目标：从发送钮右侧下拉「发送到…」选一个应用"))
		return
	}
	if ns := []store.Note{fragNote(n, frag, a.fragRange(n, frag))}; sn != nil {
		a.sendWithTemplate(ns, *sn)
	} else {
		a.send(ns)
	}
	if !a.detail.pinned && !a.detailDocked() {
		a.closeDetailWin()
	}
}

// detailDocked：当前这扇详情窗停在融合里（并排的一扇：Esc、空格、发送后都不自动关，不改窗口尺寸）。
func (a *app) detailDocked() bool { return a.fuseOwnSlot(a.curPane) != nil }

// closeDetailWin 关当前详情窗（OnClose 里保存、回收空白新笔记）；放到帧外执行。
func (a *app) closeDetailWin() {
	if win := a.detailWin; win != nil {
		a.onMain(win.Close)
	}
}

// wordCount 同 Tauri textStats：汉字 / 假名每字一词，ASCII 字母数字（含 _ ' -）连写为一词。
func wordCount(s string) int {
	n, in := 0, false
	for _, r := range s {
		switch {
		case r >= 0x4e00 && r <= 0x9fff || r >= 0x3040 && r <= 0x30ff:
			n, in = n+1, false
		case r < 128 && (r >= '0' && r <= '9' || r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || r == '_' || r == '\'' || r == '-'):
			if !in {
				n++
			}
			in = true
		default:
			in = false
		}
	}
	return n
}

// detailDraftEmpty 同 Tauri draftEmpty && draftImages.length === 0：文字和图片都没了才算空；只留附件图的卡可以保存。
func (a *app) detailDraftEmpty(n store.Note) bool {
	a.syncDraft()
	return a.detail.blocks == nil && strings.TrimSpace(a.detail.text) == "" && len(n.MediaFiles()) == 0
}

// commitDetailEdit 保存编辑并退出编辑态（⌘⏎ / ⌘S / Esc / 保存钮）。正文为空时 warn 且留在编辑态（同 Tauri save）；
// 有改动时出可撤销的「已保存」（同 Tauri armNoteEditUndo）。
func (a *app) commitDetailEdit(n store.Note) bool {
	if a.detailDraftEmpty(n) {
		a.showHUD("warn", tr("笔记内容不能为空"))
		return false
	}
	a.finishDetailEdit()
	return true
}

// discardBlankDraft：新建流程打开的「新笔记」占位卡，关窗时仍是占位文字、无标题无标签无图就删掉（同 Tauri note-discard-blank）。
func (a *app) discardBlankDraft() {
	if !a.detail.blank {
		return
	}
	a.detail.blank = false
	n, ok := a.store.Note(a.detail.id)
	if ok && blankNote(n) && len(n.Tags) == 0 {
		a.store.Delete(n.ID)
		a.reload()
	}
}

// blankNote：还是「新笔记」占位文字，没写标题、没加图。
func blankNote(n store.Note) bool {
	return strings.TrimSpace(n.Text) == tr("新笔记") && strings.TrimSpace(n.Title) == "" && len(n.MediaFiles()) == 0
}

// enterDetailEdit：进编辑态；阅读态有划词选区时换算成原文偏移，编辑器里选中同一段。
func (a *app) enterDetailEdit(n store.Note) {
	a.saveDetail()
	if o := a.detail.origin; o == nil || o.ID != n.ID || !a.detail.edit {
		a.detail.origin = &n
	}
	d := a.detail
	d.autoCaret = false
	reading := !d.edit && !d.pick && !d.gallery && d.review == nil && d.readH > 0 // 从阅读页进来的
	if !d.edit {
		d.ed = nil
		if a.holdPlace(); !reading {
			d.hold = placeHold{}
		}
	}
	a.detail.edit, a.detail.pick, a.detail.text = true, false, n.Text
	a.detail.blocks, a.detail.eds, a.detail.tie = nil, nil, draftTie{}
	a.detail.editPlain, a.detail.editRaw = isCode(n) || noteURL(n) != "", a.detail.editRaw || a.detail.raw
	a.detail.blkActive, a.detail.blkRange, a.detail.blkSet, a.detail.blkSeen = 0, [2]int{}, [3]int{}, false
	a.detail.editSel = mapMDSelection(n.Text, a.detail.readSel, a.detail.mdSegs)
	a.detail.editRange = [2]int{-1, -1} // 光标未知：编辑器排出来后才有；外部插入按「追加到末尾」处理
	if a.detail.editSel[0] < 0 {        // 没有划词选区：光标落在正文末尾（面板里点卡片添加进来时接在后面）
		e := len([]rune(n.Text))
		if reading && d.scroll.MaxY > 0 { // 一屏放不下：放在最上面看得见的那一段，打字才不会跳走
			if at := a.topCaret(n); at >= 0 {
				e, d.autoCaret = at, true
			}
		}
		a.detail.editSel = [2]int{e, e}
	}
	if store.HasMixedContent(n.Blocks) {
		a.detail.blocks = slices.Clone(n.Blocks)
		if sel := a.detail.editSel; sel[0] >= 0 { // 划词 / 双击进编辑：落到对应文字块的同一处
			b0, l0, ok0 := store.BlockAtRune(n.Blocks, sel[0])
			b1, l1, ok1 := store.BlockAtRune(n.Blocks, sel[1])
			if ok0 {
				if !ok1 || b1 != b0 {
					l1 = l0
				}
				a.detail.blkActive, a.detail.blkSet = b0+1, [3]int{b0 + 1, l0, l1}
			}
			a.detail.editSel = [2]int{-1, -1}
		}
	}
}

// mapReadSelection：阅读态各段的选区 → 原文 rune 区间。渲染出的段落 / 列表项 / 标题 / 代码块都是原文的子串，
// 按构建顺序依次在原文里定位；对不上时返回 {-1,-1}（编辑器光标照常在开头）。
func mapReadSelection(src string, parts []ui.SelectedText) [2]int {
	if len(parts) == 0 {
		return [2]int{-1, -1}
	}
	from, start, end := 0, -1, -1
	for i, p := range parts {
		idx := strings.Index(src[from:], p.Text)
		if idx < 0 {
			return [2]int{-1, -1}
		}
		idx += from
		base := utf8.RuneCountInString(src[:idx])
		if i == 0 {
			start = base + p.Start
		}
		end = base + p.End
		from = idx + len(p.Text)
	}
	if start < 0 || end < start {
		return [2]int{-1, -1}
	}
	return [2]int{start, end}
}

// detailImage：图片 + 多图上一张 / 下一张（圆形半透明钮）+ 底部「i / N · W × H」+ 文字备注条（同 Tauri ImagePreviewView）。
// detailImageView 同 Tauri ImagePreviewView：标题栏「图片 / 图片 i/N」+ 钉住 / 打码 / 标注 / 发送；
// 图片铺满中间区域（object-contain，适配态拖动整窗）；下方备注条与「i / N · W×H」页脚；没有标签行与底部坞。
func (a *app) detailImageView(c *ui.Context, k tokens, s settingsTokens, n store.Note) {
	files := a.detailFiles(n)
	if len(files) == 0 { // 看图层里图被删光：回正文
		a.exitGallery()
		return
	}
	if a.detail.img >= len(files) || files[a.detail.img] != a.detail.fullFile { // 图被替换 / 撤销 / 删除：重载当前张
		a.detailImageAt(n, a.detail.img)
	}
	many := len(files) > 1
	ro := a.detail.virt != nil
	cur := files[a.detail.img]
	ui.Column(c).Fill().Children(func() {
		// 系统按钮不随内容缩放：绿钮右缘在 72pt，中心高 20pt。留 12pt 间距，标题和返回钮共用起点。
		left, shift := float32(70), float32(0)
		docked := a.detailOnStage()
		if docked { // 停在融合里没有系统按钮：左边是把手，暂存和关闭在右端
			left = 10
		} else if !k.th.SquareWindows() {
			left, shift = 84/c.Zoom(), 20/c.Zoom()-19
		}
		ui.Row(c).Height(38).Padding(8+shift, 12, 8-shift, left).Gap(6).AlignItems(ui.Center).DragWindow().Children(func() {
			if docked {
				a.detailGrip(c, k, a.curPane)
			}
			if a.detail.gallery { // 从图文卡点开：返回正文
				if ghostIconButton(c, k, "img-back", "chevron-left", tr("返回正文（Esc）"), 22, 14, false, true).Clicked() {
					if a.detail.altEdit {
						a.commitImageAlt(n)
					}
					a.exitGallery()
				}
			}
			title := tr("图片")
			if many {
				title = fmt.Sprintf(tr("图片 %d/%d"), a.detail.img+1, len(files))
			}
			text(c, title, 12, 17, 500, k.fg.Alpha(0.8)).Grow(1).Basis(0)
			if docked {
				defer a.detailDockBtns(c, k, a.curPane)
			}
			if a.detail.imgNote { // 同 Tauri：编辑备注时收起标题栏按钮
				return
			}
			pinned, pinTip, togglePin := a.detailPin(n.ID, false)
			pin := ghostIconButton(c, k, "img-pin", "pin", pinTip, 22, 14, false, true)
			if pinned {
				pin.Background(k.track)
			}
			if pin.Clicked() {
				togglePin()
			}
			// 图片打码并进编辑图片（用户 2026-12-01）：编辑窗里有马赛克工具与「识别敏感文字并打码」
			if !ro && ghostIconButton(c, k, "img-annotate", "pen-line", tr("编辑图片：标注、裁剪、打码，完成后替换卡片里的原图（可撤销）"), 22, 14, false, true).Clicked() {
				a.onMain(func() { a.annotateFile(n, cur) })
			}
			sendTip := tr("发送")
			if a.target.PID != 0 {
				sendTip = tr("发送到 ") + a.target.Name
			}
			if !ro && ghostIconButton(c, k, "img-send", "send", sendTip, 22, 14, false, true).Clicked() { // 同 Tauri：预览里发送的是整张卡
				a.sendDetail(n)
			}
		})
		area := ui.Box(c).Grow(1).Basis(0).FillWidth().Padding(8).Center().Clip()
		if a.detail.view.zoom <= 1 { // 同 Tauri：适配 / 缩小态整体拖窗，放大后拖拽归平移
			area.DragWindow()
		}
		if files := area.DroppedFiles(); len(files) > 0 && !ro {
			a.dropIntoDetail(n, files)
		}
		area.Children(func() {
			if a.detail.full != nil {
				a.detailZoomLayer(c, a.detail.full)
				defer a.detailZoomControls(c, area.Hovered()) // 最后画：不插在翻页钮前面打乱它们的元素次序
			}
			if !many {
				return
			}
			nav := func(icon, label string, left, disabled bool) {
				col := ui.Box(c).Absolute().Top(0).Bottom(0).Width(28).Center()
				if left {
					col.Left(8)
				} else {
					col.Right(8)
				}
				col.Children(func() {
					b := tipOf(c, ui.Box(c).Size(28, 28).Radius(14).Center().Key("img-"+icon).Role(ui.RoleButton).Label(label), label)
					bg, fg := ui.RGBA(0, 0, 0, 0.4), ui.RGBA(255, 255, 255, 0.8)
					if b.Hovered() && !disabled {
						bg, fg = ui.RGBA(0, 0, 0, 0.6), ui.RGB(255, 255, 255)
					}
					if disabled {
						b.Opacity(0.3)
					}
					fadeColor(b, "bg", bg, tweenControl) // token-exception: 叠在图片上的固定暗钮（同 Tauri bg-black/40）
					b.Children(func() { licon(c, icon, 16, fg) })
					if b.Clicked() && !disabled {
						if left {
							a.detailImageAt(n, a.detail.img-1)
						} else {
							a.detailImageAt(n, a.detail.img+1)
						}
					}
				})
			}
			nav("chevron-left", tr("上一张"), true, a.detail.img == 0)
			nav("chevron-right", tr("下一张"), false, a.detail.img == len(files)-1)
		})
		if n.Kind == "image" { // 文字备注条只属于图片卡；图文卡的文字在正文里编辑
			a.detailImageCaption(c, k, n)
		}
		var meta []string
		if many {
			meta = append(meta, fmt.Sprintf("%d / %d", a.detail.img+1, len(files)))
		}
		if a.detail.imgW > 0 {
			meta = append(meta, fmt.Sprintf("%d × %d", a.detail.imgW, a.detail.imgH))
		}
		if z := a.detail.view.zoom; z > 1 {
			meta = append(meta, fmt.Sprintf("%d%%", int(math.Round(float64(z)*100))))
		}
		a.imageAltBar(c, k, n, cur, strings.Join(meta, " · "), !ro && (n.Kind != "image" || many))
	})
}

// detailImageCaption 同 Tauri 备注条：border-t px-3 py-1.5；查看态一行截断 + 铅笔，编辑态多行输入 + 保存。
func (a *app) detailImageCaption(c *ui.Context, k tokens, n store.Note) {
	ui.Column(c).FillWidth().Shrink(0).Padding(6, 12).BorderWidth(1, 0, 0, 0).BorderColor(k.inputBorder).Children(func() {
		if a.detail.imgNote {
			row := ui.Row(c).Gap(6).AlignItems(ui.End)
			if row.PressedOutside() { // 点详情窗别处：保存备注并退出编辑（同 Esc）
				a.saveImageNote()
				row.Hidden(true)
				c.Invalidate()
				return
			}
			row.Children(func() {
				ui.Box(c).Grow(1).Basis(0).Padding(4, 8).Radius(rr(6)).Background(k.fg.Alpha(0.05)).Children(func() {
					ui.TextAreaBase(c, &a.detail.text).FillWidth().Lines(2, 8).Font(fontSans).FontSize(12).FixedLineHeight(18).TextColor(k.fg).
						PlaceholderColor(k.muted).Placeholder(tr("给这张图片写点文字…")).Label(tr("图片文字备注")).Focus()
				})
				if ghostIconButton(c, k, "imgnote-save", "check", tr("保存（⌘⏎）；Esc 保存并退出"), 26, 14, false, true).Clicked() {
					a.saveImageNote()
				}
			})
			return
		}
		note := imageNoteText(n)
		label := tr("添加文字备注")
		if note != "" {
			label = tr("编辑文字备注")
		}
		b := tipOf(c, ui.Row(c).Padding(4, 6).Gap(6).Radius(rr(6)).AlignItems(ui.Center).Key("imgnote").Role(ui.RoleButton).Label(label), label)
		pc := k.fg.Alpha(0.4)
		if b.Hovered() {
			b.Background(k.fg.Alpha(0.1))
			pc = k.fg.Alpha(0.8)
		}
		b.Children(func() {
			licon(c, "pencil", 12, pc)
			if note != "" {
				text(c, note, 12, 18, 400, k.fg.Alpha(0.85)).SingleLine().Grow(1).Basis(0)
			} else {
				text(c, tr("添加文字备注…"), 12, 18, 400, k.muted).Grow(1).Basis(0)
			}
		})
		if b.Clicked() {
			a.detail.text, a.detail.imgNote = note, true
		}
	})
}

// noteURL：链接卡的网址（只放行 http / https）。
func noteURL(n store.Note) string {
	u := strings.TrimSpace(cmpOr(n.URL, n.Text))
	if n.Kind != "link" || !(strings.HasPrefix(u, "http://") || strings.HasPrefix(u, "https://")) {
		return ""
	}
	return u
}

// editInDetail：卡片「编辑」（悬停铅笔、右键菜单、↩）一律开详情窗进编辑态（同 Tauri openNoteDetail(id, true)）——
// 面板太窄不适合改长文。图片卡进文字备注编辑；秘文不进详情窗（通用编辑器保存会以明文改写密文信封）。
func (a *app) editInDetail(n store.Note) {
	if n.Kind == "secret" {
		a.showHUD("info", tr("秘文请在秘文页查看"))
		return
	}
	openDetailFn(a, n)
	if n.Kind == "image" {
		a.detail.text, a.detail.imgNote = imageNoteText(n), true
		return
	}
	a.enterDetailEdit(n)
}

// mapTextBlocks：对每个文字块套用 fn，图片块原样。
func mapTextBlocks(bs []store.ContentBlock, fn func(string) (string, error)) ([]store.ContentBlock, error) {
	out := slices.Clone(bs)
	for i, b := range out {
		if b.Type == "image" {
			continue
		}
		t, err := fn(b.Text)
		if err != nil {
			return nil, err
		}
		out[i].Text = t
	}
	return out, nil
}

// editTextOpMenu：编辑态坞的「处理」（同 Tauri renderTextOpMenu 编辑分支）：有选区只处理选中内容并选中结果，
// 否则处理整篇草稿（图文卡逐文字块，图片位置不变）；结果无变化出 info「内容无变化」。改的是草稿，保存时落库。
func (a *app) editTextOpMenu(c *ui.Context, k tokens, n store.Note) {
	scope := tr("处理当前草稿")
	if _, _, sel := a.detailSelection(n.Text); sel != "" {
		scope = tr("处理选中内容")
	}
	tipOf(c, dockButton(c, k, "wand-sparkles", tr("处理"), false), scope).PopoverMenuButton(func(m *ui.Menu) {
		run := func(_ string, apply func(string) (string, error)) { a.applyEditTextOp(n, apply) }
		_, _, sel := a.detailSelection(n.Text)
		termItem(m, n, cmpOr(sel, a.detail.text), run)
		textOpItems(m, run)
	})
}

func (a *app) applyEditTextOp(n store.Note, apply func(string) (string, error)) {
	a.syncDraft()
	fail := func(err error) { a.showHUD("warn", tr("处理失败：")+errText(err)) }
	if lo, hi, sel := a.detailSelection(n.Text); sel != "" && a.detail.blocks != nil { // 图文卡有选区：只处理选中内容（同纯文字卡）
		out, err := apply(sel)
		if err != nil {
			fail(err)
			return
		}
		if out == sel {
			a.showHUD("info", tr("内容无变化"))
			return
		}
		a.replaceDetailRange(n, lo, hi, out)
		return
	}
	if bs := a.detail.blocks; bs != nil {
		next, changed := slices.Clone(bs), false
		for i, b := range next {
			if b.Type != "text" {
				continue
			}
			out, err := apply(b.Text)
			if err != nil {
				fail(err)
				return
			}
			changed = changed || out != b.Text
			next[i].Text = out
		}
		if !changed {
			a.showHUD("info", tr("内容无变化"))
			return
		}
		a.tieDraft(func() { a.detail.blocks = next })
		return
	}
	if lo, hi, sel := a.detailSelection(n.Text); sel != "" {
		out, err := apply(sel)
		if err != nil {
			fail(err)
			return
		}
		if out == sel {
			a.showHUD("info", tr("内容无变化"))
			return
		}
		a.replaceDetailRange(n, lo, hi, out)
		return
	}
	out, err := apply(a.detail.text)
	if err != nil {
		fail(err)
		return
	}
	if out == a.detail.text {
		a.showHUD("info", tr("内容无变化"))
		return
	}
	a.detail.text = out
	a.detail.editSel = [2]int{len([]rune(out)), len([]rune(out))}
}

// openBatchDetail：发送记录「查看发送内容」含多张来源卡时，按当前仍存在的来源重建只读合并预览
// （同 Tauri openNoteBatchDetail：正文与多卡发送同一拼法，图片去重附后；单卡照旧开原详情）。
func (a *app) openBatchDetail(src []store.Note, expected int) {
	if len(src) == 0 {
		return
	}
	if len(src) == 1 && expected <= 1 {
		openDetailFn(a, src[0])
		return
	}
	var texts, files []string
	for _, n := range src {
		if t := imageNoteText(n); strings.TrimSpace(t) != "" {
			texts = append(texts, t)
		}
		for _, f := range n.MediaFiles() {
			if !slices.Contains(files, f) {
				files = append(files, f)
			}
		}
	}
	v := store.Note{ID: "delivery-source-" + strconv.FormatInt(a.now().UnixNano(), 36), Title: tr("合并发送内容"), CreatedAt: a.now()}
	if len(texts) > 0 {
		v.Text, v.Attachments = sendText(texts), files
	} else if len(files) > 0 {
		v.Kind, v.ImageFile, v.Attachments = "image", files[0], files[1:]
	}
	exp := max(len(src), expected)
	count := trn("%d 张当前来源卡片", len(src))
	if len(src) != exp {
		count = trn("%d/%d 张当前可用来源卡片", len(src), exp)
	}
	openDetailFn(a, v)
	a.detail.virt, a.detail.subtitle = &v, count+tr(" · 发送记录不保存正文")
}

// looksLikeMarkdown 同 Tauri markdownDetection：标题 / 列表 / 引用 / 代码围栏 / 粗斜体 / 链接 / 行内代码。
var mdLike = regexp.MustCompile("(^|\\n)\\s{0,3}(#{1,6}\\s|[-*+]\\s|\\d+\\.\\s|>\\s|```)|\\*\\*[^*\\n]+\\*\\*|(^|[^*])\\*[^*\\s]([^*\\n]*\\S)?\\*([^*]|$)|\\[[^\\]\\n]+\\]\\([^)\\n]+\\)|`[^`\\n]+`")

func looksLikeMarkdown(s string) bool { return mdLike.MatchString(s) }
