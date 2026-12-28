// 生成 native/internal/store/pinyin.txt：拼音搜索用的读音表（每行「读音,读音<TAB>这组读音的字」，不带声调）。
// 读音取自 go-pinyin（MIT）。只在升级它时重跑：go -C script/gen-pinyin run . > /tmp/pinyin.txt && mv /tmp/pinyin.txt native/internal/store/pinyin.txt
package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/mozillazg/go-pinyin"
)

const notice = `# 汉字读音表，由 script/gen-pinyin 从 go-pinyin v0.21.0 生成；匹配规则（pinyin.go）改写自 Quiet 的 spell.rs。
# The MIT License (MIT)
#
# Copyright (c) 2016 mozillazg（github.com/mozillazg/go-pinyin）
# Copyright (c) 2026 s1dashu（github.com/s1dashu/quiet-md）
#
# Permission is hereby granted, free of charge, to any person obtaining a copy
# of this software and associated documentation files (the "Software"), to deal
# in the Software without restriction, including without limitation the rights
# to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
# copies of the Software, and to permit persons to whom the Software is
# furnished to do so, subject to the following conditions:
#
# The above copyright notice and this permission notice shall be included in all
# copies or substantial portions of the Software.
#
# THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
# IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
# FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
# AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
# LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
# OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
# SOFTWARE.
`

func main() {
	args := pinyin.NewArgs()
	args.Heteronym = true
	sets := map[string][]rune{}
	for r := rune(0x4E00); r <= 0x9FFF; r++ {
		var rs []string
		for _, s := range pinyin.SinglePinyin(r, args) {
			s = strings.TrimSpace(s)
			if s == "" || strings.Trim(s, "abcdefghijklmnopqrstuvwxyz") != "" {
				continue // 个别叹词的读音没有字母拼法（如「ê」）
			}
			rs = append(rs, s)
			if t := strings.Replace(s, "ve", "ue", 1); t != s { // 略：lve、lue 都有人打
				rs = append(rs, t)
			}
		}
		if len(rs) == 0 {
			continue
		}
		slices.Sort(rs)
		key := strings.Join(slices.Compact(rs), ",")
		sets[key] = append(sets[key], r)
	}
	fmt.Print(notice)
	for _, k := range slices.Sorted(maps.Keys(sets)) {
		fmt.Printf("%s\t%s\n", k, string(sets[k]))
	}
}
