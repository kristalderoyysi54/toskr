package main

import (
	"cmp"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/toskr/native/internal/store"
)

// 报错与核验报告的英文（2026-12-10）：这些句子在 internal/ 里拼好（带路径、数字、内层错误），到显示时才知道界面语言，
// 所以按整句或「模板」反查——enMsgs 的键里 %s 匹配任意内容，匹配到的内层错误再翻一次。诊断日志仍记中文原文。

// lastFail：最近给界面的那句报错。气泡里常截短了显示，「复制原因」要给全的（failReason）。
var lastFail atomic.Pointer[string]

// errText：给用户看的报错。
func errText(err error) string {
	s := trMsg(err.Error())
	lastFail.Store(&s)
	return s
}

// failReason：失败气泡里没截短的整句。不是报错、只是我们写的一句提示（「剪贴板忙，请重试」）时为空，不给「复制原因」。
func failReason(kind, text string) string {
	p := lastFail.Load()
	if kind != "warn" || p == nil {
		return ""
	}
	i := strings.Index(text, truncateRunes(*p, 40))
	if i < 0 {
		return ""
	}
	return text[:i] + *p
}

type msgPattern struct {
	re *regexp.Regexp
	en string
}

var msgPatterns = sync.OnceValue(func() []msgPattern {
	var out []msgPattern
	keys := slices.SortedFunc(maps.Keys(enMsgs), func(a, b string) int { return cmp.Or(len(b)-len(a), strings.Compare(a, b)) }) // 长的先配：「AI 返回 %s：%s」先于「AI 返回 %s」
	for _, k := range keys {
		if strings.Contains(k, "%s") {
			out = append(out, msgPattern{regexp.MustCompile("(?s)^" + strings.ReplaceAll(regexp.QuoteMeta(k), "%s", "(.+?)") + "$"), enMsgs[k]})
		}
	}
	return out
})

// trMsg 翻译一句整句消息；认不出的原样返回。
func trMsg(s string) string {
	if !langEN.Load() || !hasHan(s) {
		return s
	}
	if t, ok := enMsgs[s]; ok {
		return t
	}
	if t, ok := en[s]; ok {
		return brand(t)
	}
	for _, p := range msgPatterns() {
		if m := p.re.FindStringSubmatch(s); m != nil {
			args := make([]any, len(m)-1)
			for i, x := range m[1:] {
				args[i] = trMsg(strings.ReplaceAll(x, "、", ", "))
			}
			return fmt.Sprintf(pluralize(p.en, args), args...)
		}
	}
	return s
}

var reportLead = regexp.MustCompile(`^(?:#+ |- (?:\[\w+\] )?|\d+\. )?`)

// trReport 逐行翻译核验报告（行首的 Markdown 标记不动）。
func trReport(s string) string {
	if !langEN.Load() {
		return s
	}
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lead := reportLead.FindString(l)
		lines[i] = lead + trMsg(l[len(lead):])
	}
	return strings.Join(lines, "\n")
}

func hasHan(s string) bool { return strings.ContainsFunc(s, isHan) }

// snippetLabel：模板名——内置且没改过的走翻译，用户的原样。
func snippetLabel(sn store.PromptSnippet) string {
	if store.SnippetSource(sn) == "内置" {
		return tr(sn.Label)
	}
	return sn.Label
}

