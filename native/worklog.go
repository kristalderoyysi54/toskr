package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
	"github.com/toskr/native/internal/store"
)

// 一天的时间条（日报最上面，只给自己看）。每 30 秒看一次最前面是哪一类应用，只记类别和起止时间；
// 应用名、窗口标题不记，日志里也不写。只留今天的，加密存在本机的默认数据目录（不进自定义目录，那里可能会同步出去）。

// workKind 是时间条里的类别。
type workKind int

const (
	workOther workKind = iota
	workCode           // 代码和 AI
	workMeet           // 开会
	workChat           // 聊天
	workVideo          // 视频
	workKinds
)

// workSpan 是一段时间：只有类别和起止，不记是哪个应用、哪个窗口。
type workSpan struct {
	Kind workKind  `json:"k"`
	From time.Time `json:"f"`
	To   time.Time `json:"t"`
}

const workSlot = 5 * time.Minute // 时间条上最短的一段

// workTotals：各类一共多久。
func workTotals(spans []workSpan) (sum [workKinds]time.Duration) {
	for _, s := range spans {
		if s.Kind >= 0 && s.Kind < workKinds {
			sum[s.Kind] += s.To.Sub(s.From)
		}
	}
	return sum
}

// workBar：并成时间条上看得清的几段：每五分钟归给用得最久的那一类，记到不足一分钟的算空着。
func workBar(spans []workSpan) (bar []workSpan) {
	if len(spans) == 0 {
		return nil
	}
	end := spans[len(spans)-1].To
	for at := spans[0].From.Truncate(workSlot); at.Before(end); at = at.Add(workSlot) {
		var part []workSpan
		for _, s := range spans {
			from, to := s.From, s.To
			if from.Before(at) {
				from = at
			}
			if next := at.Add(workSlot); to.After(next) {
				to = next
			}
			if to.After(from) {
				part = append(part, workSpan{s.Kind, from, to})
			}
		}
		kind, most, all := workOther, time.Duration(0), time.Duration(0)
		for k, d := range workTotals(part) {
			all += d
			if d > most {
				kind, most = workKind(k), d
			}
		}
		if all < time.Minute {
			continue
		}
		to := at.Add(workSlot)
		if n := len(bar); n > 0 && bar[n-1].Kind == kind && bar[n-1].To.Equal(at) {
			bar[n-1].To = to
		} else {
			bar = append(bar, workSpan{kind, at, to})
		}
	}
	return bar
}

// workApps：没声明类别、或声明得不对的常用应用（QQ、哔哩哔哩这类 Electron 应用写的是「开发者工具」）。其余看它声明的类别。
var workApps = map[string]workKind{
	"com.tencent.xinWeChat": workChat, "com.tencent.qq": workChat, "com.tencent.WeWorkMac": workChat, "com.electron.lark": workChat,
	"com.alibaba.DingTalkMac": workChat, "com.taobao.Aliwangwang": workChat, "com.tinyspeck.slackmacgap": workChat,
	"com.microsoft.teams2": workChat, "com.microsoft.teams": workChat,
	"com.tencent.meeting": workMeet, "us.zoom.xos": workMeet, "com.apple.FaceTime": workMeet, "com.webex.meetingmanager": workMeet,
	"com.bilibili.bilibiliPC": workVideo, "com.colliderli.iina": workVideo, "com.apple.QuickTimePlayerX": workVideo, "org.videolan.vlc": workVideo,
	"com.tencent.tenvideo": workVideo, "com.iqiyi.player": workVideo, "com.youku.mac": workVideo, "com.apple.TV": workVideo,
	"com.openai.chat": workCode, "com.yetone.alma": workCode, "so.pen.herdr-gpui": workCode, "com.superlogical.rex": workCode, "io.dcloud.HBuilderX": workCode,
}

// workTeam：公司用的聊天应用，让屏幕别熄的时候是在开会。微信、QQ 里可能是在看视频，仍算聊天。
var workTeam = []string{"com.electron.lark", "com.alibaba.DingTalkMac", "com.tencent.WeWorkMac", "com.tinyspeck.slackmacgap", "com.microsoft.teams2", "com.microsoft.teams"}

var ( // 测试替换
	workAwake    = macos.AwakeFor
	workCategory = macos.AppCategory
	workIdle     = macos.InputIdleSeconds
)

const (
	workAway = 180             // 这么多秒没碰键盘鼠标算离开
	workSave = 5 * time.Minute // 隔多久写一次盘
)

type workLog struct {
	spans  []workSpan
	loaded bool
	saved  time.Time
	kinds  map[string]workKind // 按类别查过的应用
}

func workLogPath() string { return filepath.Join(filepath.Dir(fuseRestorePath()), "worklog.bin") }

func workLogOn(st store.Settings) bool { return st.WorkOn && !st.WorkLogOff }

