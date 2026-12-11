package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/toskr/native/internal/diag"
)

// 冒充的辅助程序（能完成 hello 握手，但签名不是锁定的产物）必须被拒绝，且不发出请求。
func TestKeychainHelperRejectsImpostor(t *testing.T) {
	fake := filepath.Join(t.TempDir(), "fake-helper")
	if err := os.WriteFile(fake, []byte("#!/bin/sh\nprintf TSKKEY01\nexec cat >/dev/null\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	diag.Init(t.TempDir())
	_, _, err := helperRequest(fake, "load", nil)
	if err == nil || !strings.Contains(err.Error(), "身份校验失败") {
		t.Fatalf("冒充者应被身份校验拒绝，得 %v", err)
	}
	// 诊断日志写明是哪个文件、实际指纹（脚本没有签名）与锁定值
	raw, _ := os.ReadFile(diag.Path())
	if line := string(raw); !strings.Contains(line, "密钥辅助程序身份校验失败: fake-helper") ||
		!strings.Contains(line, "指纹 读不到") || !strings.Contains(line, nativeHelper.cdhash) {
		t.Fatalf("诊断日志应记下身份校验失败的细节，得 %q", line)
	}
}

// 读包内辅助程序的实际指纹：两种架构各对得上锁定值（仓库里的旧版辅助程序是 4K 页签的原样产物）。
func TestSignedCDHash(t *testing.T) {
	bin := filepath.Join("resources", "darwin", releaseHelper.file)
	if got := signedCDHash(bin, "arm64"); got != releaseHelper.cdhash {
		t.Fatalf("arm64 指纹 %s，应为 %s", got, releaseHelper.cdhash)
	}
	if got := signedCDHash(bin, "x86_64"); got != releaseHelper.cdhashX86 {
		t.Fatalf("x86_64 指纹 %s，应为 %s", got, releaseHelper.cdhashX86)
	}
}
