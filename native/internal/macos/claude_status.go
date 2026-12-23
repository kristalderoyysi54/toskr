//go:build darwin

package macos

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

var (
	claudeRunningHeading = regexp.MustCompile(`(?i)^(?:运行中|執行中|運行中|running)\s*([0-9]{1,5})$`)
	claudeCommandBadge   = regexp.MustCompile(`(?i)^([0-9]{1,5})(?:\s*个后台命令正在运行|\s*個背景命令正在執行|\s*個背景指令正在執行|\s+background commands? (?:are |is )?running)$`)
	// 侧边栏里在跑的行：「初中数学, 运行中」（界面文案 {name}, {status}，日语用「、」分隔）
	claudeRowRunning = regexp.MustCompile(`(?i)[,，、]\s*(?:运行中|執行中|運行中|running)$`)
	// 停下来的行：只剩名称、或标着「未读」是做完了；「需要关注」「错误」不是
	claudeRowDone = regexp.MustCompile(`(?i)^(?:[,，、]\s*(?:未读|未讀|unread))?$`)
	// 主窗格：正在回答时的状态文字，和输入区的停止按钮
	claudeWorking = regexp.MustCompile(`(?i)^claude\s*(?:正在处理|正在處理|is working)$`)
	claudeStop    = regexp.MustCompile(`(?i)^(?:停止|stop)$`)
)

// ClaudeWork：窗口上看到的项目和会话在不在跑。项目在云端跑，本机没有会话进程，也不触发钩子，只能从窗口上读。
type ClaudeWork struct {
	Busy    bool // 有在跑的。刚停下、还要再看一拍的也算
	Sure    bool // false 时 Busy=false 不能当成「没在跑」
	Stopped bool // 侧边栏有一行这一拍起不写「运行中」了
	Done    bool // 有一行确认停下，而且是做完了，不是等用户处理、也不是出错
}

func claudeTaskCount(label string, panelHeading bool) int {
	re := claudeCommandBadge
	if panelHeading {
		re = claudeRunningHeading
	}
	m := re.FindStringSubmatch(strings.Join(strings.Fields(label), " "))
	if m == nil {
		return 0
	}
	n, _ := strconv.Atoi(m[1])
	return n
}

// Read 优先使用目标窗口的活动列表。面板关闭时，只在唯一的融合 Claude 窗口上
// 补充仍有子进程的后台任务，多窗口不把进程级数据分摊到各个窗口。
//
// ClaudeWork 有两个来源：主窗格只说打开着的那一个；侧边栏列着整个账号的，几个窗口都一样，所以只在唯一的 Claude 窗口上看。
func (r *ClaudeTaskReader) Read(home string, pid int32, id uint32, unique bool) (n int, known bool, rows []ClaudeTask, work ClaudeWork) {
	loadWinhost()
	if owner, ok := WindowOwner(id); !ok || owner != pid || !AXIsProcessTrustedWithOptions(0) {
		return 0, false, nil, work
	}
	n, known, rows, work.Busy = claudeWindowTasks(pid, id)
	work.Sure = known
	if unique {
		titles, whole := claudeSidebar(pid, id)
		work.Sure = known && whole
		r.settle(titles, whole, &work)
	} else {
		r.rows = nil
	}
	if !unique || n > 0 && len(rows) == n {
		r.active = nil
		return n, known, rows, work
	}
	if live := r.activeTasks(home, pid); len(live) > len(rows) {
		return max(n, len(live)), true, live, work
	}
	return n, known, rows, work
}

