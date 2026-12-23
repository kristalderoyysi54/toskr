package macos

import "testing"

func TestMeetingURL(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"会议主题：周会\n点击链接入会：\nhttps://meeting.tencent.com/dm/AbC123xyz\n#腾讯会议：123-456-789", "https://meeting.tencent.com/dm/AbC123xyz"},
		{"加入会议（https://vc.feishu.cn/j/123456789）。", "https://vc.feishu.cn/j/123456789"},
		{"拨入号码 https://us02web.zoom.us/u/kabc 入会 https://us02web.zoom.us/j/8812345678?pwd=a1b2.", "https://us02web.zoom.us/j/8812345678?pwd=a1b2"},
		{`<a href="https://teams.microsoft.com/l/meetup-join/19%3ameeting?a=1&amp;b=2">Join</a>`, "https://teams.microsoft.com/l/meetup-join/19%3ameeting?a=1&b=2"},
		{"https://meet.google.com/abc-defg-hij", "https://meet.google.com/abc-defg-hij"},
		{"https://acme.webex.com/acme/j.php?MTID=m1", "https://acme.webex.com/acme/j.php?MTID=m1"},
		{"资料 https://acme.feishu.cn/docx/abc 帮助 https://help.webex.com/article 仿冒 https://zoom.us.evil.com/j/1", ""},
		{"3 楼会议室", ""},
	} {
		if got := MeetingURL("", c.in); got != c.want {
			t.Errorf("%q\n得 %q\n应 %q", c.in, got, c.want)
		}
	}
}
