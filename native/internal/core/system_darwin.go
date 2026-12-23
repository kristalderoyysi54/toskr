//go:build darwin

package core

import (
	"os"
	"time"

	"github.com/toskr/native/internal/macos"
)

// Mac 是真实系统实现。
type Mac struct{}

func (Mac) Frontmost() (macos.FrontApp, bool)            { return macos.Frontmost() }
func (Mac) SelectedText() (macos.Selection, string)      { return macos.SelectedText() }
func (Mac) ChangeCount() int                             { return macos.ChangeCount() }
func (Mac) Types() []string                              { return macos.Types() }
func (Mac) ReadSourceURL() string                        { return macos.ReadSourceURL() }
func (Mac) FilePaths() []string                          { return macos.FilePaths() }
func (Mac) WindowDocument(pid int32) (string, string)    { return macos.FocusedWindowDocument(pid) }
func (Mac) ReadString() (string, string)                 { return macos.ReadString() }
func (Mac) Snapshot() []macos.Item                       { return macos.Snapshot() }
func (Mac) Write(items []macos.Item, transient bool) int { return macos.Write(items, transient) }
func (Mac) PostKey(k uint16, f uint64)                   { macos.PostKey(k, f) }
func (Mac) Activate(pid int32) bool                      { return macos.Activate(pid) }
func (Mac) Sleep(d time.Duration)                        { time.Sleep(d) }
func (Mac) SelfPID() int32                               { return int32(os.Getpid()) }

func (Mac) ProcessStartMs(pid int32) int64 { return macos.ProcessStartMs(pid) }
func (Mac) FocusedValue() (string, bool)   { return macos.FocusedValue() }

func (Mac) WritePaste(items []macos.Item) (int, bool) { return macos.WriteChecked(items, true) }

func (Mac) pasteTarget(app macos.FrontApp, window uint32) pasteTarget {
	if window == 0 && app.BundleID != macos.ClaudeDesktop {
		return nil
	}
	return macos.NewPasteTarget(app, window)
}
