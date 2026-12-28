package main

import (
	"cmp"
	"context"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/core"
	"github.com/toskr/native/internal/detector"
	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 面板页
// 页签与 Tauri 版一致：剪贴 / 笔记 / 任务；账单与秘文从「更多」菜单进入。
const (
	pageClip = iota
	pageNotes
	pageTasks
)

// delivery 是一条发送记录（内存中保留最近 50 条，设置 → 发送记录可查）。
// app 的字段只在主线程读写（view、窗口回调、托盘、快捷键都在主线程）；
// 其他 goroutine 一律经 panel.Update 回到主线程。
type app struct {
	band                                  *deliveryBand           // 卡片底缘发送状态带（delivery_band.go）
	stick                                 stickCtx                // 笔记分组吸顶（sticky.go）
	tsw                                   targetSwitch            // 目标栏切换动效（target_switch.go）
	msgScrollTo                           string                  // 消息列表键盘换选后要滚进视口的消息
	cmpOnly                               bool                    // 对比窗「只看改动」
	cmpCur                                int                     // 对比窗当前第几处改动
	cmpJump                               int                     // 对比窗待滚进视口的行下标 + 1
	cmpWin                                *mygo.Window            // 发送前对比窗（pf_compare.go）
	cmpView                               string                  // 对比窗看的是："" = 当前预检（实时）；否则某次发送的快照 id
	cmpExpand                             map[int]bool            // 对比窗里展开了的折叠段
	cmpMenuRow                            int                     // 对比窗里操作菜单开着的行 + 1
	cmpSnaps                              map[string]*cmpSnapshot // 发送对比快照（只在内存，最多 50 次）
	cmpOrder                              []string
	secColorPick, secColorSrc, secMenuSrc string          // 分组颜色弹层：哪个分组、在哪弹（head / rail / bar）、菜单从哪打开（section_color.go）
	yieldUntil                            time.Time       // 发送时面板让出焦点：此前的失焦不自动收起
	caretApps                             map[string]bool // 发送时读到过焦点输入框的应用（bundle）：下次读不到就提示没有光标（本次运行内）
	// 紧凑行悬停与原图窥视（peek.go）
	rowHov       rowHover
	gp           groupPeek           // 合上的分组悬停速览（group_peek.go）
	cp           clipPeek            // 剪贴页侧边速览（clip_peek.go）
	flights      []*objFlight        // 发送成功后正在飞向目标图标的物件（clip_fly.go）
	targetIconAt ui.Rect             // 目标栏里目标图标的位置（飞行终点）
	flyHit       time.Time           // 最近一次物件到达（帧时钟）：目标图标弹一下
	linkTints    map[string]ui.Color // 站点图标主色（物件行网页纸上的色块，clip_object.go），按图标数据缓存
	peekWin      *mygo.Window
	peekImg      ui.ImageSource
	peekFiles    []string
	peekIdx      int
	peekOn       bool
	sys          core.System
	store        *store.Store

	panel, hud, settingsWin, detailWin *mygo.Window
	tray                               *mygo.Tray
	shot                               *shotSession // 进行中的截图
	pins                               []*pinWin    // 钉图小窗
	pinsStowed                         []*pinWin    // 用户收起的（shot_pinstow.go）
	pinsGone                           []*gonePin   // 刚关掉的，30 秒内可撤销
	pinsGoneGen                        int
	longOpen                           int                         // 开着几扇标注窗
	longGone                           *longEditor                 // 没出图就关掉的标注窗：气泡「撤销」原样重开，30 秒后放掉整图引用
	longCap                            atomic.Pointer[longCapture] // 进行中的长截屏（键盘 tap 读：Esc 取消）

	// 面板状态
	page                        int
	section                     string // 当前笔记分组
	query                       string
	notes                       []store.Note // 当前分组 + 搜索后的未完成项
	done                        []store.Note // 当前分组已完成项
	counts                      map[string]int
	noteIdx                     map[string]int // 笔记 ID → a.notes 下标（卡片构建时 O(1) 取键盘选中位置）
	vis                         visWindow
	clipList                    []store.Note // 剪贴页列表快照：换页动画里旧页不会读到另一页的 a.notes
	clipScroll                  ui.ScrollState
	selected                    int
	chosen                      ui.Selection[string]
	search                      ui.Handle
	draft                       string
	draftIn                     ui.Handle
	clipPinAll                  bool            // 置顶段展开了全部（平时只露 clipPinShow 条）
	clipSrcCollapsed            map[string]bool // 折叠的分段：键为「视图 + 分段名」（clipCollapseKey）
	clipBandSpans               []clipBandSpan  // 本帧各分段在列表内容里的上下界（分段胶囊吸顶用）
	chosenOrder                 []string        // 多选的先后（点选顺序，清单里能再排）
	picked                      chosenList      // 批量条上方的清单（chosen_list.go）
	noRank                      bool            // 正在画批量条里的缩小物件：不画顺序号
	clipRowKey                  string          // 正在画的剪贴行所在的段（滑动浅底的键）与它在段里的纵坐标
	clipRowY                    float32
	clipGlideHov, clipGlideNext rowGlideAt // 剪贴页的滑动浅底：上一帧 / 本帧的悬停或焦点行（clipGlide）
	clipPrevLit                 bool       // 段里上一行有底色（悬停 / 焦点 / 勾选）：这一行顶上的分隔线不画
	secretCache                 map[string]secretHit
	heldCache                   map[string]heldHit
	menuTarget                  *store.Note // 右键单卡菜单期间的作用对象（chosenNotes 收窄到它）
	headRename, headRenameText  string      // 笔记分组头就地改名（同 Tauri SectionGroup renaming）
	headRenameFocused           bool
	secClickSeq                 int      // 分组名单击 / 双击消歧
	secMenuOpen                 string   // 「…」分组菜单展开中的分组
	secSort                     sortDrag // 笔记分组拖动排序（列表区头）
	secOrder                    []string // 本帧笔记列表的分组顺序（让位计算用）
	secJump, secSeen            bool     // 落下那一帧归零平移 / 本帧拖动源仍在拖
	tsecSort                    sortDrag // 任务分组拖动排序
	tsecOrder                   []string
	tsecJump, tsecSeen          bool
	dropHov                     dropHover   // 拖入详情编辑器的悬停状态
	permPolled                  time.Time   // 权限页上次重取授权状态
	permSys                     permSys     // 输入监控 / 屏幕录制授权的最近一次查询结果
	permTicking                 bool        // 权限页 2 秒重画已排上
	edge                        *edgeAnchor // 拖拽入坞后的贴边锚点（edge_hide.go）
	edgeHidden, edgeArmed       bool
	dockPending, dragBlur       bool     // 拖动后等入坞评估中 / 期间失过焦（edge_hide.go）
	bar                         barState // 屏幕顶部 / 底部横栏的视图态（hbar.go）
	holdOpen, holdNext          bool     // 快捷键 / 双击唤出：拖动或 Esc 前不随失焦收起、不贴边滑出（同 Tauri shortcutHoldOpen + panel_auto_hide_armed）
	edgeAway                    time.Duration
	trayStale                   bool
	cardHits                    map[cardKey]cardHit
	suggest                     searchSuggestion // 搜不到时的建议（search_suggest.go）
	edgeTouch                   time.Duration    // 收在屏缘时鼠标在屏缘停了多久
	edgeStay                    bool             // 刚从屏缘唤回、鼠标还没进过面板也没离开屏缘
	edgeMachineUntil            time.Time
	dockSeq, edgeAnimSeq        int // 剪贴页按来源分组时各组的折叠态（仅本次运行，同 Tauri useState）
	pinned                      bool
	showDone                    bool
	newSecOn                    bool
	noteFilter                  string // 笔记分组过滤（"" = 全部；分组头菜单「只看此组」）
	detailSize                  [2]int // 详情窗上次的尺寸（用户拖过即沿用；0 = 首次按屏幕定）
	newSec                      string
	target                      macos.FrontApp     // 发送目标：面板唤出前的前台应用
	targetStarted               int64              // 目标进程启动时刻（身份锁定）
	draftTarget                 draftTarget        // 预检 / 回车确认时冻结的目标（draft_target.go）
	pending                     []store.Note       // 预检命中、等待确认的发送
	pf                          preflightState     // 发送预检：逐项处理状态
	sendPNG                     map[string][]byte  // 本次发送用的图片遮挡副本（文件 → 遮挡后 PNG，图片隐私检查）
	sendFinal                   string             // 预检里手动改过的最终文本（非空即原样发送，不再套模板 / 格式）
	sendKeep                    *bool              // 预检「发送后保留面板」本次覆盖（nil = 按方案）
	sendMode                    string             // 本次发送的输出格式覆盖（选择条 / 详情窗「输出格式」，发完或取消即清）
	appNames                    map[string]string  // bundle → 应用显示名（设置里的应用名单）
	appMissing                  map[string]bool    // 系统查不到的应用（没装）
	lp                          longPress          // 浮钮长按（收进笔记选分类）
	clipPick                    string             // 长按弹出分组选择的剪贴卡
	clipPickAt                  ui.Rect            // 弹出浮层挂靠的浮钮位置
	clipPickQuery               string             // 分组多于 9 个时浮层顶部的搜索词
	redactFill                  string             // 马赛克工具当前的遮法（redact_scan.go；本次运行内记住）
	thumbs                      *imgCache          // 卡片缩略图与 favicon（按字节限额，imgcache.go）
	trimGen                     int                // 内存整理的代次（再次唤出面板即作废）
	adoptErr                    string             // 正式版：旧版数据没接上的原因（非空时面板顶部常驻横幅）
	aiBusy                      string             // 正在 AI 处理的笔记 ID
	aiReviewing                 *aiReview          // 进行中的 AI 核对（取消时一并作废）
	focus                       *focusState        // 进行中的专注（today_blocks.go；只在内存里，重启即结束）
	fanout                      *fanout            // 进行中的多目标发送（fanout.go）
	fanPick                     []string           // 「同时发到」上次勾选的应用（bundle id，本次运行内记住）
	aiCancel                    context.CancelFunc // 进行中的 AI 改写（可取消）
	composerWas, composerFlip   bool               // 输入区为勾选让位的状态（composerShown）
	draftFocused                bool               // 输入区正拿着键盘
	draftShow                   bool               // 快捷键「新建笔记」要用输入区：勾选着也先放出来
	draftImgs                   []pastedImage      // 输入区暂存的粘贴 / 拖入图片（提交时与草稿合成一张卡）
	bigImgs                     *imgCache          // 详情窗内嵌大图缓存
	docked                      bool               // 面板当前停靠在伴随应用窗口旁（位置不由自己记）
	fuse                        *fusion            // 融合布局开着（fusion.go）；nil = 没开
	fuseBye                     *fusion            // 刚退出、外框和侧脊还在淡出的那份融合（fusion_bye.go）
	batch                       *fuseBatch         // 当前批量选窗或主动恢复
	localOCR                    fusionOCRModel
	bark                        fuseBarkDevice
	lastSet                     *fuseSet           // 上次组合，仅保存在本机
	namedSets                   []*fuseNamedSet    // 命名组合（fusion_named.go）；nil = 还没从文件读
	cardHeights                 map[string]int     // 侧脊旁单页卡片每页的高（fusion_page_card.go）；nil = 还没从文件读
	cardCut                     time.Time          // 这之前不留单页卡片的残影：窗口跟着换了大小，残影会错位
	fuseNaming                  *fuseNameDraft     // 面板里开着「窗口组合」页（存为 / 管理）
	fuseStartPicker             fusePicker         // 尚未进入融合时标题栏的候选窗口
	fuseGiving                  bool               // 正在把分出去的窗口放回原位（期间不接受再摆窗口进来）
	fuseViewPick                fuseViewChoice     // 左栏视图按钮上次在分段条里选的（fusion_view_menu.go），只在本次运行内记着
	fuseDeskCheck               time.Time          // 等待原屏或桌面重新可用
	fuseRecoverAfter            time.Time          // 锁屏时保留清单，解锁后再启动归位
	fuseGiveN                   int                // 还有几批窗口在放回
	fuseGiven                   func()             // 放完之后要做的事：撤销退出 / 分离（fusion_undo.go）
	fuseNew                     fuseNewWin         // 盯成员应用的新窗口（fusion_newwin.go）
	fuseTourFor                 *fusion            // 已经判断过要不要出走查的那个融合（fusion_tour.go）
	hides                       fuseHides          // 替用户隐藏着的应用（fusion_hide_ledger.go）
	boss                        *fuseBoss          // 秒切工作台：切过去期间非空（fusion_boss.go）
	bossHeld                    string             // 秒切工作台此刻注册着的组合键（fusion_boss_key.go）
	bossFailed                  string             // 注册不上、已经提示过的那个
	digitHeld                   []string           // 此刻注册着的「数字键直达组合」，第 i 个到第 i 份；空 = 没注册上（fusion_next_set.go）
	shade                       shades             // 私密窗口自动蒙上（fusion_shade.go）
	shelf                       sceneShelf         // 封存着的现场（fusion_snapshot.go）
	mini                        *miniWin           // 小窗开着（mini.go）；nil = 没开
	miniPopped                  miniPopped         // 上次从小窗弹出成真窗口的那扇
	miniPick                    fusePicker         // 小窗菜单「换一个窗口」里的候选
	work                        offworkState       // 下班提醒到了哪一步（fusion_offwork.go）
	worklog                     workLog            // 今天的时间条（worklog.go）
	daily                       *daily             // 日报草稿（daily.go）
	dailyWin                    *mygo.Window       // 日报窗
	dayFacts                    dayFacts           // 最近一次读到的今天的记录
	progress                    progress           // 回一句进度（progress.go）
	guide                       permGuide          // 系统设置下面的授权指引（perm_guide.go）
	push                        rowPush            // 列表刚被别的事推动过（row_push.go）
	quitBy                      time.Time          // 这之前再按一次 ⌘Q 就退出（quit_twice.go）
	flock                       *focusLock         // 专注时藏着社交应用：从开始到全部放回期间非空（fusion_focus_lock.go）
	fuseResume                  *fuseKeep          // 退出前融合开着：启动后接着摆回（fusion_keep.go）
	fuseBack                    *fuseKeep          // 正在换组合：交给下一个选窗（fuseBatch.back）
	exitHUD                     int                // 「已退出融合」是第几条气泡
	fuseOwed                    []fuseDock         // 分出去、还没放回原位的窗口（恢复清单里也记着）
	reloadBuf                   []store.Note       // reload 反复用的那块内存，别处不读
	ahead                       clipAhead          // 剪贴列表滚动提前备的行（clip_ahead.go）
	thumbJobs                   []thumbJob         // 等着后台解的缩略图
	thumbNow                    string             // 正在解的那张
	thumbDrawn                  int                // 剪贴页这一帧画了几张小缩略图
	warm                        pageWarm           // 页面预热（page_warm.go）
	fusePending                 []*fuseRejoin      // 应用重启时等新窗口回来，只留在内存
	fdrag                       fuseDrag           // 别的应用的窗口正被拖着（fusion_drag.go）
	fullDrag                    fuseFullDrag       // 放满之后拖窗口过来：只为松手时说明原因（fusion_full.go）
	dropGuideSeen               bool               // 本次运行已经显示过融合首次拖入引导
	dropEsc                     atomic.Uint32      // 按下 Esc 的序号，供鼠标松手前核对
	comp                        companionTracker   // 伴随跟随（companion_track.go）
	vdrag                       vDrag              // 上 / 下缘把手拖动中
	dragExp                     dragExpand         // 拖拽悬停在折叠分组头上（500ms 后自动展开）
	kbd                         kbDrag             // 键盘拖拽排序中拾起的卡
	gripFocus                   string             // 键盘焦点所在的拖拽把手（卡片 id）
	redactions                  []redactionSession // 各次发送的占位符映射（只在内存，同 Tauri redactionSessions）
	verify                      verifyState        // 回复检查浮层
	sendPH                      sendRedaction      // 本次发送的「原文 → 占位符」与次数（预检替换时设置）
	tourOpen                    bool               // 首启导览盖在面板上（onboarding.go）
	lesson                      *lessonSession     // 进行中的进阶课（只在内存，同 Tauri lessonStore）
	keyLent                     bool               // 键盘正借给融合里的另一扇（fusion_rail_fill.go）：前台那一下变化不算用户切了应用
	lastFront                   macos.FrontApp     // 最近一次处于前台的外部应用（edge_hide.go observeFront）
	pfRehearsal                 bool               // 当前预检是安全发送演练：强制脱敏、不回车、保留面板

	// 1:1 主面板
	noteGroups                               []noteGroup
	doneOpen                                 map[string]bool
	searchOpen                               bool
	menuOpen                                 bool
	placementOpen                            bool // 面板菜单「位置与停靠」二级页
	openAtLogin                              bool // 设置页「开机启动」（打开设置时读一次）
	noteScroll                               ui.ScrollState
	prevPage                                 int       // 换页动画中的旧页（-1 = 无）
	flashID                                  string    // 刚捕获、正在闪烁的笔记
	hudAt, hudLogoAt, hudLeaveAt, hudGhostAt time.Time // HUD 进场 / logo / 离场 / 残影的起点（帧时刻；零值 = 下一帧记下）
	hudLeaving                               bool
	panelHiding                              bool       // 面板离场动画中（播完藏窗）
	presenceArm                              bool       // 本次显示需从 0 起播进场
	hudGhost                                 *hudBubble // 被新气泡顶替、正在下沉淡出的上一条
	flashAt                                  time.Time  // 闪烁起点（帧时刻；零值 = 下一帧记下）
	pageAt                                   time.Time  // 旧页开始离场的帧时刻（零值 = 下一帧记下）
	setScroll                                ui.ScrollState
	focusList                                bool
	headFocus                                string   // 笔记页：键盘停在哪个组头上（focusList 为假时才算，见 headOn）
	kbEnter                                  string   // 正用键盘展开的分组：展开后选中它的第一张
	kbReveal                                 bool     // 键盘刚移动过：下次画列表时把选中的滚进可视区
	kbPick                                   struct { // 键盘选中的那张：列表上面插进新条目时跟着它走，不滑到旁边一张
		id string
		at int
	}

	clock func() time.Time // 可注入时钟（视觉对照测试固定在参照截图时刻）

	// 任务页
	tasks        []store.Task
	taskDraft    string
	taskSub      int // 0 今天 1 任务
	sparkMode    bool
	taskAI       bool            // 速记 ✨ AI 模式（与 💡 互斥）
	dueOpenID    string          // 到期弹层开在哪个任务上
	dueDraft     time.Time       // 到期弹层里的自定义日期时间草稿
	dueCount     string          // 「共几次」输入草稿
	dueText      string          // 到期弹层里直接写的时间
	dueFold      string          // 到期弹层展开的那一段：date / recur / remind
	taskAIBusy   bool            // AI 解析中
	taskAIDraft  *taskDraft      // 待确认的 AI 解析结果
	taskQuickOff map[string]bool // 速记本地解析：被点掉的片（due / rec / pri / sec），草稿清空即复位
	// 卡片右键「重命名…」「新标签…」的就地输入
	titleEditID, titleText, tagEditID, tagText string
	placed                                     mygo.Rectangle // 程序上次摆放面板的位置（与之相同的移动 / 缩放不当作用户操作记忆）
	lastRedactions                             int            // 下一次投递前遮罩的敏感项数（记进发送记录）
	out                                        outcomeDraft   // 使用概览：当前这次发送（发送前生成 ID，直到结果落定）
	drawerOpen                                 bool           // 「最近发送」抽屉
	drawerQuery                                string
	drawerMore                                 map[string]bool // 抽屉行「更多」展开态
	// 发送方案：临时指定 / 规则覆盖只对 tempFor / ruleFor 记下的目标身份有效
	tempProfile, tempFor                       string
	ruleOv                                     store.RuleOverrides
	ruleFor                                    string
	lensOpen, quickOpen                        bool
	quickIdx                                   int
	pickOpen, quickPick                        bool            // 选应用的列表：目标条上的 / 快速切换浮层里的
	pickApps                                   []macos.AppInfo // 打开列表时列一次
	pickRecent, pickIdx                        int
	manualFor                                  string // 手动选的目标（targetKey）
	pfStash                                    pfStash
	sendPF                                     *preflightState // 从预检发出时的预检状态：没贴进去时重试要用
	retry                                      *sendRetry      // 没贴进去、可以重试的那次
	pfKeyAt                                    time.Time       // 预检打开前一帧 / 上次按 ⌘⏎ 的时刻
	editProfileID                              string          // 设置里正在编辑的方案
	profName                                   string
	enterAsk                                   []store.Note // 方案为「每次发送前确认」时挂起，等用户选回车与否
	pendingTmpl, enterTmpl                     string       // 挂起中的发送所带的提示词模板
	snipAdd                                    bool         // 设置里正在新增模板
	snipEditID, snipLabel, snipText, snipGroup string
	snip                                       snipUI // 模板编辑区的试用预览 / AI 助手（templates_ai.go）
	// 任务行内编辑与任务分组改名
	taskOpen, taskTitle, taskNote, ckDraft string
	taskTitleFocus                         bool // 展开任务后首帧聚焦标题
	taskCk                                 map[string]*string
	taskSecRename, taskSecName             string
	taskSecFocus                           bool                      // 进入分组改名的首帧聚焦
	taskSecClickSeq                        int                       // 分组名单击延迟折叠的序号（双击作废前一次单击）
	recordingKey                           string                    // 设置里正在录制的全局快捷键（panel / shot / newnote）
	keyFailed                              map[string]string         // 注册不上的快捷键：hotkeySlot.id → 组合键（hotkey_trouble.go）
	keySys                                 map[string]string         // 和系统快捷键撞了的：组合键 → 系统里的名字
	altSince                               time.Time                 // 只按住 ⌥ 的起点（长按 650ms 弹快捷键速查）
	collect                                collectState              // 采集模式（A3）
	ocrSeen                                map[string]string         // 剪贴图片 ID → 已排队识别的图片文件（A2，主线程）
	ocrMu                                  sync.Mutex                // 后台识别一次一张
	pasteAs                                pasteAsState              // 「粘贴为…」弹层（C1）
	linkSeen                               map[string]string         // 链接卡 ID → 已处理的 URL（新卡 / 新 URL 才抓预览）
	linkSem                                chan struct{}             // 链接预览并发上限
	appIconColors                          map[string]ui.Color       // 来源应用图标主色（同 Tauri AppIconInfo.color，详情窗晕光兜底色）
	appIcons                               map[string]ui.ImageSource // 来源应用图标（bundle → 图，nil = 加载中或无图标）
	calEvents                              []macos.CalendarEvent     // 今天的苹果日历日程（后台刷新）
	calStatus                              string                    // 日历授权状态（空 = 未查）
	calendars                              []macos.CalendarInfo      // 设置页「显示的日历」
	calListing                             bool
	cmdOpen                                bool    // ⌘K 命令面板
	panelCorner                            float64 // 面板窗口当前圆角（建窗 18；主题要直角窗时为 0）
	clipInnerW                             float32 // 剪贴页内容区上一帧的可用宽（方格墙排列用）
	cmdQuery                               string
	cmdCursor                              int
	cmdHover                               hoverHold
	cmdPause                               bool     // ⌘K 里正在选暂停时长
	cmdRecent                              []string // 最近执行过的命令编号，新的在前；nil = 还没读文件
	cmdScroll                              ui.ScrollState
	taskScroll                             ui.ScrollState // 任务页滚动（双击页签回到开头）
	anchorID                               string         // ⇧点击范围选的锚点（上一次普通 / ⌘ 点击的卡）
	fw                                     firewallUI     // 设置「发送前隐私检查」展开态与字段输入
	aliasUI                                aliasUI        // 设置「可逆化名」词典编辑态
	paste                                  pasteUI        // 设置「粘贴规则」主从布局编辑态
	setShortcutsOpen                       bool           // 设置「面板内快捷键」表展开
	setAdvOpen                             advOpen        // 设置各子页签的「高级」折叠展开态（键见 advKey）
	setJump                                string         // 设置窗下一帧要跳到的页名
	setLit                                 *setLit        // 跳过去后要亮的那一行
	lastClipID                             string         // 上一次外部复制入库的卡（连续复制两次置顶用）；剪贴协程写、主线程读，经 lastClipMu
	lastClipAt                             time.Time
	lastClipMu                             sync.Mutex
	trayBuilt                              string             // 托盘菜单上次重建时的状态键
	trayIconKey, trayTitleShown            string             // 托盘图标当前状态键 / 图标旁标题
	forceCheck                             bool               // 本次发送强制先过检查条（检查后发送…）
	outRetry                               bool               // 本次发送来自「最近发送 → 重新准备」
	outUI                                  outcomeUI          // 设置 → 使用概览的范围 / 筛选 / 展开
	quitting                               bool               // 正在退出：窗口关闭不再改成隐藏
	permAX                                 bool               // 辅助功能已授权（每 3 秒复查）
	tapReceiving                           atomic.Bool        // 键盘监听收到过真实按键
	tapStarted                             time.Time          // 键盘监听建立时刻
	permNoAuth, permStuck                  int                // 权限守护：输入监控查询连续为否 / 监听连续无事件的 tick 数
	permKeySeen                            bool               // 面板自己看到过键盘活动（判「被拦截」的铁证之一）
	permDraft                              string             // 上一帧的输入区文字（变了即有人在打字）
	tauriImporting                         bool               // 正在从 Tauri 版导入
	merging                                bool               // 正在并入正式版（merge_release.go）
	migrate                                *migrateState      // 旧版迁移向导（nil = 未打开）
	migrateLater                           bool               // 本次进程选过「稍后」
	lastTauriReport                        *store.TauriReport // 最近一次 Tauri 导入的结果（迁移向导完成页的数字）
	dataDirMissing                         string             // 指针指向的自定义数据目录启动时不可用（本次只读打开默认目录）
	heldWarnAt                             time.Time          // 只读（目录没接上）期间上次提醒修改被拒的时刻
	dirPlan                                *dirPlan           // 待确认的数据目录切换
	rem                                    remSync            // 提醒事项同步调度（含锁，app 只按指针传）
	fx                                     *fxCache           // 当日汇率（数据目录 toskr-fx-rates.json 缓存）
	fxLoaded, fxFetching                   bool
	taskFocus                              string // 任务页键盘焦点（↑↓）
	taskQuickFocused                       bool   // 速记框有焦点（上一帧）
	diagFilter                             string // 设置 → 诊断的筛选：all | capture | delivery
	billRange                              string // 消费分析趋势：month | year
	remStatusAsked                         bool   // 设置页已查过提醒事项授权状态
	remRulesOpen                           bool   // 设置页「同步规则」已展开
	shotFrameOpen                          bool   // 截图 / 标注窗的圆角阴影滑块已展开
	// 设置页「本机翻译」状态
	ltStatus                        string
	ltPreparing, ltFailed, ltOpened bool
	// 任务页头部开关：搜索与筛选、任务月历（会话态，同 Tauri）
	taskFilterOn, taskCalOn            bool
	taskFilter                         taskFilter
	taskCalMonth, taskCalWeek          int // 月历翻到第几页（0 = 本月 / 本周）
	taskCalDay                         time.Time
	taskCalDraft                       string
	taskCalHideTasks, taskCalHideBills bool
	// 提醒页改版（会话态）：今天页跳转目标、「下一个」卡换一个的次数、晚间收尾卡关掉的那天、时间轴展开空闲、逐条处理
	todayJump                   string
	todayNextSkip               int
	earlierAll                  bool   // 今天页「往日未完成」全部展开
	navTo                       string // 键盘刚移到的任务 / 账单：滚进视口一次
	billFocus                   string // 订阅页键盘焦点
	billHist                    billHist
	eveningOffDay               time.Time
	todayGridFull               bool
	triage                      *triageState
	taskChosen                  map[string]bool // 任务多选
	taskAnchor                  string          // ⇧ 点击区间选择的锚点
	clipView                    string          // 剪贴页视图：time | source | image
	clipSwapAt                  time.Time       // 剪贴视图切换时刻与方向（clipSwapIn）
	clipSwapDX                  float32
	clipViewNext                string // 点了还没换过去的视图（clipSwapStep）
	clipNextArmed, clipSwapLive bool   // 本帧按旧视图带退场构建 / 换视图后的进场窗口内
	noteSub                     int    // 内容页子视图：subNotes / subSecret / subMessages
	// 内容 → 消息
	messages     []store.Message
	msgFilter    string          // new | waiting | done
	msgChosen    map[string]bool // 勾选
	msgAnchor    string          // ⇧ 范围选锚点
	msgOpen      map[string]bool // x:<id> 展开全文、c:<id> 展开前文
	msgDraftBusy string          // 正在生成 AI 回复草稿的消息
	im           imCtl
	aiUI         aiUI           // 设置 → AI 的会话态（模型列表、请求中）
	dueEdit      dueEditor      // 设置 → 到期快捷档的编辑态
	swapIdx      map[string]int // swapView 各组上一次的序号（定进场方向）
	multiStash   []string       // 双击发送前第一击塌掉的多选（同 Tauri lastMultiSelection）
	multiStashAt time.Time
	locateWin    *mygo.Window // 定位原会话的高亮框
	locateGen    int

	// 秘文
	secretKeyID   string
	secretDraft   string
	secretBusy    bool
	secretOpening map[string]bool      // 正在后台试解的卡
	secretPlain   map[string]string    // 已显现的明文（只在内存）
	secretFx      map[string]time.Time // 秘文卡过场起点（r: 解密 / m: 回遮罩）
	updMu         sync.Mutex
	updQueue      []func() // 无窗口时的主线程回调队列（视图测试）

	// 订阅子视图
	billDay       time.Time
	billView      string // week | month
	billFilter    string // upcoming | all
	billMonth     int    // 月历相对本月的偏移
	billAnalytics bool
	paying        string // 正在「标记已还」的账单
	payAmount     string
	periodEdit    string // 正在填「本期金额」的信用卡（C4）
	periodAmount  string
	rowJump       string // 正定位到的任务 / 账单行（jumpRow）
	rowJumpAt     time.Time
	billJump      bool            // 周 / 月格点了某天：列表滚到该天的第一笔
	bandOpen      map[string]bool // 智能区 / 分组折叠（已到期、灵感、已完成）
	taskIn        ui.Handle
	taskSel       int
	taskList      ui.ListState
	showDoneT     bool

	// 账单页
	bills    []store.Bill
	billForm billForm

	// 秘文页
	secrets  []store.Secret
	revealed map[string]time.Time

	// 详情窗
	detail  *detailState  // 当前详情窗的状态（指向 curPane 自己那份；无窗时是空状态）
	panes   []*detailPane // 打开着的详情窗（📌 固定的并存）
	curPane *detailPane   // a.detail / detailWin 当前对应的窗
	keyPane *detailPane   // 最近获得焦点的详情窗：帧间 a.detail 停在它上面（parkKeyPane），划词工具条只在它上面出

	// HUD
	hudText, hudKind string
	retainAskGen     int         // 全局保留时长缩短的待确认代次（settings_confirm.go）
	hudStreak        int         // 连续捕获计数：气泡仍在场时再捕获累加（同 Tauri hud.streak）
	hudBurst         []hudCaught // 连着收进来的这几条（hud_burst.go）
	hudBurstAt       time.Time   // 上次换内容的时刻：连点的第二下不算
	hudGen           int
	hudUntil         time.Time  // 同一条气泡换过字：至少留到这时（hudRetext）
	hudUndo          func()     // 可撤销气泡的撤销动作
	hudStep          int        // 这个动作在 undoLog 里的编号
	undoLog          []undoStep // ⌘Z 能撤的最近几步（hud_queue.go）
	undoSeq          int
	billPend         []store.BillReminder // 还没处理的账单提醒（bill_remind.go）
	hudBills         []string             // 账单提醒气泡里的账单
	hudWhy           string               // 失败气泡：完整的原因，「复制原因」用
	hudSwipe         hudSwipe             // 正往右拨（hud_swipe.go）
	hudAct2          func()               // 第二颗操作钮
	hudAct2Label     string
	duePend          []dueItem        // 还没处理的到期任务：气泡被别的顶掉后，等它收起再出来
	drops            dropState        // 命令行放进来的（cli_inbox.go）
	hudHover         bool             // 光标在气泡上（关闭穿透、显出撤销）
	hudDock          mygo.Rectangle   // 上次定位时的融合右栏，屏幕坐标
	hudSide          bool             // 气泡贴在融合右栏左侧
	hudSub           string           // 标题下的一行小字（「上次发送 3 天前」）；added / duplicate 用正文预览，不用它
	hudTarget        string           // 点气泡查看时定位的卡片（捕获类）
	shotLast         *shotLast        // 上次出图的范围（shot_again.go）
	hudPic           string           // 截图气泡：左边的缩略图（图片文件名，hud_shot.go）
	hudSrc, hudTag   string           // 捕获气泡：来源应用 bundle（状态圆右下角叠小图标）与内容类型小标（图文 ×3 / 链接 / sql…）
	hudDue           []string         // 任务到期气泡的任务
	hudBoxH          int              // 气泡这一帧实际画到多高（窗口坐标）
	hudFile          []fileSuggestion // 捕获气泡上的去向（点一下把刚捕获的那条归过去）
	hudResend        func()           // 「添加到卡片」气泡上的「改发到 <目标>」：撤销添加并照常外发
	hudResendTo      string           // 改发目标的应用名（气泡钮文字）
	hudReplace       func()           // 捕获气泡「替换相似旧卡」
	hudReplaceTo     string           // 相似旧卡的预览（气泡钮文字）
	hudAct           func()           // 气泡第二行的通用操作钮（hud_action.go）
	hudActLabel      string           // 操作钮文字；空 = 没有
	hudActIcon       string           // 操作钮图标
	hudActInline     bool             // 操作钮放在标题行右侧，不另起一行
	detailAway       bool             // 详情窗开着时用户点去了别的应用（Toskr 没有键盘窗口）：面板里发剪贴卡改回外发，详情窗重新获焦后清除

	logHits   map[string]logHit         // 报错卡判定缓存（按原文）
	lastSent  map[string]store.Delivery // 每张卡最近一次成功发送（reload 时由发送记录重建）
	sentTo    map[string]map[string]int // 目标应用 bundle → 卡 → 发往它的次数
	quickBase []store.Note              // 常用区手动顺序（a.quick 是按当前目标重排后的）
	quickFor  string                    // a.quick 是按哪个目标排的
	quickPos  map[string]int            // 卡在常用区的位置（从 1 起）

	// 设置窗编辑态
	setModifier                         int
	setGap                              float64
	setClip                             bool
	setGlass                            int
	setExcluded                         string
	setClipExcluded                     string
	setRetain                           float64
	setLang                             int
	setAIKey                            string
	setAIEnd                            string
	setAIModel                          string
	setPrivate                          string // 秒切工作台要隐藏的应用（换行分隔）
	setSocial                           string // 专注时要隐藏的社交应用（换行分隔）
	setCompan                           string
	axTrusted                           bool
	tapErr                              string
	shortcut                            string
	recovery                            []string
	health                              string
	updateMsg                           string
	upd                                 updateState // 应用更新（updater.go）
	setPage                             int         // 设置窗左侧分类
	setSub                              int         // 分类内子页签
	setQuery                            string      // 设置搜索
	setSearch                           ui.Handle
	newKeyLabel, newKeyPass, newKeyNote string // 添加共享密钥的草稿（设置页、秘文页共用）
	secretUI                            secretKeyUI

	// 收下 / 收件箱归类 / 常用栏（keep_inbox.go）
	inboxSug       map[string]fileSuggestion // 收件箱每条的建议分组（reload 时算好）
	quick          []store.Note              // 内容页顶部「常用」区
	quickScroll    ui.ScrollState            // 常用区超过 3 行时的纵向滚动
	quickSort      quickSort                 // 常用区拖动排序 / 拖入的落点
	quickJump      bool                      // 本帧落下：让位平移直接归零
	quickDragID    string                    // 本帧正被拖起的常用方块
	inboxScroll    ui.ScrollState            // 收件箱抽屉里的滚动位置
	quickSentID    string                    // 上一次点击发送的常用方块（双击只发一次）
	quickSentAt    time.Time                 // 上一次点击发送的时刻
	quickDragLast  string                    // 上一帧拖起的常用方块（拖到列表上下缘自动滚）
	triageOn       bool                      // 收件箱「逐条整理」进行中
	triageSkip     map[string]bool           // 逐条整理里按空格跳过的条目
	followGen      int                       // 面板 ↑↓ 带着详情换卡：只认最后一次
	aiSel          bool                      // 正在跑的 AI 只改详情里选中的一段
	trashOpen      bool                      // 「最近删除」浮层
	tagPop         tagPop                    // 全部标签 / 标签改名的浮层
	tri            inboxTriage               // 逐条整理走过的每一步、「更多分组」的搜索
	triageShown    string                    // 逐条整理里点开看了正文的模糊卡
	remindPick     string                    // 弹出「提醒我」浮层的剪贴卡
	pasteFocus     pasteFocusCheck
	deliverBusy    bool    // 有投递在进行（主线程读写；deliver 起、收尾清）
	actsHold       string  // 最近一次浮出操作条的剪贴行：不显示了也照常构建（见 objectActs）
	remindAt       ui.Rect // 浮层挂靠的「提醒」链接位置
	remindText     string  // 浮层里输入的时间
	rowSec         string  // 构建中的行所在分组与其在分组框内的纵坐标（悬停浅底按它滑动）
	rowY           float32
	glideHov       rowGlideAt // 上一帧的悬停行
	glideNext      rowGlideAt
	rowGlideLast   map[string]rowGlideAt  // 各分组悬停浅底最后停的位置（淡出时留在原地）
	cardLayouts    map[cardKey]cardCached // 卡片样式排版缓存（内容 + 宽度为键）
	listBodyW      float32                // 上一帧量到的分组框宽
	rowDragID      string                 // 本帧正被鼠标拖起的行（底部分组坞据此滑出）
	rowDragLast    string                 // 上一帧拖起的行（窗口化不跳过它，拖动源不能消失）
	dockFor        string                 // 分组坞正在为哪一行列分组（收起动画期间保留）
	dockPage       int
	dockEdge       dockEdge
	dockUnder      bool            // 指针在坞上（不触发列表边缘自动滚动）
	foldSeen       map[string]bool // 各分组上一帧是否折叠（发现变化 = 刚折叠 / 展开）
	searchFold     map[string]bool // 搜索期间手动收起（true）/ 展开的分组与「已完成」；换搜索词就清空，不存盘
	searchFoldFor  string          // searchFold 对应的搜索词
	secReveal      string          // 要滚到列表顶的分组（⌘K 打开分组），展开动画走完清空
	secRevealAt    time.Time       // 第一次滚过去的时刻
	foldSpan       float32         // 刚折叠 / 展开的分组内容高度
	foldUntil      time.Time       // 折叠动画结束时刻
	foldOnly       string          // 手风琴：刚点开的分组，下一帧收起其余分组（openOnlySection）
	foldShift      float32         // 手风琴：点开的组上方要收起的内容高度（提交时从滚动量里减掉，组头留在原位）
	foldJump       bool            // 手风琴提交后的那一帧：分组整组不做跟随平移（与滚动补偿同帧到位）
	dockComp       float32         // 坞滑出时给列表补上的滚动量（收起时原样减回）
	dockNaming     []string        // 拖到「新建分组」后待放入的卡（坞留下来起名）
	dockNewName    string
	aliasHits      map[string]aliasHit // 各卡别名命中数缓存（aliasCount）
	dockFlash      dockFlash           // 放入后坞停留，格里数字冒「+N」
	dockOver       string              // 正拖在哪一格上（格子的完整去向，坞的标题行用）
	dockWas        bool                // 上一帧坞是否在（出现 / 收起时补滚动量，列表内容原地不动）
	rowSettle      string              // 刚放下的行（行高弹回动画期间）
	rowSettleUntil time.Time
	glideBg        ui.Color // 当前分组悬停浅底色（分组有颜色时用分组色；操作条遮罩按它合成）
	dragPrevFile   string   // 拖出缩略图的跟手预览缓存
	dragPrev       *image.RGBA
	rowFirst       bool      // 构建中的行是不是分组里的第一行（不画上分隔线）
	rowPrevLit     bool      // 分组里上一行有底色（悬停 / 焦点 / 勾选）：这一行顶上的分隔线淡出
	rowInView      bool      // 构建中的行在视口内（只有它们做进出场淡入淡出，见 rowTransition）
	visView        visWindow // 笔记列表视口（不含窗口化的预构建余量）
	clipViewport   visWindow // 剪贴列表视口（同上）
	rowsSeen       rowSeen   // 上一帧 / 本帧构建过的行（判断行是不是新出现的）
	taskFly        string    // 刚从速记框回车建的任务（与速记框配对过渡，taskFlyMatch）
	searchWas      bool      // 上一帧搜索行开着（searchPush 判断刚开关）
	menuOpenAt     time.Time // ☰ 菜单这次打开的时刻（条目错开淡入）
	menuCur        int       // ☰ 菜单高亮第几项（1 起，0 = 没有）
	menuBack       int       // 从「位置与停靠」返回时高亮哪一项
	menuHover      hoverHold
	tabThumbs      map[string]*thumbRun        // 各组页签选中胶囊的移动（stretchThumb）
	rowRects       map[string]ui.Rect          // 列表行在面板窗口里的位置（详情窗从这里长出来，detail_grow.go）
	readAt         map[string]readMark         // 各张长卡上次读到哪（detail_resume.go），只在内存里
	detailGrow     *winTween                   // 正从卡片长开的详情窗（detail_grow.go）
	detailShrink   map[*mygo.Window]*shrinkRun // 正缩回卡片的详情窗
	pfSheetAt      time.Time                   // 竖栏预检对话框这次出现的时刻（内容延后淡入）
	searchFlipAt   time.Time
	topFlipAt      time.Time // 顶部折叠条（展开区、横幅、回车确认条）上次增减的时刻（topFlipMark）
	topWas         int
	topBanners     int
	aboutPrivacy   bool                 // 关于页「隐私与安全」展开
	backup         backupState          // 自动备份的情况（datadir.go）
	menuSorts      map[string]*menuSort // 设置「右键菜单」各区的拖动状态
	menuCard       string               // 预览哪种卡片：note / clip
	rec            recoveryView         // 设置「恢复点」：各份的内容和差异（recovery_ui.go）
	diagSee        string               // 诊断页「看看会复制什么」展开的全文
	taskFlyAt      time.Time
	kbFocus        bool // 当前焦点由键盘（方向键）移来：只有这时焦点行常显操作钮，鼠标点选的移走即隐藏
}

func newApp(sys core.System, st *store.Store) *app {
	a := &app{sys: sys, store: st, page: pageNotes, prevPage: -1, section: store.SectionInbox, doneOpen: map[string]bool{}, bandOpen: map[string]bool{"overdue": true, "spark": true}, taskChosen: map[string]bool{}, clipView: "time", billView: "week", billFilter: "upcoming", clock: time.Now, thumbs: newImgCache(thumbBudget), bigImgs: newImgCache(bigBudget), revealed: map[string]time.Time{}, secretOpening: map[string]bool{}, secretPlain: map[string]string{}, secretFx: map[string]time.Time{}, msgOpen: map[string]bool{}, msgChosen: map[string]bool{}, drawerMore: map[string]bool{}, linkSem: make(chan struct{}, 2), appIcons: map[string]ui.ImageSource{}, rowGlideLast: map[string]rowGlideAt{}, cardLayouts: map[cardKey]cardCached{}, detail: &detailState{}}
	liveApp = a
	st0 := st.Settings() // 同 Tauri：输入框草稿与所选分组跨重启保留
	a.draft = st0.DraftText
	if st0.LastDraftSection != "" {
		a.section = st0.LastDraftSection
	}
	if v := st0.BillView; v == "week" || v == "month" {
		a.billView = v
	}
	if v := st0.ClipView; v == "source" || v == "image" {
		a.clipView = v
	}
	a.ensureSecretFrom()
	a.reload()
	return a
}

// ensureSecretFrom：含密钥短保留（A4）从首次运行起生效，升级前的剪贴照普通保留期，不一次删光。
// 启动时只读（自定义目录没接上）写不进去，解除只读时再记一次。
func (a *app) ensureSecretFrom() {
	if st := a.store.Settings(); st.ClipSecretFrom.IsZero() {
		st.ClipSecretFrom = time.Now()
		_ = a.store.SetSettings(st)
	}
}

// saveDraftState：把输入框草稿与所选分组写进设置（面板收起 / 退出 / 改选分组时）。
func (a *app) saveDraftState() {
	cur := a.store.Settings()
	if cur.DraftText == a.draft && cur.LastDraftSection == a.section {
		return
	}
	cur.DraftText, cur.LastDraftSection = a.draft, a.section
	_ = a.store.SetSettings(cur)
}

// reload 从 store 重建当前视图（主线程）。
func (a *app) reload() {
	buf := a.reloadBuf
	a.reloadBuf = nil // 用着的时候不借出去：识别文字写回会在里面再走一遍 reload
	all := a.store.AppendNotes(buf[:0])
	clear(all[len(all):max(len(all), min(len(buf), cap(all)))]) // 删掉的那几条不留着
	defer func() { a.reloadBuf = all }()
	a.suggest.q = "\x00" // 内容变了：搜不到时的建议重算
	a.trayStale = true   // 菜单栏里列着逾期任务，做完一条就要拿掉（startEdgeSupervisor 下一拍刷新）
	a.sweepLinks(all)
	a.ocrSweep(all) // 新捕获的剪贴图片后台识别文字（A2）
	a.counts = map[string]int{}
	for i := range all {
		if !all[i].Done {
			a.counts[all[i].Section]++
		}
	}
	if !slices.ContainsFunc(a.store.Sections(), func(s store.Section) bool { return s.ID == a.section }) {
		a.section = store.SectionInbox
	}
	a.notes, a.done = a.notes[:0], a.done[:0]
	if a.page == pageClip {
		a.notes = a.clipsOf(all)
		a.clipList = slices.Clone(a.notes)
		if !a.hbar() { // 折叠的分段不参与 ↑↓、⌘1–9、⌘A，与笔记页一致；画段头用的 clipList 不变
			bc := newBandClock(a.now())
			pins := 0
			a.notes = slices.DeleteFunc(a.notes, func(n store.Note) bool {
				if n.Kept {
					pins++
				}
				return a.clipSrcCollapsed[a.clipCollapseKey(a.clipBandAt(n, bc))] || n.Kept && pins > a.clipPinMax()
			})
		}
	} else {
		// 笔记页：所有非剪贴板分组按顺序展开，键盘选择在扁平列表上移动
		if a.noteFilter == doneFilter && !a.hbar() { // 「已完成」胶囊只在横栏有（同 Tauri：竖栏落回全部）
			a.noteFilter = ""
		}
		if a.searchFoldFor != a.query {
			a.searchFoldFor = a.query
			clear(a.searchFold)
		}
		a.noteGroups = a.groupsOf(all)
		bar := a.hbar()
		drawer := a.drawerMode()
		for _, g := range a.noteGroups {
			if drawer && g.sec.ID == store.SectionInbox {
				continue // 收件箱在底部抽屉里：排到最后（见下）
			}
			if !a.secShut(g.sec) || bar { // 横栏卡串不分组：折叠的组照样排进串里（同 Tauri stripNotes）
				a.notes = append(a.notes, g.open...)
			}
			a.done = append(a.done, g.done...)
		}
		if g, ok := a.inboxGroup(); ok && drawer {
			if a.inboxDrawerOpen() {
				a.notes = append(a.notes, g.open...)
			}
			a.done = append(a.done, g.done...)
		}
		if bar && a.noteFilter == doneFilter {
			a.notes = append(a.notes[:0], a.done...)
		}
	}
	for _, id := range slices.Collect(a.chosen.All()) { // 卡片已被删掉（清理示例 / 外部删除）：勾选里不留残影
		if _, ok := a.store.Note(id); !ok {
			a.chosen.Remove(id)
		}
	}
	a.refreshInboxSuggestions(all)
	st := a.store.Settings()
	a.indexDeliveries()
	a.quickBase = quickNotes(all, st.QuickOrder)
	a.blurBySection(a.quickBase)
	a.quickFor = "\x00" // 让 syncQuickTarget 按当前目标重排
	a.syncQuickTarget()
	if reduceMotionPref != st.ReduceMotion {
		reduceMotionPref = st.ReduceMotion
		if f := a.fuse; f != nil && f.win != nil {
			f.win.Invalidate() // 让已显示的监听框立即停下或恢复呼吸。
		}
	}
	a.noteIdx = make(map[string]int, len(a.notes))
	for i, n := range a.notes {
		a.noteIdx[n.ID] = i
	}
	a.keepPick()
	a.selected = max(0, min(a.selected, len(a.notes)-1))
	a.tasks = a.store.Tasks()
	a.syncDue()
	a.bills = a.store.Bills()
	a.secrets = searchSecrets(a.store.Secrets(), a.query)
	a.messages = a.store.Messages()
}

func (a *app) current() (store.Note, bool) {
	if a.selected < 0 || a.selected >= len(a.notes) {
		return store.Note{}, false
	}
	return a.notes[a.selected], true
}

// chosenNotes 返回勾选的全部笔记，按点选的先后（清单里拖动排过就按排好的），收起的分组、已完成的、被搜索滤掉的也算——
// 条上写几张就作用几张（没显示的张数写在批量条上，见 chosenHidden）。换组、插队这类挪位置的操作按列表顺序，用 chosenInList。没勾选就是空，
// 不退回键盘焦点卡（⌘⏎ / ⌘C 没勾选时用 keyNotes）。右键菜单期间 menuTarget 把作用对象收窄到被右键的那张卡。
func (a *app) chosenNotes() []store.Note {
	if a.menuTarget != nil {
		return []store.Note{*a.menuTarget}
	}
	a.syncChosenOrder()
	var out []store.Note
	for _, id := range a.chosenOrder {
		if i, ok := a.noteIdx[id]; ok && i < len(a.notes) { // 列表里现成的，不逐条去库里找
			out = append(out, a.notes[i])
		} else if n, ok := a.store.Note(id); ok && (a.page != pageClip || n.Section == store.SectionClipboard) {
			out = append(out, n)
		}
	}
	return out
}

// chosenHidden：chosen 里此刻没显示的几张（收起的分组、收着的「已完成」、被搜索或视图滤掉的）。
func (a *app) chosenHidden(chosen []store.Note) []store.Note {
	shown := map[string]bool{}
	if a.page == pageNotes {
		for _, g := range a.noteGroups {
			if a.secShut(g.sec) || !a.doneShown(g) || g.sec.ID == store.SectionInbox && a.drawerMode() && !a.inboxDrawerOpen() {
				continue
			}
			for _, n := range g.done {
				shown[n.ID] = true
			}
		}
	}
	var out []store.Note
	for _, n := range chosen {
		if _, ok := a.noteIdx[n.ID]; !ok && !shown[n.ID] {
			out = append(out, n)
		}
	}
	return out
}

// showAllChosen：清掉搜索词、分组筛选，剪贴页回到按时间，让被滤掉的勾选重新露出来。
func (a *app) showAllChosen() {
	a.query, a.searchOpen, a.noteFilter = "", false, ""
	if a.page == pageClip {
		a.clipView, a.clipPinAll = "time", true
		clear(a.clipSrcCollapsed)
	}
	a.reload()
}

// ---- 面板 ----

func (a *app) togglePanel() { a.toggleWith(false) }

// toggleFromShortcut：快捷键 / 双击修饰键开关面板（同 Tauri triggerKeepsPanelOpen：hotkey、doubleTap 唤出时保持展开）。
func (a *app) toggleFromShortcut() { a.toggleWith(true) }

// toggleFromDoubleTap：双击触发键开关面板。同 Tauri：面板钉住时双击不收起（只提示），专用面板快捷键（force）照常收起。
// 融合时没有「保持展开」：双击照常收回侧脊。
func (a *app) toggleFromDoubleTap() {
	if a.fuse == nil && a.pinned && a.panel.IsVisible() && !a.panelHiding && !a.edgeHidden {
		a.showHUD("info", tr("面板已固定 · 按 Esc 或取消图钉可收起"))
		return
	}
	a.toggleFromShortcut()
}

func (a *app) toggleWith(hold bool) {
	if a.fuse != nil { // 融合时面板常驻成侧脊：开关 = 展开 / 收回
		a.fuse.slide.keyboard = hold
		if a.fuse.open {
			a.hidePanel()
		} else {
			a.holdNext = hold
			a.showPanel()
		}
		return
	}
	if a.panel.IsVisible() && !a.panelHiding && !a.edgeHidden { // 贴边滑出时意图必然是唤出（同 Tauri edgeHidden 分支）
		a.hidePanel()
		return
	}
	a.holdNext = hold
	a.showPanel()
}

func (a *app) showPanel() {
	if a.fuse != nil && a.deliverBusy {
		a.holdNext = false
		return
	}
	a.shelf.view = nil      // 重新唤出从主界面开始，不停在上次的快照抽屉
	if a.panelCorner == 0 { // 直角窗：唤出后按画出来的形状重算阴影
		a.refreshPanelShadow()
	}
	a.trimGen++ // 取消排着的内存整理
	// 融合时不挂保持展开：侧脊按眼前的事项保持（fuseHoldPanel）
	a.holdOpen, a.holdNext = a.holdNext && a.fuse == nil, false
	a.fuseSetOpen(true)                 // 融合时唤出 = 展开侧脊（没开融合时什么都不做）
	a.manualFor, a.pickOpen = "", false // 手动选的目标只管到这次
	if f, ok := a.sys.Frontmost(); ok && f.PID != a.sys.SelfPID() {
		a.target = f
		a.targetStarted = macos.ProcessStartMs(f.PID)
	}
	a.syncTargetShown()                                                  // 隐藏期间换的目标：唤出时直接显示，不补播切换动效
	if st := a.store.Settings(); !st.FreeMove || a.companionTarget(st) { // 自由移动：保留用户拖到的位置；跟随应用的目标优先
		if a.fuse == nil || !a.fuse.slide.active { // 保留刚由快捷键启动的侧脊过渡
			a.placePanel()
		}
	}
	a.reload()
	a.maybeOpenMigrate()
	a.maybeOpenTour()
	a.presenceArm = !a.panelHiding // 离场中途被叫回则从当前位置折返，否则从 0 起播
	a.panelHiding = false
	a.edgeOnShow()
	a.panel.Show()
	a.panel.Invalidate()
	diag.Push("面板显示 target=%s", a.target.BundleID)
	a.syncCompanionTracking() // 同 Tauri show_panel → start_companion_tracker
}

// hidePanel 收起面板：先播离场（向停靠边退 16px 并淡出，140ms easeIn），播完再藏窗，同 Tauri onAnimationComplete → hidePanel。
func (a *app) hidePanel() {
	a.fuseDismissBatch()
	a.holdOpen = false
	a.closeGroupPeek("面板收起", false)
	a.closeClipPeek("面板收起", false)
	a.saveDraftState()
	a.remaskAll() // 秘文：面板收起即回遮罩，明文丢弃
	if a.fuse != nil {
		a.fuseCardClose("收起面板")
		a.fuseSetOpen(false) // 融合时面板不藏：收回侧脊
		return
	}
	if a.panel == nil || !a.panel.IsVisible() || a.panelHiding {
		return
	}
	a.panelHiding = true
	a.panel.Invalidate()
	go func() {
		time.Sleep(tweenExit.Duration + 10*time.Millisecond)
		a.panel.Update(func() {
			if a.panelHiding {
				a.panel.Hide()
				a.panelHiding = false
				a.stopCompanionTracking() // 同 Tauri hide_panel → stop_companion_tracker
			}
		})
	}()
}

// revealPanelForConfirm：发送停在预检 / 「粘贴后按回车？」时把面板真正唤到用户眼前。确认条只画在面板里，而发送可能从详情窗
// 发起——此时面板可能已收起、正在离场或贴边滑出成细条；只 Show() 不重绘、不滑回、不取焦点，看起来就是「点了发送没反应」。
// 不走 showPanel：它会按前台应用重取目标，覆盖「发送到…」/ 多目标发送刚指定的目标，投递时被判「目标已变化」。
func (a *app) revealPanelForConfirm(why string) {
	diag.Push("发送: 等待%s target=%s", why, a.target.BundleID)
	a.revealPanel(true)
}

// revealPanel：不改目标地把面板唤回眼前；hold 时等用户处理前不随失焦收起、不贴边滑走。
func (a *app) revealPanel(hold bool) {
	if a.panel == nil {
		return
	}
	a.trimGen++ // 取消排着的内存整理
	if !a.panel.IsVisible() {
		a.presenceArm = true // 藏窗后再显示：从 0 起播进场
		a.reload()
	}
	a.panelHiding = false
	a.fuseSetOpen(true)        // 融合时确认条在展开的面板里：先展开
	if hold && a.fuse == nil { // 融合按实际待确认项保护，确认结束后下一次展开不能继承它。
		a.holdOpen, a.edgeArmed, a.edgeAway = true, false, 0 // 等用户确认：不随失焦收起、不贴边滑走（Esc / 拖动照常解除）
	}
	if a.edgeHidden {
		a.edgeSlideTo(false)
	}
	a.panel.Show()
	a.panel.Focus()
	a.panel.Invalidate()
}

// yieldPanelFocus：发送后面板保留（钉住 / 方案「发送后保留面板」/ 演练）时，先让出键盘焦点再粘贴。
// 面板是不激活应用的浮窗：目标应用本就在前台时，激活它不会把键盘焦点从仍是 key 的面板拿走，⌘V 会落到面板上。
// 隐藏后不抢焦点地重新显示（同 HUD 的 ShowInactive）；期间的失焦不触发自动收起。
func (a *app) yieldPanelFocus() {
	if a.fuse != nil { // 融合时发送目标就在面板旁边：收回侧脊并让出键盘
		a.fuseCardSent()
		a.fuseSetOpen(false)
		a.fuseYieldKey()
		return
	}
	if a.panel == nil || !a.panel.IsVisible() {
		return
	}
	a.yieldUntil = time.Now().Add(600 * time.Millisecond)
	a.panel.Hide()
	a.panel.ShowInactive()
	diag.Push("发送: 面板保留，已让出键盘焦点")
}

// hidePanelNow 立即藏窗（发送、截图：焦点必须马上还给目标应用，不能等离场动画）。
func (a *app) hidePanelNow() {
	a.fuseDismissBatch()
	a.holdOpen = false
	a.closeGroupPeek("面板收起", false)
	a.closeClipPeek("面板收起", false)
	a.remaskAll()
	a.kbFocus = false // 再唤出时不接着上次的键盘选中：⌘⏎ 不会把它发出去
	a.panelHiding = false
	if a.fuse != nil { // 融合时面板不藏：收回侧脊并让出键盘
		a.fuseCardSent()
		a.fuseSetOpen(false)
		a.fuseYieldKey()
		return
	}
	if a.panel != nil {
		a.panel.Hide()
	}
	a.stopCompanionTracking()
	a.trimMemorySoon()
}

// ---- 触发与捕获 ----

// onTrigger 在事件监听线程调用：裁决「捕获选区」还是「开关面板」。
func (a *app) onTrigger() {
	front, ok := a.sys.Frontmost()
	if !ok || front.PID == a.sys.SelfPID() {
		a.panelUpdate(a.toggleFromDoubleTap)
		return
	}
	if slices.Contains(a.store.Settings().ExcludedApps, front.BundleID) {
		diag.Push("捕获: %s 在排除名单，跳过", front.BundleID)
		a.panelUpdate(a.toggleFromDoubleTap)
		return
	}
	go func() {
		started := time.Now()
		got, ok := core.Capture(a.sys, front)
		if !ok {
			if a.store.Settings().DoubleTapCaptureOnly { // 双击行为「只划词」：无选中不开关面板
				diag.Push("捕获: 无选中内容，只划词模式不动作 (%dms)", time.Since(started).Milliseconds())
				a.panelUpdate(func() { a.showHUD("info", tr("没读到选中的内容")) })
				return
			}
			diag.Push("捕获: 无选中内容 → 开关面板 (%dms)", time.Since(started).Milliseconds())
			a.panelUpdate(a.toggleFromDoubleTap)
			return
		}
		imgFile := ""
		if got.PNG != nil { // 选中的是图片：收成图片卡
			var err error
			if imgFile, err = a.store.SaveImage(got.PNG); err != nil {
				diag.Push("捕获: 存图失败 %v", err)
				a.panelUpdate(func() { a.showHUD("warn", tr("保存失败：")+errText(err)) })
				return
			}
			got.Text = fmt.Sprintf(tr("图片 %d×%d"), got.W, got.H)
		}
		if a.captureSecret(got.Text, front.Name) {
			return // 秘文信封：解密进秘文页，绝不进普通笔记
		}
		var blocks []store.ContentBlock
		lostImgs := 0
		if got.HTML != "" { // 富文本带图（同 Tauri materializeRichCapture）：图片本地化成内容块，失败的省略并提示
			if r := core.ParseRichHTML(got.Text, got.HTML, got.SourceURL); len(r.Sources) > 0 {
				blocks, lostImgs = core.LocalizeRich(r, got.SourceURL, a.store.SaveImage)
				lostImgs += r.Omitted
				if r.Omitted > 0 {
					diag.Push("富图片: 解析丢弃 %s", strings.Join(r.OmittedSchemes, ","))
				}
				if len(store.ImageBlocks(blocks)) == 0 {
					blocks = nil // 图全失败：按纯文本存
				}
			}
		}
		rehearsalText := isSafeRehearsalText(got.Text) // 演练与还原课按捕获原文判断（还原前）
		restored := 0
		if st := a.store.Settings(); !st.AliasNoAutoRestore {
			restored = core.AliasOccurrences(got.Text, st.AliasEntities)
		}
		if blocks != nil {
			for i := range blocks { // 逐个还原文字块里的化名，图片块与顺序不动
				if blocks[i].Type == "text" {
					blocks[i].Text = a.captureRestoreAliases(blocks[i].Text)
				}
			}
			got.Text = store.TextFromBlocks(blocks)
		} else {
			got.Text = a.captureRestoreAliases(got.Text)
		}
		if strings.TrimSpace(got.Text) == "" && blocks == nil {
			if lostImgs > 0 {
				a.panelUpdate(func() { a.showHUD("warn", trn("%d 张图片未能保存", lostImgs)) })
			}
			return
		}
		srcURL, srcTitle := capturePageSource(a.sys, front.PID, got.SourceURL)
		n := store.Note{Section: a.captureSection(), Text: got.Text, HTML: got.HTML, Blocks: blocks,
			SourceApp: front.Name, BundleID: front.BundleID, SourceURL: srcURL, SourceTitle: srcTitle}
		if imgFile != "" {
			n.Kind, n.ImageFile, n.ImageW, n.ImageH = "image", imgFile, got.W, got.H
		}
		a.rowsPush()
		note, dup, err := a.store.Add(n)
		var similar store.Note
		hasSimilar := false
		if err == nil && !dup {
			similar, hasSimilar = store.SimilarNote(a.store.Notes(), note)
		}
		diag.Push("捕获: %d 字符 来自 %s dup=%v %dms", len([]rune(got.Text)), front.BundleID, dup, time.Since(started).Milliseconds())
		a.panelUpdate(func() {
			a.target = front
			if err != nil {
				a.showHUD("warn", tr("保存失败：")+errText(err))
				return
			}
			a.afterCaptured(note.ID, dup, rehearsalText, restored)
			if dup {
				a.hudDuplicate(note)
				a.hudSrc, a.hudTag = front.BundleID, captureTag(note)
				return
			}
			a.playCaptureSound()
			a.flashID, a.flashAt = note.ID, time.Time{} // 卡片琥珀闪烁 1.8s
			msg := a.addedText(note)
			if lostImgs > 0 {
				msg += " · " + trn("%d 张图片未能保存", lostImgs)
			}
			if linked := a.autoLinkFanoutReply(note); linked != "" { // 多目标发送的回复：直接关联，凑够两家可对比
				msg += " · " + linked
			} else if ds := store.DeliveryCandidates(note, a.store.Deliveries()); len(ds) == 1 { // 唯一候选只提示，不自动关联（同 Tauri）
				msg += " · " + fmt.Sprintf(tr("可能是发往 %s 的回复，右键可关联"), ds[0].TargetName)
			}
			a.showAddedNote(note, msg)
			a.hudTarget = note.ID
			a.hudSrc, a.hudTag = front.BundleID, captureTag(note)
			if hasSimilar {
				a.hudOfferReplace(similar, note)
			} else {
				a.hudOfferFile(note)
			}
		})
	}()
}

// hudDuplicate：收进来的内容已经有一条了。那条若已完成（多半是发过之后自动标的），列表里看不到它：
// 取消完成、时间改成现在（Add 已把它提到组顶），气泡写放回了哪里，可撤销。
func (a *app) hudDuplicate(n store.Note) {
	if !n.Done {
		s := preview(n.Text, 40)
		if n = a.withBlur(n); n.Blur {
			s = shownTitle(n)
		}
		a.showHUD("duplicate", s)
		a.hudTarget = n.ID
		return
	}
	_ = a.store.SetDone(n.ID, false)
	_ = a.store.SetCreatedAt(n.ID, a.now())
	a.reload()
	a.flashID, a.flashAt = n.ID, time.Time{}
	a.showHUDUndo("ok", fmt.Sprintf(tr("已放回「%s」"), a.sectionLabel(n.Section)), func() {
		_ = a.store.SetDone(n.ID, true)
		_ = a.store.SetCreatedAt(n.ID, n.CreatedAt)
		a.reload()
	})
	if !n.SentAt.IsZero() && !a.store.Settings().Stealth {
		a.hudSub = fmt.Sprintf(tr("上次发送 %s"), ago(n.SentAt, a.now()))
	}
	a.hudTarget = n.ID
}

// captureSection：划词捕获存入的分组（设置「捕获存入」，分组已删时回收件箱）。
func (a *app) captureSection() string {
	id := a.store.Settings().CaptureSection
	if id != "" && slices.ContainsFunc(a.store.Sections(), func(s store.Section) bool { return s.ID == id }) {
		return id
	}
	return store.SectionInbox
}

// ---- 笔记操作（主线程） ----

func (a *app) addDraft() {
	text := strings.TrimSpace(a.draft)
	if text == "" && len(a.draftImgs) == 0 {
		return
	}
	sec := a.section
	if sec == store.SectionClipboard {
		sec = store.SectionInbox
	}
	if n, dup, err := a.store.Add(draftNote(sec, a.draft, a.draftImgs)); err == nil {
		imgs := len(a.draftImgs)
		a.draft, a.draftImgs = "", nil
		a.section, a.selected = sec, 0 // 同 Tauri DraftInput submit：不清搜索词
		a.saveDraftState()
		switch {
		case dup && n.Done:
			a.hudDuplicate(n)
		case dup:
			a.showHUD("duplicate", tr("已存在，移到顶部"))
		case imgs > 0 && text != "":
			a.showHUD("added", tr("已添加图文笔记"))
		case imgs > 0:
			a.showHUD("added", tr("已添加图片"))
		}
	}
}

// draftNote 同 Tauri DraftInput submit：有暂存图时第一张为主图、其余为附件；有文字是组合卡（kind 文本），否则是图片卡。
func draftNote(sec, draft string, imgs []pastedImage) store.Note {
	n := store.Note{Section: sec, Text: strings.TrimSpace(draft)}
	if len(imgs) == 0 {
		n.Text = draft
		return n
	}
	first := imgs[0]
	n.ImageFile, n.ImageW, n.ImageH = first.file, first.w, first.h
	for _, im := range imgs[1:] {
		n.Attachments = append(n.Attachments, im.file)
	}
	if n.Text == "" {
		n.Kind = "image"
		n.Text = fmt.Sprintf("图片 %d×%d", first.w, first.h)
		if len(imgs) > 1 {
			n.Text = fmt.Sprintf("图片 %d 张", len(imgs))
		}
	}
	return n
}

func (a *app) deleteSelected(c *ui.Context) {
	notes := a.chosenNotes()
	if len(notes) == 0 {
		return
	}
	ids := make([]string, len(notes))
	for i, n := range notes {
		ids[i] = n.ID
	}
	a.chosen.Clear()
	a.deleteNotesUndo(ids, "")
}

// deleteNotesUndo 删除一批笔记并挂撤销；msg 为空时按条数生成提示。
func (a *app) deleteNotesUndo(ids []string, msg string) {
	type gone struct {
		n   store.Note
		pos int
	}
	var removed []gone
	for _, id := range ids {
		if r, pos, ok := a.store.Delete(id); ok {
			removed = append(removed, gone{r, pos})
		}
	}
	if len(removed) == 0 {
		return
	}
	bin := make([]store.Note, len(removed))
	for i, r := range removed {
		bin[i] = r.n
	}
	a.store.Trash(bin, a.now())
	if msg == "" {
		msg = tr("已删除 · ") + preview(removed[0].n.Text, 14)
		if a.withBlur(removed[0].n).Blur {
			msg = tr("已删除 1 张模糊的卡")
		}
		if len(removed) > 1 {
			msg = trn("已删除 %d 条", len(removed))
		}
	}
	a.showHUDStep("ok", msg, func() {
		for i := len(removed) - 1; i >= 0; i-- {
			_ = a.store.Restore(removed[i].n, removed[i].pos)
		}
	})
}

func (a *app) mergeChosen(c *ui.Context) {
	notes := a.chosenNotes()
	if len(notes) < 2 {
		return
	}
	ids := make([]string, len(notes))
	for i, n := range notes {
		ids[i] = n.ID
	}
	if store.MergeDomainsMixed(notes) {
		a.showHUD("warn", tr("剪贴卡与笔记不能混合合并"))
		return
	}
	if notes[0].Section == store.SectionClipboard { // 剪贴域：组合成新卡置顶，原卡保留
		combo, ok := a.store.MergeClipsAsNew(ids, "\n\n", a.picked.sorted)
		if !ok {
			return
		}
		a.chosen.Clear()
		a.showHUDUndo("ok", trn("已合并 %d 条", len(ids)), func() { a.store.Delete(combo.ID) })
		return
	}
	merged, originals, ok := a.store.Merge(ids, "\n\n", a.picked.sorted)
	if !ok {
		return
	}
	a.keepVersion(merged.ID, originals[0], store.WhyMerge)
	a.chosen.Clear()
	a.showHUDUndo("ok", trn("已合并 %d 条", len(originals)), func() { _ = a.store.Unmerge(merged, originals) })
}

func (a *app) repositionPanel() {
	if a.panel != nil {
		a.placePanel()
	}
}

// clearAllDone 是面板菜单「清理已完成」：笔记视图清全部分组的已完成笔记，任务页清已完成任务；均可撤销。
func (a *app) clearAllDone(c *ui.Context) {
	if a.page == pageTasks {
		var removed []store.Task
		var pos []int
		for _, t := range a.store.Tasks() {
			if t.Status == "done" {
				if r, p, ok := a.store.DeleteTask(t.ID); ok {
					removed, pos = append(removed, r), append(pos, p)
				}
			}
		}
		if len(removed) > 0 {
			a.showHUDStep("ok", trn("已清理 %d 个已完成任务", len(removed)), func() {
				for i := len(removed) - 1; i >= 0; i-- {
					_ = a.store.RestoreTask(removed[i], pos[i])
				}
			})
		}
		a.reload()
		return
	}
	var removed []store.Note
	for _, sec := range a.store.Sections() {
		if sec.ID != store.SectionClipboard {
			removed = append(removed, a.store.ClearDone(sec.ID)...)
		}
	}
	if len(removed) > 0 {
		a.store.Trash(removed, a.now())
		a.showHUDStep("ok", trn("已清理 %d 条已完成", len(removed)), func() { _ = a.store.RestoreMany(removed) })
	}
	a.reload()
}

func (a *app) clearDone(sec string) {
	removed := a.store.ClearDone(sec)
	if len(removed) > 0 {
		a.store.Trash(removed, a.now())
		a.showHUDStep("ok", trn("已清理 %d 条已完成", len(removed)), func() { _ = a.store.RestoreMany(removed) })
	}
}

func (a *app) startEdit() {
	if n, ok := a.current(); ok {
		a.editInDetail(n)
	}
}

// send 先做敏感内容预检（按方案隐私策略），命中则挂起等确认；再按方案的粘贴后动作投递。
func (a *app) send(notes []store.Note) { a.sendT(notes, "") }

// sendWithTemplate：用提示词模板发送（记最近使用）。
func (a *app) sendWithTemplate(notes []store.Note, sn store.PromptSnippet) {
	st := a.store.Settings()
	st.UseSnippet(sn.ID)
	_ = a.store.SetSettings(st)
	a.sendT(notes, sn.Text)
}

// sendT：tmpl 为本次提示词模板（空 = 不套模板），随挂起状态一起保存，取消即丢弃。
func (a *app) sendT(notes []store.Note, tmpl string) {
	// 普通模式允许提前准备下一份预检。融合模式须先把键盘留给当前目标，避免预检再次唤起窄栏。
	if a.fuse != nil && a.rejectBusySend() {
		return
	}
	a.pfRehearsal = false // 演练预检由 openSafeRehearsalPreflight 在这之后单独标记
	if len(notes) == 0 {
		return
	}
	if a.target.PID == 0 {
		a.outcomeBlocked("target-not-ready")
		a.showHUD("warn", tr("没有发送目标：先切到要粘贴的应用再唤出面板"))
		return
	}
	if _, stale := a.resolution(); stale { // 同 Tauri profileOverrideNeedsConfirmation：换了目标，原临时方案确认前一律不发
		a.outcomeBlocked("profile-needs-confirmation")
		a.showHUD("warn", tr("没发出去：先在目标条选一个发送方案"))
		mode, force := a.sendMode, a.forceCheck
		a.hudOfferAction(fmt.Sprintf(trAs("用 %s 发出", "Send with %s"), profileName(a.automaticResolution().Profile)), "send", func() { // 接着这次发，不用回去再点
			a.restoreAutomatic()
			a.sendMode, a.forceCheck = mode, force
			a.sendT(notes, tmpl)
			a.forceCheck = false
			if len(a.pending) == 0 && len(a.enterAsk) == 0 {
				a.sendMode = ""
			}
		})
		return
	}
	raw := notes                // 化名前的副本：预检里逐项列出 / 还原词典替换
	notes = a.aliasNotes(notes) // 词典化名先于隐私检查：被化名的实体不会再触发正则命中
	var fs []core.Finding
	rules := a.scanRules()
	if !rules.Off && slices.ContainsFunc(notes, func(n store.Note) bool { return !core.ScanComplete(n.Text) }) { // 扫不全 ≠ 干净（同 Tauri PrivacyIncomplete）
		a.outcomeBlocked("privacy_incomplete")
		a.showHUD("warn", tr(core.ErrPrivacyIncomplete.Error()))
		return
	}
	for _, n := range notes {
		fs = append(fs, core.Scan(n.Text, rules)...)
	}
	a.outcomeDraftCreated(len(fs))
	hasImage := !rules.Off && slices.ContainsFunc(notes, func(n store.Note) bool { return len(n.MediaFiles()) > 0 }) // 图文 / 多图卡的图片同样要过图片隐私检查
	r, _ := a.resolution()
	mode := a.outputMode(r.Profile)
	// 同 Tauri shouldOpenPreflight（smart）：多张卡、套模板、代码格式、去 Markdown、确认 / 允许回车的方案都先进预检
	smart := len(notes) > 1 || tmpl != "" || mode == "code" || mode == "strip-markdown" ||
		r.Profile.EnterPolicy == "confirm" || r.Profile.EnterPolicy == "allow"
	stashed := a.pfStash.auto && a.pfStash.key == a.stashKey(raw) // 上次改过的正文要带回来看一眼
	if len(fs) > 0 || a.forceCheck || hasImage || smart || stashed {
		auto := len(fs) == 0 && !a.forceCheck && !smart && !stashed // 只为图片 OCR 打开：检查干净就自动继续
		a.forceCheck = false
		a.pending, a.pendingTmpl, a.pf = notes, tmpl, preflightState{auto: auto, preAlias: raw}
		a.pfSnapshotSources(raw)
		if stashed {
			a.useStash()
		}
		a.freezeDraftTarget()
		a.revealPanelForConfirm("预检") // 确认条在面板里
		return
	}
	a.askEnter(notes, false, tmpl)
}

// scanRules：设置里的隐私检查开关、关掉的提示类别与自定义敏感字段。
func (a *app) scanRules() core.Rules {
	st := a.store.Settings()
	return core.Rules{Off: st.FirewallOff, DisabledWarn: st.FirewallDisabledWarn, CustomFields: st.FirewallCustomFields, SkipLAN: st.FirewallSkipLAN, Allow: st.FirewallAllowed}
}

// askEnter：方案为「每次发送前确认」时先在面板里问是否回车；保留了原文则一律不回车。
func (a *app) askEnter(notes []store.Note, rawKept bool, tmpl string) {
	r, _ := a.resolution()
	switch {
	case rawKept || r.Profile.EnterPolicy == "never":
		a.deliver(notes, false, tmpl)
	case r.Profile.EnterPolicy == "confirm":
		a.enterAsk, a.enterTmpl = notes, tmpl
		if a.draftTarget.pid == 0 {
			a.freezeDraftTarget()
		}
		a.revealPanelForConfirm("回车确认")
	default:
		a.deliver(notes, true, tmpl)
	}
}

// 预检会写入本次的正文覆盖、遮挡副本和目标，也必须在这些状态被改写之前挡住重复发送。
func (a *app) rejectBusySend() bool {
	if !a.deliverBusy {
		return false
	}
	diag.Push("发送: 已有发送进行中，忽略这次")
	a.showHUD("info", tr("已有发送正在进行"))
	return true
}

// noteCaret：读得到焦点输入框的应用记下来，下次读不到就是没有光标（core.CheckNoCaret）。
func (a *app) noteCaret(bundle string, check core.Check) {
	if check != core.CheckVerified && check != core.CheckUnchanged {
		return
	}
	if a.caretApps == nil {
		a.caretApps = map[string]bool{}
	}
	a.caretApps[bundle] = true
}

func (a *app) deliver(notes []store.Note, enter bool, tmpl string) {
	if a.rejectBusySend() {
		return
	}
	rehearsal := a.pfRehearsal
	a.pfRehearsal = false
	a.retry = nil
	pf := a.sendPF
	a.sendPF = nil
	queued := a.draftTarget.outbox
	if a.draftTargetChanged() {
		return
	}
	enter = enter && !rehearsal // 演练安全锁：只粘贴，不按回车
	target := a.target
	r, _ := a.resolution()
	redactions := a.lastRedactions
	a.lastRedactions = 0
	mode, picked := a.outputMode(r.Profile), a.sendMode
	a.sendMode = ""
	override := a.sendPNG
	a.sendPNG = nil
	ph := a.sendPH
	a.sendPH = sendRedaction{}
	final, keepOv := a.sendFinal, a.sendKeep
	a.sendFinal, a.sendKeep = "", nil
	keep := r.Profile.KeepPanel
	if keepOv != nil {
		keep = *keepOv
	}
	// 同 Tauri buildDraft：图片卡的真实文字备注算正文（占位标题不算），每张卡的图片（主图 / 附件 / 图文块）都带上
	texts := sendTexts(notes)
	var imgs [][]byte
	lost := 0
	seen := map[string]bool{}
	ids := make([]string, len(notes))
	for i, n := range notes {
		ids[i] = n.ID
		for _, f := range n.MediaFiles() {
			if seen[f] {
				continue
			}
			seen[f] = true
			if masked, ok := override[f]; ok { // 图片隐私检查遮挡后的发送副本
				imgs = append(imgs, masked)
			} else if raw, err := a.store.LoadImage(f); err == nil {
				imgs = append(imgs, raw)
			} else {
				lost++
			}
		}
	}
	if lost > 0 { // 图读不出（文件缺失 / 解不开）：整次不发——只发文字等于少了图还标成已发送
		diag.Push("发送: %d 张图片读不出，中止（未粘贴）", lost)
		a.showHUD("warn", trn("有 %d 张图片读不出，没有发送", lost))
		return
	}
	payload := ""
	if len(texts) > 0 {
		payload = composePayload(texts, tmpl, mode, a.store.Settings().JoinStyle)
		if final != "" { // 预检里手动编辑过：发送编辑后的最终文本（同 Tauri draft.finalText）
			payload, texts = final, []string{final}
		}
	}
	steps := deliverySteps(notes, payload, imgs, tmpl == "" && final == "" && mode == "plain")
	again := &sendRetry{notes: notes, sigs: a.noteSigs(notes), enter: enter, tmpl: tmpl, mode: mode, png: override, ph: ph, final: final, keep: keepOv,
		redact: redactions, finds: a.out.findings, pf: pf, target: target, started: a.targetStarted, window: a.deliveryWindow(), profile: r.Profile, rules: a.scanRules()}
	if !rehearsal && a.holdForAsk(again, picked, queued) {
		return
	}
	hid := !a.pinned && !keep && !rehearsal
	solo := a.fanout == nil // 多目标发送失败由 finishFanout 汇总，不在中途唤回面板
	if hid {
		a.hidePanelNow()
	} else {
		a.yieldPanelFocus()
	}
	profile := profileName(r.Profile)
	if a.fanout != nil {
		a.fanout.delivering = true
	}
	out := a.outcomeStarted()
	out.how = a.sentHow(notes, picked, tmpl, pf)
	onClip := func(result string) {
		a.panelUpdate(func() { a.outcomeClipboard(out, result) })
		if result == "restoreFailed" {
			a.panelUpdate(func() { a.showHUD("warn", tr("原剪贴板未能还原，请检查剪贴板内容")) })
		} else if result == "skippedUserChanged" { // 发送期间用户复制了新内容：保留新的，原剪贴板回不来了，要告诉用户
			a.panelUpdate(func() { a.showHUD("info", tr("发送期间你复制了新内容，原剪贴板没有还原")) })
		}
	}
	a.beginBand(ids)
	a.deliverBusy = true
	count, image := 0, 0
	band := a.band
	opt := core.Options{
		Enter: enter, Firewall: !a.scanRules().Off, StartedMs: a.targetStarted,
		OnClipboard: onClip, Trace: diag.Push, ExpectCaret: a.caretApps[target.BundleID],
		WindowID: a.deliveryWindow(), OnStep: func() {
			count++
			if len(imgs) > 1 && len(steps[count-1].PNG) != 0 {
				image++
				at := image
				a.panelUpdate(func() { a.imageProgress(band, at, len(imgs)) })
			}
		},
	}
	opt.StepGap = a.store.Settings().PasteStepFor(target.BundleID, len(imgs))
	if id, f := opt.WindowID, a.fuse; id != 0 {
		opt.Current = func() bool { return !f.done.Load() && f.curID.Load() == id }
	}
	opt.Unkey = a.unkeyForPaste
	go func() {
		check, err := core.DeliverWith(a.sys, target, core.Payload{Steps: steps}, opt)
		steps = steps[:count]
		diag.Push("发送: %d 条 → %s 方案=%s 格式=%s enter=%v check=%s err=%v", len(notes), target.BundleID, r.Profile.ID, mode, enter, check, err)
		a.panelUpdate(func() { // 无窗口的测试里排队，由 drainUpdates 执行（多目标发送要靠这段收尾接着发下一个）
			a.deliverBusy = false // 先放行：多目标发送在这段末尾接着发下一个

			a.noteCaret(target.BundleID, check)
			prev := a.out // 期间可能已开始准备下一次发送
			a.out = out
			var open []string // 发送前未完成的卡：发送后被标记完成的可从状态带撤销
			for _, id := range ids {
				if n, ok := a.store.Note(id); ok && !n.Done {
					open = append(open, id)
				}
			}
			d := a.finishDeliver(target, ids, texts, steps, redactions, ph, profile, check, err)
			var undo []string
			for _, id := range open {
				if n, ok := a.store.Note(id); ok && n.Done {
					undo = append(undo, id)
				}
			}
			if retryable(err, count) && !rehearsal && queued == nil {
				again.at = a.now()
				if solo {
					a.offerRetry(again)
				} else {
					a.fanout.retry = again
				}
			}
			a.settleBand(err != nil, d.Status == "sent" && !d.Unconfirmed, enter && err == nil, undo)
			if d.Unconfirmed && queued != nil && a.hudAct != nil { // 用户核对过说贴上了，也从待发里去掉
				said := a.hudAct
				a.hudAct = func() { said(); a.outboxSent(queued) }
			}
			if d.Status == "sent" {
				if !d.Unconfirmed && !rehearsal {
					a.outboxSent(queued)
				}
				a.afterDelivered(ids, rehearsal)
				if !rehearsal {
					a.tasksSent(ids)
				}
			}
			a.out = prev
			a.fanoutDelivered(d)                            // 多目标发送：接着发下一个
			if err != nil && hid && solo && a.fuse == nil { // 普通模式唤回隐藏的面板；融合保留窄栏与失败提示
				diag.Push("发送: 失败，面板已唤回")
				a.revealPanel(false)
			}
		})
	}()
}

// finishDeliver：投递结束后（主线程）记历史与「最近发送」、标记已发送、出 HUD。
func (a *app) finishDeliver(target macos.FrontApp, ids, texts []string, steps []core.Step, redactions int, ph sendRedaction, profile string, check core.Check, err error) store.Delivery {
	d := store.Delivery{TargetName: target.Name, TargetBundle: target.BundleID, Status: "sent", SourceIDs: ids,
		TextChars: utf8.RuneCountInString(sendText(texts)), Profile: profile, DeliveryHow: a.out.how}
	for _, step := range steps {
		if len(step.PNG) > 0 {
			d.ImageCount++
		}
	}
	d.Redactions = redactions
	if a.fanout != nil && a.fanout.delivering {
		d.Fanout = a.fanout.id
	}
	if err != nil {
		d.Status, d.Err = "failed", err.Error()
	} else if d.ImageCount > 0 || check == core.CheckUnchanged || check == core.CheckNoCaret ||
		(target.BundleID == macos.ClaudeDesktop && check != core.CheckVerified) {
		// 输入框文字变化也不能证明附件已收齐。Claude 文本同样需要明确的核验结果。没光标、没变化：多半没贴进去，不标完成
		d.Status, d.Unconfirmed = "unconfirmed", true
	}
	d.ID = a.out.id
	d = a.store.AddDelivery(d)
	a.outcomeFinal(d, err)
	if err != nil {
		a.showHUD("warn", errText(err))
		return d
	}
	a.pfStash = pfStash{}
	a.rememberRedactionMap(d.ID, ph) // 未确认的也记：核对后标完成，之后的回复还要能恢复占位符
	if d.Status == "sent" {
		a.rowsPush()
		_ = a.store.MarkSent(ids, time.Now())
	}
	switch {
	case d.ImageCount > 0:
		a.showHUD("warn", trn("已尝试粘贴 %d 张图片，请核对", d.ImageCount))
	case check == core.CheckNoCaret:
		a.showHUD("warn", fmt.Sprintf(tr("%s 里没有光标，内容可能没粘贴进去"), target.Name))
	case check == core.CheckUnchanged:
		a.showHUD("warn", tr("已粘贴，但输入框没变化，请看一眼"))
	case d.Status == "unconfirmed":
		a.showHUD("warn", fmt.Sprintf(tr("已尝试粘贴，请核对 %s 的输入框"), target.Name))
	default:
		msg := fmt.Sprintf(tr("已发送 %d 条到 %s"), len(ids), target.Name)
		if !a.dropUsedSecrets(ids, "sent", msg) {
			a.showHUD("sent", msg)
		}
	}
	if d.Status == "unconfirmed" && a.fanout == nil {
		a.hudOfferAction(a.confirmLabel(ids), "check", func() { a.confirmDelivered(d.ID) })
	}
	return d
}

// confirmLabel：「已贴上，标完成」；这次发的都不会被标完成时（剪贴、常用卡、任务）只写「已贴上」。
func (a *app) confirmLabel(ids []string) string {
	for _, id := range ids {
		if n, ok := a.store.Note(id); ok && !n.Done && !n.Kept && n.Section != store.SectionClipboard {
			return tr("已贴上，标完成")
		}
	}
	return tr("已贴上")
}

// confirmDelivered：用户核对过确实贴上了。记录改为已发送、卡片标完成，之后可以选回复；可撤销。
func (a *app) confirmDelivered(id string) {
	d, ok := a.store.SetDeliveryConfirmed(id, true)
	if !ok {
		return
	}
	var open []string
	for _, n := range d.SourceIDs {
		if x, ok := a.store.Note(n); ok && !x.Done {
			open = append(open, n)
		}
	}
	_ = a.store.MarkSent(d.SourceIDs, d.At)
	o := a.onboarding()
	rehearsal := len(d.SourceIDs) == 1 && o.RehearsalStatus == store.RehearsalActive && o.RehearsalNoteID != nil && *o.RehearsalNoteID == d.SourceIDs[0]
	a.afterDelivered(d.SourceIDs, rehearsal)
	if !rehearsal {
		a.tasksSent(d.SourceIDs)
	}
	a.reload()
	msg := fmt.Sprintf(tr("已发送 %d 条到 %s"), len(d.SourceIDs), d.TargetName)
	if a.dropUsedSecrets(d.SourceIDs, "ok", msg) {
		return
	}
	a.showHUDUndo("ok", msg, func() {
		a.store.SetDeliveryConfirmed(id, false)
		for _, n := range open {
			_ = a.store.SetDone(n, false)
		}
		a.reload()
	})
}

func (a *app) sendSelected() {
	a.sendFromList(a.chosenNotes()) // 详情窗开着且全是剪贴卡：进卡片而非外发（同 Tauri）
}

// outputMode：本次覆盖优先，否则用发送方案的输出格式。
func (a *app) outputMode(p store.TargetProfile) string {
	if a.sendMode != "" {
		return a.sendMode
	}
	return p.OutputMode()
}

// sendWithMode：仅本次换输出格式发送（同 Tauri sendCheckedToChat(undefined, {format, markdownMode})），不改卡片与方案。
func (a *app) sendWithMode(notes []store.Note, mode string) {
	a.sendMode = mode
	a.send(notes)
	if len(a.pending) == 0 && len(a.enterAsk) == 0 {
		a.sendMode = "" // 已直接投递（deliver 同步读走了格式）或没发出去；挂起中的发送保留到确认 / 取消
	}
}

// outputModeItems：「输出格式」三项（✓ 标当前生效的格式）。
func (a *app) outputModeItems(m *ui.Menu, notes func() []store.Note) {
	r, _ := a.resolution()
	cur := a.outputMode(r.Profile)
	m.Item(tr("输出格式")).Disabled(true)
	for _, o := range []struct{ mode, label, tip string }{
		{"plain", "原文（保留 Markdown）", ""},
		{"strip-markdown", "去 Markdown 后发送", "去除标题、粗体、链接括号等；仅影响本次发送，不修改卡片"},
		{"code", "代码块 ```", "包裹为 Markdown 代码块，单条会带上检测到的语言"},
	} {
		label := tr(o.label)
		if o.mode == cur {
			label += " ✓"
		}
		if m.Item(label).Disabled(a.target.PID == 0).Chosen() {
			a.sendWithMode(notes(), o.mode)
		}
	}
}

// sendQueue 发送当前分组全部未完成项（同 ⌘⏎ 从上到下）。
func (a *app) sendQueue() {
	var pending []store.Note
	for _, n := range a.notes {
		if n.Kind != "image" {
			pending = append(pending, n)
		}
	}
	a.send(pending)
}

// reorder 是 ListState.Reorder 回调：把 rows 移到 to（仅无搜索时可排序）。
func (a *app) reorder(rows []int, to int) {
	if a.query != "" {
		return
	}
	moving := map[int]bool{}
	for _, r := range rows {
		moving[r] = true
	}
	var rest, picked []store.Note
	insert := 0
	for i, n := range a.notes {
		if moving[i] {
			picked = append(picked, n)
			continue
		}
		if i < to {
			insert++
		}
		rest = append(rest, n)
	}
	order := slices.Concat(rest[:insert], picked, rest[insert:], a.done)
	ids := make([]string, len(order))
	for i, n := range order {
		ids[i] = n.ID
	}
	_ = a.store.Reorder(a.section, ids)
	a.selected = insert
}

// ---- 剪贴板监听 ----

func (a *app) watchClipboard() {
	w := &core.ClipWatcher{
		Sys:      a.sys,
		Excluded: func() []string { return a.store.Settings().ClipExcludedApps }, // 剪贴忽略名单（与捕获排除分开，同 Tauri clipExcludedApps）
		Enabled: func() bool {
			st := a.store.Settings()
			return st.ClipboardWatch && !a.now().Before(st.ClipPauseUntil) && a.store.Held() == nil // 暂停到点自动恢复；只读时不收（存不进去）
		},
		Ignore: func() (bool, bool) {
			st := a.store.Settings()
			return !st.ClipKeepConcealed, !st.ClipKeepTransient
		},
	}
	go func() {
		for range time.Tick(core.ClipPoll) {
			ev, ok := w.Tick()
			if !ok || ev.Source.PID == a.sys.SelfPID() {
				continue
			}
			if len(ev.Files) > 0 { // 另起协程：首次读「桌面」「文稿」要等用户答系统授权框，不能停住监听
				go a.addClipFiles(ev)
				continue
			}
			if _, err := a.addClip(ev); err != nil {
				diag.Push("剪贴板: 入库失败 %v", err)
			}
		}
	}()
}

// richBlocks：富文本 HTML → 本地化后的图文块（同 Tauri materializeRichCapture）。图全失败返回 nil（按纯文本存）。
func (a *app) richBlocks(plain, html, sourceURL string) ([]store.ContentBlock, int) {
	r := core.ParseRichHTML(plain, html, sourceURL)
	if len(r.Sources) == 0 {
		return nil, r.Omitted
	}
	blocks, lost := core.LocalizeRich(r, sourceURL, a.store.SaveImage)
	lost += r.Omitted
	if r.Omitted > 0 {
		diag.Push("富图片: 解析丢弃 %s", strings.Join(r.OmittedSchemes, ","))
	}
	if len(store.ImageBlocks(blocks)) == 0 {
		return nil, lost
	}
	return blocks, lost
}

// addClip：外部复制入剪贴页——文字、整段链接（link 卡）或图片（存媒体库）。
func (a *app) addClip(ev core.ClipEvent) (store.Note, error) {
	n := store.Note{Section: store.SectionClipboard, Text: ev.Text, Title: ev.Title, SourceApp: ev.Source.Name, BundleID: ev.Source.BundleID}
	if !ev.Link { // 链接本身就是地址，不另记出处（A1）
		n.SourceURL, n.SourceTitle = clipSourceOf(a.sys, ev.Source, ev.URL)
	}
	if a.collectClip(ev, collectSource(ev.Source.Name, n.SourceURL, n.SourceTitle)) { // 采集中：并进采集卡，不另成一条（A3）
		return store.Note{}, nil
	}
	switch {
	case ev.PNG != nil:
		name, err := a.store.SaveImage(ev.PNG)
		if err != nil {
			return n, err
		}
		n.Kind, n.ImageFile, n.ImageW, n.ImageH = "image", name, ev.W, ev.H
		n.Text = fmt.Sprintf(tr("图片 %d×%d"), ev.W, ev.H)
		diag.Push("剪贴板: 收图片 %d×%d 来自 %s", ev.W, ev.H, ev.Source.Name)
	case ev.Link:
		n.Kind, n.URL = "link", strings.TrimSpace(ev.Text)
		n.Text = n.URL
		diag.Push("剪贴板: 收链接 来自 %s", ev.Source.Name)
	case ev.HTML != "": // 同 Tauri materializeRichCapture：图文复制的图片本地化成内容块，文字与图片在一张剪贴卡里
		blocks, lost := a.richBlocks(ev.Text, ev.HTML, ev.URL)
		if blocks != nil {
			n.Blocks, n.Text, n.HTML = blocks, store.TextFromBlocks(blocks), ev.HTML
		}
		diag.Push("剪贴板: 收图文 %d 字符 %d 图（失败 %d）来自 %s", len([]rune(n.Text)), len(store.ImageBlocks(blocks)), lost, ev.Source.Name)
		if lost > 0 {
			a.onMain(func() {
				a.showHUD("warn", trn("已保存可读取内容，%d 张图片未能保存", lost))
			})
		}
	default:
		diag.Push("剪贴板: 收文本 %d 字符 来自 %s", len([]rune(ev.Text)), ev.Source.Name)
	}
	a.rowsPush()
	added, dup, err := a.store.Add(n)
	now := a.now()
	if err == nil && dup { // 重复复制：刷新时间与来源，排到历史最新（同 Tauri）
		_ = a.store.BumpClip(added.ID, now, ev.Source.Name, ev.Source.BundleID, n.SourceURL, n.SourceTitle)
	}
	// 连续复制两次自动置顶（同 Tauri clipDoubleCopyKeep：10 秒内复制两次同一内容）。
	// 含密钥的不自动置顶：置顶的不按短保留删，点两下复制钮不该让密钥永久留下
	a.lastClipMu.Lock()
	again := a.lastClipID == added.ID && now.Sub(a.lastClipAt) <= 10*time.Second
	a.lastClipID, a.lastClipAt = added.ID, now
	a.lastClipMu.Unlock()
	if err == nil && dup && again && !a.store.Settings().ClipDoubleCopyOff && !added.Kept && !heldSecret(added, a.scanRules()) {
		_ = a.store.SetKept(added.ID, true)
		added.Kept = true
		diag.Push("剪贴板: 连续复制两次，已置顶")
		a.onMain(func() {
			a.showHUDUndo("ok", trAs("已置顶 · 10 秒内复制了两次", "Pinned · copied twice within 10s"), func() { _ = a.store.SetKept(added.ID, false) })
		})
	}
	return added, err
}

// ---- 键盘监听 ----

func (a *app) startTap() {
	d := detector.New()
	var prev uint64
	seen := false
	macos.WatchMenuTracking()
	macos.KeepMenusOffSeams()
	err := macos.StartKeyTap(func(ev macos.KeyEvent) {
		if ev.Synthetic {
			return
		}
		if !seen { // 事件心跳：缺「输入监控」时 tap 能建但事件被静默扣留
			seen = true
			a.tapReceiving.Store(true)
			diag.Push("键盘事件流已到达（输入监控正常）")
		}
		st := a.store.Settings()
		d.ReleaseGap = time.Duration(max(st.TriggerGapMs, 150)) * time.Millisecond
		target, others := modifierFlags(st.TriggerModifier)
		var in detector.Event
		switch ev.Type {
		case macos.EventKeyDown:
			a.shotKeyOverMenu(ev)
			if ev.Keycode == 53 { // 键盘焦点在被拖动或被截屏的应用上。
				a.dropEsc.Add(1)
				if a.longEsc() {
					diag.Push("长截屏: Esc 取消")
				}
			}
			in = detector.Event{Kind: detector.Other}
		case macos.EventFlagsChanged:
			now, was := ev.Flags&target != 0, prev&target != 0
			prev = ev.Flags
			switch {
			case now && !was:
				in = detector.Event{Kind: detector.TargetDown, At: time.Now(), OtherMods: ev.Flags&others != 0}
			case !now && was:
				in = detector.Event{Kind: detector.TargetUp, At: time.Now()}
			default:
				in = detector.Event{Kind: detector.Other}
			}
		default:
			return
		}
		out := d.Feed(in)
		if ev.Type == macos.EventFlagsChanged {
			a.warmHotkey(st, ev.Flags&symMods, in.Kind == detector.TargetUp && d.Tapped())
		}
		switch {
		case out.Triggered:
			diag.Push("双击触发")
			a.onTrigger()
		case out.Rejected != "":
			diag.Push("双击未触发: %s (%dms)", out.Rejected, out.Ms)
		}
	})
	if err != nil {
		a.tapErr = err.Error()
		diag.Push("键盘监听失败: %v", err)
		return
	}
	a.tapErr, a.tapStarted = "", time.Now()
	diag.Push("键盘监听已建立")
}

func modifierFlags(name string) (target, others uint64) {
	all := macos.FlagShift | macos.FlagControl | macos.FlagOption | macos.FlagCommand
	switch name {
	case "control":
		target = macos.FlagControl
	case "option":
		target = macos.FlagOption
	default:
		target = macos.FlagShift
	}
	return target, all &^ target
}

func (a *app) now() time.Time { return a.clock() }

// deliverySteps 同 Tauri orderedSourceSegments：单张图文穿插的卡、正文未经模板 / 格式 / 预检改写时按块顺序交错粘贴；
// 其余情况文字整段在前、图片按顺序在后（同 Tauri 无 segments 时的旧顺序）。只在块投影与正文一致时交错，
// 防止把预检替换 / 词典化名之前的原文从块里发出去。
func deliverySteps(notes []store.Note, payload string, imgs [][]byte, plain bool) []core.Step {
	if len(notes) == 1 && plain && len(imgs) > 0 {
		n := notes[0]
		if store.HasMixedContent(n.Blocks) && store.TextFromBlocks(n.Blocks) == n.Text && n.Text == payload {
			var out []core.Step
			k := 0
			for _, b := range n.Blocks {
				switch {
				case b.Type == "image" && k < len(imgs):
					out = append(out, core.Step{PNG: imgs[k]})
					k++
				case b.Type != "image" && strings.TrimSpace(b.Text) != "":
					out = append(out, core.Step{Text: b.Text})
				}
			}
			for ; k < len(imgs); k++ {
				out = append(out, core.Step{PNG: imgs[k]})
			}
			return out
		}
	}
	var out []core.Step
	if strings.TrimSpace(payload) != "" {
		out = append(out, core.Step{Text: payload})
	}
	for _, p := range imgs {
		out = append(out, core.Step{PNG: p})
	}
	return out
}

// composePayload：发送正文 = 多条编号列表 → 套提示词模板 → 按方案输出格式加工。
func composePayload(texts []string, tmpl, mode, join string) string {
	content := joinTexts(texts, join)
	if tmpl != "" {
		content = store.ApplyPromptTemplate(tmpl, content)
	}
	return store.FormatForDelivery(content, mode)
}

// checkSend：「检查后发送…」——无论有无敏感项都先在面板里展示将要发送的内容，确认后再发。
func (a *app) checkSend(notes []store.Note) {
	a.forceCheck = true
	a.send(notes)
	a.forceCheck = false
}

// exportNotes：「导出笔记包…」——系统保存面板选位置，写 zip（notes.md + media/）。
func (a *app) exportNotes(notes []store.Note) {
	md, media, err := store.BuildNotesExport(notes, a.store.Sections(), a.now())
	if err != nil {
		a.showHUD("warn", errText(err))
		return
	}
	name := tr("Toskr-笔记-") + a.now().Format("2006-01-02")
	if len(notes) > 1 {
		name += fmt.Sprintf(tr("-%d条"), len(notes))
	}
	go func() {
		home, _ := os.UserHomeDir()
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{Title: tr("导出笔记包"), DefaultPath: filepath.Join(home, "Desktop", name+".zip"),
			CreateDirectories: true, Filters: []mygo.FileFilter{{Name: tr("Toskr Markdown 笔记包"), Extensions: []string{"zip"}}}})
		if err != nil || path == "" {
			return
		}
		err = a.store.WriteNotesBundle(path, md, media)
		a.panel.Update(func() {
			switch {
			case err != nil:
				a.showHUD("warn", fmt.Sprintf(tr("导出失败：%s"), errText(err)))
			case len(notes) == 1:
				msg := tr("笔记包已导出")
				if len(media) > 0 {
					msg += trn("（含 %d 张图）", len(media))
				}
				a.showHUD("ok", msg)
			default:
				msg := trn("已导出 %d 条笔记", len(notes))
				if len(media) > 0 {
					msg += trn("、%d 张图", len(media))
				}
				a.showHUD("ok", msg)
			}
		})
	}()
}

