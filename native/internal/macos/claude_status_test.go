//go:build darwin

package macos

import "testing"

func TestClaudeTaskCount(t *testing.T) {
	for _, tc := range []struct {
		label   string
		heading bool
		want    int
	}{
		{"运行中 2", true, 2},
		{"运行中\u00a01", true, 1},
		{"Running 12", true, 12},
		{"2 个后台命令正在运行", false, 2},
		{"1 個背景指令正在執行", false, 1},
		{"1 background command is running", false, 1},
		{"2 background commands running", false, 2},
		{"运行中 2", false, 0},
		{"已完成 134 · 4 个失败", true, 0},
		{"已运行 2 个命令，已完成 1 个后台命令", false, 0},
		{"0 个后台命令正在运行", false, 0},
		{"还有 2 个后台命令正在运行", false, 0},
		{"2 个后台命令正在运行，稍后结束", false, 0},
		{"后台任务", true, 0},
		{"运行中 -1", true, 0},
		{"Running 3 tests", true, 0},
	} {
		if got := claudeTaskCount(tc.label, tc.heading); got != tc.want {
			t.Errorf("%q heading=%t got %d want %d", tc.label, tc.heading, got, tc.want)
		}
	}
}
