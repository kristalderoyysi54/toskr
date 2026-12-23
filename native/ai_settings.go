package main

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/toskr/native/internal/ai"
	"github.com/toskr/native/internal/store"
)

// 设置 → 更多功能 → AI（同 Tauri SettingsView AiSection）：总开关、提供商预设、Base URL、钥匙串密钥（覆盖 / 删除）、
// 模型名（手填或从服务取列表）、连接测试。

var aiPresets = []struct{ id, label, base, model string }{
	{"deepseek", "DeepSeek", "https://api.deepseek.com", "deepseek-chat"},
	{"openai", "OpenAI", "https://api.openai.com", "gpt-4o-mini"},
	{"kimi", "Kimi", "https://api.moonshot.cn", "moonshot-v1-8k"},
	{"qwen", "通义", "https://dashscope.aliyuncs.com/compatible-mode", "qwen-plus"},
	{"custom", "自定义", "", ""},
}

// matchAIPreset 同 Tauri matchPreset；原生版旧默认值带 /v1，也认作同一家。
func matchAIPreset(base string) string {
	b := strings.TrimSuffix(strings.TrimRight(strings.TrimSpace(base), "/"), "/v1")
	for _, p := range aiPresets {
		if p.id != "custom" && p.base == b {
			return p.id
		}
	}
	return "custom"
}

type aiUI struct {
	models             []string
	fetching, testing  bool
	deleting           bool
	keyKnown, keySaved bool   // 钥匙串里有没有密钥（queryAIKey）
	custom             bool   // 点了「自定义」：地址还是某一家的，也按自定义显示
	newLabel, newInstr string // 自定义动作的新增草稿
}

var ( // 测试替换
	aiListModels = ai.ListModels
	aiTest       = ai.Test
	aiDeleteKey  = removeAIKey
	aiSaveKey    = saveAIKey
)

func (a *app) aiDraftConfig() ai.Config {
	cfg := ai.Config{Endpoint: strings.TrimSpace(a.setAIEnd), Model: strings.TrimSpace(a.setAIModel)}
	a.putAIKey(&cfg)
	return cfg
}

// aiProvider：设置里选中的是哪一家。
func (a *app) aiProvider() string {
	if a.aiUI.custom {
		return "custom"
	}
	return matchAIPreset(a.setAIEnd)
}

// pickAIProvider：地址和模型一起换成那一家的；离开的那家记住模型，手填的地址也记住。再点一次选中的不动。
func (a *app) pickAIProvider(id string) {
	from := a.aiProvider()
	if id == from {
		return
	}
	a.patchSettings(func(s *store.Settings) {
		s.AIModels = maps.Clone(s.AIModels)
		if s.AIModels == nil {
			s.AIModels = map[string]string{}
		}
		s.AIModels[from] = strings.TrimSpace(a.setAIModel)
		if from == "custom" && matchAIPreset(a.setAIEnd) == "custom" {
			s.AICustomURL = strings.TrimSpace(a.setAIEnd)
		}
	})
	st := a.store.Settings()
	a.aiUI.custom, a.aiUI.models = id == "custom", nil
	if id == "custom" {
		if st.AICustomURL != "" { // 没填过就留着现在的地址，在它上面改
			a.setAIEnd, a.setAIModel = st.AICustomURL, st.AIModels[id]
		}
		return
	}
	for _, p := range aiPresets {
		if p.id == id {
			a.setAIEnd, a.setAIModel = p.base, cmpOr(st.AIModels[id], p.model)
		}
	}
}

// keepAIKey：存进钥匙串，并记下它属于现在这个地址。先清掉旧归属：中途失败也不会把新密钥当成旧服务的。
func (a *app) keepAIKey(key string) error {
	host := store.AIHost(a.setAIEnd)
	if host == "" {
		return ai.ErrBadEndpoint
	}
	st := a.store.Settings()
	prev := st.AIKeyHost
	st.AIKeyHost = ""
	if err := a.store.SetSettings(st); err != nil {
		return err
	}
	err := aiSaveKey(key)
	if err != nil {
		host = prev
	}
	a.patchSettings(func(s *store.Settings) { s.AIKeyHost = host })
	return err
}