var enMsgs = map[string]string{
	"剪贴板已变化，已停止后续粘贴，请核对目标内容":      "Clipboard changed. Pasting stopped. Check the destination.",
	"写入剪贴板失败，已停止粘贴":               "Couldn't write to the clipboard. Pasting stopped.",
	"未能定位 Claude 输入框，请点回对话输入框后重试": "Click the message box in Claude, then try again.",

	"文件太大，不像是模板文件":           "The file is too large to be a template file",
	"不是 Toskr 导出的模板文件":       "This isn't a template file exported from Toskr",
	"模板文件来自更新的版本，请先更新 Toskr": "This template file is from a newer version. Update Toskr first",
	"模板太多，一次最多导入 200 个":      "Too many templates. You can import up to 200 at a time",
	"文件里没有可用的模板":             "No usable templates in this file",

	"该原文已存在于词典":  "This text is already in the dictionary",
	"没有可发送的目标应用": "No target app to send to",
	"目标应用未能回到前台，已中止发送（未粘贴、未标记完成）":        "The target app didn't come to the front. Nothing was pasted or marked done",
	"发送中止：目标应用已退出（未粘贴、未标记完成）":            "Send stopped: the target app quit. Nothing was pasted or marked done",
	"目标应用已重启（进程身份变化），已中止发送：请切回目标后重新唤出面板": "The target app restarted, so the send was stopped. Switch to it and open the panel again",
	"没有可发送的内容": "Nothing to send",
	"发送中途目标应用失去前台，已停止后续粘贴（未标记完成）": "The target app lost focus partway, so pasting stopped. Not marked done",
	"自定义敏感字段：%s":   "Custom sensitive field: %s",
	"图片不可用":        "Image unavailable",
	"没有可复制的内容":     "Nothing to copy",
	"内容块过多":        "Too many content blocks",
	"内容过大，无法写入剪贴板": "Too large for the clipboard",
	"图片读取失败":       "Couldn't read the image",
	"图片不是 PNG":     "The image isn't a PNG",
	"图片无法解码":       "Couldn't decode the image",
	"秘文内容过长":       "The secret is too long",
	"不支持的秘文格式":     "Unsupported secret format",
	"密文过短":         "The encrypted text is too short",
	"非秘文信封":        "Not a secret envelope",
	"秘文版本不支持":      "Unsupported secret version",
	"不是有效的备份文件":    "Not a valid backup file",
	"备份内单个文件过大":    "A file in the backup is too large",
	"备份解压后的大小异常":   "The unpacked backup has an unexpected size",
	"备份清单缺失或格式不支持": "The backup manifest is missing or unsupported",
	"这份备份没设密码，只能在导出它的电脑上打开": "This backup has no password, so it only opens on the Mac that made it",
	"备份密码读不出来了，请在设置里重新设置":   "The backup password can't be read. Set it again in Settings.",
	"备份数据与清单哈希不一致":          "The backup data doesn't match its manifest",
	"恢复点写入失败，已中止导入：%s":      "Couldn't write a restore point, so the import was stopped: %s",
	"恢复点写入失败，已中止恢复：%s":      "Couldn't write a restore point, so the restore was stopped: %s",
	"卡片里没有这张图片":             "This image isn't in the card",
	"数据密钥不可用":               "The data key is unavailable",
	"密文损坏或用途不匹配":            "The encrypted data is damaged or meant for something else",
	"不是文件夹":                 "Not a folder",
	"无法读取该目录的数据（%s）：可能来自另一台电脑的钥匙串或已损坏": "Couldn't read the data in that folder (%s): it may be damaged or use another computer's Keychain",
	"目标目录已有数据文件":                      "The target folder already has a data file",
	"复制后核对不一致：笔记 %s、任务 %s":            "The copy didn't match: notes %s, tasks %s",
	"新密钥长度不对":                         "The new key has the wrong length",
	"目标目录不能与当前数据目录重叠":                 "The target folder can't overlap the current data folder",
	"图片 %s 重存后文件名变成 %s":               "Image %s was saved under a different name: %s",
	"交接后核对不一致：笔记 %s、任务 %s":            "The handoff didn't match: notes %s, tasks %s",
	"秘文与剪贴历史不能作为普通笔记导出":               "Secrets and clipboard history can't be exported as notes",
	"没有可导出的笔记":                        "No notes to export",
	"笔记包必须保存为 .zip":                   "The notes bundle must be saved as a .zip",
	"目标文件已存在":                         "The file already exists",
	"笔记库的文件夹不在了":                      "The vault folder is gone",
	"有一张图读不出来":                        "One of the images can't be read",
	"没有写这个文件夹的权限":                     "No permission to write to this folder",
	"磁盘满了":                            "The disk is full",
	"读取图片 %s 失败：%s":                   "Couldn't read image %s: %s",
	"旧 JSON 备份过大":                     "The old JSON backup is too large",
	"文件不是有效的备份或旧 JSON（顶层必须是对象）":       "Not a valid backup or old JSON file (the top level must be an object)",
	"旧 JSON %s 必须是对象数组":               "Old JSON: %s must be an array of objects",
	"旧 JSON %s 记录缺少 id/%s":            "Old JSON: a %s record is missing id/%s",
	"旧 JSON settings 必须是对象":           "Old JSON: settings must be an object",
	"旧 JSON 字段类型无法识别：%s":              "Old JSON: unrecognized field type: %s",
	"文件过大":                            "The file is too large",
	"迁移保险档不是 TSK1 加密信封":               "The migration safety copy isn't a TSK1 envelope",
	"迁移保险档解密失败（需要 Tauri 版的数据密钥）：%s":   "Couldn't decrypt the migration safety copy (it needs the Tauri version's data key): %s",
	"非法媒体文件名":                         "Invalid media file name",
	"目标密钥长度不对":                        "The target key has the wrong length",
	"目标目录里还没有数据":                      "The target folder has no data yet",
	"打不开目标数据：%s":                      "Couldn't open the target data: %s",
	"目标的恢复点写入失败，没有并入：%s":              "Couldn't write a restore point in the target, so nothing was merged: %s",
	"并入后核对不一致：笔记 %s、任务 %s":            "The merge didn't match: notes %s, tasks %s",
	"模板引用的分组不存在，请先检查模板分组":             "A template uses a group that doesn't exist. Check the template groups first",
	"模板导出目标必须是绝对 .json 文件路径":          "Templates must be exported to an absolute .json path",
	"模板导出目标不是普通文件":                    "The export target isn't a regular file",
	"模板导出格式或版本无效":                     "Invalid template export format or version",
	"数据文件被外部修改，已停止自动覆盖":               "The data file was changed outside Toskr, so auto-save stopped",
	"数据只读：请先处理外部修改冲突":                 "Read-only: resolve the external change first",
	"数据只读：这份数据由更新版本的 Toskr 写入，请先更新应用": "Read-only: this data was written by a newer Toskr. Update the app first",
	"空内容":    "Empty content",
	"图片卡不存在": "The image card doesn't exist",
	"Tauri 数据解密失败（密钥不对或文件损坏）：%s":             "Couldn't decrypt the Tauri data (wrong key or damaged file): %s",
	"Tauri 数据里没有可导入的内容（格式未识别或数据为空），未做任何改动":   "Nothing to import from the Tauri data (unknown format or empty). Nothing was changed",
	"Tauri 数据格式无法识别：%s":                      "Can't read the Tauri data format: %s",
	"Tauri 持久化状态 %s 类型无效":                    "Tauri state %s has an invalid type",
	"没有找到 Tauri 版数据（toskr-data.json）":        "No Tauri data found (toskr-data.json)",
	"还没填这个服务的密钥（设置 › AI 智能）":                 "No key for this service yet (Settings › AI)",
	"还没填 AI 密钥（设置 › AI 智能）":                  "No AI key yet (Settings › AI)",
	"还没选 AI 模型（设置 › AI 智能）":                  "No AI model yet (Settings › AI)",
	"AI 地址必须是 https（本机 http://localhost 除外）": "The AI address must use https (except http://localhost)",
	"AI 还没打开（设置 › AI 智能）":                    "AI is off (Settings › AI)",
	"AI 密钥无效：%s":                             "Invalid AI key: %s", "AI 密钥无效": "Invalid AI key",
	"60 秒没有收到内容": "Nothing received for 60 seconds", "连不上 AI 服务，检查地址或网络": "Can't reach the AI service. Check the address or your network", "和 AI 服务的连接断了": "The connection to the AI service dropped",
	"AI 返回 %s：%s": "AI returned %s: %s",
	"AI 返回 %s":    "AI returned %s",
	"AI 服务要求跳转到别的地址，已停止发送：%s": "The AI service redirected to another address, so nothing was sent there: %s",
	"模型列表响应非 JSON":            "The model list response isn't JSON",
	"模型列表响应格式异常":              "Unexpected model list format",
	"AI 没有返回内容":               "AI returned nothing",
	"自动预览已跳过内网或特殊地址；可手动确认获取此链接预览":         "Automatic preview skips local and special addresses; you can fetch this one yourself",
	"预览仅支持无凭据的 HTTP(S) 地址":                "Previews need an HTTP(S) address without credentials",
	"预览域名解析失败":                            "Couldn't resolve the preview domain",
	"预览重定向次数超限":                           "Too many redirects",
	"预览请求失败：%s":                           "Preview request failed: %s",
	"预览服务器返回 %s":                          "The server returned %s",
	"预览响应过大":                              "The preview response is too large",
	"预览响应读取失败：%s":                         "Couldn't read the preview response: %s",
	"页面没有标题与图标":                           "The page has no title or icon",
	"目标 IM 档案不完整，请重新探测":                   "The IM profile is incomplete. Detect it again",
	"仅支持应用包内的主可执行文件":                      "Only the main executable inside an app bundle is supported",
	"目标 IM 未在限定时间内打开调试通道":                 "The IM app didn't open its debug port in time",
	"目标 IM 未响应退出，已强制结束":                   "The IM app didn't quit and was force-closed",
	"目标 IM 未退出（可能有未保存的内容），请手动退出后重试":       "The IM app didn't quit (it may have unsaved content). Quit it yourself and try again",
	"连接 CDP 失败：%s":                        "Couldn't connect to CDP: %s",
	"CDP 读失败：%s":                          "CDP read failed: %s",
	"CDP 命令响应超时：%s":                       "CDP command timed out: %s",
	"CDP 命令失败：%s":                         "CDP command failed: %s",
	"未找到 IM 页面（加载超时）":                     "IM page not found (timed out)",
	"attach 未返回 sessionId":                "attach returned no sessionId",
	"CDP 连接断开：%s":                         "CDP disconnected: %s",
	"桥版本不兼容":                              "Incompatible bridge version",
	"消息标识无效":                              "Invalid message ID",
	"消息未命中 @我、特别关注或组合规则":                  "The message matched no @me, special follow or rule",
	"实验监听只接收群组消息":                         "The experimental watch only takes group messages",
	"消息字段过大":                              "A message field is too large",
	"CGEventTapCreate 失败：缺少辅助功能 / 输入监控权限": "CGEventTapCreate failed: Accessibility or Input Monitoring permission is missing",
	"EventKit 操作失败":                       "EventKit failed",
	"找不到可写的提醒事项账户":                        "No writable Reminders account",
	"未获得提醒事项权限":                           "No permission for Reminders",
	"读取提醒事项超时":                            "Reading Reminders timed out",
	"提醒列表不见了":                             "The Reminders list is gone",
	"ScreenCaptureKit 需要 macOS 14+":       "ScreenCaptureKit needs macOS 14 or later",
	"选区 %s 不在可共享的屏上":                      "The selection %s isn't on a shareable display",
	"SCContentFilter 创建失败":                "Couldn't create SCContentFilter",
	"选区过小 %s":                             "The selection is too small: %s",
	"SCStream 创建失败":                       "Couldn't create SCStream",
	"addStreamOutput 失败：%s":               "addStreamOutput failed: %s",
	"SCStream 启动失败：%s":                    "SCStream failed to start: %s",
	"SCStream 无帧":                         "SCStream returned no frames",
	"取可共享内容失败：%s":                         "Couldn't get shareable content: %s",
	"取可共享内容超时":                            "Getting shareable content timed out",
	"超时":                                  "Timed out",
	"未知错误":                                "Unknown error",
	"文字识别失败：%s":                           "Text recognition failed: %s",
	"二维码识别失败：%s":                          "QR code recognition failed: %s",
	"内置密钥辅助程序不存在":                         "The built-in key helper is missing",
	"辅助程序返回无效密钥":                          "The key helper returned an invalid key",
	"辅助程序握手失败：%s":                         "The key helper handshake failed: %s",
	"辅助程序身份不符：pid %s ≠ %s":                "The key helper's identity doesn't match: pid %s ≠ %s",
	"辅助程序身份校验失败，已停止访问钥匙串：%s":              "The key helper failed its identity check, so Keychain access stopped: %s",
	"辅助程序无响应：%s":                          "The key helper didn't respond: %s",
	"辅助程序返回无效数据":                          "The key helper returned invalid data",
	"已取消钥匙串授权：Toskr Native 需要读取数据密钥才能打开加密数据，请重新打开并点「始终允许」": "Keychain access was canceled. Toskr Native needs the data key to open your encrypted data. Open it again and click Always Allow",
	"已取消钥匙串授权：Toskr 需要读取数据密钥才能打开加密数据，请重新打开并点「始终允许」":        "Keychain access was canceled. Toskr needs the data key to open your encrypted data. Open it again and click Always Allow",
	"无法访问钥匙串（%s）：请解锁或允许 Toskr Native 密钥服务后重试":              "Can't access Keychain (%s): unlock it or allow the Toskr Native key service, then try again",
	"无法访问钥匙串（%s）：请解锁或允许 Toskr 密钥服务后重试":                     "Can't access Keychain (%s): unlock it or allow the Toskr key service, then try again",
	"钥匙串里没有数据密钥，但数据文件已存在：拒绝新建密钥覆盖":                         "Keychain has no data key but a data file exists, so no new key was created",
	"无法写入钥匙串（%s）": "Can't write to Keychain (%s)",
	"内置密钥辅助程序缺失：请重新安装完整的 Toskr Native（%s）":                          "The built-in key helper is missing: reinstall Toskr Native (%s)",
	"内置密钥辅助程序缺失：请重新安装完整的 Toskr（%s）":                                 "The built-in key helper is missing: reinstall Toskr (%s)",
	"钥匙串中的 AI 密钥记录无效":                                               "The AI key in Keychain is invalid",
	"旧版数据所在的文件夹现在打不开：%s":                                            "Can't open the folder with the previous version's data: %s",
	"正式版要用的数据目录不可用：%s":                                              "The release version's data folder is unavailable: %s",
	"自定义数据目录不可用：%s":                                                 "Custom data folder unavailable: %s",
	"这台机器上没有 Toskr Native 的数据":                                      "No Toskr Native data on this Mac",
	"正式版不需要交接：它直接使用自己的数据":                                           "The release version needs no handoff: it uses its own data",
	"正式版的数据目录里已经有数据，没有覆盖：%s":                                        "The release version's data folder already has data, so nothing was overwritten: %s",
	"读不到正式版要用的数据密钥：%s":                                              "Can't read the release version's data key: %s",
	"这份数据正被 %s 使用，请先退出它":                                            "This data is in use by %s. Quit it first",
	"已把 Toskr Native 的数据交接给正式版：笔记 %s、任务 %s、图片 %s。\n位置：%s\n原数据原样保留。": "Handed Toskr Native's data to the release version: %s {note|notes}, %s {task|tasks}, %s {image|images}.\nLocation: %s\nThe original data is unchanged.",
	"结果正文存在":          "The reply has content",
	"结果为空":            "The reply is empty",
	"结果正文":            "Reply content",
	"结果相对过短，可能不完整":    "The reply is short and may be incomplete",
	"结果过短，可能遗漏来源内容":   "The reply is short and may have left things out",
	"结果长度未见明显异常":      "The reply length looks normal",
	"结果结尾或代码围栏疑似异常截断": "The ending or a code fence looks cut off",
	"结果疑似截断":          "The reply may be cut off",
	"未发现常见截断标记":       "No signs of truncation",
	"本次未要求 JSON":      "JSON wasn't requested",
	"JSON 语法有效":       "Valid JSON",
	"结果不是合法 JSON":     "The reply isn't valid JSON",
	"合法 JSON":         "Valid JSON",
	"缺少 JSON 必填字段：%s": "Missing required JSON fields: %s",
	"JSON 必填字段齐全":     "All required JSON fields are present",
	"未指定 JSON 必填字段":   "No required JSON fields set",
	"JSON 字段 %s":      "JSON field %s",
	"缺少必要标题或段落：%s":    "Missing required headings or sections: %s",
	"必要标题或段落齐全":       "All required headings and sections are present",
	"未指定必要标题或段落":      "No required headings or sections set",
	"章节 %s":           "Section %s",
	"应用重启过或该次发送较久，临时占位符清单已清理；无法确认是否有占位符丢失": "The placeholder list was cleared (Toskr restarted or the send is old), so lost placeholders can't be detected",
	"%s 处临时占位符无法核对（应用重启过或该次发送较久）":          "%s {placeholder|placeholders} can't be checked (Toskr restarted or the send is old)",
	"占位符存在丢失、重复或未知项":                       "Some placeholders are missing, repeated or unknown",
	"占位符数量与已知发送会话一致":                       "Placeholder counts match the send",
	"占位符 %s":   "Placeholder %s",
	"占位符重复：%s": "Repeated placeholders: %s",
	"应用重启过或该次发送较久，临时占位符清单已清理，数量核对不可用；如需严格核对请人工比对": "The placeholder list was cleared (Toskr restarted or the send is old), so counts can't be checked. Compare by hand if it matters",
	"临时占位符 %s 无法判断是否来自本次发送":                       "Can't tell whether placeholders %s came from this send",
	"未知占位符 %s":     "Unknown placeholder %s",
	"原卡发送后没有改过":    "The original card hasn't changed since it was sent",
	"对照的是原卡现在的内容":  "Compared with the original card as it is now",
	"来源引用缺失 %s 项":  "%s {source|sources} missing",
	"来源 %s":        "Source %s",
	"来源关联":         "Source link",
	"当前来源 %s 项均存在": "All %s {source|sources} are present",
	"参照正文没有可核验文本":  "The source has no text to check",
	"来源文本":         "Source text",
	"参照正文包含可核验文本":  "The source has text to check",
	"图片附件不在本阶段文本核验范围（来源 %s，结果 %s）": "Image attachments aren't covered by the text check (source %s, reply %s)",
	"图片附件内容需人工核对":                  "Check image attachments by hand",
	"本次没有超出文本核验范围的图片附件":            "No image attachments outside the text check",
	"是否补齐所有明确缺失项后重新核验？":            "Fill in everything that's missing and check again?",
	"结果核验报告":  "Reply check report",
	"状态：%s":   "Status: %s",
	"生成时间：%s": "Generated: %s",
	"说明：核验只呈现规则内证据与问题，不代表结果完全正确，也不替代人工审批。": "Note: checks show only rule-based evidence and questions. They don't prove the reply is correct or replace human review.",
	"检查":        "Checks",
	"请补齐：%s":    "Please fill in: %s",
	"请核对风险：%s":  "Please check this risk: %s",
	"结果核验待确认问题": "Reply check open questions",
	"请基于下列问题给出证据充分、逐项对应的答复；不知道时明确说明，不要猜测：": "Answer each question below with evidence. Say so if you don't know; don't guess:",
}
