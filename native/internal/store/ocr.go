package store

import "strings"

// ImageText：图片里识别出的文字（剪贴页 A2）。File 记识别时的图片，与 Note.ImageFile 不一致即作废（打码 / 换图之后）。
type ImageText struct {
	File  string     `json:"file"`
	Lines []TextLine `json:"lines,omitempty"`
}

// TextLine：一行识别文字与它在图里的位置（相对图片宽高的 0–1，原点左上）。
type TextLine struct {
	Text string  `json:"text"`
	X    float32 `json:"x"`
	Y    float32 `json:"y"`
	W    float32 `json:"w"`
	H    float32 `json:"h"`
}

// OCRLines：仍然有效的识别结果（图没换过）。
func (n Note) OCRLines() []TextLine {
	if n.OCR == nil || n.ImageFile == "" || n.OCR.File != n.ImageFile {
		return nil
	}
	return n.OCR.Lines
}

// OCRText：识别文字逐行拼起来。
func (n Note) OCRText() string {
	ls := n.OCRLines()
	if len(ls) == 0 {
		return ""
	}
	parts := make([]string, len(ls))
	for i, l := range ls {
		parts[i] = l.Text
	}
	return strings.Join(parts, "\n")
}

// SetOCR 写回识别结果：图片还是识别时那张才写（后台识别期间用户可能打码 / 换图 / 删除）。lines 为空也记下，免得反复识别。
func (s *Store) SetOCR(id, file string, lines []TextLine) bool {
	ok := false
	_ = s.mutate(func() bool {
		i := s.index(id)
		if i < 0 || file == "" || s.notes[i].ImageFile != file {
			return false
		}
		s.notes[i].OCR = &ImageText{File: file, Lines: lines}
		ok = true
		return true
	})
	return ok
}
