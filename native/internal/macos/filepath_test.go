package macos

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ebitengine/purego/objc"
)

// 访达给的是「file:///.file/id=…」引用：要换算成真实路径。
func TestFilePathResolvesReferenceURL(t *testing.T) {
	load()
	p := filepath.Join(t.TempDir(), "合同 1.pdf")
	if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	var ref, plain string
	withPool(func() {
		u := class("NSURL").Send(sel("fileURLWithPath:"), nsString(p))
		plain = goString(uintptr(u.Send(sel("absoluteString"))))
		r := objc.Send[objc.ID](u, sel("fileReferenceURL"))
		ref = goString(uintptr(r.Send(sel("absoluteString"))))
	})
	want, _ := filepath.EvalSymlinks(p)
	for _, s := range []string{plain, ref} {
		got, _ := filepath.EvalSymlinks(FilePath(s))
		if got != want {
			t.Fatalf("%s → %q，应是 %q", s, got, want)
		}
	}
	if FilePath("https://a.b/c") != "" {
		t.Fatal("网页地址不是文件")
	}
}