// queryAIKey：钥匙串里有没有 AI 密钥。首次读约 20ms（正式版还要启动辅助程序），而设置窗每帧都构建所有页，
// 所以不在绘制时读：打开设置窗、保存或删除密钥后放后台查，界面只读结果。
func (a *app) queryAIKey() {
	calAsync(func() {
		saved := aiKey() != ""
		a.onMain(func() {
			if !a.aiUI.keyKnown || saved != a.aiUI.keySaved {
				a.aiUI.keyKnown, a.aiUI.keySaved = true, saved
				a.redrawSettings()
			}
		})
	})
}

func (a *app) aiSettingsRows(c *ui.Context, k tokens, s settingsTokens, st store.Settings, changed *bool) []setRow {
	configured := a.aiUI.keySaved
	local := ai.Config{Endpoint: a.setAIEnd}.Local()
	keyHint := tr("未配置")
	switch {
	case !a.aiUI.keyKnown:
		keyHint = tr("检查中…")
	case configured:
		keyHint = tr("已配置")
	case local: // 本机网关多数不验密钥：不填也能用
		keyHint = tr("本机地址可不填；网关要求密钥时再保存")
	}
	preset, host := a.aiProvider(), store.AIHost(a.setAIEnd)
	foreign := configured && host != st.AIKeyHost
	if foreign {
		keyHint = fmt.Sprintf(trAs("现有密钥属于 %s，不会发给这里", "The saved key is for %s and won't be sent here"), st.AIKeyHost)
		if st.AIKeyHost == "" {
			keyHint = trAs("现有密钥没记是哪家的，不会发给这里", "The saved key's service is unknown, so it won't be sent here")
		}
	}
	modelHint := ""
	if n := len(a.aiUI.models); n > 0 {
		modelHint = trn("已获取 %d 个模型", n)
	}
	return []setRow{
		{title: tr("AI 智能"), control: func() {
			on := st.AIOn()
			if toggle(c, s, &on) {
				cur := a.store.Settings()
				cur.AIEnabled = &on
				_ = a.store.SetSettings(cur)
			}
		}},
		{title: tr("提供商（OpenAI 兼容）"), hint: tr("只在你用 AI 时，才把文字发给所选服务"), below: func() {
			ui.Row(c).Wrap().Gap(6).Children(func() {
				for _, p := range aiPresets {
					chip := ui.Row(c).Height(22).Padding(0, 10).Radius(11).AlignItems(ui.Center).Key("aip-" + p.id).Role(ui.RoleButton).Label(tr(p.label))
					fg := k.muted
					if preset == p.id {
						chip.Background(s.primary.Alpha(0.1)).Border(1, s.cardBorder)
						fg = k.fg
					} else {
						chip.Border(1, s.cardBorder)
					}
					chip.Children(func() { text(c, tr(p.label), 11, 16, 500, fg) })
					if chip.Clicked() {
						a.pickAIProvider(p.id)
						*changed = true
					}
				}
			})
		}},
		{title: "Base URL", hint: tr("远程地址要用 HTTPS"), control: func() {
			if textField(c, k, s, &a.setAIEnd, 280, "https://…", false) {
				*changed = true
			}
		}},
		{title: "API Key", hint: keyHint, control: func() {
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				ph := tr("输入新密钥")
				if configured {
					ph = tr("输入新密钥以覆盖")
				}
				if foreign {
					ph = fmt.Sprintf(trAs("输入 %s 的密钥", "Enter the %s key"), aiName(preset, host))
				}
				textField(c, k, s, &a.setAIKey, 180, ph, true)
				label := "保存"
				if configured {
					label = "覆盖"
				}
				if button(c, s, label) {
					switch key := strings.TrimSpace(a.setAIKey); {
					case key == "" && local:
						a.showHUD("info", tr("本机地址不填密钥也能用，可直接测试连接"))
					case key == "":
						a.showHUD("info", tr("先在左边输入密钥"))
					default:
						if err := a.keepAIKey(key); err != nil {
							a.showHUD("warn", tr("保存失败：")+errText(err))
						} else {
							a.setAIKey = ""
							a.queryAIKey()
							a.showHUD("ok", tr("已存入钥匙串"))
						}
					}
				}
				if configured {
					label := "删除"
					if a.aiUI.deleting {
						label = "删除中…"
					}
					if button(c, s, label) && !a.aiUI.deleting {
						a.confirmDeleteAIKey()
					}
				}
			})
		}},
		{title: tr("模型名"), hint: modelHint, control: func() {
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				if len(a.aiUI.models) > 0 {
					cur := cmpOr(strings.TrimSpace(a.setAIModel), tr("选择模型…"))
					settingsSelect(c, k, s, cur, func(m *ui.Menu) {
						for _, id := range a.aiUI.models {
							if m.Item(id).Radio(id == a.setAIModel).Chosen() {
								a.setAIModel = id
								*changed = true
							}
						}
						m.Separator()
						if m.Item(tr("手动输入…")).Chosen() {
							a.aiUI.models = nil
						}
					})
				} else if textField(c, k, s, &a.setAIModel, 180, tr("模型 ID"), false) {
					*changed = true
				}
				label := "获取列表"
				switch {
				case a.aiUI.fetching:
					label = "获取中…"
				case len(a.aiUI.models) > 0:
					label = "刷新"
				}
				if button(c, s, label) && !a.aiUI.fetching {
					a.fetchAIModels()
				}
			})
		}},
		{title: tr("连接测试"), hint: tr("不用先启用"), control: func() {
			label := "测试连接"
			if a.aiUI.testing {
				label = "测试中…"
			}
			if button(c, s, label) && !a.aiUI.testing {
				a.testAIConnection()
			}
		}},
		{title: tr("右键笔记 → AI"), hint: tr("润色、精简、翻译、写成提示词")},
		{title: tr("自定义动作"), hint: tr("出现在右键 AI 菜单里"), below: func() { a.aiActionEditor(c, k, s) }},
	}
}