// settle 对照上一拍看侧边栏里哪些行停下了。界面重绘时「运行中」可能闪掉一下，连着两拍没有才算停。没看全的一拍不作数。
func (r *ClaudeTaskReader) settle(titles []string, whole bool, work *ClaudeWork) {
	running := map[string]bool{}
	for _, t := range titles {
		if at := claudeRowRunning.FindStringIndex(t); at != nil {
			running[t[:at[0]]] = true
		}
	}
	if r.rows == nil {
		r.rows = map[string]int{}
	}
	for name := range running {
		r.rows[name] = 0
	}
	for name, gone := range r.rows {
		switch {
		case running[name] || !whole:
		case gone == 0:
			r.rows[name], work.Stopped = 1, true
		default:
			delete(r.rows, name)
			work.Done = work.Done || slices.ContainsFunc(titles, func(t string) bool {
				rest, ok := strings.CutPrefix(t, name)
				return ok && claudeRowDone.MatchString(rest)
			})
		}
	}
	// 没看全时只认这一拍真的看到的：窗口读不到了，不能靠记着的行一直算在跑
	work.Busy = work.Busy || len(running) > 0 || whole && len(r.rows) > 0
}

// claudeWindow：应用和目标窗口的辅助功能元素，用完都要 CFRelease；拿不到时都是 0。
// 跨桌面时 AXWindows 可能为空，AXFocusedWindow 也必须与目标窗口号一致。
func claudeWindow(pid int32, id uint32) (app, win uintptr) {
	if app = axUIElementCreateApplication(pid); app == 0 {
		return 0, 0
	}
	axUIElementSetMessagingTimeout(app, axMessagingTimeout)
	win = copyAttr(app, "AXFocusedWindow")
	var num uint32
	if win != 0 && (axUIElementGetWindow(win, &num) != 0 || num != id) {
		CFRelease(win)
		win = 0
	}
	if win == 0 {
		if win, _ = windowElement(id); win == 0 {
			CFRelease(app)
			return 0, 0
		}
	}
	axUIElementSetMessagingTimeout(win, axMessagingTimeout)
	return app, win
}

// claudeSidebar：侧边栏里各行的名称，连同状态。侧边栏排在主窗格前面，走到主窗格就是看全了（收起来时一行都没有，也算看全）。
func claudeSidebar(pid int32, id uint32) (titles []string, whole bool) {
	app, win := claudeWindow(pid, id)
	if win == 0 {
		return nil, false
	}
	defer CFRelease(app)
	defer CFRelease(win)
	deadline := time.Now().Add(180 * time.Millisecond)
	walk(win, 1500, 40, func(el uintptr) bool {
		switch elString(el, "AXRole") {
		case "AXLink":
			titles = append(titles, elString(el, "AXTitle"))
		case "AXGroup":
			whole = elString(el, "AXSubrole") == "AXLandmarkMain"
		}
		return whole || time.Now().After(deadline)
	})
	return titles, whole
}

