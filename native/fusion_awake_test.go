package main

import (
	"testing"
	"time"

	"github.com/toskr/native/internal/store"
)

func init() { keepAwake = func() func() { return func() {} } } // 测试里不动这台机器的睡眠

func TestFuseAwake(t *testing.T) {
	d := pingApp(t)
	held, took := 0, 0
	old := keepAwake
	keepAwake = func() func() { held++; took++; return func() { held-- } }
	defer func() { keepAwake = old }()
	want := func(what string, n int) {
		t.Helper()
		if held != n {
			t.Fatalf("%s：占着 %d 个，应是 %d", what, held, n)
		}
	}
	d.fuseTick()
	want("都没在跑", 0)
	d.hear("claude run 500 a")
	d.hear("claude run 600 c")
	fuseTicks(d.app, 5)
	want("有在跑的，只占一次", 1)
	d.hear("claude done 600 c")
	want("还有一个在跑", 1)
	d.hear("claude ask 500 a")
	want("等确认时没在干活", 0)
	d.hear("claude run 500 a")
	want("又跑起来", 1)
	d.patchSettings(func(s *store.Settings) { s.FuseAwakeOff = true })
	d.fuseTick()
	want("设置里关掉就放开", 0)
	d.patchSettings(func(s *store.Settings) { s.FuseAwakeOff = false })
	d.fuseTick()
	want("再打开", 1)
	d.wait(fuseStaleAfter + time.Minute)
	want("很久没动静的不一直占着", 0)
	d.hear("claude run 500 a")
	want("来了新动静", 1)
	d.fuseExit("测试")
	want("退出融合就放开", 0)
	if took != 4 {
		t.Fatalf("一共占过 %d 次", took)
	}
}
