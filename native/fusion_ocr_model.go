package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/toskr/native/internal/diag"
	"github.com/toskr/native/internal/macos"
)

// PaddlePaddle 的 PP-OCRv6 Small，OhMyShot 的 Core ML 转换（Apache-2.0）。
// 仅取横排识别所需的数据和许可。版本、文件名和摘要一起锁定，不下载可执行代码。
const ppModelURL = "https://huggingface.co/MoraxCheng/ohmyshot-ppocrv6-small-coreml/resolve/787b19abc12b19a2b3faa3258777a330036ef222/"
const ppFolder = "PP-OCRv6-Small-787b19ab"

type ppFile struct {
	name string
	size int64
	sha  string
}

var ppFiles = []ppFile{
	{"LICENSE.txt", 13152, "c8e0ae636676938d6f308effebe902feec5c6c98db2a306e759f779e2500b0d2"},
	{"characters.txt", 74947, "b5f2bfe2bdd9448429e3e82b51c789775d9b42f2403d082b00662eb77e401c5d"},
	{"head.bin", 4527820, "2e46ec25a70df159e08416387a955e29cf6417fe30430432d8fcc749363c70b0"},
	{"rec.mlpackage/Manifest.json", 617, "7f9aac7a4737bead51fc016ebc1cceb14a694a44e64a7bac8ef0edc3dbfab11e"},
	{"rec.mlpackage/Data/com.apple.CoreML/model.mlmodel", 125026, "2cfe1669a442be5359e1c9b6c4b6241791725fb2254d1c19d0522d257c1fc386"},
	{"rec.mlpackage/Data/com.apple.CoreML/weights/weight.bin", 6015024, "e77f341e2272fb38cfc10e47e11983a457d7a1482a8f642a82247c4c8b552ba0"},
}

var errPPData = errors.New("模型文件校验失败")

func checkPPFile(dir string, f ppFile) error {
	p := filepath.Join(dir, f.name)
	info, err := os.Lstat(p)
	if err != nil || !info.Mode().IsRegular() || info.Size() != f.size {
		return errPPData
	}
	data, err := os.ReadFile(p)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != f.sha {
		return errPPData
	}
	return nil
}

