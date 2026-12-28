package store

import (
	"bytes"
	"encoding/json"
	"testing"
)

const mixedNote = "## 怎么跑\n\n存成 main.go：\n\n```go\npackage main\n\nfunc main() {\n\tprintln(\"hi\")\n}\n```\n\n然后运行。"

// 以前夹着代码块的说明存成了代码：读盘时改回文字，最近删除里的也改；真的代码、用户存成代码的不动。
func TestMixedNotesReadAsText(t *testing.T) {
	code := "package main\n\nfunc main() {\n}"
	raw, _ := json.Marshal(map[string]any{"version": SchemaVersion, "notes": []Note{
		{ID: "mixed", Text: mixedNote, CodeLang: "go"}, {ID: "code", Text: code, CodeLang: "go"}, {ID: "kind", Text: mixedNote, Kind: "code", CodeLang: "go"},
	}, "trash": []Note{{ID: "gone", Text: mixedNote, CodeLang: "go"}}})
	var sn snapshot
	if err := json.Unmarshal(raw, &sn); err != nil {
		t.Fatal(err)
	}
	if sn.Notes[0].CodeLang != "" || sn.Trash[0].CodeLang != "" {
		t.Fatalf("夹着代码块的说明应改回文字：%q %q", sn.Notes[0].CodeLang, sn.Trash[0].CodeLang)
	}
	if sn.Notes[1].CodeLang != "go" || sn.Notes[2].CodeLang != "go" {
		t.Fatalf("代码不动：%q %q", sn.Notes[1].CodeLang, sn.Notes[2].CodeLang)
	}
}

func TestMixedNoteAddedAsText(t *testing.T) {
	s, err := OpenDir(t.TempDir(), bytes.Repeat([]byte{7}, 32))
	if err != nil {
		t.Fatal(err)
	}
	n, _, err := s.Add(Note{Section: SectionInbox, Text: mixedNote})
	if err != nil || n.CodeLang != "" {
		t.Fatalf("收进来就该是文字：%q %v", n.CodeLang, err)
	}
}