const aiActionMax = 12

// addAIAction：新增自定义动作；返回问题说明（空 = 成功）。
func (a *app) addAIAction(label, instr string) string {
	label, instr = strings.TrimSpace(label), strings.TrimSpace(instr)
	st := a.store.Settings()
	switch {
	case label == "" || instr == "":
		return "名称和指令都要填"
	case len([]rune(label)) > 12:
		return "名称最多 12 个字"
	case len([]rune(instr)) > 400:
		return "指令最多 400 个字"
	case len(st.AIActions) >= aiActionMax:
		return "最多 12 个自定义动作"
	}
	for _, x := range a.allAIActions() {
		if x.label == label {
			return "已有同名动作"
		}
	}
	st.AIActions = append(st.AIActions, store.AIAction{ID: fmt.Sprintf("act-%d", a.now().UnixNano()), Label: label, Instruction: instr})
	_ = a.store.SetSettings(st)
	return ""
}

func (a *app) removeAIAction(id string) {
	st := a.store.Settings()
	prev := slices.Clone(st.AIActions)
	st.AIActions = slices.DeleteFunc(slices.Clone(st.AIActions), func(x store.AIAction) bool { return x.ID == id })
	_ = a.store.SetSettings(st)
	a.showHUDUndo("ok", tr("已删除自定义动作"), func() { a.patchSettings(func(x *store.Settings) { x.AIActions = prev }) })
}

// aiActionEditor：已有动作列表（悬停出删除）+ 一行新增表单。
func (a *app) aiActionEditor(c *ui.Context, k tokens, s settingsTokens) {
	u := &a.aiUI
	ui.Column(c).Gap(6).Margin(6, 0, 0, 0).Key("ai-actions").Children(func() {
		for _, x := range a.store.Settings().AIActions {
			row := ui.Row(c).Gap(8).Padding(4, 4, 4, 8).Radius(rr(6)).Background(k.track).AlignItems(ui.Center).Key("aia-" + x.ID)
			hov := row.Hovered()
			row.Children(func() {
				text(c, x.Label, 12, 17, 500, k.fg).SingleLine().Shrink(0).MaxWidth(140)
				tipOf(c, text(c, x.Instruction, 11, 16, 400, k.muted).SingleLine().Grow(1).Basis(0), x.Instruction)
				if ghostIconButton(c, k, "aia-rm-"+x.ID, "trash-2", tr("删除")+" "+x.Label, 22, 13, true, hov).Clicked() {
					a.removeAIAction(x.ID)
				}
			})
		}
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			textField(c, k, s, &u.newLabel, 120, tr("名称，如「改成邮件」"), false)
			ui.Row(c).Grow(1).Basis(0).Height(32).Padding(0, 8).Radius(rr(10)).Background(s.input).Border(1, s.inputBorder).AlignItems(ui.Center).Children(func() {
				ui.TextInputBase(c, &u.newInstr).Grow(1).Font(fontSans).FontSize(12).FixedLineHeight(17).TextColor(k.fg).PlaceholderColor(k.muted).
					Placeholder(tr("指令，如「把下面的文字改写成礼貌的工作邮件」")).Label(tr("自定义动作的指令"))
			})
			if button(c, s, "添加") {
				if issue := a.addAIAction(u.newLabel, u.newInstr); issue != "" {
					a.showHUD("warn", tr(issue))
				} else {
					u.newLabel, u.newInstr = "", ""
				}
			}
		})
	})
}