// clipRunes 截到 n 个字符（保留换行），超出加省略号。
func clipRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}

// rangeSelect：⇧点击把锚点到这张卡之间全部勾选（并入已有勾选，同 Tauri / Finder）；没有锚点返回 false 按普通点击处理。
func (a *app) rangeSelect(id string) bool {
	from, ok1 := a.noteIdx[a.anchorID]
	to, ok2 := a.noteIdx[id]
	if a.anchorID == "" || a.anchorID == id || !ok1 || !ok2 {
		return false
	}
	a.chooseRun(a.notes[min(from, to) : max(from, to)+1])
	a.selected, a.focusList, a.kbFocus = to, true, false
	return true
}

// searchSecrets：秘文按密钥名 / 来源应用过滤（同 Tauri matchSecretNote；密文本身不参与匹配）。
func searchSecrets(list []store.Secret, q string) []store.Secret {
	q = strings.ToLower(strings.TrimSpace(q))
	if q == "" {
		return list
	}
	return slices.DeleteFunc(list, func(x store.Secret) bool {
		return !strings.Contains(strings.ToLower(x.KeyLabel), q) && !strings.Contains(strings.ToLower(x.SourceApp), q)
	})
}

// unkeyForPaste（投递协程调用）：目标已到前台、粘贴之前，看 Toskr 自己的窗口是否还拿着键盘，每次发送记一行。
// 面板不激活应用，目标本来就在前台时激活它不会把键盘从 Toskr 的面板拿走；融合开着时面板一藏，AppKit 还会把键盘
// 转给外框、底板（keyback.go），⌘V 落进 Toskr（用户 2026-12-15：融合中发给推推总失败，不融合时同样操作能核对成功）。
// 只在融合开着时交还：取消激活，150ms 后仍在 Toskr 就把那扇窗藏一下再显示。不融合时只记录，行为不变。
func (a *app) unkeyForPaste() {
	main := func(fn func()) {
		done := make(chan struct{})
		a.onMain(func() { defer close(done); fn() })
		select {
		case <-done:
		case <-time.After(300 * time.Millisecond):
		}
	}
	type state struct {
		held          string
		fused, handed bool
	}
	got := make(chan state, 1)
	main(func() {
		var s state
		s.held, _ = a.toskrKeyWindow()
		s.fused = a.fuse != nil
		if s.held != "" && s.fused {
			a.yieldUntil = time.Now().Add(600 * time.Millisecond)
			s.handed = handBackKey()
		}
		got <- s
	})
	var s state
	select {
	case s = <-got:
	default: // 主线程忙、没等到：按键盘不在 Toskr 上处理，迟到的结果不看
	}
	switch {
	case s.held == "":
		diag.Push("发送: 粘贴前键盘不在 Toskr 上")
		return
	case !s.fused:
		diag.Push("发送: 粘贴前键盘在 Toskr 的%s上（未融合，不处理）", s.held)
		return
	}
	time.Sleep(150 * time.Millisecond)
	main(func() {
		still, w := a.toskrKeyWindow()
		if still != "" {
			a.yieldUntil = time.Now().Add(600 * time.Millisecond)
			a.unkeyHide(w)
		}
		after, _ := a.toskrKeyWindow()
		diag.Push("发送: 粘贴前键盘在 Toskr 的%s上，取消激活=%v，150ms 后在%s，藏一下后在%s", s.held, s.handed,
			cmp.Or(still, "目标应用"), cmp.Or(after, "目标应用"))
	})
}

// unkeyHide：把拿着键盘的那扇 Toskr 窗口藏一下再不取焦点地显示。外框、底板同 fuseYieldAll 一起藏，只藏一个键盘会转给另一个。
func (a *app) unkeyHide(w *mygo.Window) {
	f := a.fuse
	if f == nil || (w != f.win && w != f.mat) {
		w.Hide()
		w.ShowInactive()
		return
	}
	mat := f.mat != nil && f.mat.IsVisible()
	if mat {
		f.mat.Hide()
	}
	f.win.Hide()
	if a.panel != nil && a.panel.IsFocused() {
		a.panel.Hide()
		a.panel.ShowInactive()
	}
	if mat {
		fuseSetMat(f, f.matAnchor())
	}
	f.win.ShowInactive()
	f.z = 0
}
