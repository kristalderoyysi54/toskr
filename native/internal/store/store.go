// Package store 是原生版的笔记队列与加密持久化。
package store

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/toskr/native/internal/codehl"
	"github.com/toskr/native/internal/linkmeta"
)

const (
	SectionInbox     = "inbox"
	SectionClipboard = "clipboard"
	DataFile         = "toskr-native.json"
)

type Note struct {
	ID        string    `json:"id"`
	Section   string    `json:"section"`
	Text      string    `json:"text"`
	HTML      string    `json:"html,omitempty"`
	SourceApp string    `json:"sourceApp,omitempty"`
	BundleID  string    `json:"bundleId,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
	SentAt    time.Time `json:"sentAt,omitzero"`
	SendCount int       `json:"sendCount,omitempty"` // 成功发送次数（永久累计；旧数据加载时按发送历史回填，见 ensureDefaults）
	Kept      bool      `json:"kept,omitempty"`
	Done      bool      `json:"done,omitempty"`
	Kind      string    `json:"kind,omitempty"` // text | link | code | image
	LinkTitle string    `json:"linkTitle,omitempty"`
	Tags      []string  `json:"tags,omitempty"` // 标签（详情窗编辑；同 Tauri note.tags） // 链接卡的网页标题（与 Tauri 数据同名字段；缺省展示 URL）
	ImageFile string    `json:"imageFile,omitempty"`
	ImageW    int       `json:"imageW,omitempty"`
	ImageH    int       `json:"imageH,omitempty"`
	// 与 Tauri Note 同名同义的字段（Tauri 数据导入与后续功能对齐用）
	Title       string            `json:"title,omitempty"`       // 自定义标题（右键「重命名」）
	Blur        bool              `json:"blur,omitempty"`        // 模糊内容（卡面打码防肩窥）
	Attachments []string          `json:"attachments,omitempty"` // 附加图片（合并后的组合卡）
	Blocks      []ContentBlock    `json:"contentBlocks,omitempty"`
	ImageAlts   map[string]string `json:"imageAlts,omitempty"` // 主图 / 附件的图片说明（文件 → 说明）；图文块的说明存在块的 Alt（同 Tauri block.alt）
	URL         string            `json:"url,omitempty"`       // 链接卡
	LinkIcon    string            `json:"linkIcon,omitempty"`
	CodeLang    string            `json:"codeLang,omitempty"`
	UpdatedAt   time.Time         `json:"updatedAt,omitzero"`
	Provenance  *Provenance       `json:"provenance,omitempty"`  // 回复笔记：来自哪次发送
	MergedFrom  int               `json:"mergedFrom,omitempty"`  // 合并出来的卡：由几条合成（0 = 不是合并卡；此前合并的旧卡没有记）
	SavedTo     string            `json:"savedTo,omitempty"`     // 剪贴卡「收下」后指向内容页里的那份副本（原卡留在剪贴页、不再按保留时长清理）
	SourceURL   string            `json:"sourceUrl,omitempty"`   // 捕获时所在网页（浏览器复制带的来源地址 / 窗口文档地址）
	SourceTitle string            `json:"sourceTitle,omitempty"` // 该网页的标题（窗口标题）；非浏览器应用为焦点窗口标题
	DeletedAt   time.Time         `json:"deletedAt,omitzero"`    // 只有「最近删除」里的卡有（trash.go）
	Frag        [2]int            `json:"-"`                     // 只发选中的一段时：它在原卡正文里的起止（字）；对不上原文是 {-1,-1}。只在发送副本上有
	FromShot    bool              `json:"-"`                     // 截图识别出来直接发的文字，没有存成卡。只在发送副本上有
	OCR         *ImageText        `json:"ocr,omitempty"`         // 图片自动识别的文字（只读、随 ImageFile：换了图即失效）；不进正文、不随发送 / 复制
}

// ContentBlock 是富卡的权威内容块（同 Tauri NoteContentBlock）：文字或图片。
type ContentBlock struct {
	Type   string `json:"type"` // text | image
	Text   string `json:"text,omitempty"`
	File   string `json:"file,omitempty"`
	Alt    string `json:"alt,omitempty"`
	Width  int    `json:"width,omitempty"`
	Height int    `json:"height,omitempty"`
}

// MediaFiles：笔记引用的全部媒体文件（主图、附件、内容块里的图）。
func (n Note) MediaFiles() []string {
	var out []string
	add := func(f string) {
		if f != "" && !slices.Contains(out, f) {
			out = append(out, f)
		}
	}
	add(n.ImageFile)
	for _, f := range n.Attachments {
		add(f)
	}
	for _, b := range n.Blocks {
		add(b.File)
	}
	return out
}

// FusionRect 的四个值均按当前成员窗口归一化，原点为左上角。
type FusionRect struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	W float64 `json:"w"`
	H float64 `json:"h"`
}

type FusionWebTarget struct {
	Origin string  `json:"origin"`
	Role   string  `json:"role"`
	Label  string  `json:"label,omitempty"`
	Page   string  `json:"page,omitempty"` // 只保留网址摘要，阻止同站其他页面误触发
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
}

type FusionBarkOptions struct {
	Frequency   string `json:"frequency,omitempty"`
	Seconds     int    `json:"seconds,omitempty"`
	Results     bool   `json:"results,omitempty"`
	Success     string `json:"success,omitempty"`
	Failure     string `json:"failure,omitempty"`
	Timeout     string `json:"timeout,omitempty"`
	IdleSeconds int    `json:"idleSeconds,omitempty"`
}

// FusionRule 只保留匹配条件、命中动作和授权范围。监听状态、目标窗口、命中原文和待确认内容限本次融合。
type FusionRule struct {
	ID            string            `json:"id"`
	Bundle        string            `json:"bundle"`
	Kind          string            `json:"kind"`
	Pattern       string            `json:"pattern,omitempty"`
	Action        string            `json:"action,omitempty"` // 空值沿用仅提醒
	BarkOptions   FusionBarkOptions `json:"barkOptions,omitzero"`
	Bark          bool              `json:"bark,omitempty"`
	BarkText      string            `json:"barkText,omitempty"` // 用户填写的固定提醒语，设备密钥单独存入钥匙串
	Param         string            `json:"param,omitempty"`    // 用户设置的动作文本，不写入命中原文
	AfterKey      string            `json:"afterKey,omitempty"` // 仅按显式配置派发，旧规则默认为空
	Change        bool              `json:"change,omitempty"`
	Web           FusionWebTarget   `json:"web,omitzero"`
	Next          string            `json:"next,omitempty"`
	Confirm       bool              `json:"confirm,omitempty"`
	Success       string            `json:"success,omitempty"`
	Failure       string            `json:"failure,omitempty"`
	ResultArea    FusionRect        `json:"resultArea,omitzero"`
	Regex         bool              `json:"regex,omitempty"`
	Pane          string            `json:"pane,omitempty"`
	TerminalEvent string            `json:"terminalEvent,omitempty"`
	QuietSeconds  int               `json:"quietSeconds,omitempty"`
	Note          string            `json:"note,omitempty"`
	NoteIDs       []string          `json:"noteIDs,omitempty"` // 多篇正文引用，按本步骤首次出现的顺序编号
	Rows          []int             `json:"rows,omitempty"`
	Digest        string            `json:"digest,omitempty"`
	Section       string            `json:"section,omitempty"`
	Area          FusionRect        `json:"area,omitzero"`
	Exclude       []FusionRect      `json:"exclude,omitempty"`
	Follow        bool              `json:"follow,omitempty"` // 仅保存吸附方式，控件身份限本次融合

	WaitSeconds int `json:"waitSeconds,omitempty"` // 0 表示首步持续监听，后续默认 60 秒，静默步骤至少多留 5 秒
}

type Settings struct {
	TriggerModifier  string   `json:"triggerModifier"` // shift | control | option
	TriggerGapMs     int      `json:"triggerGapMs"`
	ClipboardWatch   bool     `json:"clipboardWatch"`
	ExcludedApps     []string `json:"excludedApps"`     // 捕获排除：这些应用里双击只开关面板，不读选区
	ClipExcludedApps []string `json:"clipExcludedApps"` // 剪贴忽略：不保存从这些应用复制的内容（同 Tauri，与捕获排除分开）
	Glass            string   `json:"glass"`            // glass | clear | none
	PanelHotkey      string   `json:"panelHotkey"`
	Language         string   `json:"language"`       // system | zh | en
	Stealth          bool     `json:"stealth"`        // 隐身：只保留 warn 气泡
	ClipRetainDays   int      `json:"clipRetainDays"` // 剪贴板保留天数（0 = 不按时间清理）
	// 按来源单独设定的保留天数（同 Tauri clipAppRetentionDays，键 = bundle id，没有则应用名），优先于全局
	ClipAppRetention map[string]int `json:"clipAppRetentionDays,omitempty"`
	PasteThenEnter   bool           `json:"pasteThenEnter"`          // 粘贴后回车（终端类目标默认关闭）
	NewNoteKey       string         `json:"newNoteHotkey,omitempty"` // 全局新建笔记（空 = 不注册）
	// 融合布局里换应用的全局快捷键（只在融合开着时注册）。nil = 没设过，用默认；指向 "" = 用户清掉了，不注册
	FuseNextKey *string `json:"fuseNextKey,omitempty"`
	FusePrevKey *string `json:"fusePrevKey,omitempty"`
	// 融合的另外四个全局快捷键：进入 / 退出、加入前台窗口、分离当前窗口、外框最大化 / 还原。空 = 不注册（默认）
	FuseToggleKey string `json:"fuseToggleKey,omitempty"`
	FuseAddKey    string `json:"fuseAddKey,omitempty"`
	FuseDetachKey string `json:"fuseDetachKey,omitempty"`
	FuseZoomKey   string `json:"fuseZoomKey,omitempty"`
	// 融合开着时换命名组合的全局快捷键（空 = 不注册，默认）：下一份、上一份、数字键直达（存数字 1 的组合键，1–9 用同一套修饰键）
	FuseNextSetKey string `json:"fuseNextSetKey,omitempty"`
	FusePrevSetKey string `json:"fusePrevSetKey,omitempty"`
	FuseSetDigits  string `json:"fuseSetDigits,omitempty"`
	// 秒切工作台（fusion_boss.go）：全局快捷键（空 = 默认的 ⌥⇧D，用得上时才注册）、总开关、触发时要隐藏的私密应用（bundle id）。
	// 切到哪份组合存在 fusion-roles.json（fusion_named.go），改名不断
	BossKey     string   `json:"bossKey,omitempty"`
	BossOff     bool     `json:"bossOff,omitempty"`
	PrivateApps []string `json:"privateApps,omitempty"`
	// 专注时隐藏社交应用（默认关）与社交应用名单；现场封存的全局快捷键（空 = 不注册）。两项功能随后接入，
	// 字段先一起加好：每升一次 SchemaVersion，旧版本应用读同一份数据就只读一次
	FocusHideSocial bool     `json:"focusHideSocial,omitempty"`
	SocialApps      []string `json:"socialApps,omitempty"`
	SceneSaveKey    string   `json:"sceneSaveKey,omitempty"`
	// 私密窗口自动蒙上（fusion_shade.go，名单用上面的 PrivateApps）：总开关（默认开，名单空着时什么都不做）；
	// 融合里全部蒙上的快捷键（同 FuseNextKey：nil = 默认，"" = 用户清掉了）
	ShadeOff bool    `json:"shadeOff,omitempty"`
	ShadeKey *string `json:"shadeKey,omitempty"`
	// 下班倒计时和收工卡（offwork.go，默认关）：上班、午饭、下班的时刻（"09:30" 这样，空 = 9:30 / 12:00 / 18:30；午饭不在上下班之间就不算）；
	// 日报的时间条不记了（开着下班倒计时才记，worklog.go）；「回一句进度」的全局快捷键（空 = 不注册）
	WorkOn      bool   `json:"workOn,omitempty"`
	WorkStart   string `json:"workStart,omitempty"`
	WorkLunch   string `json:"workLunch,omitempty"`
	WorkEnd     string `json:"workEnd,omitempty"`
	WorkLogOff  bool   `json:"workLogOff,omitempty"`
	ProgressKey string `json:"progressKey,omitempty"`
	// 启动时恢复上次融合（没开着的成员应用会被打开）。默认关
	FuseRestoreOnLaunch bool `json:"fuseRestoreOnLaunch,omitempty"`
	// 台前调度开着时，进入融合不再替用户把收在左侧的成员拖进当前组（默认会拖）
	FuseStageGroupOff bool `json:"fuseStageGroupOff,omitempty"`
	// 融合侧脊上钉住的笔记（笔记 ID，按钉的先后）：融合开着时一直列在侧脊，窗口关了、退出再进都还在
	FusePinnedNotes []string `json:"fusePinnedNotes,omitempty"`
	// 台前调度左侧条有缩略图时，外框左缘离工作区左缘至少多少点：系统把外框推开过一次后记下（0 = 还没见过）
	FuseShelfInset int `json:"fuseShelfInset,omitempty"`
	// 融合焦点模式的缩略图侧栏放在舞台左边（默认右边）：侧栏顶上的 ⇄ 换边后记下
	FuseFocusLeft bool `json:"fuseFocusLeft,omitempty"`
	// 悬停左栏图标时读本机的会话记录，显示它最后说的话。默认关
	FuseLastWords bool `json:"fuseLastWords,omitempty"`
	// 融合里有 AI 在跑时照常睡眠（默认不让电脑闲置睡眠）
	FuseAwakeOff bool `json:"fuseAwakeOff,omitempty"`
	// 第一次进融合的三步走查看过了（或跳过了）：只出现一次
	FuseTourSeen bool `json:"fuseTourSeen,omitempty"`
	// 融合的节日装饰：空 = 自动（每年 12 月 1 日到 1 月 6 日出现），"on" = 一直开，"off" = 关
	FuseHoliday string `json:"fuseHoliday,omitempty"`
	// 哪一年的 12 月 25 日进融合时弹过节日气泡（一年一次）
	FuseXmasGreeted int `json:"fuseXmasGreeted,omitempty"`
	// 目标行融合入口的新功能卡看过了（升级用户只出一次；新装用户看完首启导览即记为已看）
	FuseEntryTipSeen bool              `json:"fuseEntryTipSeen,omitempty"`
	FusionRules      []FusionRule      `json:"fusionRules,omitempty"`
	FusionFolders    map[string]string `json:"fusionFolders,omitempty"` // 应用 Bundle ID → 现有笔记分组
	// 双击行为（同 Tauri doubleTapCaptureOnly：true = 只划词捕获，无选中时不开关面板）与捕获存入的分组（空 = 收件箱）
	DoubleTapCaptureOnly bool   `json:"doubleTapCaptureOnly,omitempty"`
	CaptureSection       string `json:"captureSectionId,omitempty"`
	LastDraftSection     string `json:"lastDraftSectionId,omitempty"`    // 底部输入框所选分组（同 Tauri settings.lastDraftSectionId）
	ClipKeepLast         string `json:"clipKeepLastSectionId,omitempty"` // 剪贴「收到哪里」上次选的分组：下次弹出时是默认项（⏎）
	DraftText            string `json:"draftText,omitempty"`             // 输入框未提交的草稿（同 Tauri store.draftText，随数据加密落盘）
	// 剪贴板（同 Tauri clipPauseUntil / clipDoubleCopyKeep / clipIgnoreConcealed / clipIgnoreTransient；布尔用「关闭」语义，缺字段即默认开）
	ClipPauseUntil    time.Time `json:"clipPauseUntil,omitzero"`
	ClipDoubleCopyOff bool      `json:"clipDoubleCopyKeepOff,omitempty"`
	ClipKeepConcealed bool      `json:"clipKeepConcealed,omitempty"` // true = 不忽略密码管理器 / 隐藏内容
	ClipKeepTransient bool      `json:"clipKeepTransient,omitempty"` // true = 不忽略瞬时内容
	// 剪贴页改版（2026-12-04）
	ClipIntentTemplates map[string]string `json:"clipIntentTemplates,omitempty"` // 内容类型（error / code / foreign / link）→ 推荐的模板 ID；缺省用内置映射
	ClipPasteAs         map[string]string `json:"clipPasteAs,omitempty"`         // 来源应用 → 上次「粘贴为…」选的变换
	ClipSecretTTL       string            `json:"clipSecretTTL,omitempty"`       // 含密钥的剪贴：""= 10 分钟后删、"once" = 用一次后删、"normal" = 按普通保留期
	ClipSecretFrom      time.Time         `json:"clipSecretFrom,omitzero"`       // 上面的短保留从这一刻起生效：之前复制的照普通保留期（升级 / 从「按保留时长」切回时记下）
	// 外观细项（同 Tauri windowOpacity / panelOpacity / cardOpacity / hudDurationMs / companionGap；0 / nil = 默认）
	WindowOpacity     float64           `json:"windowOpacity,omitempty"`          // 0.3–1，默认 1
	PanelOpacity      float64           `json:"panelOpacity,omitempty"`           // 内容底色浓度 0.25–1，默认 0.62
	CardOpacity       float64           `json:"cardOpacity,omitempty"`            // 0.3–1，默认 1
	HUDDurationMs     int               `json:"hudDurationMs,omitempty"`          // 2000–10000，默认 3000
	CompanionGap      *int              `json:"companionGap,omitempty"`           // 0–40，默认 8
	CardTintOff       bool              `json:"cardTintOff,omitempty"`            // 卡片彩色通栏（Tauri cardTint，默认开）
	ClipTemplate      string            `json:"clipCardTemplate,omitempty"`       // 已停用（用户 2026-12-01 去掉剪贴卡模板，剪贴页只有物件行）；字段留着免得持久化指纹变、SchemaVersion 升版
	ContextMenu       []MenuItem        `json:"contextMenu,omitempty"`            // 卡片右键菜单的显隐与区内顺序（空 = 默认）
	CalendarOn        bool              `json:"appleCalendarEnabled,omitempty"`   // 在「今天」显示苹果日历日程（只读）
	CalendarHidden    []string          `json:"appleCalendarHiddenIds,omitempty"` // 不显示的日历
	PageOrder         []string          `json:"pageOrder,omitempty"`              // 一级页签顺序（可拖动重排）
	ScreenshotKey     string            `json:"screenshotKey"`
	ScreenshotOff     bool              `json:"screenshotOff,omitempty"`      // 区域截图总开关（Tauri screenshotEnabled，默认开）
	ShotHideSelf      bool              `json:"screenshotHideSelf,omitempty"` // 截图时隐藏 Toskr 自己的窗口（默认不隐藏）
	AIActions         []AIAction        `json:"aiActions,omitempty"`          // 自定义 AI 动作（名称 + 一句指令），出现在卡片右键 / 详情窗「处理」里
	AIEndpoint        string            `json:"aiEndpoint"`
	AIModel           string            `json:"aiModel"`
	AIKeyHost         string            `json:"aiKeyHost,omitempty"`         // 钥匙串里那把 AI 密钥属于哪个主机（AIHost）；和当前地址不同就不发出去
	AIModels          map[string]string `json:"aiModels,omitempty"`          // 提供商 → 上次用的模型
	AICustomURL       string            `json:"aiCustomUrl,omitempty"`       // 上次手填的地址，切回「自定义」时还原
	AutoCheckUpdate   *bool             `json:"autoCheckUpdate,omitempty"`   // 自动检查更新（同 Tauri autoCheckUpdate，nil = 默认开）
	AutoInstallUpdate bool              `json:"autoInstallUpdate,omitempty"` // 发现新版直接后台下载，重启后生效（同 Tauri，默认关）
	AutoRestartUpdate bool              `json:"autoRestartUpdate,omitempty"` // 下载好的新版趁空闲自动重启换上（默认关；要和 AutoInstallUpdate 一起开）
	UpdateEveryMin    int               `json:"updateEveryMin,omitempty"`    // 多少分钟检查一次更新（UpdateIntervals 之一，0 = 30）
	UpdateButtonOff   bool              `json:"updateButtonOff,omitempty"`   // 有新版本时标题栏不显示「更新」按钮
	AIEnabled         *bool             `json:"aiEnabled,omitempty"`         // 「AI 智能」总开关（同 Tauri aiEnabled）；nil = 旧数据，按开启
	Companion         []string          `json:"companion"`                   // 伴随停靠的应用 bundle id
	EdgeHide          bool              `json:"edgeHide"`
	Currency          string            `json:"currency"`
	BillRemind        []int             `json:"billDefaultReminderOffsets"`
	PasteStepMs       int               `json:"pasteStepGapMs,omitempty"` // 0 = 自动，多图 600ms，其他 350ms
	DueReminders      bool              `json:"dueReminders"`
	ReminderVia       string            `json:"taskReminderChannel,omitempty"` // 任务提醒方式 hud | system | both（同 Tauri taskReminderChannel，空 = hud）
	DuePresets        *[]DuePreset      `json:"duePresets,omitempty"`          // 到期快捷档（同 Tauri duePresets）；nil = 默认七档，空 = 全删了

	PasteStepByApp map[string]int `json:"pasteStepByApp,omitempty"` // Bundle ID → 毫秒，未设置跟随全局

	// 与 Tauri 一致的可选功能域（默认关闭）：订阅进「提醒」页第三个子视图，秘文进「内容」页
	SubscriptionsEnabled bool   `json:"subscriptionsEnabled"`
	TaskCalView          string `json:"taskCalView,omitempty"`  // 任务月历「周 / 月」："" = 周 | month
	TodayHour            int    `json:"todayDueHour,omitempty"` // 今天的任务没写时间时几点到期（TodayHours 之一，0 = 20）
	ClipView             string `json:"clipView,omitempty"`     // 剪贴页上次的视图："" = 按时间 | source | image
	BillView             string `json:"billView,omitempty"`     // 订阅页「周 / 月」视图记忆（同 Tauri localStorage）
	TaskView             string `json:"taskView,omitempty"`     // 任务页列表视图记忆："" = 按分组 | time | priority
	SecretEnabled        bool   `json:"secretEnabled"`
	// 面板菜单「位置与停靠」：CompanionOff 关闭跟随应用；FreeMove 不再自动贴屏幕右缘
	SecretKeys         []SecretKey `json:"secretKeys,omitempty"`
	SecretDefaultKeyID string      `json:"secretDefaultKeyId,omitempty"`
	SecretCipherStyle  string      `json:"secretCipherStyle,omitempty"` // classic | code | log | quote
	SecretRevealMs     int         `json:"secretRevealTimeoutMs"`       // 显现后自动回遮罩（0 = 不自动）
	// 窗口与外观（与 Tauri 同名设置；布尔用「关闭」语义，旧数据缺字段即默认开启）
	Theme           string   `json:"theme,omitempty"`           // system | light | dark
	ColorScheme     string   `json:"colorScheme,omitempty"`     // default | platinum | paper | matcha | sakura | fog
	LastColorScheme string   `json:"lastColorScheme,omitempty"` // 切到 Platinum 等风格主题前用的颜色，切回「现代」时恢复
	CardDensity     string   `json:"cardDensity,omitempty"`     // comfortable | compact
	InboxOpen       bool     `json:"inboxOpen,omitempty"`       // 笔记页底部收件箱抽屉展开着
	ReduceMotion    bool     `json:"reduceMotion,omitempty"`    // 减弱动态效果总开关（系统「减弱动态效果」开着时同样生效）
	QuickOrder      []string `json:"quickOrder,omitempty"`      // 内容页「常用」区的顺序（卡 ID，拖动排出来的；不在其中的常用卡排在后面）
	// 拖动分组坞的排序依据：各分组被放入的次数与最近一次（Unix 秒）
	DockUse         map[string]int   `json:"dockUse,omitempty"`
	DockLast        map[string]int64 `json:"dockLast,omitempty"`
	PtHighlight     string           `json:"platinumHighlight,omitempty"` // lavender | blue | teal | graphite
	PtScrollbar     string           `json:"platinumScrollbar,omitempty"` // classic | thin
	PanelNotOnTop   bool             `json:"panelNotOnTop,omitempty"`     // 面板置顶（默认开）
	KeepOnBlur      bool             `json:"keepOnBlur,omitempty"`        // 失焦自动隐藏（默认开）
	SoundOff        bool             `json:"soundOff,omitempty"`          // 捕获音效（默认开）
	DetailFontSize  int              `json:"detailFontSize,omitempty"`    // 详情窗字号 10–24，0 = 12
	UIZoom          int              `json:"uiZoom,omitempty"`            // 界面缩放百分比（ZoomLevels 之一），0 = 100；面板、详情窗、设置窗整体缩放
	ListFontSize    int              `json:"listFontSize,omitempty"`      // 列表字号 11–16，0 = 12；笔记卡片、紧凑行、剪贴页行的主文字按「字号 / 12」等比放大
	MessageFontSize int              `json:"messageFontSize,omitempty"`   // IM 消息放大阅读的字号 10–24，0 = 14（与普通详情窗分开记）
	DetailTipsOff   bool             `json:"detailTipsOff,omitempty"`     // 详情窗能力卡（内容较短时正文下方的几张用法提示，默认开）
	CompanionOff    bool             `json:"companionOff,omitempty"`
	FreeMove        bool             `json:"freeMove,omitempty"`
	TrayNextDue     bool             `json:"trayNextDue,omitempty"` // 菜单栏图标旁显示今天下一个到期时间（默认关）
	// 面板尺寸与位置（同 Tauri set_panel_width / 高度拖拽 / 自由移动位置；0 = 默认：宽 380、高度自动铺满）
	PanelWidth  int    `json:"panelWidth,omitempty"`
	PanelHeight int    `json:"panelHeight,omitempty"`
	PanelTop    int    `json:"panelTopOffset,omitempty"` // 顶部下移量（同 Tauri panelTopOffset；0 = 贴顶）
	PanelX      int    `json:"panelX,omitempty"`
	PanelY      int    `json:"panelY,omitempty"`
	SidebarEdge string `json:"sidebarEdge,omitempty"` // 跟随应用时停在 left | right（默认右侧）
	// 发送方案（同 Tauri promptGroups / targetProfiles / defaultTargetProfileId；空 = 内置默认，见 ProfileConfig）
	PromptGroups     []PromptGroup   `json:"promptGroups,omitempty"`
	TargetProfiles   []TargetProfile `json:"targetProfiles,omitempty"`
	DefaultProfileID string          `json:"defaultTargetProfileId,omitempty"`
	PromptSnippets   []PromptSnippet `json:"promptSnippets,omitempty"`
	RecentSnippets   []string        `json:"recentSnippetIds,omitempty"` // Tauri 存 localStorage
	// 截图编辑器（Tauri 存 localStorage：toskr.screenshotStyle / CalloutStyle / Frame / Crosshair）
	Shot ShotPrefs `json:"shot,omitempty"`
	// IM 消息监听（同 Tauri messagesEnabled / messageWatchRules；监听目标 Tauri 存 localStorage）
	MessagesEnabled bool          `json:"messagesEnabled,omitempty"`
	MessageRules    []MessageRule `json:"messageWatchRules,omitempty"`
	IMProfile       *IMProfile    `json:"imProfile,omitempty"`
	// 定期自动备份（同 Tauri autoBackupEnabled / autoBackupDir / autoBackupKeep / autoBackupLastAtMs；默认开）
	AutoBackupOff  bool      `json:"autoBackupOff,omitempty"`
	AutoBackupDir  string    `json:"autoBackupDir,omitempty"`  // 空 = 文稿/Toskr Native 自动备份
	AutoBackupKeep int       `json:"autoBackupKeep,omitempty"` // 3 | 7 | 14 | 30，0 = 7
	AutoBackupAt   time.Time `json:"autoBackupLastAt,omitempty"`
	VaultDir       string    `json:"vaultDir,omitempty"` // 「存进笔记库」写到的文件夹；空 = 还没选
	// 苹果提醒事项同步（同 Tauri appleReminders*；默认关）
	RemindersOn      bool      `json:"appleRemindersEnabled,omitempty"`
	RemindersListID  string    `json:"appleRemindersListId,omitempty"`
	RemindersAlarm   bool      `json:"appleRemindersAlarm,omitempty"`
	RemindersSection string    `json:"appleRemindersImportSectionId,omitempty"`
	RemindersError   string    `json:"appleRemindersLastError,omitempty"`
	RemindersSyncAt  time.Time `json:"appleRemindersLastSyncAt,omitempty"`
	// 发送前隐私检查（同 Tauri firewallEnabled / firewallDisabledWarnCategories / firewallCustomSensitiveFields；默认开）
	FirewallOff          bool              `json:"firewallOff,omitempty"`
	FirewallDisabledWarn []string          `json:"firewallDisabledWarnCategories,omitempty"`
	JoinStyle            string            `json:"joinStyle,omitempty"`       // 几张卡一起发的拼法："" 编号 | blank 空一行 | line 分隔线
	TemplateFills        map[string]string `json:"templateFills,omitempty"`   // 模板里每个空上次填的值（空的名字 → 值）
	FirewallSkipLAN      bool              `json:"firewallSkipLan,omitempty"` // 「IP 地址」里内网地址不提醒
	FirewallAllowed      AllowList         `json:"firewallAllowed,omitempty"` // 不再提醒的值（allowed.go）
	FirewallCustomFields []string          `json:"firewallCustomSensitiveFields,omitempty"`
	// 可逆化名（同 Tauri aliasEntitiesEnabled / aliasEntities / aliasCustomCategories / aliasNextNumberByCategory / aliasAutoRestoreOnCapture；开关用「关闭」语义）
	AliasOff           bool            `json:"aliasOff,omitempty"`
	AliasEntities      []AliasEntity   `json:"aliasEntities,omitempty"`
	AliasCategories    []AliasCategory `json:"aliasCustomCategories,omitempty"`
	AliasNext          map[string]int  `json:"aliasNextNumberByCategory,omitempty"`
	AliasNoAutoRestore bool            `json:"aliasNoAutoRestore,omitempty"`
	// 使用概览（同 Tauri outcomeMetricsEnabled / outcomeRetentionDays / outcomeMetricsEpoch；开关用「关闭」语义）
	OutcomeOff       bool `json:"outcomeMetricsOff,omitempty"`
	OutcomeRetention int  `json:"outcomeRetentionDays,omitempty"` // 7 / 30 / 90，0 = 30
	OutcomeEpoch     int  `json:"outcomeMetricsEpoch,omitempty"`
	// 首启导览与上手演练（同 Tauri welcomeTourSeen / onboarding）
	WelcomeTourSeen bool            `json:"welcomeTourSeen,omitempty"`
	TauriMigration  string          `json:"tauriMigration,omitempty"`  // 旧版迁移向导：done / dismissed，空 = 未处理
	TauriMigratedAt int64           `json:"tauriMigratedAt,omitempty"` // 最近一次迁移导入成功的时刻（毫秒）
	Onboarding      OnboardingState `json:"onboarding,omitzero"`
	// 收件箱归类规则：同一来源应用 + 类型的内容归到哪个分组（同类归同组 3 次后自动记下，设置里可看可删）
	FileRules []FileRule `json:"fileRules,omitempty"`
}

// FileRule：来自 Bundle 应用、类型为 Kind（text / link / code / image，空 = 不限）的内容建议归到 Section。
type FileRule struct {
	Bundle  string `json:"bundle"`
	App     string `json:"app,omitempty"` // 应用显示名（设置里展示用）
	Kind    string `json:"kind,omitempty"`
	Section string `json:"section"`
}

// ShotPrefs 是截图编辑器记住的使用习惯；零值都表示默认（粗细存档位 +1，0 = 默认中档）。
type ShotPrefs struct {
	Ink            string  `json:"ink,omitempty"`        // 标注色，默认 #FF3B30
	SizeLv         int     `json:"sizeLv,omitempty"`     // 粗细档位 +1
	CalloutInk     string  `json:"calloutInk,omitempty"` // 批注单独一套，默认 #007AFF
	CalloutSizeLv  int     `json:"calloutSizeLv,omitempty"`
	Radius         float64 `json:"radius,omitempty"`      // 出图圆角 pt
	Shadow         float64 `json:"shadow,omitempty"`      // 出图阴影 pt，0 = 无
	ShadowAlpha    float64 `json:"shadowAlpha,omitempty"` // 阴影浓淡 %，0 = 默认 45
	Crosshair      string  `json:"crosshair,omitempty"`   // sky | white | lime | magenta
	CrosshairAlpha float64 `json:"crosshairAlpha,omitempty"`
	RedactStyle    int     `json:"redactStyle,omitempty"`  // 打码新框样式：0 马赛克 / 1 黑 / 2 白 / 3 取色
	TextHintSeen   bool    `json:"textHintSeen,omitempty"` // 文字工具的「⏎ 换行 · ⌘⏎ 完成」提示已出过
}

// ReleaseDefaults：正式版（接替旧版）的默认值与旧版一致——双击 ⇧ 触发、剪贴板保留 30 天。
// 迭代期默认值与旧版错开（见下）。由主程序在打开数据前按身份设置。
var ReleaseDefaults bool

func DefaultSettings() Settings {
	d := evaluationDefaults()
	if ReleaseDefaults {
		d.TriggerModifier, d.ClipRetainDays = "shift", 30
	}
	return d
}

func evaluationDefaults() Settings {
	// 迭代期双击键与旧版错开（⌥），两版并存时双击不会同时触发两边。开关面板快捷键两种身份都是 ⇧⌘C
	// （同旧版默认，用户 2026-11-12 指定；迭代版与正式版同时运行时一次按键两边都会响）。
	return Settings{
		TriggerModifier: "option", TriggerGapMs: 400, ClipboardWatch: true, Glass: "glass",
		PanelHotkey: "Shift+Cmd+C", Language: "system", ClipRetainDays: 7,
		ScreenshotKey: "Ctrl+Alt+A", AIEndpoint: "https://api.openai.com/v1", AIModel: "gpt-4o-mini", AIEnabled: new(bool),
		Companion: []string{"com.googlecode.iterm2", "com.apple.Terminal", "com.todesktop.230313mzl4w4u92", "com.microsoft.VSCode"},
		EdgeHide:  true, Currency: "¥", DueReminders: true, SecretRevealMs: 8000, DetailFontSize: 12, MessageFontSize: 14,
		ExcludedApps:     []string{"com.1password.1password", "com.apple.keychainaccess", "com.bitwarden.desktop"},
		ClipExcludedApps: []string{"com.1password.1password", "com.agilebits.onepassword7", "com.bitwarden.desktop", "com.apple.Passwords", "com.apple.keychainaccess"},
	}
}

// SchemaVersion：数据文件的格式版本。两种身份（迭代期 / 正式版）可能读写同一份数据，而反序列化会丢掉不认识的字段——
// 旧版本一保存，新版本写的字段就没了。所以读到比自己新的版本一律只读（ErrNewer）。
// 给持久化的结构体增删字段时把它 +1（schema_test.go 的字段指纹会在忘了改时失败）。
const SchemaVersion = 42

type snapshot struct {
	Version      int            `json:"version"`
	Notes        []Note         `json:"notes"`
	Settings     Settings       `json:"settings"`
	Sections     []Section      `json:"sections,omitempty"`
	Tasks        []Task         `json:"tasks,omitempty"`
	TaskSections []Section      `json:"taskSections,omitempty"`
	Bills        []Bill         `json:"bills,omitempty"`
	Secrets      []Secret       `json:"secrets,omitempty"`
	Deliveries   []Delivery     `json:"deliveries,omitempty"`
	Outcomes     []OutcomeEvent `json:"outcomes,omitempty"`
	Messages     []Message      `json:"messages,omitempty"`
	MessagesGone []string       `json:"messagesGone,omitempty"` // 删过的消息标识：重放账本时不再收回
	Trash        []Note         `json:"trash,omitempty"`        // 最近删除（trash.go）
	SendCounted  bool           `json:"sendCounted,omitempty"`  // 笔记发送次数已按发送历史回填过（只做一次）
}

// UnmarshalJSON：读盘、恢复、导入都经这里，旧版本的数据顺带补上后来才有的字段。
func (sn *snapshot) UnmarshalJSON(b []byte) error {
	type plain snapshot // 去掉 UnmarshalJSON，避免递归
	if err := json.Unmarshal(b, (*plain)(sn)); err != nil {
		return err
	}
	if sn.Version < 32 {
		for i := range sn.Bills {
			sn.Bills[i].restoreDueDay()
		}
	}
	if sn.Version < 39 { // 之前没记密钥是哪家的：当作属于正在用的地址
		at := sn.Settings.AIEndpoint
		if at == "" {
			at = DefaultSettings().AIEndpoint
		}
		sn.Settings.AIKeyHost = AIHost(at)
	}
	for _, list := range [][]Note{sn.Notes, sn.Trash} {
		for i := range list {
			list[i].dropMixedCode()
		}
	}
	return nil
}

// dropMixedCode：夹着代码块的说明以前会整条存成代码（2026-12-25 前），改回文字。
func (n *Note) dropMixedCode() {
	if n.CodeLang != "" && n.Kind == "" && codehl.Mixed(n.Text) {
		n.CodeLang = ""
	}
}

// PersistDelay 合并连续修改的落盘延迟：内存与界面即时生效，磁盘写入在后台线程合并执行
// （每次全量加密 + fsync 约 8ms/800 条，逐次同步写会卡住主线程，实测 900 次写入 7.4s）。
var PersistDelay = 300 * time.Millisecond

// Store 线程安全；修改即时生效并通知，落盘延迟合并（Flush 立即写出）。
type Store struct {
	mu           sync.Mutex
	writeMu      sync.Mutex // 串行化磁盘写入
	histMu       sync.Mutex // 串行化 history/ 的读写（history.go）；拿着 mu 时不要再拿它
	dir          string
	key          []byte
	notes        []Note
	trash        []Note // 最近删除（trash.go）
	settings     Settings
	shown        atomic.Pointer[Settings] // 给外面读的那份设置，改过就整份换掉：读它不用等 mu（存盘时要拿着 mu 把全部数据转成 JSON）
	sections     []Section
	tasks        []Task
	taskSections []Section
	bills        []Bill
	secrets      []Secret
	deliveries   []Delivery
	outcomes     []OutcomeEvent
	messages     []Message
	messagesGone []string
	sendCounted  bool // 见 snapshot.SendCounted
	onChange     []func()
	dirty        bool
	timer        *time.Timer
	OnError      func(error) // 后台落盘失败回调
	disk         fileStamp   // 上次读到 / 写出的数据文件状态（外部修改检测）
	conflict     bool        // 数据文件被外部修改：停止自动覆盖，进入只读
	newer        bool        // 数据文件的格式版本比本程序新：只读（ErrNewer）
	held         error       // 应用要求暂时只读（如自定义数据目录没接上，见 SetHold）
	OnConflict   func()      // 检测到外部修改时回调（后台线程）
}

// fileStamp：数据文件的修改时间与大小；外部进程（另一个实例、同步工具）改了文件，二者至少一个会变。
type fileStamp struct {
	mod  time.Time
	size int64
	ok   bool
}

func stampOf(path string) fileStamp {
	fi, err := os.Stat(path)
	if err != nil {
		return fileStamp{}
	}
	return fileStamp{fi.ModTime(), fi.Size(), true}
}

var (
	// ErrConflict：数据文件被外部修改，本次没有覆盖（同 Tauri 持久化 CAS 拒绝）。
	ErrConflict = errors.New("数据文件被外部修改，已停止自动覆盖")
	// ErrReadOnly：冲突待处理期间拒绝修改。
	ErrReadOnly = errors.New("数据只读：请先处理外部修改冲突")
	// ErrNewer：数据文件由更新版本的应用写入，本版本不认识其中的新字段，写回去会把它们抹掉，所以只读。
	ErrNewer = errors.New("数据只读：这份数据由更新版本的 Toskr 写入，请先更新应用")
	// ErrDirMissing：指针指向的自定义数据目录没接上，本次打开的默认目录只读——写进去的内容等外置盘接回后会与那边分叉。
	ErrDirMissing = errors.New("数据只读：自定义数据目录没接上")
)

// Open 读取 dir 下的数据文件；文件不存在视为全新安装。密钥错误显式报错，不返回空集合。
func OpenDir(dir string, key []byte) (*Store, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	s := &Store{dir: dir, key: key, settings: DefaultSettings()}
	s.showLocked()
	defer s.ensureDefaults()
	raw, err := os.ReadFile(filepath.Join(dir, DataFile))
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	plain := raw
	if Sealed(raw) {
		if plain, err = Open(key, PurposeData, raw); err != nil {
			return nil, err
		}
	}
	var snap snapshot
	if err := json.Unmarshal(plain, &snap); err != nil {
		return nil, ErrCorrupt
	}
	s.notes, s.settings = snap.Notes, mergeSettings(snap.Settings)
	s.sections, s.tasks, s.taskSections, s.bills, s.secrets = snap.Sections, snap.Tasks, snap.TaskSections, snap.Bills, snap.Secrets
	s.deliveries, s.outcomes = snap.Deliveries, snap.Outcomes
	s.messages, s.messagesGone, s.sendCounted, s.trash = snap.Messages, snap.MessagesGone, snap.SendCounted, snap.Trash
	s.disk = stampOf(filepath.Join(dir, DataFile))
	s.newer = snap.Version > SchemaVersion
	s.showLocked()
	return s, nil
}

// Newer 报告数据文件是否由更新版本写入（只读，更新应用后解除）。
func (s *Store) Newer() bool { s.mu.Lock(); defer s.mu.Unlock(); return s.newer }

// Conflict 报告是否处于「外部修改冲突」只读状态。
func (s *Store) Conflict() bool { s.mu.Lock(); defer s.mu.Unlock(); return s.conflict }

// SetHold：应用要求暂时只读（err 为原因，修改时返回它）；nil 解除。
func (s *Store) SetHold(err error) { s.mu.Lock(); s.held = err; s.mu.Unlock(); s.notify() }

// Held：SetHold 设的只读原因（没有则 nil）。
func (s *Store) Held() error { s.mu.Lock(); defer s.mu.Unlock(); return s.held }

// ReloadFromDisk 丢弃内存里未落盘的修改，重新读入磁盘上的数据文件并解除只读（同 Tauri reloadAfterPersistenceConflict）。
func (s *Store) ReloadFromDisk() error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	path := filepath.Join(s.dir, DataFile)
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	plain := raw
	if Sealed(raw) {
		if plain, err = Open(s.key, PurposeData, raw); err != nil {
			return err
		}
	}
	var snap snapshot
	if err := json.Unmarshal(plain, &snap); err != nil {
		return ErrCorrupt
	}
	s.mu.Lock()
	if s.timer != nil {
		s.timer.Stop()
		s.timer = nil
	}
	s.notes, s.settings = snap.Notes, mergeSettings(snap.Settings)
	s.sections, s.tasks, s.taskSections, s.bills, s.secrets = snap.Sections, snap.Tasks, snap.TaskSections, snap.Bills, snap.Secrets
	s.deliveries, s.outcomes = snap.Deliveries, snap.Outcomes
	s.messages, s.messagesGone, s.sendCounted, s.trash = snap.Messages, snap.MessagesGone, snap.SendCounted, snap.Trash
	s.disk, s.conflict, s.dirty = stampOf(path), false, false
	s.newer = snap.Version > SchemaVersion
	s.showLocked()
	s.mu.Unlock()
	s.ensureDefaults()
	s.notify()
	return nil
}

// SaveMemoryAsRecovery 把内存里的当前数据另存为一个恢复点（冲突时保底，同 Tauri 另存恢复副本），返回路径。
func (s *Store) SaveMemoryAsRecovery(now time.Time) (string, error) {
	s.mu.Lock()
	plain, err := json.Marshal(s.snapshotLocked())
	s.mu.Unlock()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(s.dir, "recovery")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	sealed, err := sealRecovery(s.key, plain)
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, fmt.Sprintf("%s%013d-conflict.bak", recoveryPrefix, now.UnixMilli()))
	return path, atomicWrite(path, sealed)
}

func (s *Store) OnChange(fn func()) { s.mu.Lock(); s.onChange = append(s.onChange, fn); s.mu.Unlock() }

func (s *Store) Notes() []Note { s.mu.Lock(); defer s.mu.Unlock(); return slices.Clone(s.notes) }

// AppendNotes 把全部笔记接到 dst 后面：每次改动都要重建列表的地方反复用同一块内存，不每次新拷一份。
func (s *Store) AppendNotes(dst []Note) []Note {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append(dst, s.notes...)
}

func (s *Store) Settings() Settings { return *s.shown.Load() }

// View 把设置交给 f 只读查看，不整份复制——列表每行都要取一两个字段时用它（Settings() 每次复制整份，
// 一帧上百次能占到一成）。f 里只读字段：不改、不留指针。
func (s *Store) View(f func(*Settings)) { f(s.shown.Load()) }

// showLocked 换上刚改过的设置。mutate 每次都会调；不经 mutate 改 s.settings 的地方要自己调。
func (s *Store) showLocked() { st := s.settings; s.shown.Store(&st) }

// Section 返回某分组的笔记（保持队列顺序）。
func (s *Store) Section(section string) []Note {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []Note
	for _, n := range s.notes {
		if n.Section == section {
			out = append(out, n)
		}
	}
	return out
}

// FusionShortcuts 每帧只取前三条可见文字，避免复制整个分组。
func (s *Store) FusionShortcuts(id string) []Note {
	s.mu.Lock()
	defer s.mu.Unlock()
	if g, ok := s.section(id); !ok || g.Blur || id == SectionClipboard {
		return nil
	}
	var notes []Note
	for _, n := range s.notes {
		if n.Section == id && !n.Done && !n.Blur && strings.TrimSpace(n.Text) != "" {
			notes = append(notes, n)
			if len(notes) == 3 {
				break
			}
		}
	}
	return notes
}

// AIAction：用户自定义的 AI 改写动作。
type AIAction struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Instruction string `json:"instruction"`
}

func newID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// Add 入库到分组顶部；同分组已有相同正文则移到顶部并返回 duplicate=true。
func (s *Store) Add(n Note) (Note, bool, error) {
	n.Text = strings.TrimRight(n.Text, "\n")
	if strings.TrimSpace(n.Text) == "" {
		return Note{}, false, errors.New("空内容")
	}
	if n.Kind == "" && n.ImageFile == "" && len(n.Attachments) == 0 { // 整段就是链接 → link 卡（同 Tauri detectLink，裸域名补 https://）
		if u := linkmeta.Detect(n.Text); u != "" {
			n.Kind, n.URL = "link", u
		} else if n.CodeLang == "" && len(n.Blocks) == 0 {
			n.CodeLang = codehl.Detect(n.Text) // 同 Tauri addNote：非链接文字卡识别代码语言
		}
	}
	s.mu.Lock()
	if err := s.blockedLocked(); err != nil {
		s.mu.Unlock()
		s.readOnlyHit(err)
		return Note{}, false, err
	}
	dup := false
	if i := slices.IndexFunc(s.notes, func(o Note) bool {
		return o.Section == n.Section && o.Text == n.Text && o.ImageFile == n.ImageFile && slices.Equal(o.Attachments, n.Attachments)
	}); i >= 0 {
		n = s.notes[i]
		s.notes = slices.Delete(s.notes, i, i+1)
		dup = true
	} else {
		if n.ID == "" {
			n.ID = newID()
		}
		if n.CreatedAt.IsZero() {
			n.CreatedAt = time.Now()
		}
	}
	s.notes = slices.Insert(s.notes, 0, n) // 剪贴板不设条数上限，只按保留天数清理（同 Tauri pruneClipHistory）
	s.schedulePersistLocked()
	s.mu.Unlock()
	s.notify()
	return n, dup, nil
}

// readOnlyHit：只读期间有修改被拒，交给 OnError 提示（调用方多数忽略返回值，否则用户只会看到「点了没反应」）。
func (s *Store) readOnlyHit(err error) {
	if s.OnError != nil {
		s.OnError(err)
	}
}

// blockedLocked：此刻不能修改的原因（没有则 nil）。
func (s *Store) blockedLocked() error {
	switch {
	case s.held != nil:
		return s.held
	case s.newer:
		return ErrNewer
	case s.conflict:
		return ErrReadOnly
	}
	return nil
}

func (s *Store) mutate(fn func() bool) error {
	s.mu.Lock()
	if err := s.blockedLocked(); err != nil {
		s.mu.Unlock()
		s.readOnlyHit(err)
		return err
	}
	if !fn() {
		s.mu.Unlock()
		return nil
	}
	s.showLocked()
	s.schedulePersistLocked()
	s.mu.Unlock()
	s.notify()
	return nil
}

func (s *Store) schedulePersistLocked() {
	s.dirty = true
	if s.timer == nil {
		s.timer = time.AfterFunc(PersistDelay, func() {
			if err := s.Flush(); err != nil && s.OnError != nil {
				s.OnError(err)
			}
		})
	}
}

// Flush 立即把未落盘的修改写出（退出前、测试中调用）。
func (s *Store) Flush() error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	s.mu.Lock()
	if s.timer != nil {
		s.timer.Stop()
		s.timer = nil
	}
	if !s.dirty {
		s.mu.Unlock()
		return nil
	}
	if s.newer { // 不认识的新字段写回去就丢了
		s.mu.Unlock()
		return ErrNewer
	}
	path := filepath.Join(s.dir, DataFile)
	if s.conflict || stampOf(path) != s.disk { // 别人改过磁盘文件：不覆盖（同 Tauri CAS 拒绝）
		first := !s.conflict
		s.conflict = true
		s.mu.Unlock()
		if first {
			if s.OnConflict != nil {
				s.OnConflict()
			}
			s.notify()
		}
		return ErrConflict
	}
	plain, err := json.Marshal(s.snapshotLocked())
	s.dirty = false // 先清：写盘期间的新改动会再置上。下面任何一步失败都要置回来，否则这批改动不再重试
	s.mu.Unlock()
	var sealed []byte
	if err == nil {
		sealed, err = Seal(s.key, PurposeData, plain)
	}
	if err == nil {
		err = atomicWrite(path, sealed)
	}
	if err != nil {
		s.mu.Lock()
		s.dirty = true
		s.mu.Unlock()
		return err
	}
	s.mu.Lock()
	s.disk = stampOf(path)
	s.mu.Unlock()
	return nil
}

func (s *Store) index(id string) int {
	return slices.IndexFunc(s.notes, func(n Note) bool { return n.ID == id })
}

// Delete 删除并返回被删项（供撤销）。
func (s *Store) Delete(id string) (Note, int, bool) {
	var removed Note
	pos, ok := -1, false
	_ = s.mutate(func() bool {
		if pos = s.index(id); pos < 0 {
			return false
		}
		removed, ok = s.notes[pos], true
		s.notes = slices.Delete(s.notes, pos, pos+1)
		return true
	})
	return removed, pos, ok
}

// Restore 把撤销的项放回原位置。
func (s *Store) Restore(n Note, pos int) error {
	return s.mutate(func() bool {
		if s.index(n.ID) >= 0 {
			return false
		}
		pos = min(max(pos, 0), len(s.notes))
		s.notes = slices.Insert(s.notes, pos, n)
		s.untrash()
		return true
	})
}

func (s *Store) Update(id, text string) error {
	return s.mutate(func() bool {
		i := s.index(id)
		if i < 0 || s.notes[i].Text == text {
			return false
		}
		n := &s.notes[i]
		if HasMixedContent(n.Blocks) { // 图文卡：改动映射回内容块（块是权威内容，只改 Text 卡面不会变）
			n.Blocks = SpliceBlocksText(n.Blocks, text)
			n.Text, n.HTML, n.UpdatedAt = TextFromBlocks(n.Blocks), "", time.Now()
			return true
		}
		n.Text, n.HTML, n.UpdatedAt = text, "", time.Now()
		relink(n)
		return true
	})
}

// relink：编辑后重判链接（同 Tauri normalizeNoteContent）——仍是链接且 URL 变了清掉旧标题图标等重抓；不再是链接则退回文字卡。
func relink(n *Note) {
	if n.Kind != "" && n.Kind != "link" || n.ImageFile != "" || len(n.Attachments) > 0 {
		return
	}
	u := linkmeta.Detect(n.Text)
	switch {
	case u != "":
		if u != n.URL {
			n.LinkTitle, n.LinkIcon = "", ""
		}
		n.Kind, n.URL, n.CodeLang = "link", u, ""
	case n.Kind == "link":
		n.Kind, n.URL, n.LinkTitle, n.LinkIcon = "", "", "", ""
	}
	if n.Kind == "" || n.Kind == "code" { // 同 Tauri normalizeNoteContent：编辑后重判代码语言
		n.CodeLang = codehl.Detect(n.Text)
	}
}

// SetLinkMeta 写入抓到的网页标题 / 图标；抓取期间 URL 被改或卡片已删则丢弃（同 Tauri enrichLinkMeta）。
func (s *Store) SetLinkMeta(id, url, title, icon string) bool {
	ok := false
	_ = s.mutate(func() bool {
		i := s.index(id)
		if i < 0 || s.notes[i].Kind != "link" || s.notes[i].URL != url || title == "" && icon == "" {
			return false
		}
		n := &s.notes[i]
		if title != "" {
			n.LinkTitle = title
		}
		if icon != "" {
			n.LinkIcon = icon
		}
		ok = true
		return true
	})
	return ok
}

// ReplaceImage 换掉图片卡里的图（打码 / 标注写回），返回原图信息供撤销。
func (s *Store) ReplaceImage(id, file string, w, h int) (prevFile string, prevW, prevH int, err error) {
	err = s.mutate(func() bool {
		i := s.index(id)
		if i < 0 || s.notes[i].Kind != "image" {
			return false
		}
		n := &s.notes[i]
		prevFile, prevW, prevH = n.ImageFile, n.ImageW, n.ImageH
		n.ImageFile, n.ImageW, n.ImageH = file, w, h
		return true
	})
	if err == nil && prevFile == "" {
		err = errors.New("图片卡不存在")
	}
	return
}

// 同 Tauri NOTE_TAG_MAX_COUNT / NOTE_TAG_MAX_LENGTH。
const (
	TagMaxCount  = 8
	TagMaxLength = 24
)

// SetTags 覆盖笔记标签（同 Tauri sanitizeNoteTags：去前导空白与 #、去空、大小写不敏感去重保首个写法、
// 单条按字截到 24、最多 8 个）。
func (s *Store) SetTags(id string, tags []string) error {
	var clean []string
	seen := map[string]bool{}
	for _, t := range tags {
		t = CleanTag(t)
		if k := strings.ToLower(t); t != "" && !seen[k] && len(clean) < TagMaxCount {
			seen[k] = true
			clean = append(clean, t)
		}
	}
	return s.mutate(func() bool {
		i := s.index(id)
		if i < 0 || slices.Equal(s.notes[i].Tags, clean) {
			return false
		}
		s.notes[i].Tags = clean
		return true
	})
}

// Note 按 id 取一条（详情窗刷新用）。
func (s *Store) Note(id string) (Note, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if i := s.index(id); i >= 0 {
		return s.notes[i], true
	}
	return Note{}, false
}

// SetSendCount 改一张卡的发送次数（右键「清零发送次数」与它的撤销），返回原值。
func (s *Store) SetSendCount(id string, n int) (prev int, err error) {
	err = s.mutate(func() bool {
		i := s.index(id)
		if i < 0 {
			return false
		}
		prev = s.notes[i].SendCount
		s.notes[i].SendCount = max(n, 0)
		return prev != s.notes[i].SendCount
	})
	return prev, err
}

// MarkSent 发送成功：记录发送时间；非常用、非剪贴、所在分组未设 KeepAfterSend 的卡同时标记完成。
func (s *Store) MarkSent(ids []string, at time.Time) error {
	return s.mutate(func() bool {
		changed := false
		for _, id := range ids {
			if i := s.index(id); i >= 0 {
				s.notes[i].SentAt, changed = at, true
				s.notes[i].SendCount++
				n := &s.notes[i]
				// 同 Tauri doneIdsAfterSend：「常用」卡、「发送后保留」分组、剪贴板历史发送后都不标完成，留在原位
				if sec, ok := s.section(n.Section); !n.Kept && n.Section != SectionClipboard && (!ok || !sec.KeepAfterSend) {
					n.Done = true
				}
			}
		}
		return changed
	})
}

func (s *Store) SetKept(id string, kept bool) error {
	return s.mutate(func() bool {
		i := s.index(id)
		if i < 0 || s.notes[i].Kept == kept {
			return false
		}
		s.notes[i].Kept = kept
		return true
	})
}

// MoveTo 把 id 移到某分组顶部（例如剪贴板项「转为笔记」）。
func (s *Store) MoveTo(id, section string) error {
	return s.mutate(func() bool {
		i := s.index(id)
		if i < 0 || s.notes[i].Section == section {
			return false
		}
		n := s.notes[i]
		n.Section = section
		s.notes = slices.Insert(slices.Delete(s.notes, i, i+1), 0, n)
		return true
	})
}

// Reorder 在分组内把 ids 按给定顺序排列（分组外的项位置不变）。
func (s *Store) Reorder(section string, ids []string) error {
	return s.mutate(func() bool {
		var slots []int
		byID := map[string]Note{}
		for i, n := range s.notes {
			if n.Section == section {
				slots = append(slots, i)
				byID[n.ID] = n
			}
		}
		if len(ids) != len(slots) {
			return false
		}
		for k, id := range ids {
			n, ok := byID[id]
			if !ok {
				return false
			}
			s.notes[slots[k]] = n
		}
		return true
	})
}

// ClearSection 清空分组（保留置顶项），返回被清掉的数量。
func (s *Store) ClearSection(section string) int {
	removed := 0
	_ = s.mutate(func() bool {
		s.notes = slices.DeleteFunc(s.notes, func(n Note) bool {
			if n.Section == section && !n.Kept {
				removed++
				return true
			}
			return false
		})
		return removed > 0
	})
	return removed
}

var ErrFusionNote = errors.New("请选择可用的分组，避开模糊笔记")

// SaveFusionRule 和可选的新文字笔记一起入库，避免规则保存失败时留下孤立笔记。
// 同分组同正文沿用原笔记，不改变已有笔记的内容、授权或位置。
func (s *Store) SaveFusionRule(r FusionRule, draft *Note) (FusionRule, error) {
	var invalid bool
	err := s.mutate(func() bool {
		if draft != nil {
			g, ok := s.section(draft.Section)
			body := strings.TrimRight(draft.Text, "\n")
			if !ok || g.Blur || g.ID == SectionClipboard || strings.TrimSpace(body) == "" {
				invalid = true
				return false
			}
			i := slices.IndexFunc(s.notes, func(n Note) bool {
				return n.Section == g.ID && n.Text == body && n.ImageFile == "" && len(n.Attachments) == 0
			})
			if i < 0 {
				r.Note = newID()
				s.notes = slices.Insert(s.notes, 0, Note{ID: r.Note, Section: g.ID, Text: body, CreatedAt: time.Now()})
			} else if s.notes[i].Blur {
				invalid = true
				return false
			} else {
				r.Note = s.notes[i].ID
			}
		}
		if r.ID == "" {
			r.ID = rand.Text()
		}
		r.NoteIDs = slices.Clone(r.NoteIDs)
		r.Rows = slices.Clone(r.Rows)
		r.Exclude = slices.Clone(r.Exclude)
		rules := slices.Clone(s.settings.FusionRules)
		if i := slices.IndexFunc(rules, func(x FusionRule) bool { return x.ID == r.ID }); i >= 0 {
			rules[i] = r // 编辑范围时保留规则和页面标记的顺序
		} else {
			rules = append(rules, r)
		}
		s.settings.FusionRules = rules
		return true
	})
	if invalid {
		return FusionRule{}, ErrFusionNote
	}
	return r, err
}

func (s *Store) SetSettings(st Settings) error {
	return s.mutate(func() bool { s.settings = st; return true })
}

// Search 在全部笔记中做不区分大小写的子串匹配。
func (s *Store) notify() {
	s.mu.Lock()
	fns := slices.Clone(s.onChange)
	s.mu.Unlock()
	for _, fn := range fns {
		fn()
	}
}

// FileSync 把写好的临时文件刷到磁盘。
var FileSync = (*os.File).Sync // 测试替换

func atomicWrite(path string, data []byte) error {
	tmp := path + ".tmp-" + newID()
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if _, err = f.Write(data); err == nil {
		err = FileSync(f)
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, path)
}

// Fingerprint 只含条数与内容哈希前缀，供诊断日志（不含正文）。
func Fingerprint(notes []Note) string {
	h := sha256.New()
	for _, n := range notes {
		h.Write([]byte(n.ID))
	}
	return hex.EncodeToString(h.Sum(nil))[:12]
}

func (s *Store) snapshotLocked() snapshot {
	return snapshot{Version: SchemaVersion, Notes: s.notes, Settings: s.settings, Sections: s.sections,
		Tasks: s.tasks, TaskSections: s.taskSections, Bills: s.bills, Secrets: s.secrets, Deliveries: s.deliveries, Outcomes: s.outcomes,
		Messages: s.messages, MessagesGone: s.messagesGone, SendCounted: s.sendCounted, Trash: s.trash}
}

// AIHost 是地址里的主机（带端口，小写）；认不出返回空。
func AIHost(endpoint string) string {
	u, err := url.Parse(strings.TrimSpace(endpoint))
	if err != nil {
		return ""
	}
	return strings.TrimSuffix(strings.ToLower(u.Host), ":443")
}

// mergeSettings 用默认值补齐旧版本数据里缺的字段（只补零值）。
func mergeSettings(st Settings) Settings {
	d := DefaultSettings()
	if st.TriggerModifier == "" {
		return d
	}
	if st.DetailFontSize == 0 {
		st.DetailFontSize = 12
	}
	if st.MessageFontSize == 0 {
		st.MessageFontSize = 14
	}
	if st.Language == "" {
		st.Language = d.Language
	}
	if st.AIEndpoint == "" {
		st.AIEndpoint, st.AIModel = d.AIEndpoint, d.AIModel
	}
	if st.Currency == "" {
		st.Currency = d.Currency
	}
	if st.Companion == nil {
		st.Companion = d.Companion
	}
	if st.ClipExcludedApps == nil { // 拆分前两份名单是同一份：老数据沿用原名单，剪贴行为不变
		st.ClipExcludedApps = slices.Clone(st.ExcludedApps)
	}
	return st
}

// TodayHours 是「今天任务的默认时间」可选的钟点。
var TodayHours = []int{12, 18, 20, 21}

func (st Settings) TodayDueHour() int {
	if slices.Contains(TodayHours, st.TodayHour) {
		return st.TodayHour
	}
	return 20
}

// 外观细项的生效值（未设 = Tauri 默认）。
// ZoomLevels 是界面缩放可选档位（百分比）。
var ZoomLevels = []int{90, 100, 110, 125}

// Zoom 返回界面缩放倍率；不在档位里的值（含 0）按 100%。
func (st Settings) Zoom() float32 {
	for _, v := range ZoomLevels {
		if v == st.UIZoom {
			return float32(v) / 100
		}
	}
	return 1
}

// ListScale 返回列表主文字的放大倍率（列表字号 / 12）；未设或越界按 12。
func (st Settings) ListScale() float32 {
	if st.ListFontSize < 11 || st.ListFontSize > 16 {
		return 1
	}
	return float32(st.ListFontSize) / 12
}

func (st Settings) WindowAlpha() float64 { return orDefault(st.WindowOpacity, 1, 0.3, 1) }
func (st Settings) PanelAlpha() float64  { return orDefault(st.PanelOpacity, 0.62, 0.25, 1) }
func (st Settings) CardAlpha() float64   { return orDefault(st.CardOpacity, 1, 0.3, 1) }
func (st Settings) HUDDuration() time.Duration {
	return time.Duration(orDefault(float64(st.HUDDurationMs), 3000, 2000, 10000)) * time.Millisecond
}
func (st Settings) Gap() int {
	if st.CompanionGap == nil {
		return 8
	}
	return min(max(*st.CompanionGap, 0), 40)
}

func orDefault(v, def, lo, hi float64) float64 {
	if v == 0 {
		return def
	}
	return min(max(v, lo), hi)
}

// DuePreset 到期快捷档（同 Tauri DuePresetCfg）：relative 相对分钟；today / tomorrow 定点；weekday 下个周几定点（0 = 周日）。
type DuePreset struct {
	ID      string `json:"id"`
	Kind    string `json:"kind"`
	Minutes int    `json:"minutes,omitempty"`
	Hour    int    `json:"hour"`
	Minute  int    `json:"minute"`
	Weekday int    `json:"weekday"`
}

// DefaultDuePresets 同 Tauri DEFAULT_DUE_PRESETS。
func DefaultDuePresets() []DuePreset {
	return []DuePreset{
		{ID: "rel-30m", Kind: "relative", Minutes: 30}, {ID: "rel-1h", Kind: "relative", Minutes: 60},
		{ID: "rel-3h", Kind: "relative", Minutes: 180}, {ID: "rel-6h", Kind: "relative", Minutes: 360},
		{ID: "today-20", Kind: "today", Hour: 20}, {ID: "tomorrow-9", Kind: "tomorrow", Hour: 9},
		{ID: "next-mon-9", Kind: "weekday", Weekday: 1, Hour: 9},
	}
}

// Presets：未设置时用默认档。
func (s Settings) Presets() []DuePreset {
	if s.DuePresets == nil {
		return DefaultDuePresets()
	}
	return slices.Clone(*s.DuePresets)
}

// Valid 同 Tauri 导入校验：kind 合法、数值在范围内。
func (p DuePreset) Valid() bool {
	switch p.Kind {
	case "relative":
		return p.Minutes > 0
	case "today", "tomorrow", "weekday":
		return p.Hour >= 0 && p.Hour < 24 && p.Minute >= 0 && p.Minute < 60 && (p.Kind != "weekday" || p.Weekday >= 0 && p.Weekday <= 6)
	}
	return false
}

// Due 同 Tauri presetCfgDue：语义固定（「今天 20:00」已过也不跳明天；「下个周几」排除当天）。
func (p DuePreset) Due(now time.Time) time.Time {
	at := func(add int) time.Time {
		return time.Date(now.Year(), now.Month(), now.Day()+add, p.Hour, p.Minute, 0, 0, now.Location())
	}
	switch p.Kind {
	case "relative":
		return now.Add(time.Duration(p.Minutes) * time.Minute).Truncate(time.Minute)
	case "today":
		return at(0)
	case "tomorrow":
		return at(1)
	case "weekday":
		add := (p.Weekday - int(now.Weekday()) + 7) % 7
		if add == 0 {
			add = 7
		}
		return at(add)
	}
	return time.Time{}
}

// AutoCheckOn：自动检查更新（未设置时默认开，同 Tauri）。
func (st Settings) AutoCheckOn() bool { return st.AutoCheckUpdate == nil || *st.AutoCheckUpdate }

// UpdateIntervals：设置「检查更新间隔」的档位（分钟），第一档是默认。
var UpdateIntervals = []int{30, 60, 6 * 60, 24 * 60}

// UpdateEvery：多久检查一次更新；认不出的值按默认。
func (st Settings) UpdateEvery() time.Duration {
	return time.Duration(UpdateIntervals[max(0, slices.Index(UpdateIntervals, st.UpdateEveryMin))]) * time.Minute
}

// BillDefaultRemind：新建账单默认勾选的提前天数（nil 走 Tauri 默认 [3, 1]）。
func (s Settings) BillDefaultRemind() []int {
	if s.BillRemind == nil {
		return []int{3, 1}
	}
	return slices.Clone(s.BillRemind)
}

// PasteStepOptions：设置「多段粘贴间隔」的档位（毫秒）与默认档。
var PasteStepOptions = []int{200, 350, 600, 1000}

const DefaultPasteStepMs = 350

// PasteStep：多段粘贴之间的等待（未设或非法 = 350ms）。
func (s Settings) PasteStep() time.Duration {
	if !slices.Contains(PasteStepOptions, s.PasteStepMs) {
		return DefaultPasteStepMs * time.Millisecond
	}
	return time.Duration(s.PasteStepMs) * time.Millisecond
}

// PasteStepFor：应用单独设置优先，然后是全局手动档位。均未指定时，多图预留 600ms 读取时间。
func (s Settings) PasteStepFor(bundle string, images int) time.Duration {
	if ms := s.PasteStepByApp[bundle]; slices.Contains(PasteStepOptions, ms) {
		return time.Duration(ms) * time.Millisecond
	}
	if images > 1 && !slices.Contains(PasteStepOptions, s.PasteStepMs) {
		return 600 * time.Millisecond
	}
	return s.PasteStep()
}

// Settings 是浅拷贝，更新时不要改变已有快照。
func (s *Settings) SetPasteStepFor(bundle string, ms int) {
	s.PasteStepByApp = maps.Clone(s.PasteStepByApp)
	if !slices.Contains(PasteStepOptions, ms) {
		delete(s.PasteStepByApp, bundle)
		return
	}
	if s.PasteStepByApp == nil {
		s.PasteStepByApp = make(map[string]int)
	}
	s.PasteStepByApp[bundle] = ms
}