// requireAIKey：远程服务要先存密钥；本机地址没存也放行（ai.Config.Local）。
func (a *app) requireAIKey(cfg ai.Config) bool {
	switch {
	case cfg.Key != "" || cfg.Local():
		return true
	case cfg.OtherKey:
		a.showHUD("info", trAs("先填这个服务的密钥", "Enter this service's key first"))
	default:
		a.showHUD("info", tr("请先填写 AI 密钥"))
	}
	return false
}

// aiName：提供商的名字，自定义的用主机名。
func aiName(preset, host string) string {
	for _, p := range aiPresets {
		if p.id == preset && p.base != "" {
			return tr(p.label)
		}
	}
	return cmpOr(host, tr("自定义"))
}

func (a *app) fetchAIModels() {
	cfg := a.aiDraftConfig()
	if !a.requireAIKey(cfg) {
		return
	}
	a.aiUI.fetching = true
	go func() {
		ids, err := aiListModels(context.Background(), cfg)
		a.panelUpdate(func() {
			a.aiUI.fetching = false
			if err != nil {
				a.showHUD("warn", fmt.Sprintf(tr("获取失败：%s"), truncateRunes(errText(err), 80)))
				return
			}
			a.aiUI.models = ids
			a.showHUD("ok", trn("获取到 %d 个模型", len(ids)))
		})
	}()
}

func (a *app) testAIConnection() {
	cfg := a.aiDraftConfig()
	if !a.requireAIKey(cfg) {
		return
	}
	a.aiUI.testing = true
	go func() {
		err := aiTest(context.Background(), cfg)
		a.panelUpdate(func() {
			a.aiUI.testing = false
			if err != nil {
				a.showHUD("warn", fmt.Sprintf(tr("连接失败：%s"), truncateRunes(errText(err), 120)))
				return
			}
			a.showHUD("ok", tr("AI 连接成功"))
		})
	}()
}

// confirmDeleteAIKey：删前确认（同 Tauri removeKey 的 ask 对话框）；Dialog.Message 阻塞，放后台。
func (a *app) confirmDeleteAIKey() {
	go func() {
		if !confirmAsk(confirmSpec{icon: "key-round", danger: true, title: tr("删除 AI 密钥？"),
			body:  tr("删除后 AI 功能会停止，且 Toskr 无法恢复原密钥。"),
			facts: []confirmFact{{label: tr("位置"), value: tr("macOS 钥匙串")}}, ok: tr("从钥匙串删除")}) {
			return
		}
		a.panelUpdate(func() { a.deleteAIKey() })
	}()
}

func (a *app) deleteAIKey() {
	a.aiUI.deleting = true
	err := aiDeleteKey()
	a.aiUI.deleting = false
	a.queryAIKey()
	if err != nil {
		a.showHUD("warn", tr("AI 密钥删除失败；原密钥仍保留"))
		return
	}
	a.setAIKey = ""
	a.aiUI.models = nil
	a.showHUD("ok", tr("AI 密钥已删除"))
}

func init() {
	for k, v := range map[string]string{
		"本机地址可不填；网关要求密钥时再保存":  "Optional for local URLs; save one if your gateway asks for it",
		"本机地址不填密钥也能用，可直接测试连接": "Local URLs work without a key; just test the connection",
		"先在左边输入密钥":            "Enter a key on the left first",
	} {
		if _, ok := en[k]; !ok {
			en[k] = v
		}
	}
}
