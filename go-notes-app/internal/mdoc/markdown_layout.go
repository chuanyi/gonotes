package mdoc

import (
	"strconv"
	"strings"
)

// HeadingSize is the native document heading scale.
func HeadingSize(level int, body float32) float32 {
	switch level {
	case 1:
		return body * 2.1
	case 2:
		return body * 1.65
	case 3:
		return body * 1.4
	case 4:
		return body * 1.2
	case 5:
		return body
	default:
		return body * 0.875
	}
}

// HTMLOnlyImage recognizes an HTML block that contains just one image.
func HTMLOnlyImage(s string) (src, alt, title string, w, h float32, ok bool) {
	low := strings.ToLower(s)
	start := strings.Index(low, "<img")
	if start < 0 {
		return "", "", "", 0, 0, false
	}
	end := strings.Index(s[start:], ">")
	if end < 0 {
		return "", "", "", 0, 0, false
	}
	tag := s[start : start+end]
	src = htmlAttr(tag, "src")
	if src == "" {
		return "", "", "", 0, 0, false
	}
	w = cssSize(htmlAttr(tag, "width"))
	h = cssSize(htmlAttr(tag, "height"))
	// Everything outside the tag must be whitespace or other tags.
	rest := s[:start] + s[start+end+1:]
	for i := 0; i < len(rest); {
		if rest[i] == '<' {
			j := strings.IndexByte(rest[i:], '>')
			if j < 0 {
				return "", "", "", 0, 0, false
			}
			i += j + 1
			continue
		}
		if !strings.ContainsRune(" \t\r\n", rune(rest[i])) {
			return "", "", "", 0, 0, false
		}
		i++
	}
	return src, htmlAttr(tag, "alt"), htmlAttr(tag, "title"), w, h, true
}

// cssSize reads an HTML width or height, such as 128 or 128px.
func cssSize(v string) float32 {
	v = strings.TrimSpace(strings.TrimSuffix(strings.ToLower(v), "px"))
	if v == "" {
		return 0
	}
	n, err := strconv.ParseFloat(v, 32)
	if err != nil || n < 0 {
		return 0
	}
	return float32(n)
}

func htmlAttr(tag, name string) string {
	low := strings.ToLower(tag)
	i := strings.Index(low, name+"=")
	if i < 0 {
		return ""
	}
	rest := tag[i+len(name)+1:]
	if rest == "" {
		return ""
	}
	q := rest[0]
	if q != '"' && q != '\'' {
		end := strings.IndexAny(rest, " \t>")
		if end < 0 {
			return rest
		}
		return rest[:end]
	}
	end := strings.IndexByte(rest[1:], q)
	if end < 0 {
		return ""
	}
	return rest[1 : end+1]
}
