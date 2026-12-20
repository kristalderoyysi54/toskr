//go:build race

package main

import "testing"

// skipUnderRace：按真实时间断言的用例不在竞态检测下跑（画一帧慢上百倍，必然超时）；平时的全量照跑。
func skipUnderRace(t *testing.T) { t.Skip("按真实时间断言，竞态检测下不跑") }
