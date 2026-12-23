package macos

import (
	"html"
	"net/url"
	"regexp"
	"strings"
)

var linkRe = regexp.MustCompile(`https?://[^\s<>"'（）()，。；、」】]+`)

// meetingHosts：线上会议的域名（含子域名）和会议地址里才有的路径开头；路径为空 = 有路径就算。
// 限定路径是因为邀请正文里常带同域名的帮助、拨入号码页面。
var meetingHosts = []struct {
	host  string
	paths []string
}{
	{"meeting.tencent.com", []string{"/dm/", "/p/", "/s/", "/v2/", "/dw/"}},
	{"voovmeeting.com", []string{"/dm/", "/p/", "/s/", "/v2/", "/dw/"}},
	{"vc.feishu.cn", []string{"/j/"}}, {"meetings.feishu.cn", []string{"/s/", "/j/"}},
	{"vc.larksuite.com", []string{"/j/"}}, {"meetings.larksuite.com", []string{"/s/", "/j/"}},
	{"zoom.us", []string{"/j/", "/my/", "/w/", "/s/", "/wc/"}}, {"zoom.com", []string{"/j/", "/my/", "/w/", "/s/", "/wc/"}}, {"zoom.com.cn", []string{"/j/", "/my/", "/w/", "/s/"}},
	{"teams.microsoft.com", []string{"/l/meetup-join/", "/meet/"}}, {"teams.live.com", []string{"/meet/"}},
	{"meet.google.com", nil},
	{"webex.com", []string{"/meet/", "/join/", "/wbxmjs/", "/webappng/"}},
}

// MeetingURL 从链接、地点、备注里找第一个线上会议地址；没有为空。
func MeetingURL(texts ...string) string {
	for _, s := range texts {
		for _, raw := range linkRe.FindAllString(html.UnescapeString(s), -1) {
			raw = strings.TrimRight(raw, ".,;:!?*_")
			if u, err := url.Parse(raw); err == nil && isMeeting(u) {
				return raw
			}
		}
	}
	return ""
}

func isMeeting(u *url.URL) bool {
	host, path := strings.ToLower(u.Hostname()), strings.ToLower(u.Path)
	for _, m := range meetingHosts {
		if host != m.host && !strings.HasSuffix(host, "."+m.host) {
			continue
		}
		if m.paths == nil {
			return len(path) > 1
		}
		for _, p := range m.paths {
			if strings.HasPrefix(path, p) {
				return true
			}
		}
		return m.host == "webex.com" && strings.HasSuffix(path, "/j.php")
	}
	return false
}
