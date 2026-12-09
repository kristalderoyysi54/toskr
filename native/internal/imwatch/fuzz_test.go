package imwatch

import (
	"encoding/json"
	"testing"
	"time"
)

// 调试端口那头返回的 JSON / 页面推来的消息：解析与校验不能 panic。
func FuzzFindPageTarget(f *testing.F) {
	f.Add([]byte(`[{"type":"page","url":"https://x","webSocketDebuggerUrl":"ws://127.0.0.1:1/devtools/page/1"}]`))
	f.Add([]byte(`{"targetInfos":[{"type":"page"}]}`))
	f.Add([]byte(`null`))
	f.Fuzz(func(t *testing.T, b []byte) { FindPageTarget(json.RawMessage(b)) })
}

func FuzzValidateMessage(f *testing.F) {
	f.Add([]byte(`{"bridgeVersion":1,"conversationId":"c","messageId":"m","senderUid":"u","capturedAtMs":1,"text":"hi"}`))
	f.Add([]byte(`{"matchedRuleIds":null}`))
	f.Fuzz(func(t *testing.T, b []byte) {
		var m Message
		if json.Unmarshal(b, &m) != nil {
			return
		}
		if Validate(&m) == nil {
			FormatNote(m, time.Unix(0, 0))
		}
	})
}
