// Package proptest 是属性测试的小工具：随机生成大量用例，断言某条性质恒成立。
// 每轮一个子测试、一个种子；失败时打印种子，PROPTEST_SEED=<种子> PROPTEST_N=1 重放。PROPTEST_N 调轮数（加大跑深度）。
package proptest

import (
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"testing"
	"time"
)

// Check 跑 n 轮 f，每轮给一个独立种子的随机源。
func Check(t *testing.T, n int, f func(t *testing.T, r *rand.Rand)) {
	t.Helper()
	seed := uint64(time.Now().UnixNano())
	if s, err := strconv.ParseUint(os.Getenv("PROPTEST_SEED"), 10, 64); err == nil {
		seed = s
	}
	if v, err := strconv.Atoi(os.Getenv("PROPTEST_N")); err == nil && v > 0 {
		n = v
	}
	for i := range n {
		s := seed + uint64(i)
		if !t.Run(fmt.Sprintf("#%d", i), func(t *testing.T) { f(t, rand.New(rand.NewPCG(s, s^0x9e3779b97f4a7c15))) }) {
			t.Fatalf("反例：PROPTEST_SEED=%d PROPTEST_N=1 go test -run '%s' 重放", s, t.Name())
		}
	}
}

// Str：从 set 里随机取 n 个字符。
func Str(r *rand.Rand, n int, set string) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = set[r.IntN(len(set))]
	}
	return string(b)
}

const (
	Alnum       = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
	UpperDigits = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	Lower       = "abcdefghijklmnopqrstuvwxyz"
)