// 下载到同一目录下的临时文件夹，全部通过校验后才可见。中断不留下可加载的半包。
func installPP(ctx context.Context, dir, base string, files []ppFile, progress func(int)) error {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(dir, ".download-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	var total, done int64
	for _, f := range files {
		total += f.size
	}
	last := 0
	client := http.Client{Timeout: 3 * time.Minute}
	for _, f := range files {
		path := filepath.Join(tmp, f.name)
		if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+f.name, nil)
		if err != nil {
			return err
		}
		res, err := client.Do(req)
		if err != nil {
			return err
		}
		if res.StatusCode != http.StatusOK {
			res.Body.Close()
			return fmt.Errorf("HTTP %d", res.StatusCode)
		}
		buf := make([]byte, f.size+1)
		n := 0
		for n < len(buf) {
			var read int
			read, err = io.ReadFull(res.Body, buf[n:min(n+128*1024, len(buf))])
			n += read
			if pct := min(99, int(100*(done+int64(n))/total)); pct > last {
				progress(pct)
				last = pct
			}
			if err != nil {
				break
			}
		}
		res.Body.Close()
		if err != nil && err != io.ErrUnexpectedEOF && err != io.EOF {
			return err
		}
		if int64(n) != f.size || fmt.Sprintf("%x", sha256.Sum256(buf[:n])) != f.sha {
			return errPPData
		}
		if err = os.WriteFile(path, buf[:n], 0600); err != nil {
			return err
		}
		done += int64(n)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.Rename(tmp, filepath.Join(dir, ppFolder)); err != nil {
		return err
	}
	progress(100)
	return nil
}

type fusionOCRPrefs struct {
	Enabled   bool
	Threshold int
}

type fusionOCRModel struct {
	fusionOCRPrefs
	dir                string
	installed, confirm bool
	jump               bool // 从框选区域跳过来：设置页滚到这一行
	reader             *macos.PPReader
	cancel             context.CancelFunc
	percent            int
	problem            string
}

func (m *fusionOCRModel) config() macos.FusionOCRConfig {
	if !m.Enabled {
		return macos.FusionOCRConfig{}
	}
	return macos.FusionOCRConfig{Reader: m.reader, Threshold: float64(m.Threshold) / 100}
}

func (a *app) initLocalOCR() {
	m := &a.localOCR
	m.dir = filepath.Join(defaultDir(), "ocr")
	raw, _ := os.ReadFile(filepath.Join(m.dir, "settings.json"))
	if json.Unmarshal(raw, &m.fusionOCRPrefs) != nil {
		m.fusionOCRPrefs = fusionOCRPrefs{}
	}
	if m.Threshold != 80 && m.Threshold != 90 && m.Threshold != 95 {
		m.Threshold = 80
	}
	info, err := os.Lstat(filepath.Join(m.dir, ppFolder))
	m.installed = err == nil && info.IsDir()
	if !m.installed {
		m.Enabled = false
	}
	if m.Enabled {
		a.loadLocalOCR(false)
	}
}

func (a *app) saveLocalOCR(p fusionOCRPrefs) bool {
	m := &a.localOCR
	path := filepath.Join(m.dir, "settings.json")
	data, _ := json.Marshal(p)
	if os.WriteFile(path+".tmp", data, 0600) != nil || os.Rename(path+".tmp", path) != nil {
		a.showHUD("warn", trAs("文字识别设置保存失败", "Couldn't save text recognition settings"))
		return false
	}
	m.fusionOCRPrefs = p
	m.confirm = false
	if !p.Enabled {
		m.reader = nil
	}
	a.resetLocalOCR()
	return true
}

// 不让旧引擎的异步结果、静止摘要、断行或匹配状态影响新设置。
func (a *app) resetLocalOCR() {
	if f := a.fuse; f != nil {
		t := &f.tools
		t.revision.Add(1)
		t.next = time.Time{}
		for _, r := range t.runs {
			if r.rule.Area.W > 0 && r.ocr {
				r.screen = macos.FusionOCRState{}
				r.primed, r.prior, r.pending = false, nil, nil
			}
		}
		if t.sample != nil {
			t.stopSample()
			t.startSample(f.cur)
		}
		a.fuseToolsRepaint()
	}
	a.invalidateAll()
}

func (a *app) loadLocalOCR(download bool) {
	m := &a.localOCR
	if m.cancel != nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	m.cancel, m.problem, m.confirm = cancel, "", false
	dir := m.dir
	m.percent = 0
	if !download {
		m.percent = 100
	}
	go func() {
		var err error
		if download {
			err = installPP(ctx, dir, ppModelURL, ppFiles, func(pct int) { a.onMain(func() { m.percent = pct; a.invalidateAll() }) })
		}
		pack := filepath.Join(dir, ppFolder)
		installed := err == nil
		if installed {
			for _, file := range ppFiles {
				if err = checkPPFile(pack, file); err != nil {
					break
				}
			}
		}
		var reader *macos.PPReader
		if err == nil && ctx.Err() == nil {
			reader, err = macos.OpenPPReader(pack)
		}
		a.onMain(func() {
			defer cancel()
			m.cancel = nil
			m.installed = installed
			a.invalidateAll()
			if ctx.Err() != nil {
				return
			}
			if err != nil {
				m.Enabled = false
				m.problem = trAs("下载失败，请检查网络或磁盘空间", "Download failed. Check network and disk space.")
				if err == errPPData {
					m.problem = trAs("下载校验失败，请重新下载", "Verification failed. Download again.")
					if installed {
						m.problem = trAs("文件损坏，请在高级中移除后重新下载", "Damaged model. Remove it under Advanced and download again.")
					}
				}
				if installed && err != errPPData {
					m.problem = trAs("识别模型不可用，已改用系统识别", "Recognition model unavailable. Using system recognition.")
				}
				diag.Push("融合 OCR: %s", m.problem)
				a.showHUD("warn", m.problem)
				return
			}
			m.reader = reader
			diag.Push("融合 OCR: PP-OCRv6 Small 已加载，Core ML，阈值 %d%%", m.Threshold)
			if m.Enabled {
				a.resetLocalOCR()
				return
			}
			p := m.fusionOCRPrefs
			p.Enabled = true
			if a.saveLocalOCR(p) {
				a.showHUD("ok", trAs("已启用离线文字识别", "Offline text recognition on"))
			}
		})
	}()
}
