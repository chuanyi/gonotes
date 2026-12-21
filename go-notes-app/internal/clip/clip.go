package clip

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

const Marker = "GO_NOTES_CLIP_V1\n"
const StickyTarget = "sticky"
const MaxBytes = 8 * 1024 * 1024

var uuid = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

type Clip struct {
	Target   string `json:"target,omitempty"`
	Version  int    `json:"version"`
	ID       string `json:"id"`
	Title    string `json:"title"`
	Source   string `json:"source"`
	Created  string `json:"created"`
	Markdown string `json:"markdown"`
}

func ParseURI(raw string) (string, error) {
	if len(raw) > 1024 {
		return "", errors.New("协议地址过长")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", errors.New("无效的协议地址")
	}
	if u.Scheme != "go-notes" || u.Host != "clip" || u.User != nil || (u.Path != "" && u.Path != "/") || u.Fragment != "" || u.Opaque != "" {
		return "", errors.New("仅支持 go-notes://clip 剪藏协议")
	}
	q, err := url.ParseQuery(u.RawQuery)
	if err != nil || len(q) != 2 || len(q["id"]) != 1 || len(q["clipboard"]) != 1 || q.Get("clipboard") != "true" || !uuid.MatchString(q.Get("id")) {
		return "", errors.New("剪藏协议参数无效")
	}
	return strings.ToLower(q.Get("id")), nil
}

func Parse(raw, id string) (Clip, error) {
	var c Clip
	if len(raw) > MaxBytes {
		return c, errors.New("剪藏内容超过 8 MiB")
	}
	if !utf8.ValidString(raw) || strings.ContainsRune(raw, 0) {
		return c, errors.New("剪藏文本编码无效")
	}
	// Windows clipboard text may use CRLF for the marker line.
	if strings.HasPrefix(raw, "GO_NOTES_CLIP_V1\r\n") {
		raw = Marker + strings.TrimPrefix(raw, "GO_NOTES_CLIP_V1\r\n")
	}
	if !strings.HasPrefix(raw, Marker) {
		return c, errors.New("剪贴板不是 GoNotes 剪藏内容，请重新点击插件发送")
	}
	d := json.NewDecoder(strings.NewReader(strings.TrimPrefix(raw, Marker)))
	d.DisallowUnknownFields()
	if err := d.Decode(&c); err != nil {
		return c, fmt.Errorf("剪藏 JSON 无效: %w", err)
	}
	if err := d.Decode(new(any)); err != io.EOF {
		return c, errors.New("剪藏包含多余数据")
	}
	return Validate(c, id)
}

// Validate applies the transport checks to a decoded clipboard snapshot.
func Validate(c Clip, id string) (Clip, error) {
	if len(c.Markdown) > MaxBytes || strings.ContainsRune(c.Markdown, 0) {
		return c, errors.New("剪藏正文包含无效字符")
	}
	if c.Version != 1 || !uuid.MatchString(c.ID) {
		return c, errors.New("剪藏版本或 ID 无效")
	}
	if c.Target != "" && c.Target != StickyTarget {
		return c, errors.New("无效的剪藏目标")
	}
	c.ID = strings.ToLower(c.ID)
	if c.ID != id {
		return c, errors.New("剪贴板已改变，与本次剪藏 ID 不匹配，请重新发送")
	}
	c.Title = strings.TrimSpace(c.Title)
	if (c.Target == "" && c.Title == "") || utf8.RuneCountInString(c.Title) > 240 || strings.TrimSpace(c.Markdown) == "" {
		return c, errors.New("标题或正文为空，或标题超过 240 字符")
	}
	u, err := url.Parse(c.Source)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") || len(c.Source) > 16384 {
		return c, errors.New("来源必须是有效的 HTTP / HTTPS 地址")
	}
	if _, err := time.Parse(time.RFC3339, c.Created); err != nil {
		return c, errors.New("创建时间必须是带时区的 ISO 8601 时间")
	}
	return c, nil
}

func (c Clip) Document() []byte {
	quote := func(s string) string { b, _ := json.Marshal(s); return string(b) }
	body := "---\ntitle: " + quote(c.Title) + "\nsource: " + quote(c.Source) + "\ncreated: " + quote(c.Created) + "\n---\n\n" + c.Markdown
	if !strings.HasSuffix(body, "\n") {
		body += "\n"
	}
	return []byte(body)
}
