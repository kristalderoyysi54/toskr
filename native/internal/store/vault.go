package store

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"unicode"
)

// 存进笔记库：把笔记写成用户自己文件夹（Obsidian 等）里的普通文件，一张卡一个 .md，图片放旁边。
// 只写新文件：同名加序号，已有的不动，写出去之后也不再管它。写的是明文，要不要先问由界面决定。

var vaultWrite = func(path string, data []byte) error { // 测试替换
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	return errors.Join(err, f.Close())
}

// SaveToVault 返回写好的 .md（与 notes 同序）和图片张数。先把图都取出来，取不到就一个文件也不写；写到一半出错，撤掉这次写的。
func (s *Store) SaveToVault(dir string, notes []Note) (paths []string, images int, err error) {
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		return nil, 0, errors.New("笔记库的文件夹不在了")
	}
	raw := map[string][]byte{}
	for _, n := range notes {
		if n.Section == SectionClipboard || n.Kind == "secret" {
			return nil, 0, ErrExportClipboard
		}
		for _, f := range ImageBlocks(vaultBlocks(n)) {
			if raw[f] != nil {
				continue
			}
			if raw[f], err = s.LoadImage(f); err != nil {
				return nil, 0, errors.New("有一张图读不出来")
			}
		}
	}
	var wrote []string
	defer func() {
		if err != nil {
			for _, p := range wrote {
				_ = os.Remove(p)
			}
		}
	}()
	put := func(name string, data []byte) error {
		p := filepath.Join(dir, name)
		if err := vaultWrite(p, data); err != nil {
			switch {
			case errors.Is(err, os.ErrPermission), errors.Is(err, syscall.EROFS):
				return errors.New("没有写这个文件夹的权限")
			case errors.Is(err, syscall.ENOSPC):
				return errors.New("磁盘满了")
			}
			return err
		}
		wrote = append(wrote, p)
		return nil
	}
	for _, n := range notes {
		files := ImageBlocks(vaultBlocks(n))
		stem, names := vaultFree(dir, vaultName(n), files)
		for _, f := range files {
			if err = put(names[f], raw[f]); err != nil {
				return nil, 0, err
			}
		}
		if err = put(stem+".md", []byte(vaultText(n, names, stem))); err != nil {
			return nil, 0, err
		}
		paths, images = append(paths, filepath.Join(dir, stem+".md")), images+len(files)
	}
	return paths, images, nil
}

// vaultBlocks：全部图（含附件），加上不是占位标题的说明文字。
func vaultBlocks(n Note) []ContentBlock {
	bs := n.ContentBlocks()
	if len(n.Blocks) == 0 && n.Kind == "image" && strings.TrimSpace(n.Text) != "" && !IsImagePlaceholder(n.Text) {
		bs = append(slices.Clone(bs), ContentBlock{Type: "text", Text: n.Text})
	}
	return bs
}

// vaultFree：给这张卡找一个 .md 和各张图都没被占用的名字。
func vaultFree(dir, base string, files []string) (stem string, names map[string]string) {
	taken := func(name string) bool { _, err := os.Lstat(filepath.Join(dir, name)); return err == nil }
	for k := 1; ; k++ {
		if stem = base; k > 1 {
			stem += " " + strconv.Itoa(k)
		}
		names = map[string]string{}
		busy := taken(stem + ".md")
		for i, f := range files {
			names[f] = stem + filepath.Ext(f)
			if len(files) > 1 {
				names[f] = stem + "-" + strconv.Itoa(i+1) + filepath.Ext(f)
			}
			busy = busy || taken(names[f])
		}
		if !busy {
			return stem, names
		}
	}
}

// vaultTitle：卡片自己的标题，没有就用链接标题。
func vaultTitle(n Note) string { return strings.TrimSpace(cmp(n.Title, n.LinkTitle)) }

// vaultName：文件名取自标题，没有就取正文首行；去掉文件名和 Obsidian 链接里不能用的字符，最多 60 字。
func vaultName(n Note) string {
	first := ""
	for _, b := range vaultBlocks(n) {
		if first = strings.TrimSpace(b.Text); first != "" {
			first, _, _ = strings.Cut(first, "\n")
			break
		}
	}
	s := strings.Join(strings.FieldsFunc(cmp(vaultTitle(n), first), func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsControl(r) || strings.ContainsRune(`/\:*?"<>|#^[]`, r)
	}), " ")
	s = strings.TrimSpace(strings.TrimLeft(s, " .-"))
	if r := []rune(s); len(r) > 60 {
		s = string(r[:60])
	}
	if s = strings.TrimRight(s, " ."); s != "" {
		return s
	}
	kind := "笔记"
	if n.Kind == "image" {
		if kind, _, _ = strings.Cut(n.Text, " "); !IsImagePlaceholder(n.Text) {
			kind = "图片"
		}
	}
	return kind + " " + n.CreatedAt.Local().Format("2006-01-02 15.04")
}

// vaultText：开头几行是 Obsidian 认的属性（时间、来源、标签），下面是正文。代码卡加围栏，其余原样。
func vaultText(n Note, names map[string]string, stem string) string {
	var b strings.Builder
	b.WriteString("---\n")
	line := func(key, v string) {
		if v != "" {
			b.WriteString(key + ": " + strconv.Quote(v) + "\n")
		}
	}
	if t := vaultTitle(n); t != "" && !strings.HasPrefix(stem, t) { // 名字里去掉过字符或截短过
		line("title", t)
	}
	b.WriteString("created: " + n.CreatedAt.Local().Format("2006-01-02T15:04:05") + "\n")
	line("source", n.SourceApp)
	line("url", cmp(n.URL, n.SourceURL))
	if len(n.Tags) > 0 {
		b.WriteString("tags:\n")
		for _, t := range n.Tags { // Obsidian 的标签不能有空格
			b.WriteString("  - " + strconv.Quote(strings.Join(strings.Fields(t), "-")) + "\n")
		}
	}
	b.WriteString("---\n")
	pics := 0
	for _, x := range vaultBlocks(n) {
		if x.Type != "image" {
			t := strings.Trim(strings.ReplaceAll(x.Text, "\r\n", "\n"), "\n")
			if t != "" && n.CodeLang != "" {
				t = literalBlock(t, n.CodeLang)
			}
			if t != "" {
				b.WriteString("\n" + t + "\n")
			}
			continue
		}
		pics++
		alt := exportInline(cmp(x.Alt, n.ImageAlts[x.File]))
		b.WriteString("\n![" + cmp(alt, fmt.Sprintf("图片 %d", pics)) + "](" + url.PathEscape(names[x.File]) + ")\n")
	}
	return b.String()
}