// workSpans：今天记下的各段。
func (a *app) workSpans() []workSpan {
	a.workLoad()
	return a.worklog.spans
}

func (a *app) workLoad() {
	w := &a.worklog
	if w.loaded {
		return
	}
	w.loaded = true
	raw, err := os.ReadFile(workLogPath())
	if err != nil {
		return
	}
	_, open := a.store.WorkLogCodec()
	if raw, err = open(raw); err == nil {
		err = json.Unmarshal(raw, &w.spans)
	}
	if err != nil { // 坏了就从现在重新记
		w.spans = nil
		diag.Push("时间条: 记录读不出，重新开始: %v", err)
	}
	w.trim(a.now())
}

// trim：只留今天的。
func (w *workLog) trim(now time.Time) {
	today := dayStart(now)
	w.spans = slices.DeleteFunc(w.spans, func(s workSpan) bool { return s.From.Before(today) || s.From.After(now) || s.To.Before(s.From) })
}

// workFlush：写盘。退出时、每隔几分钟各一次。
func (a *app) workFlush() {
	w := &a.worklog
	if len(w.spans) == 0 {
		return
	}
	w.saved = a.now()
	raw, err := json.Marshal(w.spans)
	if err == nil {
		seal, _ := a.store.WorkLogCodec()
		if raw, err = seal(raw); err == nil {
			err = fuseReplaceFile(workLogPath(), raw)
		}
	}
	if err != nil {
		diag.Push("时间条: 写盘失败: %v", err)
	}
}

// workForget：关掉就删，不留记录。
func (a *app) workForget() {
	a.worklog = workLog{loaded: true}
	if err := os.Remove(workLogPath()); err != nil && !errors.Is(err, os.ErrNotExist) {
		diag.Push("时间条: 记录没删掉: %v", err)
	}
}

// worklogTick：每 30 秒一次（background.go）。
func (a *app) worklogTick() {
	w, now := &a.worklog, a.now()
	if !workLogOn(a.store.Settings()) {
		if !w.loaded || len(w.spans) > 0 {
			a.workForget()
		}
		return
	}
	a.workLoad()
	w.trim(now)
	kind, ok := a.workNow()
	if !ok {
		return
	}
	w.add(kind, now)
	if now.Sub(w.saved) >= workSave {
		a.workFlush()
	}
}

// add：过去这半分钟算作 kind。同一类接着上一段延长；中间漏了一次也算连着。
func (w *workLog) add(kind workKind, now time.Time) {
	from := now.Add(-reminderTick)
	if today := dayStart(now); from.Before(today) {
		from = today
	}
	if n := len(w.spans); n > 0 {
		last := &w.spans[n-1]
		if last.Kind == kind && from.Sub(last.To) <= reminderTick {
			if now.After(last.To) {
				last.To = now
			}
			return
		}
		if last.To.After(from) {
			from = last.To
		}
	}
	if now.After(from) {
		w.spans = append(w.spans, workSpan{kind, from, now})
	}
}

// workNow：最前面的应用此刻算哪一类。人不在（三分钟没碰键盘鼠标，也没在放视频、没在通话）或锁着屏时不记。
func (a *app) workNow() (workKind, bool) {
	f, ok := a.sys.Frontmost()
	if ok && f.PID == a.sys.SelfPID() {
		f = a.lastFront
	}
	if !ok || f.BundleID == "" || f.BundleID == "com.apple.loginwindow" || f.BundleID == "com.apple.ScreenSaver.Engine" {
		return 0, false
	}
	video, call := workAwake(f.PID)
	if !video && !call && workIdle() >= workAway {
		return 0, false
	}
	kind := a.workKindOf(f.BundleID)
	switch {
	case call, video && slices.Contains(workTeam, f.BundleID):
		kind = workMeet
	case video && (fuseBrowser(f.BundleID) || f.BundleID == "company.thebrowser.dia"):
		kind = workVideo
	}
	return kind, true
}

func (a *app) workKindOf(bundle string) workKind {
	if k, ok := workApps[bundle]; ok {
		return k
	}
	switch {
	case isFuseAI(bundle), slices.Contains(store.TerminalBundleIDs, bundle):
		return workCode
	case strings.HasPrefix(bundle, "mac.im."), slices.Contains(a.store.Settings().SocialApps, bundle): // 用户自己列为社交的
		return workChat
	}
	w := &a.worklog
	k, ok := w.kinds[bundle]
	if !ok {
		switch workCategory(bundle) {
		case "developer-tools":
			k = workCode
		case "social-networking":
			k = workChat
		case "video", "entertainment":
			k = workVideo
		}
		if w.kinds == nil {
			w.kinds = map[string]workKind{}
		}
		w.kinds[bundle] = k
	}
	return k
}