func claudeWindowTasks(pid int32, id uint32) (int, bool, []ClaudeTask, bool) {
	var rows []ClaudeTask
	app, win := claudeWindow(pid, id)
	if win == 0 {
		return 0, false, nil, false
	}
	defer CFRelease(app)
	defer CFRelease(win)

	// 由窗口末尾向前找输入区和任务面板。跳过消息正文、输入内容和历史列表。
	deadline := time.Now().Add(180 * time.Millisecond)
	left := 360
	var web, editor, working, stop bool
	var visit func(uintptr, int, bool, bool) int
	visit = func(el uintptr, depth int, panel, status bool) int {
		if depth > 48 || left <= 0 || time.Now().After(deadline) {
			return 0
		}
		left--
		switch elString(el, "AXRole") {
		case "AXWebArea":
			web = true
		case "AXGroup":
			switch elString(el, "AXSubrole") {
			case "AXDocumentArticle", "AXLandmarkNavigation", "AXEmptyGroup":
				return 0
			case "AXApplicationStatus":
				status = true
			}
			if !panel {
				switch strings.ToLower(elString(el, "AXTitle")) {
				case "后台任务", "背景工作", "背景任務", "background tasks":
					panel = true
				}
			}
		case "AXHeading":
			if panel {
				n := claudeTaskCount(elString(el, "AXTitle"), true)
				if n > 0 {
					rows = claudeActiveRows(el, n, deadline)
				}
				return n
			}
			return 0
		case "AXButton":
			if panel {
				return 0 // 任务行仅在确认运行分组后读取。
			}
			label := elString(el, "AXTitle")
			if label == "" {
				label = elString(el, "AXDescription")
			}
			stop = stop || claudeStop.MatchString(label)
			return claudeTaskCount(label, false)
		case "AXStaticText":
			if status {
				label := elString(el, "AXValue")
				working = working || claudeWorking.MatchString(label)
				return claudeTaskCount(label, false)
			}
			return 0
		case "AXTextArea":
			editor = true
			return 0
		case "AXTextField", "AXLink", "AXList", "AXListBox", "AXOutline", "AXToolbar", "AXMenu", "AXImage":
			return 0
		}
		arr, kids := children(el)
		if arr == 0 {
			return 0
		}
		defer CFRelease(arr)
		// 面板内从顶部找「运行中」，避免先遍历下方展开的历史任务。
		for i := 0; i < len(kids) && left > 0 && time.Now().Before(deadline); i++ {
			j := len(kids) - 1 - i
			if panel {
				j = i
			}
			if count := visit(kids[j], depth+1, panel, status); count > 0 {
				return count
			}
		}
		return 0
	}
	n := visit(win, 0, false, false)
	busy := working && stop // 状态文字是给读屏播报的，停下来之后可能还留着：两样都在才算
	if n > 0 && web {
		return n, true, rows, busy
	}
	if !web {
		// Electron 首次启用辅助功能后异步建树，留待下一拍重试。
		key := cfString("AXManualAccessibility")
		axSetAttr(app, key, kCFBooleanTrue)
		CFRelease(key)
	}
	return 0, web && editor && time.Now().Before(deadline), nil, busy
}

// 仅从「运行中」标题的父组取同组列表，禁止向上扩大范围到已完成的历史行。
func claudeActiveRows(heading uintptr, count int, deadline time.Time) []ClaudeTask {
	parent := copyAttr(heading, "AXParent")
	if parent == 0 {
		return nil
	}
	defer CFRelease(parent)
	var tasks []ClaudeTask
	walk(parent, 12, 4, func(el uintptr) bool {
		if time.Now().After(deadline) {
			return true
		}
		if elString(el, "AXRole") != "AXList" {
			return false
		}
		arr, items := children(el)
		if arr == 0 {
			return true
		}
		defer CFRelease(arr)
		if len(items) != count {
			return true
		}
		for _, item := range items {
			if time.Now().After(deadline) {
				break
			}
			var title, elapsed string
			walk(item, 24, 9, func(node uintptr) bool {
				if time.Now().After(deadline) {
					return true
				}
				if elString(node, "AXRole") == "AXStaticText" {
					v := strings.TrimSpace(elString(node, "AXValue"))
					if title == "" {
						title = v
					} else {
						elapsed = v
					}
				}
				return elapsed != ""
			})
			if title != "" {
				tasks = append(tasks, ClaudeTask{Name: title, Service: isClaudeService(title), Started: claudeStart(elapsed, time.Now())})
			}
		}
		return true
	})
	return tasks
}

var claudeDuration = regexp.MustCompile(`(?i)^(?:(\d{1,6})(?:小时|小時|h))?(?:(\d{1,2})(?:分钟|分鐘|分|m))?(?:(\d{1,2})(?:秒|s))?$`)

func claudeStart(label string, now time.Time) time.Time {
	m := claudeDuration.FindStringSubmatch(strings.Join(strings.Fields(label), ""))
	if m == nil || m[0] == "" {
		return time.Time{}
	}
	h, _ := strconv.Atoi(m[1])
	minutes, _ := strconv.Atoi(m[2])
	seconds, _ := strconv.Atoi(m[3])
	if minutes >= 60 || seconds >= 60 {
		return time.Time{}
	}
	return now.Truncate(time.Second).Add(-time.Duration(h*3600+minutes*60+seconds) * time.Second)
}
