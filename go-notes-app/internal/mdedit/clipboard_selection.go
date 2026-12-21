package mdedit

import (
	"strings"

	"github.com/egoist/mygo/ui/markdown/parser"
)

// clipboardMarkdown restores formatting that crosses either edge of a
// visual selection. The plain-text clipboard still carries the literal bytes.
func (e *Editor) clipboardMarkdown(a, z int) string {
	e.sync()
	left, start := e.clipboardEdge(a, z, true)
	right, end := e.clipboardEdge(a, z, false)
	if start > end {
		return e.src[a:z]
	}
	return left + e.src[start:end] + right
}

func (e *Editor) clipboardEdge(a, z int, left bool) (string, int) {
	at := z
	if left {
		at = a
	}
	lookup := at
	if !left && z > a {
		lookup--
	}
	u := e.unitAt(lookup)
	if u == nil || u.id < 0 || !u.isText() {
		return "", at
	}
	ins := e.inlines(u.id)
	var markers []string
	cut := at
	for i, in := range ins {
		if at <= in.Start || at >= in.End {
			continue
		}
		cs, ce := children(ins, i, in.Start)
		open, close := "", ""
		switch in.Kind {
		case parser.Emphasis, parser.Strong, parser.Strikethrough:
			open, close = e.src[in.Start:cs], e.src[ce:in.End]
			if in.Kind == parser.Emphasis && a > in.Start && z < in.End {
				// A synthetic emphasis pair must not collapse with a
				// surrounding strong pair into an ambiguous triple run.
				open, close = "_", "_"
			}
		case parser.Link:
			if !in.Auto {
				open, close = "[", "]("+linkDest(in.Dest)+")"
			}
		case parser.Code:
			ol, cl := markerLens(e.src, in, "`", "`")
			cs, ce = codeContent(e.src, in.Start+ol, in.End-cl)
			open, close = e.src[in.Start:cs], e.src[ce:in.End]
			if a > in.Start && z < in.End && max(a, cs) < min(z, ce) {
				open, close = codeMarkers(e.src[max(a, cs):min(z, ce)])
			}
		}
		if open == "" || close == "" || max(a, cs) >= min(z, ce) {
			continue
		}
		if left && at < ce {
			markers = append(markers, open)
			cut = max(cut, cs)
		} else if !left && at > cs {
			markers = append(markers, close)
			cut = min(cut, ce)
		}
	}
	if !left {
		for i, j := 0, len(markers)-1; i < j; i, j = i+1, j-1 {
			markers[i], markers[j] = markers[j], markers[i]
		}
	}
	return strings.Join(markers, ""), cut
}
