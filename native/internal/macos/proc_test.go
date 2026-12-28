//go:build darwin

package macos

import (
	"fmt"
	"os"
	"os/exec"
	"slices"
	"syscall"
	"testing"
)

// PhysFootprint：读得到本进程的实际占用（几 MB 到几百 MB 之间）。
func TestPhysFootprint(t *testing.T) {
	v := PhysFootprint(int32(os.Getpid()))
	if v < 1<<20 || v > 4<<30 {
		t.Fatalf("实占 %d 字节", v)
	}
}

// 进程表：查得到自己起的子进程和孙进程，个数有上限。
func TestProcTable(t *testing.T) {
	cmd := exec.Command("/bin/sh", "-c", "sleep 30 & echo $!; wait")
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill() })
	var grand int32
	if _, err := fmt.Fscan(out, &grand); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = syscall.Kill(int(grand), syscall.SIGKILL) })
	self, kid := int32(os.Getpid()), int32(cmd.Process.Pid)
	procs := ProcTable()
	if tree := procs.Tree(self, 512); tree[0] != self || !slices.Contains(tree, kid) || !slices.Contains(tree, grand) {
		t.Fatalf("自己 %d、子 %d、孙 %d 都应在 %v 里", self, kid, grand, tree)
	}
	if tree := procs.Tree(kid, 512); slices.Contains(tree, self) || !slices.Contains(tree, grand) {
		t.Fatalf("只往下数：%v", tree)
	}
	if tree := procs.Tree(1, 20); len(tree) != 20 {
		t.Fatalf("到上限就停：%d 个", len(tree))
	}
	if tree := procs.Tree(0, 1<<20); len(tree) > 1<<16 {
		t.Fatal("0 号进程的父进程是自己，不能绕圈")
	}
}
