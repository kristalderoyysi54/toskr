//go:build darwin

package macos

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	claudeRunningHeading = regexp.MustCompile(`(?i)^(?:运行中|執行中|運行中|running)\s*([0-9]{1,5})$`)
	claudeCommandBadge   = regexp.MustCompile(`(?i)^([0-9]{1,5})(?:\s*个后台命令正在运行|\s*個背景命令正在執行|\s*個背景指令正在執行|\s+background commands? (?:are |is )?running)$`)
)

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
func (r *ClaudeTaskReader) Read(home string, pid int32, id uint32, unique bool) (int, bool, []ClaudeTask) {
	loadWinhost()
	if owner, ok := WindowOwner(id); !ok || owner != pid || !AXIsProcessTrustedWithOptions(0) {
		return 0, false, nil
	}
	n, known, rows := claudeWindowTasks(pid, id)
	if !unique || n > 0 && len(rows) == n {
		r.active = nil
		return n, known, rows
	}
	if live := r.activeTasks(home, pid); len(live) > len(rows) {
		return max(n, len(live)), true, live
	}
	return n, known, rows
}

// 跨桌面时 AXWindows 可能为空，AXFocusedWindow 也必须与目标窗口号一致。
func claudeWindowTasks(pid int32, id uint32) (int, bool, []ClaudeTask) {
	var rows []ClaudeTask
	app := axUIElementCreateApplication(pid)
	if app == 0 {
		return 0, false, nil
	}
	defer CFRelease(app)
	axUIElementSetMessagingTimeout(app, axMessagingTimeout)
	win := copyAttr(app, "AXFocusedWindow")
	var num uint32
	if win != 0 && (axUIElementGetWindow(win, &num) != 0 || num != id) {
		CFRelease(win)
		win = 0
	}
	if win == 0 {
		win, _ = windowElement(id)
		if win == 0 {
			return 0, false, nil
		}
	}
	defer CFRelease(win)
	axUIElementSetMessagingTimeout(win, axMessagingTimeout)

	// 由窗口末尾向前找输入区和任务面板。跳过消息正文、输入内容和历史列表。
	deadline := time.Now().Add(180 * time.Millisecond)
	left := 360
	var web, editor bool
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
			return claudeTaskCount(label, false)
		case "AXStaticText":
			if status {
				return claudeTaskCount(elString(el, "AXValue"), false)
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
	if n := visit(win, 0, false, false); n > 0 && web {
		return n, true, rows
	}
	if !web {
		// Electron 首次启用辅助功能后异步建树，留待下一拍重试。
		key := cfString("AXManualAccessibility")
		axSetAttr(app, key, kCFBooleanTrue)
		CFRelease(key)
	}
	return 0, web && editor && time.Now().Before(deadline), nil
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
