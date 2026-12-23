package store

import (
	"slices"
	"strings"
)

// AliasEntity 同 Tauri AliasEntity：用户录入的原文 → 稳定占位符（创建时一次性分配，永不改变；删除不回收编号）。
type AliasEntity struct {
	ID           string   `json:"id"`
	Category     string   `json:"category"`
	OriginalText string   `json:"originalText"`
	Others       []string `json:"others,omitempty"`     // 其他叫法：换成同一个占位符，还原时写回 OriginalText
	IgnoreCase   bool     `json:"ignoreCase,omitempty"` // 英文不分大小写；以前建的词条是 false，替换范围不变
	Placeholder  string   `json:"placeholder"`
	CreatedAtMs  int64    `json:"createdAtMs"`
	UpdatedAtMs  int64    `json:"updatedAtMs"`
}

// Names：全部叫法，第一个是还原时写回的原文。
func (e AliasEntity) Names() []string {
	return append([]string{e.OriginalText}, e.Others...)
}

// Has：name 已经是这条的一种叫法。
func (e AliasEntity) Has(name string) bool {
	return slices.ContainsFunc(e.Names(), func(x string) bool {
		return x == name || e.IgnoreCase && ASCIILower(x) == ASCIILower(name)
	})
}

// ASCIILower 只折英文字母，字节位置不变（strings.ToLower 会改变个别字符的长度）。
func ASCIILower(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'A' && r <= 'Z' {
			return r + 'a' - 'A'
		}
		return r
	}, s)
}

// SplitAliasNames 把「其他叫法」输入框的文字拆成列表：顿号、逗号、分号、换行都算分隔。半角逗号不算（Acme, Inc.）。
func SplitAliasNames(s string) []string {
	var out []string
	for _, x := range strings.FieldsFunc(s, func(r rune) bool { return strings.ContainsRune("、，；;\n", r) }) {
		if x = strings.TrimSpace(x); x != "" && !slices.Contains(out, x) {
			out = append(out, x)
		}
	}
	return out
}

// AliasCategory：自定义化名类别（预置类别硬编码，不落设置）。
type AliasCategory struct {
	Code  string `json:"code"`
	Label string `json:"label"`
}
