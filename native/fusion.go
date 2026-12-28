package main

import (
	"errors"
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 融合布局：把别的应用的真实窗口摆进一个外框的舞台上，主面板收成外框右缘的侧脊，悬停时展开。
// 外框是另开的透明窗口（舞台开洞，鼠标穿过去落到应用窗口上）；应用窗口仍归它自己的应用，分离或退出融合时放回原位。
// 几何见 fusion_layout.go，窗口调用与放回原位见 fusion_dock.go，画面见 fusion_view.go，拖进来见 fusion_drag.go。
//
// 可以摆进好几个窗口：它们叠在舞台的同一个位置，最上面那个是「当前窗口」，轨道上点图标换（⌘Tab 换过去也认）。
// 融合是一个整体，右键图标可移除单个窗口：拖当前窗口的标题栏（或缩放它），外框先淡出、侧脊藏起，
// 松手停稳后外框在它的新位置合拢，其余窗口跟过去。不一帧一帧追——外框压在窗口上面，慢半拍就盖住窗口的一条边。
//
// 自下而上：其余停靠的窗口 → 底板（和外框同色，盖住它们和桌面）→ 当前窗口或并排两窗 → 外框（高一层，盖住窗口的影子）→ 面板（浮动层）。

// fusion 是融合开着时的状态（a.fuse）。
type fusion struct {
	missing   []fuseMissingMember // 恢复时暂缺的窗口
	named     string              // 对应的命名组合（从它打开或存为它时记下，fusion_named.go）：菜单里打勾、再存时预填名字
	host      fuseHost
	win       *mygo.Window      // 外框窗口（无头测试里没有）
	mat       *mygo.Window      // 底板：垫在当前窗口正下方的一块，和外框同色
	panelKey  func() bool       // 侧栏此刻是否拿着键盘（无头测试里为空）
	yieldAll  func()            // 外框、底板、侧栏一起交还键盘（原做法，会闪一帧；取消激活没交还成功时退回它）
	frame     mygo.Rectangle    // 外框在屏幕上的位置（外框没有标题栏，内容区等于窗口）
	zoomed    mygo.Rectangle    // 应用实际接受的最大化外框，手动改变外框后不再沿用旧位置
	unzoom    mygo.Rectangle    // 双击抓手前的位置和大小
	castFrom  mygo.Rectangle    // 当前窗口开始自己动（fuseCastOff）时外框在哪，拖着走的从拖之前算：应用把窗口最大化后还原回这里
	slots     []*fuseSlot       // 停靠的窗口，按轨道上的顺序
	ahead     *[]macos.StackWin // 后台替这一拍查好的窗口列表（fuseSupervise），用完就清
	reading   bool              // 后台正在查
	stale     int               // 连续几次查回来时融合已经变了
	stack     []macos.StackWin  // 最近一拍屏上的窗口（自顶向下）：deliveryWindow 按它看目标应用最上面是哪扇
	cur       *fuseSlot         // 现在在舞台最上面的那个
	want      *fuseSlot         // 刚请到最上面、窗口服务器还没照办的那个：这一小段里不按叠放顺序改当前窗口
	cover     bool              // 洞里盖着一层外框的颜色（轨道上换应用的转场）；want 一清就撤
	photo     *fusePhoto        // 洞上盖着的截图过渡（并排开场摆好后撤；fusion_photo.go）
	veilAt    time.Time         // 几扇窗一起换位置时盖上盖板的时刻（fuseVeilHold；零 = 是换窗口的盖板）
	wantAt    time.Time
	pickID    atomic.Uint32 // 主动选中的窗口，切换桌面时 curID 暂为 0，仍要防止旧的置前操作生效
	frameID   uint32        // 外框的窗口号（无头测试里可以是假窗口的号；0 = 不看它在不在屏上）
	matID     uint32        // 底板的窗口号（同上）
	stage     macos.Rect    // 舞台（外框的洞）在屏幕上的位置：左上角始终跟着当前窗口
	seen      macos.Rect    // 上一拍看到当前窗口在哪
	nudgeAt   macos.Rect    // 上一拍看到外框窗口在哪（fuseFrameNudge）
	seenID    uint32        // seen 是哪个窗口的：换了当前窗口后的第一眼不当成它动了
	still     int           // 当前窗口连续几拍没动
	loose     bool          // 当前窗口动过、还没按停稳后的样子收拾（外框挪过去、大小对不上时重新围一次）
	adrift    bool          // 当前窗口在改大小 / 被应用自己挪：外框淡出、侧脊藏起，停稳后在它的新位置合拢
	drift     fuseWander    // 没人碰、窗口自己偏开了：先等它回来（fuseDriftTick）
	tow       fuseTowState  // 当前窗口被按着鼠标拖着走（大小没变）：外框、底板、侧脊跟着平移，不淡出（fuseTowStep）
	resize    *fuseResize   // 外框主动缩放，直到最后一次窗口调整返回
	dividerAt int           // 按下的是第几条并排分隔线（fuseDividerInput 记下，开始拖分隔线时用）
	grip      *fuseSlot     // 正按着笔记窗左上角的把手拖（fusion_stash.go）
	stashHot  bool          // 拖着把手、光标在右侧侧脊上：松手就暂存
	lift      *fuseSplit    // 拖着单独一扇笔记的把手：只这一扇的拖动状态（替身、落点），不挂在 f.split 上（fusion_stash.go）
	fly       *fuseFly      // 笔记收回侧脊 / 放回舞台时飞的那张图（fusion_fly.go）
	stash     []*fuseSlot   // 暂存的笔记窗：从舞台拿下来、窗口藏着，右侧侧脊上一格一条，点它放回舞台
	pages     []*fuseSplit  // 收起的并排（切到并排外的窗口时收成一页，左栏上一格叠放图标，fusion_page.go）
	aligning  bool          // 其余窗口正在跟随舞台
	matLag    bool          // 合拢时底板先留在原处盖着其余窗口，等它们挪到新舞台再过去
	strays    bool          // 其余窗口还没摆到现在的舞台上（舞台挪过、改过大小）
	askedAt   time.Time     // 上一次由我们改当前窗口大小的时刻：这之后一小段里它不照办就不再催
	apart     int           // 连续几拍：前台既不是停靠的应用也不是 Toskr
	z         int           // 外框现在排在哪（fuseZ*）；0 = 还没排 / 要重排
	park      uint8         // 侧脊为什么藏着（fusePark*，可以同时有几个原因）；0 = 没藏
	parked    bool          // 侧脊藏起着（park != 0）
	shot      bool          // 截图期间藏起着（「截图时隐藏 Toskr」）
	spineOut  int           // 侧脊淡出后再藏窗口的那一次（fuseFadeSpine）；换了就作废
	railSet   string        // 左栏上一帧有哪些窗口（排好序的窗口号）：变了 = 有窗口加入或移走（fuseRailShift）
	railShift time.Time     // 上次有窗口加入或移走的时刻：这之后一小会儿左栏各格滑到新位置
	bye       []*fuseSlot   // 退出后淡出期间轨道照着画的窗口（fusion_bye.go）；nil = 没在淡出

	numberKey      func(int32, int, bool) bool
	cmdSince       time.Time
	showNumbers    bool
	railSort       sortDrag
	railDrag       *fuseRailDrag
	uses           int       // 换过几次当前窗口
	byHand         bool      // 正在处理用户的直接点选（fusePick）：窗口都收着时替他打开应用
	call           *fuseCall // 请应用重新打开了，等它把窗口拿出来（fusion_call.go）；nil = 没在等
	railScroll     ui.ScrollState
	railReveal     bool
	railKey        bool
	fill           fuseRailFill // 文字拖到左栏图标上（fusion_rail_fill.go）
	preview        *fusePreview
	overview       *fuseOverview
	overviewReturn bool
	overviewFade   time.Time
	overviewShut   time.Time      // 收起总览的时刻，外框重画第一帧时记一行用了多久（看界面线程有没有被卡住）后清零
	overviewGhost  *fuseOverview  // 刚收起、还在淡出的总览：只画不接输入，淡完撤掉（fuseOverviewView）
	placing        bool           // 后台正在摆并排的两扇窗（fusePlaceSplit、fuseSplitTick 归位）：定时检查先不看位置和最上面的窗口
	veilMeter      fuseFrameMeter // 换窗口时洞里遮罩淡入淡出的逐帧间隔（fuseFrameMeter）
	tour           *fuseTour      // 第一次进融合的走查卡（fusion_tour.go）；nil = 没在出
	enterOverview  time.Time      // 点融合按钮新进的融合：外框淡进来后先开窗口总览（fusion_entry_tip.go）；零值 = 不开
	bind           string         // 绑定的笔记分组（fusion_bind.go）；空 = 没绑
	split          *fuseSplit
	retrySplit     bool     // 上次并排没能恢复，保留记录供下次主动开启时重试
	retrySet       *fuseSet // 恢复时有窗口暂缺，供组合下次重试，成员顺序变化后失效
	tools          fuseTools
	slide          fusePanelSlide
	glassLogged    atomic.Bool // 展开的面板：系统玻璃是否生效记过一次（fusion_glass.go）
	groundOn       bool        // 上一帧画了面板底板，偏移是 groundDX
	groundDX       float32
	spineTip       fuseSpineTip
	spineFocus     string // 侧脊打开的入口，收回时还原面板内的焦点
	panelFocus     bool
	dropGuide      fuseDropGuide

	// 给后台的 fuseWatch 读
	curID   atomic.Uint32              // 当前窗口的窗口号
	mark    atomic.Pointer[fuseMark]   // 上一拍看到当前窗口在哪
	gone    atomic.Bool                // 外框已经淡出（adrift）：不用再盯
	grab    atomic.Bool                // 淡出是因为用户按着当前窗口拖边缩放：其余窗口和底板这才跟着走（fuseChase）
	onShelf atomic.Bool                // 按在台前调度左侧的缩略图上：这时窗口变大小是台前调度在把它放回台上，不是用户拖边
	others  atomic.Pointer[[]uint32]   // 其余停靠窗口的窗口号
	done    atomic.Bool                // 融合已结束
	towTo   atomic.Pointer[macos.Rect] // 拖着走时当前窗口最新的位置（fuseTowAsync 排到界面线程时读最新的）
	towBusy atomic.Bool                // 已经排了一步、界面线程还没走

	tintWait int  // 还有几拍给当前窗口取下一次色；0 = 没排
	sampling bool // 有一次取色还没回来
	sysDark  bool // 上一拍系统是不是深色外观
	// 并排换了宽度后停稳了几拍：到 fuseSettleTicks（应用按新宽度排好版）再取（tintDue）
	tintSettle int

	open        bool      // 侧脊已展开成面板
	menuAt      time.Time // 融合 ▾ 菜单打开 / 送达选择的时刻：菜单开着和关掉后片刻不收回侧脊（fuseMenuHeld）
	railMenu    bool      // 菜单是从左栏、侧脊打开的：点按可能让外框或面板拿了键盘，菜单关掉后要还（fuseRailMenuTick）
	groupWait   int       // 进入后数到 fuseGroupWait 再看台前调度编组（fuseGroupTick）
	groupDone   bool      // 这个融合已经看过要不要编组
	groupSeen   []uint32  // 上一拍不在当前组的成员；连着 fuseGroupSteady 拍不变才动手（groupSteady）
	groupSteady int
	groupPass   int       // 进入后已经替用户编了几轮（fuseGroupPasses）
	stageMgr    bool      // 见过台前调度左侧的缩略图：台前调度开着
	nudged      int       // 外框窗口不在 f.frame（被系统挪了），在同一处连着看到几拍（fuseFrameNudge）
	slid        int       // 外框和台上的窗口一起偏开了几拍（正在切桌面，sliding）
	armed       bool      // 展开后光标进过面板：之后移开才收回（快捷键唤出时光标可能不在面板上）
	hoverN      int       // 光标连续几拍停在侧脊上
	waitLeave   bool      // 收回、投递或缩放松手时光标还在入口上，等离开再允许展开
	awayAt      time.Time // 光标离开展开面板的时刻
	editing     bool      // 当前面板有文字输入焦点
	priorPick   []string  // 展开前已有的勾选，不当作本次正在多选

	prev      mygo.Rectangle // 进融合前面板的位置
	prevShown bool           // 进融合前面板是否显示着

	badges        map[int32]fuseBadge      // 各应用的 Dock 角标，按进程号（fusion_status.go）
	codexSlot     atomic.Pointer[fuseSlot] // 桌面任务没有窗口号，只有一个 Codex 成员时才能确定归属
	codexRun      bool
	agSlot        atomic.Pointer[fuseSlot] // Antigravity 同理：只有一个它的窗口时，自带代理的任务状态归这个窗口
	agRun         bool
	claudeWindows atomic.Pointer[[]fuseClaudeWindow] // 按窗口核对后台命令，后台只读快照
	agents        fuseAgents                         // 钩子报上来的各个会话（fusion_agent.go）
	bell          fuseBell                           // 正挂着的「AI 停下来等你」气泡（fusion_ping.go）
	awake         func()                             // 正占着不让电脑睡眠，调它放开（fusion_awake.go）
	sessPids      atomic.Pointer[[]int32]            // 各会话的进程号，给后台循环核对
	pids          atomic.Pointer[[]int32]            // 融合里各应用的进程号：后台看状态的循环读
	almaPid       atomic.Int32                       // 融合里 Alma 的进程号（没有为 0）：herdr 终端的会话归它

	frameLost      int       // 成员还在当前桌面，外框却连续缺席的拍数
	age            int       // 外框出现后过了几拍（数到 fuseFreshTicks 为止；没有真窗口时一开始就是它）
	mixFrom, mixTo fuseTints // 外框上一套 / 现在这一套颜色（fuseMix）
	mixGen         int       // 换过几次
	mixed          bool      // 画过第一帧了

	focus    *fuseFocus    // 焦点模式开着时的侧栏状态（fusion_focus.go）；nil = 没开
	viewMenu *fuseViewMenu // 左栏视图按钮悬停展开的「总览 | 焦点」（fusion_view_menu.go）

	fusePicker

	// 侧脊「现场」格点开的卡片浮层（fusion_scene_pop.go）；nil = 没开
	scenePop *fuseScenePop

	card     fusePageCard     // 侧脊旁的单页卡片（fusion_page_card.go）
	cardHit  []mygo.Rectangle // 面板窗口现在接鼠标的部分；nil = 整窗（fuseCardRegion）
	spineMid map[string]int   // 侧脊各格的中心，距侧脊上沿（按图标名）

	offwork    *fuseOffwork // 收工卡（fusion_offwork.go）；nil = 没开
	offworkAt  offworkSpot  // 侧脊「下班」格在哪；half 为 0 = 没有这一格
	offworkMin int          // 上次按哪一分钟画的倒计时
}

type fusePicker struct {
	cands    []fuseCand // 标题栏与轨道「+」菜单上次列到的可加入窗口
	candAt   time.Time  // 什么时候列的
	scouting bool       // 正在列
}

// fuseCand：可以加进融合的一个窗口。
type fuseCand struct {
	id         uint32
	app, title string
}

// fuseSlot 是融合框里的一个窗口：它是谁、原来在哪（fuseDock），和它的边缘色。
// 颜色按窗口记着：切换时直接用，不为切换另取图（每取一次图，系统的读屏标记要亮十几秒）。
type fuseSlot struct {
	fuseDock
	historyNumber int // 本次融合的执行记录编号，不沿用系统窗口号

	own         *fuseOwn // Toskr 自己的笔记详情窗（不是别的应用的窗口，fusion_own.go）
	draft       *fuseEditorDraft
	pausedRules map[string]fusePaused // 仅记本次主动暂停的规则及其最后可见范围

	group     string        // 用户为这个窗口指定的分类，空则自动识别
	swapped   fuseDock      // 从预览列表换进来时顶替的那扇：它关了就换回去（fuseSwapBack），ID 0 = 没有
	lost      int           // 连续几拍不在屏上
	seen      time.Time     // 最后一次确认窗口还在（外框不在当前桌面期间不更新）
	checking  bool          // 后台正在核对应用是否隐藏
	tabWait   int           // 刚不在屏上、像是切了标签页：等后台答复等了几拍（fusion_tabs.go）
	tabNext   uint32        // 它消失的同一拍在原处新露出来的窗口：它要是关掉了，这就是剩下的那页，0 = 没有
	used      int           // 第几次从当前窗口换走（fusion.uses），越大越近；0 = 没当过
	heir      uint32        // 它不在屏上时，已经问过是不是来接替它的那扇（fusion_heir.go）
	face      uint32        // 换过窗口号（切标签页、应用换了一扇）：左栏图标沿用的标识，0 = 就用窗口号
	absence   macos.Absence // 已核实的离开原因，与临时的跟随锁分开
	away      bool          // 全屏或暂时不在当前桌面，不跟随其他窗口移动
	returning bool          // 回来后停稳再恢复原舞台
	late      bool          // 融合开着时才加进来的（fuseJoin）：不在台前调度当前组时左栏图标旁主动提示一次怎么编进来
	groupHint time.Time     // 那次提示开始的时刻（零 = 还没提示过；fusion_view.go）

	claudeTasks, claudeMisses int // 后台命令数、连续未读到状态的次数
	claudeDetails             []macos.ClaudeTask
	claudeServices            int
	claudeBusy                bool // 窗口上看得到有项目或会话在跑（fuseClaudeBusy）
	claudeBusyMisses          int
	claudeDone, claudeSaw     bool // 项目做完了、用户还没看；它停下时用户正看着
	claudeDoneAt              time.Time
	ping                      fusePing  // 它停下来时提醒到哪一步（fusion_ping.go）
	heldAsk, heldAt           time.Time // 发送被哪一次等确认拦下、什么时候拦的（send_hold.go）

	tint   ui.Color      // 取到的边缘色（上沿的主色）：它在最上面时外框和侧脊的底色
	edge   [4][]fuseStop // 四条边沿途的颜色（fuseTints.edge）；都空 = 整个外框就是 tint
	tinted bool          // 取到过；没取到时按 Toskr 的浅 / 深色两档
	stale  bool          // 颜色可能过期了（系统换过深浅色、取的时候不在最上面）：轮到它在最上面时再取
	// 上次取色（不论取没取到）时窗口的宽、是不是在并排里：各边沿途的位置按这个宽算，并排换了宽度要按新宽度再取（tintDue）
	tintW     float64
	tintSplit bool

	room  mygo.Rectangle // 外框为它缩小之前的样子，空 = 没为它缩过（fusion_heir.go）
	prior fuseDock       // 应用收起了这扇、换出现在的窗口；现在的没了就退回它，没有是零值
	seat  *miniSeat      // 横排散开时它在哪：应用把窗口又拿出来就拼回去（fusion_seat.go），nil = 不用拼

	frost  *ui.Bitmap // 私密窗口糊掉的缩略图（fusion_shade_face.go）
	filled bool       // 拖文字填进去过、用户还没去看（fusion_rail_fill.go）：左栏图标左上角一支笔
}

const (
	fuseRestoreFile = "fusion-restore.json"

	fuseHoverTicks  = 2                       // 光标在侧脊上停满两拍（约 0.2 秒）才展开：路过不触发
	fuseHoverPad    = 4                       // 悬停判定比面板外扩一圈
	fuseHoverInset  = 8                       // 收着的侧脊靠舞台一侧这么宽不算悬停
	fuseLeaveGrace  = 300 * time.Millisecond  // 光标离开展开的面板多久收回
	fuseSettleTicks = 10                      // 摆好后这么多拍再取一次色：换了大小，应用可能重新排了版
	fuseSwitchTicks = 5                       // 换到一个颜色过期的窗口后这么多拍取色
	fuseStillTicks  = 3                       // 窗口这么多拍没动、鼠标也松开了：算停稳，大小对不上的话外框重新围一次
	fuseAskGrace    = 1500 * time.Millisecond // 我们改过窗口大小之后这么久内它不照办：是应用不肯（最小尺寸、固定大小），不再催
	fuseWantGrace   = 800 * time.Millisecond  // 请一个窗口到最上面后等这么久：过了还没上来就按实际的叠放认
	fuseChaseEvery  = 12 * time.Millisecond   // 按着鼠标键时 fuseWatch 多久看一次当前窗口动没动（一动外框就淡出）
	fuseChaseIdle   = 40 * time.Millisecond   // 没按鼠标键时多久看一眼鼠标键
	fuseLostTicks   = 5                       // 窗口不在屏上这么多拍后核对是否关闭或隐藏
	fuseApartTicks  = 3                       // 前台是第三个应用这么多拍：侧脊让开
	fuseMaxSlots    = 16                      // 最多摆进几个窗口（左栏可滚动；叠着的窗口不至于太多；⌘1–9 只到前 9 项）
	fuseVeilLead    = 60 * time.Millisecond   // 轨道上换应用：盖板先淡入这么久，再把新窗口叫到最上面
	fuseRaiseEvery  = 15 * time.Millisecond   // 叫新窗口上来后多久看一次它到没到（到了就撤盖板，不等下一拍）
	fuseRaiseTries  = 10
	fuseVeilEndMax  = 800 * time.Millisecond  // 结束并排、恢复一页、等分时盖板最多盖这么久：应用迟迟不答复也露出来
	fuseFreshTicks  = 2                       // 外框出现后第几拍开始淡进来
	fuseCandMax     = 12                      // 「+」的菜单里最多列几个窗口
	fuseCandEvery   = 1500 * time.Millisecond // 光标在轨道上时最多这么久重列一次
	fuseCandFresh   = 10 * time.Second        // 列到的结果这么久内菜单直接用；更旧的不用
)

// 外框与当前窗口的前后。窗口排在外框上面时，它的影子落在外框上（实测边缘暗 76–82 个色阶），颜色取得再准也是一圈黑边；
// 外框排在上面，影子被外框自己的边盖住。而用户每点一下应用，系统就把那个窗口提到同层最前——所以平时外框比普通窗口高一层。
const (
	fuseZLift  = iota + 1 // 比普通窗口高一层：停靠的窗口怎么点都排不到它上面
	fuseZAbove            // 普通层，紧贴在当前窗口上面：有别的窗口压在外框的边上时用，不挡它
)

// 侧脊藏起的原因。
const (
	fuseParkAway   uint8 = 1 << iota // 前台是第三个应用
	fuseParkSpace                    // 换了桌面 / 别的应用进了全屏：外框不在屏上
	fuseParkAdrift                   // 当前窗口在动，外框淡出着
	fuseParkOff                      // 侧脊的槽位不在任何一块屏上（融合被拖到了屏幕边缘之外）
	fuseParkDrag                     // 拖外部窗口时，置顶侧脊让开，落点画在外框上
)

var fuseParkNames = [...]string{"前台是别的应用", "外框不在当前桌面", "窗口在动", "槽位不在屏上", "拖入外部窗口"}

// hidesSpine：侧脊此刻要不要藏起。前台是第三个应用时只暂停融合（区域提醒、取色、预览），侧脊留在外框旁，
// 悬停 / 点击照常展开，发送目标仍是前台那个应用（用户 2026-12-15：点融合外的软件侧脊就消失，点不到也划不出，只能点回融合里的软件，发送对象跟着变了）。
func (f *fusion) hidesSpine() bool { return f.park&^fuseParkAway != 0 }

// fuseMark：上一拍看到窗口 id 在 r。
type fuseMark struct {
	id uint32
	r  macos.Rect
}

// see：记下这一拍看到当前窗口在 r（也交给后台的 fuseWatch）。
func (f *fusion) see(r macos.Rect) {
	f.seen, f.seenID = r, f.cur.ID
	f.mark.Store(&fuseMark{id: f.cur.ID, r: r})
}

// 测试替换。
var (
	fuseSys fuseHost = sysFuseHost{}
	// fuseRestorePath：恢复清单放在默认数据目录（同诊断日志）：它记的是这台机器上的窗口，不随自定义数据目录走。
	fuseRestorePath = func() string { return filepath.Join(dataDir(), fuseRestoreFile) }
	fuseAsync       = func(f func()) { go f() }
	fuseWorkArea    = func(p mygo.Point) mygo.Rectangle { return mygo.Screen.DisplayNearestPoint(p).WorkArea }
	// fuseAppNames：有 Dock 图标的运行中应用，进程号 → 应用名。
	fuseAppNames = func() map[int32]string {
		out := map[int32]string{}
		for _, app := range macos.RegularApps() {
			out[app.PID] = app.Name
		}
		return out
	}
	// fuseDisplays：各块屏幕在屏幕坐标里的位置。
	fuseDisplays = func() []mygo.Rectangle {
		var out []mygo.Rectangle
		for _, d := range mygo.Screen.Displays() {
			out = append(out, d.Bounds)
		}
		return out
	}
	fuseCursor     = func() mygo.Point { return mygo.Screen.CursorScreenPoint() }
	fuseNow        = time.Now
	fuseSysDark    = macos.SystemDark
	fuseCanCapture = macos.ScreenCaptureAllowed // 有没有屏幕录制授权（取色要它）
	fuseMouseDown  = macos.MouseButtonsDown     // 此刻按着鼠标键（用户正在拖 / 缩放窗口）
	// fuseSetZ：按 z 排外框（无头测试里没有窗口，什么都不做）。
	fuseSetZ = func(f *fusion, z int) {
		if f.win == nil {
			return
		}
		h := f.win.NativeHandle()
		if z == fuseZLift {
			macos.SetWindowLevel(h, 1)
			return
		}
		macos.SetWindowLevel(h, 0)
		macos.OrderWindow(h, true, f.cur.ID)
	}
	// fuseSetMat：把底板排到舞台上最靠后的可见窗口正下方（不在屏上的话顺带显示出来）。
	fuseSetMat = func(f *fusion, anchor uint32) {
		if f.mat != nil {
			macos.OrderWindow(f.mat.NativeHandle(), false, anchor)
		}
	}
)

// fuseWander：两个位置相差最多的那一项（左、上、宽、高）。
func fuseDrift(a, b macos.Rect) float64 {
	return max(math.Abs(a.X-b.X), math.Abs(a.Y-b.Y), math.Abs(a.W-b.W), math.Abs(a.H-b.H))
}

func fuseRectOf(r mygo.Rectangle) macos.Rect {
	return macos.Rect{X: float64(r.X), Y: float64(r.Y), W: float64(r.Width), H: float64(r.Height)}
}

// sync：把当前窗口和其余窗口的窗口号交给后台的 fuseWatch。停靠的窗口有增减、换了当前窗口之后调。
func (f *fusion) sync() {
	if f.cur.away {
		f.curID.Store(0)
	} else {
		f.curID.Store(f.cur.ID)
	}
	ids := make([]uint32, 0, len(f.slots))
	for _, s := range f.slots {
		if s != f.cur && !s.away && !f.split.has(s) {
			ids = append(ids, s.ID)
		}
		if s.face != 0 && f.has(s.face) { // 原来那页成了单独的窗口、另占一格：标识让给它
			s.face = 0
		}
	}
	f.others.Store(&ids)
	var pids []int32
	var claude []fuseClaudeWindow
	var alma int32
	for _, s := range f.slots {
		if s.Bundle == macos.ClaudeDesktop {
			claude = append(claude, fuseClaudeWindow{s, s.PID, s.ID})
		}
		if s.Bundle == fuseAlma {
			alma = s.PID
		}
		if s.own == nil && !slices.Contains(pids, s.PID) { // 自己的窗口不进 ⌘0–9 的应用清单
			pids = append(pids, s.PID)
		}
	}
	f.pids.Store(&pids)
	f.almaPid.Store(alma)
	f.claudeWindows.Store(&claude)
	f.syncDeskSlots()
	if f.numberKey != nil {
		f.bindNumbers(pids)
	}
}

// has：窗口 id 是不是停靠在融合里。
func (f *fusion) has(id uint32) bool {
	return slices.ContainsFunc(f.slots, func(s *fuseSlot) bool { return s.ID == id })
}

// fuseEnterTarget：把当前发送目标（最近处于前台的那个应用）最上面的窗口摆进融合框；已经在融合里时是再加一个。
func (a *app) fuseEnterTarget() {
	if a.fuseGiving {
		return
	}
	t, h := a.target, fuseSys
	switch {
	case t.PID == 0 || t.PID == a.sys.SelfPID():
		diag.Push("融合: 没有目标应用")
		a.showHUD("warn", tr("没有可加入的窗口"))
		return
	case !h.Trusted():
		diag.Push("融合: 没有辅助功能授权")
		a.showHUD("warn", tr("融合需要辅助功能授权"))
		return
	}
	diag.Push("融合: 查找 %s 的窗口", t.BundleID)
	var docked []uint32
	if f := a.fuse; f != nil {
		for _, s := range f.slots {
			docked = append(docked, s.ID)
		}
	}
	a.fuseFetch(h, func(ws []macos.Win) macos.Win {
		var have macos.Win
		for _, w := range ws { // 自上而下
			if int(w.PID) != int(t.PID) {
				continue
			}
			if !slices.Contains(docked, w.ID) {
				return w
			}
			if have.ID == 0 {
				have = w
			}
		}
		return have // 这个应用的窗口都已经在里面：交回最上面那个（fuseJoin 换过去并提示）
	}, nil)
}

// fuseCandsOf：从屏上的标准窗口（自顶向下）里挑出可以加进来的——还没在融合里的，最多 fuseCandMax 个。
func fuseCandsOf(ws []macos.Win, docked func(uint32) bool) []fuseCand {
	var out []fuseCand
	for _, w := range ws {
		if docked(w.ID) || len(out) >= fuseCandMax {
			continue
		}
		out = append(out, fuseCand{id: w.ID, app: w.App, title: w.Title})
	}
	return out
}

func (a *app) fusePickerState() (*fusePicker, fuseHost, func(uint32) bool) {
	if f := a.fuse; f != nil {
		return &f.fusePicker, f.host, f.has
	}
	return &a.fuseStartPicker, fuseSys, func(uint32) bool { return false }
}

// fuseScout：逐个应用问标题可能要等，光标到达按钮时就从后台预取。
func (a *app) fuseScout() {
	p, h, docked := a.fusePickerState()
	if f := a.fuse; !a.fuseGiving && (f == nil || len(f.slots) < fuseMaxSlots) {
		a.scoutWins(p, h, docked, func() bool { return a.fuse == f })
	}
}

// scoutWins：后台列一遍窗口记进 p，skip 的不列。列完时 keep 说不要了就扔掉。小窗的「换一个窗口」也用（mini_view.go）。
func (a *app) scoutWins(p *fusePicker, h fuseHost, skip func(uint32) bool, keep func() bool) {
	if p.scouting || fuseNow().Sub(p.candAt) < fuseCandEvery || !h.Trusted() {
		return
	}
	p.scouting = true
	fuseAsync(func() {
		ws := h.Windows()
		a.onMain(func() {
			p.scouting = false
			if keep() {
				p.cands, p.candAt = fuseCandsOf(ws, skip), fuseNow()
			}
		})
	})
}

// menuWins：菜单里该列的窗口。预取尚未完成时按窗口叠放顺序列出应用名。
func (a *app) menuWins(p *fusePicker, h fuseHost, skip func(uint32) bool) []fuseCand {
	cands := p.cands
	if fuseNow().Sub(p.candAt) > fuseCandFresh {
		cands = nil
		names, self := fuseAppNames(), int32(a.sys.SelfPID())
		for _, w := range h.Stack() {
			if name := names[w.PID]; name != "" && w.Layer == 0 && w.PID != self && !skip(w.ID) && w.Frame.W >= 320 && w.Frame.H >= 200 && len(cands) < fuseCandMax {
				cands = append(cands, fuseCand{id: w.ID, app: name})
			}
		}
	}
	return slices.DeleteFunc(slices.Clone(cands), func(cd fuseCand) bool { return skip(cd.id) })
}

// fuseCandItems：候选窗口一扇一项，选中的交给 pick。
func fuseCandItems(m *ui.Menu, key string, cands []fuseCand, pick func(id uint32)) {
	for _, cd := range cands {
		it := m.Item(cd.app).ID(key + strconv.FormatUint(uint64(cd.id), 10))
		if cd.title != "" && cd.title != cd.app {
			it.Subtitle(clipRunes(cd.title, 42))
		}
		if it.Chosen() {
			pick(cd.id)
		}
	}
}

// fuseAddMenu：标题栏「融合」和轨道「+」共用。
func (a *app) fuseAddMenu(m *ui.Menu) {
	p, h, docked := a.fusePickerState()
	switch {
	case !h.Trusted():
		m.Item(tr("融合需要辅助功能授权")).Disabled(true)
		return
	case a.fuse != nil && len(a.fuse.slots) >= fuseMaxSlots:
		m.Item(tr("融合里的窗口已经放满了")).Disabled(true)
		return
	}
	cands := a.menuWins(p, h, docked)
	if len(cands) == 0 || a.fuseGiving {
		m.Item(tr("没有可以加入的窗口")).Disabled(true)
		return
	}
	fuseCandItems(m, "fuse-add-", cands, func(id uint32) {
		diag.Push("融合: 从菜单里选了窗口 %d", id)
		a.fuseFetch(h, func(ws []macos.Win) macos.Win {
			for _, w := range ws {
				if w.ID == id {
					return w
				}
			}
			return macos.Win{}
		}, nil)
	})
}

// fuseFetch：后台找到要摆进来的窗口（pick 从屏上的标准窗口里挑），读它的位置、取它的边缘色，再回界面线程摆上舞台。
// origin 非空时用它当原位——拖进来的窗口，原位是开始拖的地方，不是松手的地方。
func (a *app) fuseFetch(h fuseHost, pick func([]macos.Win) macos.Win, origin *macos.Rect) {
	group := a.fuse
	fuseAsync(func() { // 列窗口要逐个应用问标题，应用卡住时会等：不占界面线程
		w := pick(h.Windows())
		var at macos.Rect
		var err error
		var tint fuseTints
		var tinted bool
		if w.ID != 0 {
			if at, err = h.Frame(w.ID); err == nil {
				tint, tinted = h.Tint(w.ID, at) // 挪之前先取：外框一出现就是对的颜色，不用先灰一下再变
			}
		}
		where := mygo.Point{X: int(at.X + at.W/2), Y: int(at.Y + at.H/2)} // 窗口现在在哪块屏上，融合就开在哪块屏上
		// 从台前调度左侧拖进来的，按下时记的是缩略图：原位用应用报的窗口大小（台前调度放回来时就落在那里）
		if origin != nil && (fuseHasOrigin(*origin) || !fuseHasOrigin(at)) {
			at = *origin
		} else if origin != nil {
			diag.Push("融合: 拖进来的窗口 %d 按下时是缩略图 %.0f×%.0f，原位取应用报的 %.0f,%.0f %.0f×%.0f", w.ID, origin.W, origin.H, at.X, at.Y, at.W, at.H)
		}
		a.onMain(func() {
			var previous *fuseSlot
			if origin != nil {
				if a.fuse != group || a.fuseDropBusy() || w.ID != 0 && !h.OnScreen(w.ID) {
					return // 拖入后还在等窗口答复，用户已退出或换了布局。
				}
				if group != nil {
					if !group.acceptsDrop() || group.has(w.ID) || group.frameID != 0 && !h.OnScreen(group.frameID) {
						return
					}
					previous = group.cur
				}
			}
			a.fuseAdmit(h, w, at, where, err, tint, tinted)
			if origin != nil && a.fuse != nil && a.fuse.cur.ID == w.ID {
				a.fuseDropUndo(a.fuse, a.fuse.cur, previous)
			}
		})
	})
}

// fuseAdmit：把窗口 w（原位 origin，现在在 where 那块屏上）摆进融合——还没开融合就开一个，开着就加进去。界面线程。
func (a *app) fuseAdmit(h fuseHost, w macos.Win, origin macos.Rect, where mygo.Point, err error, tint fuseTints, tinted bool) {
	if a.fuseGiving {
		return
	}
	switch {
	case w.ID == 0:
		a.fuseRefuse(tr("这个应用没有可加入的窗口"), "没找到标准窗口")
		return
	case err != nil:
		a.fuseRefuse(fuseMissed(h, w.ID, err), "读不到窗口位置: "+err.Error())
		return
	case fuseFullDisplay(origin): // 选窗和重启接回已经各自滤掉全屏的；这里拦命令、快捷键和单选菜单
		a.fuseRefuse(tr("请先退出全屏，再加入融合"), "窗口是全屏的")
		return
	}
	d := fuseDock{ID: w.ID, PID: w.PID, App: w.App, Bundle: w.Bundle, Title: w.Title, Origin: origin}
	if o, ok := a.miniYield(w.ID); ok { // 正收成小窗：现在停在屏幕角外，原位是收之前的，融合也开在那块屏上
		d.Origin, where = o, mygo.Point{X: int(o.X + o.W/2), Y: int(o.Y + o.H/2)}
		defer func() {
			if a.fuse == nil || !a.fuse.has(w.ID) { // 没摆进来（放满了、屏幕放不下）：不能留在角外
				a.fuseGiveBackAsync(h, []fuseDock{d})
			}
		}()
	}
	if i := slices.IndexFunc(a.fuseOwed, func(o fuseDock) bool { return o.ID == d.ID && o.PID == d.PID }); i >= 0 {
		d.Origin = a.fuseOwed[i].Origin // 上次没放回原位的那个：它的原位还是当初记的，不是现在停着的地方
		a.fuseOwed = slices.Delete(a.fuseOwed, i, i+1)
	}
	slot := &fuseSlot{fuseDock: d, tint: tint.key, edge: tint.edge, tinted: tinted}
	var resume *fuseRejoin
	for i, p := range a.fusePending {
		if p.bundle == w.Bundle {
			if p.pid != w.PID && a.fuseAwaits(p) {
				resume = p
				slot.group = p.group
			}
			a.fusePending = slices.Delete(a.fusePending, i, i+1)
			break
		}
	}
	if a.fuse == nil {
		if resume == nil {
			a.fusePending = nil // 用户另开了一组
		}
		a.fuseBegin(h, slot, where, resume)
	} else {
		a.fuseJoin(slot, resume)
	}
}

func (a *app) fuseRefuse(msg, why string) {
	diag.Push("融合: 没有摆进来: %s", why)
	a.showHUD("warn", msg)
}

// fusePlace：把 s 摆到 stage 上。先写恢复清单再挪窗口——挪完没来得及记就崩溃的话，窗口回不到原位。
// 没摆成时放回去（可能已经挪了一半）；放不回的记着，下次启动再放。
func (a *app) fusePlace(h fuseHost, s *fuseSlot, stage macos.Rect) (placed macos.Rect, ok bool) {
	if err := a.fuseSaveRestore(s.fuseDock); err != nil {
		a.fuseRefuse(tr("融合没有打开"), "恢复清单没写成: "+err.Error())
		return placed, false
	}
	placed, err := h.SetFrame(s.ID, stage)
	if err != nil {
		if fuseGiveBack(h, s.fuseDock, 1) != nil {
			a.fuseOwed = append(a.fuseOwed, s.fuseDock)
		}
		_ = a.fuseSaveRestore()
		if p := a.batch; p != nil && p.applying && p.restore != nil && errors.Is(err, macos.ErrWindowBusy) { // 恢复时不提示，等它答复再补
			diag.Push("融合: %s 的窗口 %d 没有摆进来，等应用有响应再补: %v", s.Bundle, s.ID, err)
			p.slow = append(p.slow, s.fuseDock)
			return placed, false
		}
		a.fuseRefuse(fuseMissed(h, s.ID, err), "窗口没摆上舞台: "+err.Error())
		return placed, false
	}
	return placed, true
}

// fuseBegin：开融合——第一个窗口摆上舞台，开外框和底板，面板收成侧脊。
func (a *app) fuseBegin(h fuseHost, s *fuseSlot, where mygo.Point, resume *fuseRejoin) {
	fuseFocusGeoAt.Store(nil) // 新开的融合从整块舞台开始（焦点模式只在本次融合内有效）
	fr, ok := fuseFrameRect(fuseWorkArea(where))
	var unzoom mygo.Rectangle // 上次组合记的还原位置，只跟着它的外框一起用
	if p := a.batch; p != nil && p.restore != nil && p.applying {
		saved := p.restore.Frame
		if saved.Width >= fuseFloorW && saved.Height >= fuseFloorH && slices.ContainsFunc(fuseDisplays(), func(d mygo.Rectangle) bool { return fuseInside(saved, d) }) {
			fr, ok, unzoom = saved, true, fuseSavedUnzoom(saved, p.restore.Unzoom)
		}
	}
	if resume != nil && slices.ContainsFunc(fuseDisplays(), func(d mygo.Rectangle) bool { return fuseInside(resume.frame, d) }) {
		fr, ok, unzoom = resume.frame, true, mygo.Rectangle{}
	}
	if !ok {
		a.fuseRefuse(tr("这块屏幕放不下融合"), "屏幕可用区域太小")
		return
	}
	fr = a.fuseShelfClear(h.Stack(), fr)
	stage := fuseOnScreen(fr, fuseStage(fr.Width, fr.Height))
	placed, ok := a.fusePlace(h, s, fuseRectOf(stage))
	if !ok {
		return
	}
	f := &fusion{host: fuseWithOwn(h, int32(a.sys.SelfPID())), frame: fr, slots: []*fuseSlot{s}, cur: s, stage: fuseRectOf(stage), loose: true, askedAt: fuseNow(),
		tintWait: fuseSettleTicks, sysDark: fuseSysDark()}
	if unzoom.Width > 0 {
		f.zoomed, f.unzoom = fr, unzoom
	}
	f.see(placed)
	if a.panel != nil {
		f.panelKey = func() bool { return a.panel != nil && a.panel.IsFocused() }
		f.yieldAll = func() { a.fuseYieldAll(f) }
		f.numberKey = a.fuseMemberNumber
	}
	f.sync()
	a.fuse = f
	if a.mini != nil {
		a.mini.seat = nil // 它是从上一份融合收走的：另开了一份，以后只回原位（mini_fuse.go）
	}
	a.fuseOpenFrame()
	a.fuseWatch(f)
	a.fuseHearStart(f)
	a.fuseFeel(f)
	a.fuseBindKeys(true)
	if a.batch == nil || !a.batch.applying {
		a.fuseRaiseJoined()
	}
	a.fuseTakePanel()
	if resume == nil || !resume.sat {
		a.fuseTrail(s, s.Origin, f.stage) // 色块从原位飞进舞台（fusion_trail.go）
	}
	diag.Push("融合: 进入 app=%s 窗口=%d 外框=%d×%d@%d,%d 舞台=%d×%d 窗口实际=%.0f×%.0f",
		s.Bundle, s.ID, fr.Width, fr.Height, fr.X, fr.Y, stage.Width, stage.Height, placed.W, placed.H)
	a.fuseLogTint(s)
	a.fuseXmasGreet()
}

// fuseJoin：融合开着时再摆进一个窗口，它成为当前窗口。已经在里面的只是换过去。
func (a *app) fuseJoin(s *fuseSlot, resume *fuseRejoin) {
	f := a.fuse
	if i := slices.IndexFunc(f.slots, func(o *fuseSlot) bool { return o.ID == s.ID }); i >= 0 {
		a.fuseSwitch(f.slots[i])
		a.showHUD("info", tr("这个窗口已经在融合里了"))
		return
	}
	if len(f.slots) >= fuseMaxSlots {
		a.fuseRefuse(tr("融合里的窗口已经放满了"), "已有 "+itoa(fuseMaxSlots)+" 个窗口")
		return
	}
	placed, ok := a.fusePlace(f.host, s, f.stage)
	if !ok {
		return
	}
	at := len(f.slots)
	if resume != nil {
		at = min(at, resume.index)
	}
	f.insert(s, at)
	// 整体位置以现在的融合为准（用户 2026-12-15）：自己处理标题栏拖动的应用（Codex 等）松手后会把窗口挪回松手的地方，
	// 停稳时它不在舞台上就请它回来一次，外框不跟过去。它再不肯才按它的位置走（fuseTick）
	s.returning = true
	a.fuseSetCur(s, "刚加入")
	f.want, f.wantAt, f.tintWait = s, fuseNow(), fuseSettleTicks
	if a.batch == nil || !a.batch.applying {
		a.fuseRaiseJoined()
	}
	if err := a.fuseSaveRestore(); err != nil {
		diag.Push("融合: 恢复清单没写成: %v", err)
	}
	a.fuseTrail(s, s.Origin, f.stage)
	diag.Push("融合: 加入 app=%s 窗口=%d 共 %d 个 窗口实际=%.0f×%.0f", s.Bundle, s.ID, len(f.slots), placed.W, placed.H)
	a.fuseLogTint(s)
}

// insert：s 进名单，放在第 at 个；它的应用之前走掉过就回到原来的位置和分类。等着应用答复的那条只认它自己那扇。
func (f *fusion) insert(s *fuseSlot, at int) {
	i := slices.IndexFunc(f.missing, func(m fuseMissingMember) bool { return m.slow != nil && m.slow.dock.ID == s.ID })
	if i < 0 {
		i = slices.IndexFunc(f.missing, func(m fuseMissingMember) bool { return m.slow == nil && m.member.Bundle == s.Bundle })
	}
	if i >= 0 {
		at = min(at, f.missing[i].index)
		s.group = f.missing[i].member.Group
		f.missing = slices.Delete(f.missing, i, i+1)
	}
	f.slots = slices.Insert(f.slots, at, s)
	s.late = true
	f.fuseGroupSlots()
	f.askedAt = fuseNow()
}

// fuseClaim：窗口服务器看到 s 在 r，记下它进融合前的原位。上次没放回的、正收成小窗的，原位是当初记的那个。
func (a *app) fuseClaim(h fuseHost, s *fuseSlot, r macos.Rect) {
	s.Origin = fuseOrigin(h, s.ID, r)
	if i := slices.IndexFunc(a.fuseOwed, func(d fuseDock) bool { return d.ID == s.ID && d.PID == s.PID }); i >= 0 {
		s.Origin = a.fuseOwed[i].Origin
		a.fuseOwed = slices.Delete(a.fuseOwed, i, i+1)
	}
	if o, ok := a.miniYield(s.ID); ok { // 正收成小窗：原位是收之前的，不是角外
		s.Origin = o
	}
}

// fuseTakeIn：融合外的窗口 s 进名单，先不铺满、也不切过去——接着就去横排（fuseSplitRelease）。false = 现在加不了，已经提示过。
func (a *app) fuseTakeIn(f *fusion, s *fuseSlot) bool {
	h := f.host
	r, ok := h.Bounds(s.ID)
	pid, live := h.Owner(s.ID)
	if !ok || !live || pid != s.PID || f.has(s.ID) || !h.OnScreen(s.ID) || fuseFullDisplay(r) {
		a.fuseRefuse(trAs("窗口已变化，请重新选择", "Window changed. Choose again."), "拖进来的窗口变了")
		return false
	}
	a.fuseClaim(h, s, r)
	if err := a.fuseSaveRestore(s.fuseDock); err != nil { // 先记下原位再挪（同 fusePlace）
		if s.Origin != r { // 现在不在原位（以前没放回去的、刚从小窗放出来的）：接着欠着
			a.fuseOwed = append(a.fuseOwed, s.fuseDock)
		}
		a.fuseRefuse(trAs("窗口暂时无法横排", "Could not arrange these windows"), "恢复清单没写成: "+err.Error())
		return false
	}
	f.insert(s, slices.Index(f.slots, f.cur)+1)
	f.sync()
	diag.Push("融合: 从列表拖进来 app=%s 窗口=%d 共 %d 个", s.Bundle, s.ID, len(f.slots))
	return true
}

func (a *app) fuseRaiseJoined() {
	f := a.fuse
	if err := f.host.Raise(f.cur.ID); err != nil {
		diag.Push("融合: 窗口没能置前: %v", err)
	}
}

func (a *app) fuseLogTint(s *fuseSlot) {
	if s.tinted {
		diag.Push("融合: 外框取色 #%02x%02x%02x", s.tint.R, s.tint.G, s.tint.B)
	} else {
		diag.Push("融合: 没取到边缘色，外框按浅 / 深两档（屏幕录制授权=%v）", fuseCanCapture())
	}
}

// fuseSetCur：s 成了舞台最上面的窗口——外框、底板、侧脊按它的颜色画，外框接着贴着它走。
func (a *app) fuseSetCur(s *fuseSlot, why string) {
	f := a.fuse
	if !f.overview.expanding(s) {
		f.closeOverview()
	}
	f.closePreview()
	if f.split != nil && !f.split.has(s) {
		// 切到并排外的成员后，原来的几扇收成一页（左栏一格，点它恢复），交给 fuseAlign 异步铺满，按键回调不等应用答复。
		p := f.split
		f.split = nil // 先清掉：收页时会去掉已在当前并排里的窗口
		a.fuseNotesOff()
		f.shelvePage(p, f.cur)
		f.previewRegion()
	}
	if f.cur == s {
		return
	}
	if f.tintWait > 0 { // 给前一个排的取色不取了：下次轮到它时再取
		f.cur.stale = true
	}
	f.setSpineTip(fuseSpineTip{})
	a.fuseToolsSwitch(f.cur, s)
	f.resize = nil
	f.pickID.Store(0)
	f.uses++
	f.cur.used = f.uses
	f.cur = s
	f.railReveal = true
	f.sync()
	f.still, f.loose, f.strays, f.z, f.tintWait = 0, f.split == nil, f.strays || f.split == nil, 0, 0 // 并排内换焦点不重新摆放其余窗口
	if s.stale || !s.tinted {
		f.tintWait = fuseSwitchTicks
	}
	a.shadeStage()
	a.fuseRepaint()
	diag.Push("融合: 当前窗口 → %s（%s）", s.Bundle, why)
	a.fuseArrived()
}

// fuseSwitch：把 s 换到最上面（轨道上点了它的图标）。
func (a *app) fuseSwitch(s *fuseSlot) {
	f := a.fuse
	if f == nil || !slices.Contains(f.slots, s) || (f.split != nil && f.resize != nil) {
		return
	}
	if pg := f.parkedOf(s); pg != nil { // 收起的一页里的窗口：恢复整页（fusion_page.go）
		a.fuseOpenPage(pg, s, false)
		return
	}
	paired := f.split.has(s) && !s.away
	// 总览展开时已有不透明背景，直接在其下置前窗口，不叠加轨道切换的盖板。
	changed := s != f.cur && !paired && !f.overview.expanding(s)
	// 换应用：洞里盖一层外框的颜色，新窗口到了最上面就淡掉。不取图（用户 2026-12-16 选「换窗口快一倍」：
	// 等取图要 0.25 秒）。上一下的盖板还没撤（连按 ⌘数字）：不再等盖板淡入，直接换。
	lead := changed && !f.cover
	var grow *fusePhoto // 焦点模式点了侧栏的缩略图：那张图从卡片长到舞台，长到了再叫真窗口上来（fusion_photo.go）
	if changed {
		grow = f.focusGrow(s)
	}
	a.fuseSetCur(s, "轨道")
	a.watchStalls(time.Second)
	f.want, f.wantAt, f.cover = s, fuseNow(), changed || f.cover
	if grow != nil {
		grow.pics[0].bmp = a.slotShot(s, grow.pics[0].bmp)
		f.photo = grow
	}
	f.pickID.Store(s.ID)
	a.fuseRepaint()
	h, d, id, pid, away, stage := f.host, s.fuseDock, s.ID, s.PID, s.away, f.stage
	hand, asked := f.byHand, f.wantAt
	var ids []uint32
	for _, o := range f.slots {
		ids = append(ids, o.ID)
	}
	at := fuseNow()
	fuseAsync(func() {
		current := func() bool { return !f.done.Load() && f.pickID.Load() == id }
		switch {
		case grow != nil:
			fuseSleep(fuseFocusGrow.Duration)
		case lead:
			fuseSleep(fuseVeilLead)
		}
		if owner, ok := h.Owner(id); !ok || owner != pid || !current() {
			return
		}
		// 应用把它收起来了，叫不出来：改跟应用现在露着的那扇（fusion_heir.go）。一扇都没露着：用户点选的就请应用重新打开（fusion_call.go），
		// 其余的、没请成的把应用叫到前面，等它自己开一扇。
		if away && s.own == nil && h.Folded(id) {
			w := fuseStandIn(h, d, ids)
			if w.ID == 0 && hand && current() {
				err := h.Reopen(pid)
				if err == nil {
					a.onMain(func() { a.fuseCalled(f, s, id, asked) })
					return
				}
				a.onMain(func() { diag.Push("融合: 没能请 %s 重新打开: %v", d.Bundle, err) })
			}
			if w.ID == 0 {
				_ = h.Raise(id)
				fuseSleep(fuseOpenWait)
				w = fuseStandIn(h, d, ids)
			}
			a.onMain(func() {
				if !current() || a.fuse != f || !slices.Contains(f.slots, s) || h.OnScreen(id) { // 它自己回来了：监督循环接着摆
					return
				}
				if w.ID != 0 && a.fuseSwapTo(s, w) {
					a.fuseSwitch(s)
					return
				}
				f.pickID.Store(0)
				f.want = nil
				f.uncover()
				a.fuseRepaint()
				if w.ID != 0 { // 正在摆窗口或放回窗口
					diag.Push("融合: 窗口 %d 被应用收起来了，这会儿换不到 %d", id, w.ID)
					a.showHUD("info", tr("这一格现在切不过去，稍后再试"))
					return
				}
				diag.Push("融合: 窗口 %d 被应用收起来了，应用也没有别的窗口", id)
				a.showHUD("warn", fmt.Sprintf(trAs("%s 现在没有开着的窗口", "%s has no open windows"), a.slotName(s)))
			})
			return
		}
		// 直接置前全屏窗口会把用户带去另一个桌面。只在主动召回时退出它的原生全屏。
		if r, ok := h.Bounds(id); !paired && (away || !ok || !fuseNear(r, stage)) {
			exited, err := h.ExitFullScreen(id)
			if err != nil {
				a.onMain(func() {
					if current() {
						f.pickID.Store(0)
						f.want = nil
						f.uncover()
						a.fuseRepaint()
						diag.Push("融合: 窗口 %d 未能退出全屏: %v", id, err)
						a.showHUD("warn", tr("请先退出全屏，再点选应用"))
					}
				})
				return
			}
			if exited {
				diag.Push("融合: 主动接回全屏窗口 %d", id)
			}
		}
		if !current() {
			return
		}
		if err := h.Raise(id); err != nil {
			a.onMain(func() { diag.Push("融合: 窗口没能置前: %v", err) })
		}
		if s.own != nil { // 用户切到笔记：键盘也给它（别的应用置前时应用自己会拿键盘）
			s.own.win.Focus()
		}
		if !changed {
			return
		}
		// 新窗口到了最上面、就在舞台上：马上撤盖板，不等监督循环的下一拍（最多晚 0.1 秒）。
		// 不在舞台上（刚退出全屏、在别处）的照旧等那一拍：外框把它摆好之后再撤。
		for range fuseRaiseTries {
			if fuseRaised(h.Stack(), id, ids, stage) {
				a.onMain(func() {
					if current() && f.want == s && f.cover {
						f.uncover()
						a.fuseRepaint()
						diag.Push("融合: 换窗口到位 %dms", fuseNow().Sub(at).Milliseconds())
					}
				})
				return
			}
			fuseSleep(fuseRaiseEvery)
		}
	})
}

// fuseRaised：stack（自顶向下）里融合的窗口（ids）中最上面的是 id，而且在舞台上。
func fuseRaised(stack []macos.StackWin, id uint32, ids []uint32, stage macos.Rect) bool {
	for _, w := range stack {
		if slices.Contains(ids, w.ID) {
			return w.ID == id && !w.Shelved && fuseNear(w.Frame, stage)
		}
	}
	return false
}

// fuseStep：换到轨道上的下一个（d=1）/ 上一个（d=-1）窗口，到头绕回去（快捷键）。只有一个窗口时什么都不做。
// 叫不到眼前的跳过（stepsTo），点左栏图标、⌘1–9 仍能叫回。
func (a *app) fuseStep(d int) {
	f := a.fuse
	if f == nil || len(f.slots) < 2 {
		return
	}
	var order []*fuseSlot // 同一应用的几扇在轨道上是一格：挨个走完再到下一格
	for _, s := range f.slots {
		if mates := f.railMates(s); mates == nil {
			order = append(order, s)
		} else if s == mates[0] {
			order = append(order, mates...)
		}
	}
	n, at := len(order), slices.Index(order, f.cur)
	for i := 1; i < n; i++ {
		if s := order[((at+d*i)%n+n)%n]; f.stepsTo(s) {
			a.fuseSwitch(s)
			return
		}
	}
	a.showHUD("info", trAs("其他窗口现在都看不到，点左栏图标可以叫回", "No other windows are in view. Click an icon in the left rail to bring one back."))
}

// stepsTo：依次切换能不能停在 s 上。正在全屏、在别的桌面的不停：叫回来会让它退出全屏，路过时不该这样。
// 问不出原因的多半是应用自己把窗口收起来了、或者没答复，叫了也不出来：当前窗口退回原处，再按还是它，一直过不去（用户 2026-12-25）。
// 应用另有窗口露着的照停，那一格会改跟过去（fuseStandIn）。
func (f *fusion) stepsTo(s *fuseSlot) bool {
	if s.away && s.own == nil && s.absence == macos.UnknownAbsence {
		return slices.ContainsFunc(f.stack, func(w macos.StackWin) bool {
			return w.PID == s.PID && !f.has(w.ID) && fuseBigEnough(w) && !fuseFullDisplay(w.Frame)
		})
	}
	return !s.away || s.absence != macos.FullScreen && s.absence != macos.OtherSpace
}

func (a *app) fuseNextApp() { a.fuseStep(1) }
func (a *app) fusePrevApp() { a.fuseStep(-1) }

// fuseRepaint：外框、底板、收着的侧脊重画（颜色、轨道上的选中）。
func (a *app) fuseRepaint() {
	f := a.fuse
	if f.win != nil {
		f.win.Invalidate()
	}
	if f.mat != nil {
		f.mat.Invalidate()
	}
	if a.panel != nil && !f.open {
		a.panel.Invalidate()
	}
	a.fuseNotesFollow()
}

// fuseOpenFrame 建外框和底板并显示（不抢键盘）。
func (a *app) fuseOpenFrame() {
	f := a.fuse
	if a.panel == nil {
		f.age = fuseFreshTicks
		return // 无头测试：没有窗口
	}
	f.win = mygo.NewWindow(mygo.WindowOptions{
		Title: "Toskr Fusion", Panel: true, Hidden: true, Frameless: true, Transparent: true, DisableShadow: true,
		// 外框由 fuseResizeHandles 统一调整，避免系统缩放与内部应用争抢同一次拖动。
		DisableMove: true, DisableResize: true, CornerRadius: fuseCorner, Width: f.frame.Width, Height: f.frame.Height,
		Content: ui.View(func(c *ui.Context) { a.fuseFrameOf(c, f) }),
	})
	// 面板型窗口（点它不会把 Toskr 切成前台应用）默认浮在最上层、出现在所有桌面：
	// 外框要和停靠的应用窗口在同一个桌面，切到别的应用或别的桌面时跟着留在后面
	f.win.SetAlwaysOnTop(false)
	f.win.SetVisibleOnAllWorkspaces(false)
	f.win.SetBounds(f.frame)
	f.win.OnBlur(func() {
		if f.overview != nil {
			a.onMain(func() {
				if a.fuse == f && !f.win.IsFocused() && !f.overview.expanding(f.cur) {
					f.closeOverview()
				}
			})
		}
	})
	f.previewRegion()
	f.win.ShowInactive()
	f.frameID = macos.WindowNumber(f.win.NativeHandle())
	fuseSetZ(f, fuseZLift) // 一出现就在上面：接下来把应用窗口叫到前面时，它的影子不会在外框上闪一下
	f.z = fuseZLift
	// 底板：舞台那么大的一块实色，鼠标穿过去。排在当前窗口正下方（fuseSetMat，不用「显示到最前」——那会先盖住应用一下）
	stage := fuseOnScreen(f.frame, fuseStage(f.frame.Width, f.frame.Height))
	f.mat = mygo.NewWindow(mygo.WindowOptions{
		Title: "Toskr Fusion Stage", Panel: true, Hidden: true, Frameless: true, DisableShadow: true, IgnoreMouseEvents: true,
		DisableMove: true, DisableResize: true, Width: stage.Width, Height: stage.Height,
		Content: ui.View(a.fuseMatView),
	})
	f.mat.SetAlwaysOnTop(false)
	f.mat.SetVisibleOnAllWorkspaces(false)
	f.mat.SetBounds(stage)
	f.matID = macos.WindowNumber(f.mat.NativeHandle())
	fuseSetMat(f, f.matAnchor())
}

// fuseOrderFrame：每拍看一眼外框和底板该排在哪，变了或被别的东西打乱了就重排。stack 是屏上窗口自顶向下，di 是当前窗口在里面的位置。
//
//	· 当前窗口上面有别的普通窗口压到了外框的边上（另一个应用的窗口、这个应用的另一个窗口、Toskr 的设置窗）→ 外框回普通层、紧贴当前窗口上面，不挡它；
//	  并排时分隔线也画在外框上、伸进舞台：压到分隔线的窗口同样算；
//	· 其余 → 外框高一层。完全落在舞台里、又没压到分隔线的窗口（对话框、弹层）和别的停靠窗口不算：外框挡不着它们，或它们本来就该被挡着；
//	· 底板紧贴在当前窗口下面，中间不夹别的窗口。
//
// 当前窗口在动、外框淡出着的时候不排（fuseTick）。
func (a *app) fuseOrderFrame(stack []macos.StackWin, di int) {
	f := a.fuse
	fr := fuseRectOf(f.frame)
	meet := func(r, s macos.Rect) bool { return r.X < s.X+s.W && r.X+r.W > s.X && r.Y < s.Y+s.H && r.Y+r.H > s.Y }
	var seams []macos.Rect // 并排的分隔线（屏幕坐标），同 fuseDividerView 画的位置
	if f.split != nil && f.overview == nil {
		for _, d := range f.dividerRects() {
			seams = append(seams, macos.Rect{X: fr.X + float64(d.X), Y: fr.Y + float64(d.Y), W: float64(d.Width), H: float64(d.Height)})
		}
	}
	edge := func(r macos.Rect) bool { // 碰到外框、又不是整个落在洞里；或者压到了分隔线
		in := r.X >= f.stage.X-1 && r.Y >= f.stage.Y-1 && r.X+r.W <= f.stage.X+f.stage.W+1 && r.Y+r.H <= f.stage.Y+f.stage.H+1
		if !in {
			return meet(r, fr)
		}
		return slices.ContainsFunc(seams, func(s macos.Rect) bool { return meet(r, s) })
	}
	// 高一层的笔记不是底板、外框要比的那一层，先拿掉（fusion_note_z.go）。当前就是它时，di 是它该在的地方
	all, high := stack, f.highID(stack[di].ID)
	stack = slices.DeleteFunc(slices.Clone(all), func(w macos.StackWin) bool { return f.highID(w.ID) })
	for _, w := range all[:di] {
		if f.highID(w.ID) {
			di--
		}
	}
	bottom := di // 底板垫在哪个窗口下面：当前窗口，并排时是几扇里最靠下的那扇
	if high {
		bottom = -1
	}
	fi, mi, low := -1, -1, -1 // 外框、底板、当前窗口之上最靠下的那个压边窗口，在 stack 里的位置
	spine := fuseSpineNum(a)  // 侧脊退回普通层时也压在外框边上：不算，否则外框再也回不到高一层（fuseSpineZ）
	for i, w := range stack {
		switch {
		case w.ID == f.frameID && f.frameID != 0:
			fi = i
		case f.split.hasID(w.ID):
			bottom = max(bottom, i)
		case w.ID == f.matID && f.matID != 0:
			mi = i
		case i < di && w.Layer == 0 && !f.has(w.ID) && w.ID != spine && edge(w.Frame):
			low = i
		}
	}
	want, ok := fuseZLift, true // ok：外框现在的前后与要的相符（外框不在屏上时没得比）
	// 拖着并排里的一扇（或单独一扇笔记的把手）、笔记正从侧脊飞回舞台时外框总在高一层：替身和铺底要盖住真窗口（fuseSplitStandIn、fuseFlyView）
	if low >= 0 && (f.split == nil || !f.split.live) && f.lift == nil && (f.fly == nil || !f.fly.in) {
		want, ok = fuseZAbove, fi < 0 || (fi > low && fi < di)
	}
	if want != fuseZLift { // 外框要退回普通层：笔记先退，外框才贴得到当前窗口上面
		a.fuseNoteZ(all, false)
	}
	if want != f.z || !ok {
		fuseSetZ(f, want)
		f.z = want
		a.fuseSpineZ()
	}
	if want == fuseZLift {
		a.fuseNoteZ(all, true)
	}
	// 置前请求尚未生效时，新窗口可能仍在底板下面。此时跟着它重排会把底板带到保留窗前面。
	waiting := f.split != nil && f.want != nil && bottom == di
	if f.matID != 0 && bottom >= 0 && mi != bottom+1 && !waiting {
		fuseSetMat(f, stack[bottom].ID)
	}
}

// fuseFollow：当前窗口到了 r——外框平移过去，舞台的左上角仍对着它。界面线程。
func (a *app) fuseFollow(r macos.Rect) {
	f := a.fuse
	dx, dy := int(math.Round(r.X-f.stage.X)), int(math.Round(r.Y-f.stage.Y))
	if dx == 0 && dy == 0 {
		return
	}
	fr := f.frame
	fr.X, fr.Y = fr.X+dx, fr.Y+dy
	a.fuseMoveTo(fr)
}

// fuseMoveTo：外框搬到 fr（屏幕坐标），底板和侧脊 / 面板跟着。
func (a *app) fuseMoveTo(fr mygo.Rectangle) {
	f := a.fuse
	f.closePreview()
	resized := fr.Width != f.frame.Width || fr.Height != f.frame.Height
	f.frame = fr
	stage := fuseOnScreen(fr, fuseStage(fr.Width, fr.Height))
	f.stage, f.strays = fuseRectOf(stage), true
	if f.win != nil {
		f.win.SetBounds(fr)
		if resized {
			f.previewRegion()
		}
	}
	if f.mat != nil && !f.matLag { // 合拢时底板晚一步：先留在原处盖着其余窗口（fuseMatLand）
		f.mat.SetBounds(stage)
	}
	a.shadeFollow()
	a.fuseApplyPanel()
}

// fuseWatch：按着鼠标键的时候盯着当前窗口——只是挪了位置（按着标题栏拖）就让外框、底板、侧脊跟着走（fuseTowStep），
// 大小变了（拖边缩放）就让外框淡出。监督循环 100ms 一拍，只靠它的话外框要隔一拍才跟上。
// 问一次窗口服务器约 0.3–0.5 毫秒，所以只在按着鼠标键时每 12ms 问一次，没按时只隔一会儿看一眼鼠标键；
// 应用自己挪窗口（没按鼠标键）由监督循环发现。在后台线程问，回界面线程挪外框；其余窗口在另一个 goroutine 里挪。
func (a *app) fuseWatch(f *fusion) {
	if a.panel == nil { // 无头测试：只有监督循环那一拍
		return
	}
	h := f.host
	go func() {
		// 其余停靠窗口跟着走：辅助功能挪一个窗口要几毫秒，几个窗口串着挪会拖慢外框这一路。只挪到最新的位置
		others := make(chan macos.Rect, 1)
		defer close(others)
		go func() {
			for r := range others {
				if ids := f.others.Load(); ids != nil && !f.done.Load() {
					for _, o := range *ids {
						h.Move(o, r.X, r.Y)
					}
				}
			}
		}()
		var chased, towed macos.Rect // 其余窗口上一次跟到的位置；外框上一次跟到的位置
		var catching atomic.Bool     // 上一次还没轮到就不再排
		for !f.done.Load() {
			if !fuseMouseDown() {
				towed = macos.Rect{}
				time.Sleep(fuseChaseIdle)
				continue
			}
			time.Sleep(fuseChaseEvery)
			if f.fill.dragging() && catching.CompareAndSwap(false, true) { // 正拖着文字：到左栏之前就要接住（fuseCatchTick）
				mygo.RunOnMain(func() { catching.Store(false); a.fuseCatchTick() })
			}
			if f.mark.Load() == nil { // 正从外框拖边，内部窗口是跟随方
				continue
			}
			if f.gone.Load() { // 外框已经淡出、还按着：用户拖边缩放的话，其余窗口和底板跟着当前窗口走
				if f.grab.Load() {
					a.fuseChase(f, h, &chased)
				}
				continue
			}
			chased = macos.Rect{}
			m := f.mark.Load()
			if m == nil || m.id != f.curID.Load() {
				continue
			}
			r, ok := h.Bounds(m.id)
			if !ok || fuseNear(r, m.r) || fuseNear(r, towed) {
				continue
			}
			if fuseSameSize(r, m.r) { // 只挪了位置：整个融合跟着走，不淡出
				towed = r
				a.fuseTowAsync(f, m.id, r)
				select { // 换成最新的位置，不排队
				case <-others:
				default:
				}
				others <- r
				continue
			}
			f.gone.Store(true) // 这一次已经交给界面线程：别重复排
			id := m.id
			mygo.RunOnMain(func() {
				// 鼠标不在窗口上（点了台前调度左侧、Dock、别的应用）：是系统或应用在改它，交给监督循环按「应用自己挪的」处理
				if a.fuse != f || f.cur.ID != id || f.resize != nil || f.split != nil || f.shot || !fuseGrabbing(r) || f.onShelf.Load() {
					f.gone.Store(f.adrift)
					return
				}
				a.fuseCastOff("按着鼠标，改了大小", true)
			})
		}
	}()
}

// fuseChase：拖动中（外框淡出着）其余停靠的窗口和底板跟着当前窗口走，不留在原处——
// 留在原处的话当前窗口挪开后露出一整块底板（用户 2026-12-12：「活动的时候背后总是有一个白底」）。
// 跟得比当前窗口慢一点，露出来的只是边上一条。只有一个窗口时底板藏着，没有要跟的。在 fuseWatch 的后台线程调。
func (a *app) fuseChase(f *fusion, h fuseHost, chased *macos.Rect) {
	ids := f.others.Load()
	id := f.curID.Load()
	if ids == nil || len(*ids) == 0 || id == 0 {
		return
	}
	r, ok := h.Bounds(id)
	if !ok || fuseNear(r, *chased) {
		return
	}
	resized := chased.W != r.W || chased.H != r.H
	*chased = r
	mygo.RunOnMain(func() {
		if a.fuse == f && f.adrift && f.mat != nil && f.cur.ID == id {
			f.mat.SetBounds(mygo.Rectangle{X: int(r.X), Y: int(r.Y), Width: int(r.W), Height: int(r.H)})
		}
	})
	for _, o := range *ids {
		if resized {
			_, _ = h.SetFrame(o, r)
		} else {
			h.Move(o, r.X, r.Y)
		}
	}
}

// fuseCastOff：当前窗口改了大小（用户拖边缩放），或应用自己挪了它——外框淡出、不再接鼠标，侧脊藏起。
// 只是被按着拖着走、大小没变的不到这里（fuseTowStep）。
// 按着鼠标键的时候其余停靠的窗口和底板跟着走（fuseChase）；应用自己挪的（没按鼠标键）它们留在原处、底板盖着，停稳后再过去。
// 只有这一个窗口时底板下面没有要盖的，藏起。停稳后外框在窗口的新位置合拢（fuseReform）。界面线程。
func (a *app) fuseCastOff(why string, grab bool) {
	f := a.fuse
	if f.adrift || f.shot {
		return
	}
	f.adrift, f.castFrom, f.drift = true, f.frame, fuseWander{}
	if f.tow.on { // 拖着窗口走到屏幕顶部、系统铺满：还原回拖之前的位置，不是松手时外框被带到的地方
		f.castFrom = f.tow.from
	}
	f.gone.Store(true)
	f.grab.Store(grab)
	if f.open {
		a.fuseSetOpen(false)
	} else if !f.card.pin {
		a.fuseCardClose("外框淡出")
	}
	a.fuseSetPark(f.park | fuseParkAdrift)
	if f.win != nil {
		f.win.SetIgnoreMouseEvents(true) // 淡出的外框不接鼠标：轨道上的按钮不能在看不见的地方被点到
	}
	if f.mat != nil && len(f.slots) == 1 {
		f.mat.Hide()
	}
	a.fuseRepaint()
	diag.Push("融合: 当前窗口在动，外框淡出（%s）", why)
}

// fuseWander：当前窗口没人碰、自己偏开了。多半不到一秒就自己回来（切换应用时常见），这期间外框留着，左栏照样能点。
type fuseWander struct {
	at   time.Time
	from macos.Rect // 偏开前在哪
}

const fuseDriftWait = 600 * time.Millisecond

// fuseDriftTick：还在等偏开的窗口回来时返回 true（这一拍不收拾外框）。回到原处就当没动过；等够了、大小变了、用户按下鼠标，照旧淡出。
func (a *app) fuseDriftTick(r macos.Rect, switched bool) bool {
	f := a.fuse
	d := f.drift
	if d.at.IsZero() {
		return false
	}
	took := fuseNow().Sub(d.at)
	switch {
	case switched || f.split != nil || f.grip != nil:
		f.drift = fuseWander{}
	case fuseNear(r, d.from):
		f.drift = fuseWander{}
		diag.Push("融合: 偏开的窗口 %dms 后回到原处，外框没动", took.Milliseconds())
	case took >= fuseDriftWait || !fuseSameSize(r, d.from) || fuseMouseDown():
		a.fuseCastOff(fmt.Sprintf("没按鼠标，应用自己挪的，偏开 %.0f,%.0f", r.X-d.from.X, r.Y-d.from.Y), false)
		f.still = 0 // 先淡出，下面几拍停稳了再到新位置合拢
	default:
		return true
	}
	return false
}

// fuseReform：当前窗口停稳了，外框已经挪到它的新位置（fuseFollow / fuseSettle）——淡回来，重新接鼠标。
// 侧脊由 fuseTick 接着按原因放回；底板等其余窗口挪过来再过去（fuseMatLand）。
func (a *app) fuseReform() {
	f := a.fuse
	f.adrift = false
	f.gone.Store(false)
	f.grab.Store(false)
	f.z = 0 // 外框相对当前窗口重排
	if f.win != nil {
		f.win.SetIgnoreMouseEvents(false)
	}
	if f.mat != nil && !f.matLag {
		fuseSetMat(f, f.matAnchor()) // 只有一个窗口时底板藏过：排回当前窗口下面（顺带显示）
	}
	a.fuseRepaint()
	diag.Push("融合: 窗口停稳，外框在 %d×%d@%d,%d 合拢", f.frame.Width, f.frame.Height, f.frame.X, f.frame.Y)
}

// fuseMatLand：其余窗口已经挪到新舞台（或没有要等的）——底板跟过去，排回当前窗口正下方。
func (a *app) fuseMatLand() {
	f := a.fuse
	if !f.matLag {
		return
	}
	f.matLag = false
	if f.mat != nil {
		f.mat.SetBounds(fuseOnScreen(f.frame, fuseStage(f.frame.Width, f.frame.Height)))
		fuseSetMat(f, f.matAnchor())
	}
}

// fuseSettle：当前窗口停稳了（外框已经平移到它的位置，这里只管大小）。大小和舞台对不上时：
//
//	· 外框围得住（不出屏幕可用区域）→ 外框改成正好围住它：用户缩放了窗口、应用按字符格对齐、固定大小的窗口；
//	· 围不住，而且是用户弄的（最大化、贴到屏幕半边、拉过了头）→ 外框占窗口想要的那块，窗口退进舞台，只请它一次；
//	· 围不住，是我们刚请它改大小而它不肯（最小尺寸比舞台大）→ 不再催，超出的部分压在外框的边下面。
func (a *app) fuseSettle(r macos.Rect) {
	f := a.fuse
	if math.Abs(r.W-f.stage.W) <= 1 && math.Abs(r.H-f.stage.H) <= 1 {
		return
	}
	x, y, w, h := int(math.Round(r.X)), int(math.Round(r.Y)), int(math.Round(r.W)), int(math.Round(r.H))
	work := fuseWorkArea(mygo.Point{X: x + w/2, Y: y + h/2})
	if hug := fuseHug(x, y, w, h); fuseInside(hug, work) {
		if hug != f.frame {
			f.keepRoom(hug)
			a.fuseMoveTo(hug)
			diag.Push("融合: 外框按窗口的大小重新围住 %d×%d@%d,%d", hug.Width, hug.Height, hug.X, hug.Y)
		}
		return
	}
	if fuseNow().Sub(f.askedAt) < fuseAskGrace {
		diag.Push("融合: 窗口 %d×%d 比舞台 %.0f×%.0f 大，应用不肯再小", w, h, f.stage.W, f.stage.H)
		return
	}
	fr, ok := fuseFit(x, y, w, h, work)
	if !ok {
		return
	}
	// 应用自己最大化（⌥ 点绿灯、双击标题栏、系统「填充」）：外框铺满，记下动之前的位置，双击 / 快捷键 / 菜单还原回去
	full := fuseFills(fr, work)
	if full {
		fr = work
	}
	from := f.frame
	if f.adrift {
		from = f.castFrom
	}
	f.dropRooms()
	a.fuseMoveTo(fr)
	if full && !fuseFills(from, work) {
		f.zoomed, f.unzoom = fr, from
	}
	f.askedAt = fuseNow()
	diag.Push("融合: 窗口放大到外框围不住，外框占 %d×%d@%d,%d，窗口退进舞台", fr.Width, fr.Height, fr.X, fr.Y)
	id, host, want := f.cur.ID, f.host, f.stage
	fuseAsync(func() { // 要等应用答复：不占界面线程。它落在哪，监督循环照样跟
		if _, err := host.SetFrame(id, want); err != nil {
			a.onMain(func() { diag.Push("融合: 窗口没能退进舞台: %v", err) })
		}
	})
}

// fuseSetPark：按原因决定侧脊藏不藏——有一个原因就藏，都没了才回来。
func (a *app) fuseSetPark(bits uint8) {
	f := a.fuse
	was := f.park
	f.park, f.parked = bits, bits != 0
	if f.parked {
		if was == 0 {
			f.setSpineTip(fuseSpineTip{})
			f.tools.stopSample()
			f.tools.revision.Add(1)
		}
		f.tools.stopWatches()
		f.cancelScope()
		f.closeOverview()
	}
	hid := was&^fuseParkAway != 0
	if (was^bits)&fuseParkAway != 0 && a.panel != nil {
		a.panel.Invalidate() // 侧脊上的发送目标角标跟着变
	}
	if (was != 0) == (bits != 0) && hid == f.hidesSpine() {
		return
	}
	if a.panel != nil && !f.shot {
		f.spineOut++
		if f.hidesSpine() {
			a.fuseFadeSpine(f)
		} else {
			if !a.panel.IsVisible() {
				a.panel.ShowInactive()
			}
			a.panel.Invalidate() // 从淡出的样子淡回来（fuseSpineView）
		}
	}
	if !f.parked {
		diag.Push("融合: 侧脊回来")
		return
	}
	var why []string
	for i, name := range fuseParkNames {
		if bits&(1<<i) != 0 {
			why = append(why, name)
		}
	}
	if !f.hidesSpine() {
		diag.Push("融合: 暂停（%s），侧脊留着", strings.Join(why, "、"))
		return
	}
	diag.Push("融合: 侧脊让开（%s）", strings.Join(why, "、"))
}

// fuseShotHide / fuseShotShow：「截图时隐藏 Toskr」——截图期间外框和侧脊都藏起，截完照原样回来。
func (a *app) fuseShotHide() {
	f := a.fuse
	if f == nil || f.shot {
		return
	}
	a.fuseSetOpen(false)
	a.fuseCardClose("截图")
	f.closeOverview()
	f.shot = true
	f.setSpineTip(fuseSpineTip{})
	f.tools.revision.Add(1)
	f.cancelScope()
	f.tools.stopWatches()
	f.closePreview()
	f.dropGuide.close()
	if f.railDrag != nil {
		f.railDrag.remove.close()
	}
	if f.win != nil {
		f.win.Hide()
	}
	if f.mat != nil {
		f.mat.Hide()
	}
	if a.panel != nil {
		a.panel.Hide()
	}
}

func (a *app) fuseShotShow() {
	f := a.fuse
	if f == nil || !f.shot {
		return
	}
	f.shot = false
	f.z = 0 // 重新显示后层级要重排
	if f.win != nil {
		f.win.ShowInactive()
	}
	fuseSetMat(f, f.matAnchor()) // 直接排到当前窗口下面：先显示到最前的话会盖住应用一下
	if a.panel != nil && !f.hidesSpine() {
		a.panel.ShowInactive()
	}
}

// fuseTakePanel：面板让位——停掉伴随停靠与贴边滑走，收成侧脊，压在最上层，并把键盘让给停靠的应用。
func (a *app) fuseTakePanel() {
	a.fuseByeNow() // 上一份融合还在淡出：先收掉，面板回原位后再记进融合前的位置
	f := a.fuse
	a.closeGroupPeek("进入融合", false)
	a.closeClipPeek("进入融合", false)
	a.menuOpen, a.holdOpen = false, false
	a.stopCompanionTracking()
	if a.panel == nil {
		return
	}
	f.prev, f.prevShown = a.panel.Bounds(), a.panel.IsVisible() && !a.panelHiding
	if a.edgeHidden && a.edge != nil { // 正贴边滑出着：记展开时的位置
		f.prev.X, f.prev.Y = a.edge.pos(a.edge.shownAt())
	}
	a.edgeAnimSeq++ // 作废进行中的滑动
	a.edge, a.edgeHidden, a.edgeAway, a.panelHiding = nil, false, 0, false
	a.panel.SetAlwaysOnTop(true)
	a.fuseApplyPanel()
	// 融合期间的玻璃画在底板上（fusePanelGround），退出时换回整窗材质
	a.panel.SetVibrancy(mygo.VibrancyNone)
	a.fuseHideKey() // 从命令面板进来时面板拿着键盘：让给停靠的应用
	if !a.panel.IsVisible() {
		a.panel.ShowInactive()
	}
	a.panel.Invalidate()
}

// fuseApplyPanel 按展开 / 收回把面板窗口摆到融合框右缘。
func (a *app) fuseApplyPanel() {
	f := a.fuse
	if f == nil || a.panel == nil {
		return
	}
	r := a.fusePanelBounds()
	a.fuseResetSlide(f)
	a.placed = r
	a.edgeMachineUntil = time.Now().Add(250 * time.Millisecond)
	a.panel.SetMinimumSize(fuseSpineW, min(panelMinH, r.Height)) // 侧脊比面板的最小宽度窄：先放开限制再设位置
	a.panel.SetMaximumSize(0, 0)
	// 融合期间面板不能拖边缩放：它的大小由外框定；而且可缩放窗口的缩放热区伸到自己边缘之外，
	// 侧脊离舞台只有 fuseGap，会把停靠窗口右边缘的热区盖掉（用户 2026-12-12 报右边缘拉不动）。退出时放开（fuseClose）
	a.panel.SetResizable(false)
	a.panel.SetBounds(r)
	a.followHUD()
	// 收着的侧脊是外框的一部分：不要窗口阴影和描边（否则像一颗浮在外框上的胶囊，影子还落在应用窗口上）。展开成面板时照常有
	a.panel.SetHasShadow(f.open)
	a.fuseCardRegion(f)
}

func (a *app) fusePanelBounds() mygo.Rectangle {
	f := a.fuse
	if f.cardWide() {
		return a.fuseCardWindow(f)
	}
	w, _ := panelSize(a.store.Settings())
	r := fusePanelRect(f.frame, w, f.open)
	if f.open { // 展开的面板收进屏内：融合被拖到屏幕边缘之外时，快捷键叫出来的面板也要看得见
		r = fuseClamp(r, fuseWorkArea(mygo.Point{X: r.X + r.Width/2, Y: r.Y + r.Height/2}))
	}
	return r
}

// fusePanelHit：面板窗口现在实际在哪——判断光标在不在它上面用这个。整个落在屏幕之外的窗口，系统会把它挪到最近的一块屏上
// （2026-12-12 实测），和 fusePanelBounds 算出来的位置不一样；槽位不在屏上时侧脊本来就藏着（fuseParkOff），这里是兜底。
// 没有窗口或窗口藏着时按算出来的。
func (a *app) fusePanelHit() mygo.Rectangle {
	if f := a.fuse; f != nil && f.slide.active && f.slide.frame.Width > 0 {
		return f.slide.frame
	}
	if a.fuse != nil && a.fuse.cardWide() { // 旁边开着卡片：只算侧脊那一条
		r := a.fusePanelBounds()
		if a.panel != nil && a.panel.IsVisible() {
			r = a.panel.Bounds()
		}
		r.X, r.Width = r.X+r.Width-fuseSpineW, fuseSpineW
		return r
	}
	if a.panel != nil && a.panel.IsVisible() {
		return a.panel.Bounds()
	}
	return a.fusePanelBounds()
}

// 确认、菜单和快捷键唤出同时阻止失焦收回与移出收回。
// 只按眼前真有的事项保持展开：选窗、菜单、等确认的发送。快捷键唤出的「保持展开」（holdOpen）不算——
// 融合里面板贴着外框拖不动，那个标记解除不了，点哪都收不回侧脊（用户 2026-12-15 报「主面板关不掉」）。
func (a *app) fuseHoldPanel() bool {
	return a.batch != nil || a.menuOpen || len(a.pending) > 0 || len(a.enterAsk) > 0 || a.fuseMenuHeld()
}

// 融合 ▾ 菜单是原生菜单：打开期间面板会失焦，选中的项要等菜单关掉后的下一帧才送达菜单按钮。
// 侧脊这时收回就不画那个按钮，选择静默丢失（用户 2026-12-15：点「融合介绍」没反应）。
// 菜单构建时记下时刻；菜单开着、或打开 / 关掉不到 fuseMenuGrace 时不收回。按时刻放开，不靠面板重画。
func (a *app) fuseMenuHoldMark() {
	if f := a.fuse; f != nil {
		if f.menuAt.IsZero() {
			diag.Push("融合: 打开融合菜单")
		}
		f.menuAt = fuseNow()
	}
}

const fuseMenuGrace = 300 * time.Millisecond

// fuseMenuTracking / fuseMenuEnded：原生菜单此刻开着、上次关掉的时刻（测试替换）。
var (
	fuseMenuTracking = macos.MenuTracking
	fuseMenuEnded    = macos.MenuTrackingEnded
)

// fuseMenuHeld：融合 ▾ 菜单开着或刚关掉。过了宽限就放开并记一行。
func (a *app) fuseMenuHeld() bool {
	f := a.fuse
	if f == nil || f.menuAt.IsZero() {
		return false
	}
	now := fuseNow()
	if fuseMenuTracking() || now.Sub(f.menuAt) < fuseMenuGrace {
		return true
	}
	if end := fuseMenuEnded(); end.After(f.menuAt) && now.Sub(end) < fuseMenuGrace {
		return true
	}
	f.menuAt = time.Time{}
	diag.Push("融合: 融合菜单关了，侧脊照常收回")
	return false
}

// fuseRailMenuTick：左栏、侧脊的菜单关掉后，把键盘还给停靠的应用。总览和介绍自己要用外框的键盘，面板和卡片开着时要用面板的键盘，不还。
func (a *app) fuseRailMenuTick(f *fusion) {
	if !f.railMenu || a.fuseMenuHeld() {
		return
	}
	f.railMenu = false
	if f.overview == nil && f.tour == nil {
		f.yieldFrameKey()
		if !f.busy() {
			a.fuseYieldKey()
		}
	}
}

// fuseSetOpen 展开或收回侧脊。收回时若面板拿着键盘，让给停靠的应用。
func (a *app) fuseSetOpen(open bool) {
	f := a.fuse
	if f == nil || f.open == open {
		return
	}
	f.open, f.armed, f.hoverN, f.awayAt = open, false, 0, time.Time{}
	if f.win != nil && (len(f.tools.runs) > 0 || f.tools.sample != nil) {
		f.win.Invalidate()
	}
	f.editing = false
	f.panelFocus = open
	if open {
		f.slide.fromCard = f.cardWide()
		a.fuseCardDrop(f)
		f.card.fading = false
		f.setSpineTip(fuseSpineTip{})
		f.cancelScope()
		f.closeOverview()
		f.priorPick = slices.Collect(a.chosen.All())
	} else {
		a.fuseDismissBatch()
		a.fuseNaming, a.shelf.view = nil, nil
		f.priorPick = nil
		f.waitLeave = fuseOverSpine(fuseCursor(), a.fusePanelBounds())
		a.holdOpen = false
		f.slide.leavingTools = f.tools.visible
		f.tools.stopSample()
		f.tools.visible = false
		f.tools.answer.stop()
		a.closeGroupPeek("侧脊收回", false)
		a.closeClipPeek("侧脊收回", false)
		a.menuOpen, a.quickOpen, a.pickOpen, a.secMenuOpen = false, false, false, ""
	}
	a.fuseSlidePanel()
	a.fuseSpineZ() // 展开成面板时置顶，收回时跟着外框
	if !open {
		a.fuseYieldKey()
		if f.hidesSpine() && a.panel != nil { // 让开期间被快捷键叫出来过：收回时接着藏
			a.panel.Hide()
		}
	}
	if a.panel != nil {
		a.panel.Invalidate()
	}
	if open {
		diag.Push("融合: 侧脊展开")
	} else {
		diag.Push("融合: 侧脊收回")
	}
}

// fuseYieldKey：面板若拿着键盘就让出去。面板不激活应用：它是键盘窗口时，停靠的应用即使在前台也收不到按键。
// 取消激活交还，面板留在屏上（keyback.go）。原来一律藏一下再显示：侧脊和旁边的卡片整个消失一帧，
// 从卡片里发一条、收起卡片时都看得见闪（用户 2026-12-24），键盘还会转给外框，粘贴前要再还一次。
// 150ms 后键盘仍在面板就退回原做法；这期间又点了面板（OnFocus 清掉 yieldUntil）或另有一次交还的不算。
func (a *app) fuseYieldKey() {
	if !fusePanelKeyed(a) {
		return
	}
	f, until := a.fuse, time.Now().Add(600*time.Millisecond)
	a.yieldUntil = until // 先记下：交还时当场就会失焦，不算用户点走
	if !fuseHandBack() {
		diag.Push("融合: Toskr 在前台，面板交还键盘改为藏一下再显示")
		a.fuseHideKey()
		return
	}
	fuseKeyLater(func() {
		if a.fuse != f || f.done.Load() || !a.yieldUntil.Equal(until) {
			return
		}
		if !fusePanelKeyed(a) {
			diag.Push("融合: 面板交还键盘，面板不藏")
			return
		}
		diag.Push("融合: 面板交还键盘 150ms 后键盘仍在面板，改为藏一下再显示")
		if f.win != nil && f.win.IsVisible() {
			a.fuseYieldAll(f)
		} else {
			a.fuseHideKey()
		}
	})
}

// fuseHideKey：原做法，藏一下再不取焦点地显示（同 yieldPanelFocus）。进入融合时面板本来就在换样子，照旧用它；别处只作兜底。
func (a *app) fuseHideKey() {
	if !fusePanelKeyed(a) {
		return
	}
	a.yieldUntil = time.Now().Add(600 * time.Millisecond)
	fusePanelBlink(a)
}

// 交还面板键盘的几步。测试换掉它们。
var (
	fusePanelKeyed = func(a *app) bool { return a.panel != nil && a.panel.IsFocused() }
	fusePanelBlink = func(a *app) { a.panel.Hide(); a.panel.ShowInactive() }
	fuseHandBack   = handBackKey
	fuseKeyLater   = func(fn func()) { time.AfterFunc(150*time.Millisecond, func() { mygo.RunOnMain(fn) }) }
)

// toskrKeyWindow：此刻拿着键盘的 Toskr 窗口（面板、剪贴速览、详情窗、外框、底板），都没有时为空。
func (a *app) toskrKeyWindow() (string, *mygo.Window) {
	names := []string{"面板", "剪贴速览", "详情窗", "融合外框", "融合底板"}
	ws := []*mygo.Window{a.panel, a.cp.win, a.detailWin, nil, nil}
	if f := a.fuse; f != nil {
		ws[3], ws[4] = f.win, f.mat
	}
	for i, w := range ws {
		if w != nil && w.IsFocused() {
			return names[i], w
		}
	}
	return "", nil
}

// 切换桌面时外框和成员可能先后离屏。只有成员仍在、系统也查不到原外框或它已被隐藏时才补建。
// 沿用原来的融合和归位清单，下一拍看见新外框再恢复跟随。
func (a *app) fuseRecoverFrame(stack []macos.StackWin, at map[uint32]int) {
	f := a.fuse
	if a.shot != nil || fuseMouseDown() || !slices.ContainsFunc(f.slots, func(s *fuseSlot) bool {
		i, ok := at[s.ID]
		return ok && stack[i].PID == s.PID && !fuseFullDisplay(stack[i].Frame)
	}) {
		f.frameLost = 0
		return
	}
	if f.frameLost++; f.frameLost < fuseLostTicks || (f.frameLost-fuseLostTicks)%20 != 0 {
		return
	}
	if pid, ok := f.host.Owner(f.frameID); ok && pid == a.sys.SelfPID() && (f.win == nil || f.win.IsVisible()) {
		return // 仍在另一个桌面，不把它拉过来
	}
	oldFrame, oldMat := f.frameID, f.matID
	if f.win != nil {
		f.win.Destroy()
	}
	if f.mat != nil {
		f.mat.Destroy()
	}
	f.frameID, f.matID, f.age = 0, 0, 0
	f.strays = true
	a.fuseOpenFrame()
	diag.Push("融合: 成员仍在，重建外框 %d → %d、底板 %d → %d", oldFrame, f.frameID, oldMat, f.matID)
}

// fuseFrameNudge：外框窗口被系统挪了位置（台前调度开着时把外框推离屏幕左侧缩略图那一条；实机 2026-12-16 右移 16 点）。
// 舞台、侧脊、停靠窗口还按原来的位置摆：舞台左边露出一条缝（洞里透出桌面），侧脊右边多出一截外框。
// 连着两拍都这样就整体跟过去（外框、侧脊、底板，当前窗口 / 并排的几扇平移到新舞台，同拖外框走 moveStage），
// 不往回挪：挪回去系统还会再推，来回抢。当前窗口收在台前调度左侧时只挪外框，窗口回到台上时按新舞台归位。
// 大小变了的不算（那是自己在改外框大小的途中）；外框在动、在摆、按着鼠标时不判断。true = 跟过去了。
// fuseShelfOn：台前调度左侧那一条在 work 这块屏上（有收着的缩略图）。
func fuseShelfOn(stack []macos.StackWin, work mygo.Rectangle) bool {
	return slices.ContainsFunc(stack, func(w macos.StackWin) bool {
		return w.Shelved && w.Frame.X >= float64(work.X) && w.Frame.X < float64(work.X+work.Width)
	})
}

// fuseShelfLearn：外框被系统往右推开、这块屏上有台前调度左侧条——记下推到离工作区左缘多远，下次进融合直接摆在条外。
func (a *app) fuseShelfLearn(stack []macos.StackWin, from, to mygo.Rectangle) {
	work := fuseWorkArea(mygo.Point{X: to.X + to.Width/2, Y: to.Y + to.Height/2})
	inset, known := to.X-work.X, a.store.Settings().FuseShelfInset
	// 已经让到记下的位置还被推：不是左侧条的缘故（或条变宽了），不再往大里记——否则每次进融合都更窄
	if to.X <= from.X || inset <= 0 || inset > work.Width/4 || !fuseShelfOn(stack, work) || inset == known || known > 0 && from.X >= work.X+known {
		return
	}
	diag.Push("融合: 记下台前调度左侧条外的起点：离工作区左缘 %d", inset)
	a.patchSettings(func(s *store.Settings) { s.FuseShelfInset = inset })
}

// fuseShelfClear：进融合时这块屏上有台前调度左侧条，外框左缘让到上次被系统推到的位置（右缘不动、宽度收窄），
// 省得摆好之后被推开再整体跟过去的那一跳。收窄后放不下融合就照旧摆，交给 fuseFrameNudge 跟。
func (a *app) fuseShelfClear(stack []macos.StackWin, fr mygo.Rectangle) mygo.Rectangle {
	inset := a.store.Settings().FuseShelfInset
	work := fuseWorkArea(mygo.Point{X: fr.X + fr.Width/2, Y: fr.Y + fr.Height/2})
	x, right := work.X+inset, fr.X+fr.Width
	if inset <= 0 || fr.X >= x || right-x < fuseMinW || !fuseShelfOn(stack, work) {
		return fr
	}
	diag.Push("融合: 台前调度左侧条开着，外框左缘从 %d 让到 %d", fr.X, x)
	return mygo.Rectangle{X: x, Y: fr.Y, Width: right - x, Height: fr.Height}
}

// fuseSlideMax：外框和台上的窗口一起偏开时最多等这么多拍（约 3 秒），还不回来就当真的被挪了。
const fuseSlideMax = 30

// sliding：正在切桌面。动画途中窗口服务器报的位置一路在变，用手指滑到一半还会停住：整块桌面一起滑，外框偏开多少，
// 台上的窗口也偏开多少，外框窗口自己记的位置却没变。换显示器时它自己记的位置也变，台前调度推外框时窗口不跟着偏，都不算。
func (f *fusion) sliding(stack []macos.StackWin, at map[uint32]int) bool {
	i, on := at[f.frameID]
	if f.frameID == 0 || !on || f.moving() || fuseMouseDown() {
		return false
	}
	r, home := stack[i].Frame, fuseRectOf(f.frame)
	if fuseNear(r, home) || !fuseSameSize(r, home) || f.win != nil && !fuseNear(fuseRectOf(f.win.Bounds()), home) {
		return false
	}
	return slices.ContainsFunc(f.slots, func(s *fuseSlot) bool {
		j, on := at[s.ID]
		if !on || stack[j].PID != s.PID || stack[j].Shelved {
			return false
		}
		w, spot := stack[j].Frame, f.spotOf(s)
		return math.Abs(w.X-spot.X-(r.X-home.X)) <= 1 && math.Abs(w.Y-spot.Y-(r.Y-home.Y)) <= 1
	})
}

func (a *app) fuseFrameNudge(f *fusion, stack []macos.StackWin, at map[uint32]int) bool {
	i, on := at[f.frameID]
	if f.frameID == 0 || !on || f.moving() || f.placing || f.aligning || fuseMouseDown() {
		f.nudged = 0
		return false
	}
	r := stack[i].Frame
	if math.Abs(r.W-float64(f.frame.Width)) > 1 || math.Abs(r.H-float64(f.frame.Height)) > 1 || fuseNear(r, fuseRectOf(f.frame)) {
		f.nudged = 0
		return false
	}
	if f.nudged++; f.nudged < 2 || !fuseNear(r, f.nudgeAt) { // 头一眼看到，或者还在动：停住了再跟
		f.nudged, f.nudgeAt = 1, r
		return false
	}
	f.nudged = 0
	to := mygo.Rectangle{X: int(math.Round(r.X)), Y: int(math.Round(r.Y)), Width: f.frame.Width, Height: f.frame.Height}
	diag.Push("融合: 外框被系统从 %d,%d 挪到 %d,%d，整体跟过去", f.frame.X, f.frame.Y, to.X, to.Y)
	a.fuseShelfLearn(stack, f.frame, to)
	cur, from := f.cur, f.stage
	var pair *fuseSplit
	if f.split != nil {
		pair = f.split.clone()
	}
	a.fuseMoveTo(to)
	if cur.away {
		return true
	}
	stage := f.stage
	f.placing = true
	// 是我们请它挪的：它挪到新舞台不算「应用自己挪的」，外框不淡出
	f.askedAt = fuseNow()
	fuseAsync(func() { // 要等应用答复：不占界面线程
		err := f.moveStage(cur, pair, from, stage, true)
		a.onMain(func() {
			f.placing = false
			if a.fuse != f {
				return
			}
			if err != nil {
				diag.Push("融合: 外框被挪后窗口没跟到新舞台: %v", err)
				f.strays = true
				if f.split == nil {
					cur.returning = true // 停稳后按「回到原舞台」再请它一次
				} else {
					a.fusePlaceSplitAs(f, f.split.clone(), f.cur, true, nil) // 按原比例在新舞台重摆；不是用户要的，摆不成不弹提示
				}
			} else if pair != nil && f.split != nil && slices.Equal(f.split.slots, pair.slots) {
				f.split.frames = pair.frames
			}
		})
	})
	return true
}

// fuseTick：监督循环一拍（界面线程，约 0.1 秒）。只问窗口服务器与光标位置，不走辅助功能——应用卡住时不会拖住界面。
func (a *app) fuseTick() {
	if f := a.fuse; f != nil && f.cover && !f.veilAt.IsZero() && fuseNow().Sub(f.veilAt) > fuseVeilEndMax+fuseAskGrace {
		f.uncover() // 几扇窗一起换位置时盖的盖板（fuseVeilHold）：改大小期间监督循环停着，应用一直不答复也露出来
		a.fuseRepaint()
	}
	if len(a.fuseOwed) > 0 && !a.fuseGiving && !a.quitting && !fuseNow().Before(a.fuseDeskCheck) {
		a.fuseDeskCheck = fuseNow().Add(2 * time.Second)
		a.fuseRetryDesktop()
	}
	if !a.fuseRecoverAfter.IsZero() && !a.quitting && !fuseNow().Before(a.fuseRecoverAfter) {
		if fuseSys.Locked() {
			a.fuseRecoverAfter = fuseNow().Add(time.Second)
		} else {
			a.fuseRecoverAfter = time.Time{}
			diag.Push("融合: 会话已解锁，继续窗口归位")
			a.fuseRecoverAtStart()
		}
	}
	if f := a.fuse; f != nil && !f.adrift && !f.tow.on && f.resize == nil && f.railSort.active == "" {
		a.fuseSnapshot()
	}
	if len(a.fusePending) != 0 {
		a.fuseCheckRestart()
	}
	f := a.fuse
	if f == nil {
		return
	}
	showKeys := false
	defer func() {
		f.numberHints(showKeys)
		// Esc 也可能由前台应用接收，指针停住时外框没有新一帧。
		if d := f.railDrag; d != nil {
			if d.remove.win != nil && !d.valid(a, f) {
				d.remove.close()
			}
			if len(d.cards) > 0 && (!d.valid(a, f) || !fuseCanCapture()) {
				clear(d.cards)
				if f.win != nil {
					f.win.Invalidate()
				}
			}
		}
		if a.fuse == f && f.preview != nil {
			a.fusePreviewTick(f)
		}
		if a.fuse == f && f.viewMenu != nil {
			a.fuseViewMenuTick(f)
		}
		if a.fuse == f && f.scenePop != nil {
			a.fuseScenePopTick(f)
		}
		if a.fuse == f && f.cardOn() {
			a.fuseCardTick(f)
		}
		if a.fuse == f {
			a.fuseOffworkTick(f)
		}
		if a.fuse == f {
			a.fuseRailMenuTick(f)
		}
		if a.fuse == f && (len(f.tools.markerHits) > 0 || f.tools.hover.id != "") {
			a.fuseMarkerTick(f)
		}
		if a.fuse == f {
			a.fusePingTick(f)
			a.fuseAwakeTick(f)
		}
	}()
	a.fuseEntryOverviewTick(f)
	a.fuseTourTick(f)
	a.fuseGroupTick(f)
	a.fuseFocusTick(f)
	if f.tools.picking != nil && !f.canMark() {
		f.cancelScope()
	}
	if f.shot {
		return // 截图期间外框和侧脊都藏着：不判断、不显示
	}
	if rs := f.resize; rs != nil {
		f.pickID.Store(0)
		// 外框随光标移动时局部坐标可能没变，补读屏幕坐标，也处理在窗外松手。
		if !rs.up {
			a.fuseResizeTo(fuseCursor(), !fuseMouseDown(), false)
		}
		if f.strays && rs.edge != fusePan {
			a.fuseAlign()
		}
		return
	}
	was, stack := f.stack, a.fuseStackNow(f.host)
	stack = a.fuseNoteBlur(stack)
	f.stack = stack
	if !f.stageMgr && slices.ContainsFunc(stack, func(w macos.StackWin) bool { return w.Shelved }) {
		f.stageMgr = true
	}
	a.fuseNewWinTick(f, was, stack)
	at := make(map[uint32]int, len(stack)) // 窗口号 → 自顶向下第几个
	for i, w := range stack {
		at[w.ID] = i
	}
	if i, on := at[f.frameID]; f.frameID != 0 && (!on || stack[i].PID != a.sys.SelfPID()) {
		for _, s := range f.slots {
			s.lost = 0
		}
		if !f.cur.away {
			f.cur.away = true
			f.sync()
		}
		f.want, f.call = nil, nil
		if f.cover { // 盖板也撤：回来时不该还盖着
			f.uncover()
			a.fuseRepaint()
		}
		a.fuseSetPark(f.park | fuseParkSpace)
		a.fuseHear() // 人在别的桌面，AI 停下来也要提醒（fusion_ping.go）
		a.fuseRecoverFrame(stack, at)
		return
	}
	f.frameLost = 0
	if !f.sliding(stack, at) {
		f.slid = 0
	} else if f.slid < fuseSlideMax {
		if f.slid++; f.slid == 2 { // 只有一拍的多半是自己刚挪外框、窗口服务器还没跟上
			diag.Push("融合: 外框和窗口一起偏开，在切桌面，先不跟")
		}
		f.nudged, f.drift = 0, fuseWander{}
		return
	}
	if a.fuseFrameNudge(f, stack, at) {
		return // 这一拍读到的窗口位置是挪之前的：下一拍再看
	}
	// 外框出现后的第 2 拍才淡进来（fuseFrameView 按 f.age 画）。2026-12-12 实测：不这样做时 38 次进入里 6 次外框整个是空的，
	// 之后没有东西变就一直空着；第 2、6 拍各补画一次同样的内容，52 次里仍 4 次；改成淡入后 60 次里 0 次。
	// 原因是推断，没有追到底：窗口刚显示时画的头两帧没到屏上，而渲染只提交变了的地方——淡入的每一帧整个外框都在变
	if f.age < fuseFreshTicks {
		if f.age++; f.age == fuseFreshTicks {
			a.fuseRepaint()
		}
	}
	// 各个窗口还在不在；在屏上的里面最上面的那个是当前窗口
	var top *fuseSlot
	for _, s := range slices.Clone(f.slots) {
		if i, on := at[s.ID]; on && stack[i].PID == s.PID {
			s.lost, s.tabWait, s.tabNext, s.heir, s.seen = 0, 0, 0, 0, fuseNow()
			r := stack[i].Frame
			// 台前调度把它收到了左侧（前台换成了别的应用）：屏上那块是缩略图，不跟、不挪它，等它回来（用户 2026-12-15：外框追着缩略图乱跳）
			shelved := stack[i].Shelved
			full := !shelved && !fuseNear(r, f.stage) && fuseFullDisplay(r)
			reason := macos.UnknownAbsence
			switch {
			case full:
				reason = macos.FullScreen
			case shelved:
				reason = macos.StageShelf
			}
			a.fuseAbsence(s, reason)
			if away := full || shelved; away != s.away {
				s.away = away
				f.sync()
				if shelved {
					diag.Push("融合: %s 的窗口 %d 收进台前调度左侧", s.Bundle, s.ID)
				}
				if !away && !fuseNear(r, f.stage) {
					// 用全屏前的舞台还原，不让播放器返回时的临时尺寸改变整组窗口。台前调度放回来的位置也可能偏一点。
					s.returning = true
					f.strays = true
				}
			}
			if shelved {
				continue // 缩略图不算「最上面的那个」
			}
			if top == nil || i < at[top.ID] {
				top = s
			}
			continue
		}
		if s.own != nil && (f.placing || s.lost < fuseLostTicks) && f.host.OnScreen(s.ID) {
			// 笔记窗刚露出来，窗口服务器的列表里还没有它：窗口自己说显示着，先不算离开。原来马上记成「不在」，
			// 摆横排时恰好来这一拍，笔记就被撤成独立窗口（用户 2026-12-27，43 次里 9 次）
			if !f.placing {
				s.lost++
			}
			continue
		}
		if a.fuseTabHold(f, s, was, stack) {
			return
		}
		if !s.away {
			s.away = true
			f.sync()
		}
		if s.lost++; s.lost >= fuseLostTicks {
			a.fuseMissing(s)
			if a.fuse != f {
				return
			}
		}
	}
	a.fuseCallTick(f, top)
	if p := f.split; p != nil && !f.placing {
		if i := slices.IndexFunc(p.slots, func(s *fuseSlot) bool { return s.away }); i >= 0 {
			f.keepSeats(p)
			a.fuseSplitLose(p.slots[i], "不在当前桌面")
		}
	}
	if f.placing {
		return // 后台在摆并排：窗口位置和最上面的窗口都在变，摆好再看（不然会把半宽的窗口当成被挪走，或在两扇之间来回认当前窗口）
	}
	if top == nil || top.away {
		a.fuseCastOff("不在最上面", false)
		if f.mat != nil && f.mat.IsVisible() {
			f.mat.Hide()
		}
		return
	}
	grace := fuseWantGrace
	if f.want != nil && f.want.away && f.pickID.Load() == f.want.ID {
		grace = 2 * time.Second // 跨桌面退出全屏的动画可能比普通置前更长
	}
	if f.want != nil && (top == f.want || !slices.Contains(f.slots, f.want) || fuseNow().Sub(f.wantAt) > grace) {
		f.want = nil
	}
	if f.want == nil && f.cover && (f.veilAt.IsZero() || fuseNow().Sub(f.veilAt) > fuseVeilEndMax) { // 新窗口到了（或等不到了）：盖板淡掉
		f.uncover()
		a.fuseRepaint()
	}
	if f.want == nil && top != f.cur { // 用 ⌘Tab、点 Dock 换到了另一个停靠的应用：认它
		if pg := f.parkedOf(top); pg != nil { // 它在收起的一页里：恢复整页（fusion_page.go）
			a.fuseOpenPage(pg, top, true)
		} else {
			a.fuseSetCur(top, "到了最上面")
		}
	}
	if a.fuseSeatTick(f) {
		return
	}
	di, on := at[f.cur.ID]
	if !on || f.cur.away {
		return
	}
	// 当前窗口动了。按着鼠标拖、大小没变：外框、底板、侧脊跟着平移，不淡出（fuseTowStep，fuseWatch 每 12ms 跟一步，这里补一拍）。
	// 改了大小，或应用自己挪了它：外框淡出、侧脊藏起，不追。位置以窗口服务器看到的为准。停稳且松开鼠标后，
	// 外框挪到它的新位置（大小对不上的话重新围一次，fuseSettle），淡出过的淡回来，其余窗口摆到同一个位置（fuseAlign），
	// 整个融合还是一个整体。我们刚请它改过位置的那一小段里它动不算。
	r := stack[di].Frame
	// Chrome 置前几百毫秒后可能才恢复之前屏幕上的位置。短时间内只把点选的窗口接回，
	// 不让外框和其余成员跟着跑。用户自己拖动、切换或超时就让出控制。
	if f.pickID.Load() != 0 && (fuseMouseDown() || fuseNow().Sub(f.wantAt) > fuseAskGrace) {
		f.pickID.Store(0)
	}
	picked := top == f.cur && f.pickID.Load() == f.cur.ID
	first := f.seenID != f.cur.ID // 刚换的当前窗口：第一眼不算它动了
	stable := !first && fuseNear(r, f.seen)
	if f.grip != nil { // 按着笔记窗的把手：窗口不动，按光标走替身、看落点（fusion_stash.go）
		a.fuseGripTick()
		stable = false
	} else if f.split != nil {
		stable = a.fuseSplitTick(stack, at)
	} else {
		prev := f.seen
		f.see(r)
		if stable {
			f.still++
		} else {
			f.still, f.loose = 0, true
			down := fuseMouseDown()
			// 拖着走的时候松手那一下窗口可能还在动：仍算拖着走，不因为没按着就淡出。
			// 拖着走只看按着鼠标：快拖时自绘标题栏的应用窗口落后光标好几十点，按光标位置判断会让外框淡出
			if !first && !picked && !f.adrift && (down || f.tow.on || fuseNow().Sub(f.askedAt) >= fuseAskGrace) {
				if (down || f.tow.on) && fuseSameSize(r, prev) {
					a.fuseTowStep(r)
				} else if !down && !f.onShelf.Load() && fuseSameSize(r, prev) {
					if f.drift.at.IsZero() {
						f.drift = fuseWander{at: fuseNow(), from: prev}
						diag.Push("融合: 没按鼠标，窗口偏开 %.0f,%.0f，先等它回来（台前调度开着=%v）", r.X-prev.X, r.Y-prev.Y, macos.StageManagerOn())
					}
				} else {
					held := fuseGrabbing(r) && !f.onShelf.Load()
					why := "没按鼠标，应用自己挪的"
					switch {
					case held:
						why = "按着鼠标，改了大小"
					case f.onShelf.Load():
						why = "拖着台前调度左侧的缩略图，台前调度在放它回台上"
					case down:
						why = "按着鼠标但不在窗口上，系统或应用挪的"
					}
					a.fuseCastOff(why, held)
				}
			}
		}
	}
	if a.fuseDriftTick(r, first) {
		return
	}
	if f.split == nil && f.still >= fuseStillTicks && !fuseMouseDown() {
		// 进全屏的转场会先经过最大化尺寸，稍后才切桌面。只在占满工作区时多等几拍。
		if !picked && f.loose && f.still < 10 && !fuseNear(r, f.stage) {
			center := mygo.Point{X: int(r.X + r.W/2), Y: int(r.Y + r.H/2)}
			if fuseNear(r, fuseRectOf(fuseWorkArea(center))) {
				return
			}
		}
		if f.cur.returning || picked {
			f.cur.returning = false
			if !fuseNear(r, f.stage) {
				f.pickID.Store(0)
				diag.Push("融合: 请求窗口 %d 回到原舞台，偏移 %.0f,%.0f", f.cur.ID, r.X-f.stage.X, r.Y-f.stage.Y)
				f.askedAt, f.still = fuseNow(), 0
				id, pid, stage := f.cur.ID, f.cur.PID, f.stage
				fuseAsync(func() {
					if owner, ok := f.host.Owner(id); !ok || owner != pid || !f.host.OnScreen(id) || f.done.Load() || f.curID.Load() != id || fuseMouseDown() {
						return
					}
					if _, err := f.host.SetFrame(id, stage); err != nil {
						a.onMain(func() { diag.Push("融合: 未能恢复窗口 %d: %v", id, err) })
					}
				})
				return
			}
		}
		if f.loose {
			f.loose = false
			f.matLag = f.adrift && len(f.slots) > 1 // 其余窗口还在原处：底板先留着盖住它们
			a.fuseFollow(r)
			a.fuseSettle(r)
		}
		if f.tow.on {
			a.fuseTowEnd()
		}
		if f.adrift {
			a.fuseReform()
		}
		if f.strays {
			a.fuseAlign()
		} else {
			a.fuseMatLand()
		}
	}
	if !f.adrift {
		a.fuseOrderFrame(stack, di)
	} else {
		a.fuseNoteZ(stack, false)
	}

	a.fuseHear()
	a.fuseSeen()
	// 前台换成第三个应用：融合暂停（不执行区域提醒的动作、不取色），侧脊留着可点（hidesSpine）；回到停靠的应用或 Toskr 时恢复。
	front, ok := a.sys.Frontmost()
	if ok && a.fuseOutside(f, front.PID) {
		f.apart++
	} else {
		f.apart = 0
	}
	park := f.park &^ (fuseParkSpace | fuseParkAdrift | fuseParkOff | fuseParkDrag)
	switch {
	case park&fuseParkAway == 0 && !f.open && f.apart >= fuseApartTicks:
		park |= fuseParkAway
	case park&fuseParkAway != 0 && f.apart == 0: // 侧脊展开不算回来：前台仍是别的应用时规则动作照旧暂停，免得把融合窗口切到前面、改了发送目标
		park &^= fuseParkAway
	}
	if !f.open && a.fdrag.id != 0 {
		park |= fuseParkDrag
		f.hoverN = 0
	}
	if f.adrift {
		park |= fuseParkAdrift
	}
	// 槽位不在任何一块屏上（融合被拖到了屏幕边缘之外）：藏起，回到屏内再出现。展开的面板已经收进屏内，不算
	if !f.open && !fuseSpineShown(fusePanelRect(f.frame, fuseSpineW, false), fuseDisplays()) {
		park |= fuseParkOff
	}
	a.fuseSetPark(park)
	a.fuseSlowTick(f)
	showKeys = ok && !f.parked && f.railSort.active == "" && !a.fuseDropBusy() &&
		(front.PID == a.sys.SelfPID() || f.numberTarget(int32(front.PID), stack))
	a.fuseToolsTick(front)
	if f.hidesSpine() {
		return
	}
	if f.parked { // 前台是别的应用：只留侧脊的悬停展开 / 移开收回
		a.fuseHoverTick(f)
		return
	}
	// 排了取色的：到点且窗口停稳时取（正在挪的窗口取样带对不准）。系统换了深浅色，应用的颜色多半跟着变：
	// 当前窗口排一次，其余的记成过期，轮到它们在最上面时再取
	if d := fuseSysDark(); d != f.sysDark {
		f.sysDark, f.tintWait = d, fuseTintAfterTheme
		for _, s := range f.slots {
			s.stale = s != f.cur
		}
	}
	if f.tintWait > 0 && !f.sampling {
		if f.tintWait > 1 || stable {
			f.tintWait--
		}
		if f.tintWait == 0 {
			a.fuseSample(f.cur, r, false)
		}
	}
	// 并排换了宽度（开始并排、拖分隔条、结束并排）：两侧停稳一会儿再按各自的新位置各取一次，不定时取
	if s, fr := f.tintDue(r); s == nil || !stable || f.resize != nil || fuseMouseDown() { // 拖着分隔条停一下不算停稳
		f.tintSettle = 0
	} else if f.tintWait == 0 && !f.sampling {
		if f.tintSettle++; f.tintSettle >= fuseSettleTicks {
			f.tintSettle, s.stale = 0, false
			diag.Push("融合: 横排换了宽度，按新位置取色 %s 宽 %.0f", s.Bundle, fr.W)
			a.fuseSample(s, fr, false)
		}
	}

	if f.overview != nil {
		a.fuseOverviewTick(f)
		return
	}
	a.fuseHoverTick(f)
}

// fuseHoverTick：悬停展开 / 移开收回。
func (a *app) fuseHoverTick(f *fusion) {
	p, pb := fuseCursor(), a.fusePanelHit()
	if !f.open {
		// 收着时靠舞台的那一侧不外扩、还往里让 fuseHoverInset：去够停靠窗口的右边缘时手一偏不会把面板叫出来盖住那条边
		over := fuseOverSpine(p, pb)
		if !over {
			f.waitLeave = false
		} else if a.deliverBusy || f.slide.active {
			f.waitLeave = true
		}
		if !over && !f.slide.active {
			a.warmIdle()
		}
		// 底部按钮只点按，拖入经过不展开；卡片开着时点「Toskr」才换成完整面板；右键菜单开着时展开会把格子换掉，选的那项送不到
		if !over || f.waitLeave || f.slide.active || fuseMouseDown() || f.cardOn() || a.fuseMenuHeld() {
			f.hoverN = 0
		} else if f.hoverN++; f.hoverN >= fuseHoverTicks {
			a.fuseSetOpen(true)
			f.armed = true
		}
		return
	}
	// 已展开时经过最外侧的缩放边不收回。
	inside := p.X >= pb.X-fuseHoverPad && p.X < pb.X+pb.Width+fusePad && p.Y >= pb.Y-fuseHoverPad && p.Y < pb.Y+pb.Height+fuseHoverPad
	if inside {
		f.armed, f.awayAt = true, time.Time{}
		return
	}
	selecting := a.chosen.Len() > 1 && (a.chosen.Len() != len(f.priorPick) ||
		slices.ContainsFunc(f.priorPick, func(id string) bool { return !a.chosen.Has(id) }))
	if f.tools.picking != nil || !f.armed || a.fuseHoldPanel() || f.editing || selecting || fuseMouseDown() ||
		a.gp.sec != "" || a.cp.id != "" || a.quickOpen || a.pickOpen || a.secMenuOpen != "" || (f.tools.visible && f.tools.edit != nil) {
		f.awayAt = time.Time{}
		return
	}
	if f.awayAt.IsZero() {
		f.awayAt = fuseNow()
	} else if fuseNow().Sub(f.awayAt) >= fuseLeaveGrace {
		a.fuseSetOpen(false)
	}
}

// fuseOutside：进程 pid 是融合外的应用：不是停靠的应用，也不是 Toskr。
func (a *app) fuseOutside(f *fusion, pid int32) bool {
	return pid != a.sys.SelfPID() && !slices.ContainsFunc(f.slots, func(s *fuseSlot) bool { return s.PID == pid })
}

// fuseAlign：其余停靠的窗口摆到现在的舞台上（位置和大小）。外框挪到当前窗口的新位置 / 改大小之后调一次；
// 不肯照办的应用不再催——它们在底板下面，看不见。
func (a *app) fuseAlign() {
	f := a.fuse
	if f.aligning {
		return
	}
	f.strays = false
	ids := *f.others.Load()
	if len(ids) == 0 {
		a.fuseMatLand()
		return
	}
	h, stage := f.host, f.stage
	f.aligning = true
	fuseAsync(func() { // 要等各个应用答复：不占界面线程
		for _, id := range ids {
			if f.done.Load() || f.curID.Load() == id || !slices.Contains(*f.others.Load(), id) {
				continue
			}
			if _, err := h.SetFrame(id, stage); err != nil {
				a.onMain(func() { diag.Push("融合: 窗口 %d 没跟到舞台: %v", id, err) })
			}
		}
		a.onMain(func() { // 它们到了（或不肯动）：底板这才离开原处
			f.aligning = false
			if a.fuse == f {
				if f.strays && !f.adrift && !f.loose {
					a.fuseAlign()
				} else {
					a.fuseMatLand()
				}
			}
		})
	})
}

// fuseDetach：把 s 从融合里分出去。back=true 放回它进融合前的位置（用户点了分离、窗口被藏起来了）；
// back=false 是窗口已经不在了。分走的是当前窗口时下一个顶上来；一个都不剩就关掉融合。
func (a *app) fuseDetach(s *fuseSlot, why string, back bool) {
	f := a.fuse
	i := slices.Index(f.slots, s)
	if i < 0 {
		return
	}
	a.fuseSnapshot()
	seat := s.seat
	if f.pageOf(s) != nil { // 还在横排里（收着的那一页）就走了
		seat = f.seatOf(s)
	}
	if f.overview != nil {
		delete(f.overview.cards, s)
		f.overview.picks = slices.DeleteFunc(f.overview.picks, func(x *fuseSlot) bool { return x == s })
		if len(f.slots) <= 2 {
			f.overview.selecting = false
		}
	}
	f.closePreview()
	f.slots = slices.Delete(f.slots, i, i+1)
	var partner *fuseSlot // 并排里留下的一扇（离开的是当前窗口时由它顶上来）
	if p := f.split; p.has(s) {
		for _, x := range p.slots {
			if x != s && partner == nil {
				partner = x
			}
		}
		a.fuseSplitLose(s, "离开融合")
	}
	f.tools.removeWindow(s)
	f.prunePages()
	if f.want == s {
		f.want = nil
	}
	diag.Push("融合: %s 的窗口 %d 分离（%s），还剩 %d 个", s.Bundle, s.ID, why, len(f.slots))
	switch {
	case len(f.slots) == 0:
		if back {
			a.fusePending = nil
		}
		a.fuseClose(f)
		diag.Push("融合: 退出（%s）", why)
	case f.cur == s:
		next := f.slots[min(i, len(f.slots)-1)]
		if partner != nil {
			next = partner
		}
		a.fuseSetCur(next, "前一个分离了")
		if back { // 用户点的分离：下一个窗口顶上来。窗口自己没了（关了、藏了）时不替用户换前台
			f.want, f.wantAt = next, fuseNow()
			h, id := f.host, next.ID
			fuseAsync(func() { _ = h.Raise(id) })
		}
	default:
		f.sync()
		a.fuseRepaint()
	}
	// 窗口自己走了（关了、应用退出）：留在组合里，下次打开时补上，期间同一应用的窗口加进来就回到原位。
	// 只有用户移除（分离、撤销拖入、菜单里移出不在的应用）才从组合里删（用户 2026-12-15：重新打开总漏软件）。
	if why == "窗口已关闭" && s.Bundle != "" {
		f.missing = append(f.missing, fuseMissingMember{member: fuseMember{s.Bundle, s.App, s.group}, index: i, pid: s.PID, title: s.Title, seen: s.seen, origin: s.Origin, seat: seat})
	}
	if len(f.slots) > 0 {
		a.fuseSnapshot()
	} else if why == "用户分离" || why == "撤销拖入" {
		a.fuseSaveSet(fuseSet{})
	}
	if s.own != nil {
		a.fuseOwnLeave(f, s, back)
		return
	}
	if back {
		a.fuseGiveBackAsync(f.host, []fuseDock{s.fuseDock})
		return
	}
	f.host.Forget(s.ID)
	if err := a.fuseSaveRestore(); err != nil {
		diag.Push("融合: 恢复清单没写成: %v", err)
	}
}

// fuseDetachCur：菜单、命令和快捷键共用，将当前窗口从融合移除并放回原位。
func (a *app) fuseDetachCur() {
	if f := a.fuse; f != nil {
		a.fuseDetachByUser(f.cur)
	}
}

// fuseExit 退出融合：所有窗口放回进融合前的位置，关外框，面板回到进融合前的位置。
func (a *app) fuseExit(why string) {
	xmasCostReport() // 外框绘制耗时余下的一段（fusion_xmas.go）
	a.fuseDismissBatch()
	a.fuseSnapshot()
	a.fusePending = nil
	f := a.fuse
	if f == nil {
		return
	}
	docks, own := fuseOwnDocks(f.slots)
	for _, s := range f.slots { // 色块从舞台（并排时它那一扇）飞回原位（fusion_trail.go）
		if s.own == nil && !s.away {
			from := f.stage
			if p := f.split; p.has(s) && len(p.frames) == len(p.slots) {
				from = p.frames[p.index(s)]
			}
			a.fuseTrail(s, from, s.Origin)
		}
	}
	a.fuseByeArm(f)
	f.slots, f.photo = nil, nil
	a.fuseClose(f)
	diag.Push("融合: 退出（%s）", why)
	a.fuseGiveBackAsync(f.host, docks)
	for _, o := range own { // 停在融合里的笔记窗随融合关掉（内容随关窗保存）
		o.win.Close()
	}
}

// fuseClose：关掉外框和底板，面板恢复原样。窗口放不放回由调用方管。
func (a *app) fuseClose(f *fusion) {
	a.fuseCardDrop(f)
	a.fuseDismissBatch()
	a.fusePingEnd(f)
	f.letSleep()
	a.fuseNaming, a.shelf.view = nil, nil
	f.dropGuide.close()
	if f.railDrag != nil {
		f.railDrag.remove.close()
	}
	f.closePreview()
	a.fuseBindKeys(false)
	f.tools.answer.stop()
	f.tools.stopMatch()
	f.tools.stopBark()
	f.tools.stopWatches()
	a.fuse = nil
	if f.numberKey != nil {
		macos.SetNumberKeys(nil, nil)
	}
	f.done.Store(true)
	for _, s := range f.stash { // 暂存的笔记窗随融合关掉（内容随关窗保存）
		s.own.win.Close()
	}
	f.stash = nil
	f.closeOverview()
	a.shadeAllEnd()
	if f.mat != nil {
		f.mat.Close()
	}
	if a.fuseByeStart(f) {
		return // 外框和侧脊淡完再关窗、面板回原位（fusion_bye.go）
	}
	if f.win != nil {
		f.win.Close()
	}
	a.fuseReleasePanel(f)
}

// fuseSaveRestore：按现在的状态重写恢复清单——融合里的窗口 + 收成小窗的 + 分出去还没放回原位的（a.fuseOwed）+ extra（马上要挪的）。
// 清单为空时删掉文件。每次挪别人的窗口之前、每次放回之后都调。
func (a *app) fuseSaveRestore(extra ...fuseDock) error {
	var docks []fuseDock
	if f := a.fuse; f != nil {
		docks, _ = fuseOwnDocks(f.slots)
	}
	if m := a.mini; m != nil && m.out {
		docks = append(docks, m.dock)
	}
	docks = append(append(docks, a.fuseOwed...), extra...)
	return saveFuseRestore(fuseRestorePath(), docks)
}

// 不占用融合入口。只在原屏幕和窗口都回来后重试，已重新加入融合的窗口不在欠还清单中。
func (a *app) fuseRetryDesktop() {
	if !slices.ContainsFunc(a.fuseOwed, func(d fuseDock) bool { return d.waitDesktop }) || fuseSys.Locked() {
		return
	}
	var ready, keep []fuseDock
	for _, d := range a.fuseOwed {
		pid, ok := fuseSys.Owner(d.ID)
		here := ok && pid == d.PID
		if !d.waitDesktop || here && (!fuseSys.HasDisplay(d.Origin) || !fuseSys.OnScreen(d.ID)) {
			d.seen = macos.Rect{}
			keep = append(keep, d)
			continue
		}
		if f := a.fuse; f != nil && slices.ContainsFunc(f.slots, func(s *fuseSlot) bool {
			return s.PID == d.PID && !fuseSys.OnScreen(s.ID) && (!s.away || a.fusePrior(f, s).ID == d.ID)
		}) {
			keep = append(keep, d) // 多半是融合里那扇窗口切到了这个标签页（fuseToTab），或者那一格正要退回它（fuseHeir）：等那一格先认领
			continue
		}
		if here && d.Left.W > 0 {
			if r, _ := fuseSys.Bounds(d.ID); d.seen.W == 0 || !fuseNear(r, d.seen) {
				d.seen = r
				keep = append(keep, d)
				a.fuseDeskCheck = fuseNow().Add(300 * time.Millisecond)
				continue
			}
			if d.moved(fuseSys) {
				diag.Push("融合: %s 的窗口已经被重新摆过，不再放回原位", d.Bundle)
				fuseSys.Forget(d.ID)
				continue
			}
		}
		d.waitDesktop, d.late = false, here && !d.folded && !fuseAtOriginOrGone(fuseSys, d) // 应用自己收起过的没说过在等，放回也不说
		ready = append(ready, d)
	}
	dropped := len(keep)+len(ready) < len(a.fuseOwed)
	a.fuseOwed = keep
	if len(ready) > 0 {
		a.fuseGiveBackAsync(fuseSys, ready)
	} else if dropped {
		if err := a.fuseSaveRestore(); err != nil {
			diag.Push("融合: 恢复清单没写成: %v", err)
		}
	}
}

// fuseGiveBackAsync：把分出去的窗口放回原位。要等应用答复、可能重试：不占界面线程。
// 放回之前它们记在 a.fuseOwed 里（所以也在恢复清单里）；没放回的留着，下次启动再放。期间不接受再摆窗口进来。
func (a *app) fuseGiveBackAsync(h fuseHost, docks []fuseDock) {
	a.shadePart(docks)
	if len(docks) == 0 {
		if err := a.fuseSaveRestore(); err != nil {
			diag.Push("融合: 恢复清单没写成: %v", err)
		}
		return
	}
	a.fuseOwed = append(a.fuseOwed, docks...)
	a.fuseGiveN++
	a.fuseGiving = true
	if err := a.fuseSaveRestore(); err != nil {
		diag.Push("融合: 恢复清单没写成: %v", err)
	}
	fuseAsync(func() {
		var remaining []fuseDock
		failed := false
		for _, d := range docks {
			if !fuseHasOrigin(d.Origin) {
				diag.Push("融合: %s 的窗口没记下原位（进融合时收在台前调度左侧），留在原处", d.Bundle)
			}
			if err := fuseGiveBack(h, d, fuseGiveBackTries); err != nil {
				if d.waitDesktop, d.folded = errors.Is(err, errFuseWaitDesktop), err == errFuseFolded; d.waitDesktop {
					d.leftAt(h)
				}
				failed = failed || !d.waitDesktop
				remaining = append(remaining, d)
				diag.Push("融合: %s 的窗口未归位: %v", d.Bundle, err)
			}
		}
		a.onMain(func() {
			a.fuseGiveN--
			a.fuseGiving = a.fuseGiveN > 0
			defer a.fuseGivenDone()
			a.fuseOwed = slices.DeleteFunc(a.fuseOwed, func(o fuseDock) bool {
				return slices.ContainsFunc(docks, func(d fuseDock) bool { return d.ID == o.ID && d.PID == o.PID })
			})
			a.fuseOwed = append(a.fuseOwed, remaining...)
			if err := a.fuseSaveRestore(); err != nil {
				diag.Push("融合: 恢复清单没写成: %v", err)
			}
			if failed { // 留在清单里：下次启动再放
				a.showHUD("warn", tr("窗口没能放回原位"))
				return
			}
			var late []string
			for _, d := range docks {
				if d.late && !slices.ContainsFunc(remaining, func(o fuseDock) bool { return o.ID == d.ID }) && !slices.Contains(late, d.App) {
					late = append(late, d.App)
				}
			}
			if len(late) > 0 {
				a.showHUD("info", fmt.Sprintf(trAs("%s 已放回原位", "%s is back in place"), joinNames(late)))
			}
			if len(remaining) > 0 {
				diag.Push("融合: 等待桌面可用后归位（%d 个）", len(remaining))
				if a.exitHUD == a.hudGen { // 「已退出融合」还在：第二行说明还有几扇没放回
					a.hudSub = a.fuseWaitNote()
					if a.hud != nil {
						a.hud.Invalidate()
					}
				}
				return
			}
			diag.Push("融合: 窗口已放回原位（%d 个）", len(docks))
		})
	})
}

// fuseReleasePanel：面板恢复成进融合前的样子，伴随停靠与贴边滑走重新生效。
func (a *app) fuseReleasePanel(f *fusion) {
	a.fuseResetSlide(f)
	if a.panel == nil {
		return
	}
	if f.cardHit != nil {
		f.cardHit = nil
		a.panel.SetInputRegion(nil)
	}
	a.panel.SetAlwaysOnTop(!a.store.Settings().PanelNotOnTop)
	a.panel.SetVibrancy(vibrancyFor(a.store.Settings().Glass))
	a.panel.SetHasShadow(true)
	a.panel.SetResizable(true)
	a.applySizeLimits()
	a.placed = f.prev // 与程序摆放的位置相同的缩放不当作用户操作，不写进记忆
	a.edgeMachineUntil = time.Now().Add(250 * time.Millisecond)
	a.panel.SetBounds(f.prev)
	if !f.prevShown {
		a.panel.Hide()
		return
	}
	if !a.panel.IsVisible() {
		a.panel.ShowInactive()
	}
	a.edgeOnShow()
	a.syncCompanionTracking()
	a.panel.Invalidate()
}

// fuseQuit：应用退出时把窗口放回原位。每个只试一次：应用卡住时不拖住退出，没放回的留在恢复清单里下次启动再放。
func (a *app) fuseQuit() {
	a.fuseByeNow()
	a.fuseDismissBatch()
	a.fuseSnapshot()
	a.fuseResumeSave()
	f := a.fuse
	if f == nil {
		return
	}
	f.tools.answer.stop()
	f.tools.stopMatch()
	f.tools.stopBark()
	f.tools.stopWatches()
	a.fuse = nil
	if f.numberKey != nil {
		macos.SetNumberKeys(nil, nil)
	}
	f.done.Store(true)
	f.closeOverview()
	f.dropGuide.close()
	if f.host.Locked() {
		// 停靠前已写入清单。登录窗口期间 AX 无法写外部窗口，原样留到解锁。
		diag.Push("融合: 锁屏退出，保留 %d 个窗口的归位记录", len(f.slots))
		f.slots = nil
		return
	}
	for _, s := range f.slots {
		if s.own != nil { // 自己的笔记窗在界面线程上摆，不进恢复清单
			_ = fuseGiveBack(f.host, s.fuseDock, 1)
		}
	}
	docks, _ := fuseOwnDocks(f.slots)
	left, start := 0, time.Now()
	for i, err := range fuseGiveBackAll(f.host, docks) {
		if err != nil {
			if errors.Is(err, errFuseWaitDesktop) {
				docks[i].leftAt(f.host)
			}
			a.fuseOwed = append(a.fuseOwed, docks[i])
			left++
			diag.Push("融合: 退出应用时 %s 的窗口没放回原位，下次启动再放: %v", docks[i].Bundle, err)
		}
	}
	f.slots = nil
	_ = a.fuseSaveRestore()
	diag.Push("融合: 退出应用，%d 个窗口没放回，用时 %d 毫秒", left, time.Since(start).Milliseconds())
}

// fuseRecoverAtStart：上次没来得及放回的窗口（崩溃、被强杀、退出时应用没答复）现在放回。
func (a *app) fuseRecoverAtStart() {
	// 恢复清单归位期间，不能让新一次融合覆盖还没处理的原位。
	a.fuseGiving = true
	fuseAsync(func() {
		path := fuseRestorePath()
		locked := fuseSys.Locked()
		var left []fuseDock
		if locked {
			left = loadFuseRestore(path)
		} else {
			_, _, left = fuseRecoverPending(fuseSys, path, func(s string) { diag.Push("%s", s) })
		}
		a.onMain(func() {
			if a.quitting {
				return
			}
			if k := a.fuseResumeLoad(); k != nil {
				a.fuseResume = k
			}
			if (len(left) > 0 || a.fuseResume != nil || a.store.Settings().FuseRestoreOnLaunch) && (locked || fuseSys.Locked()) {
				a.fuseRecoverAfter = fuseNow().Add(time.Second)
				diag.Push("融合: 等待解锁后归位，剩余 %d 个窗口", len(left))
				return
			}
			a.fuseOwed = left
			a.fuseGiving = false
			a.fuseGivenDone()
			k := a.fuseResume
			if a.fuseResume = nil; k != nil && a.fuse == nil && a.batch == nil {
				a.fuseResumeGo(k)
				return
			}
			a.fuseRestoreAtLaunch()
		})
	})
}
