package mdedit

import (
	"strings"

	"github.com/egoist/mygo/ui/markdown/parser"
)

// RewriteImagePaths updates destinations of inline Markdown images, keeping
// their labels, titles, surrounding markup, and unrelated source intact.
// revise returns an empty string to leave an image as written.
func RewriteImagePaths(src string, revise func(path string) (string, error)) (string, error) {
	d := parser.New(exts)
	d.Set(parserText(maskFrontMatter(src, frontMatterEnd(src))))
	var out strings.Builder
	at := 0
	for id := 1; id < d.Len(); id++ {
		ins := d.Inlines(id)
		for i, in := range ins {
			if in.Kind != parser.Image || in.Pending || in.Dest == "" {
				continue
			}
			a, z, kind := inlineTarget(src, ins, i)
			if kind != '(' || a < at {
				continue
			}
			path, err := revise(in.Dest)
			if err != nil {
				return "", err
			}
			if path != "" && path != in.Dest {
				out.WriteString(src[at:a])
				out.WriteString(path)
				at = z
			}
		}
	}
	if at == 0 {
		return src, nil
	}
	out.WriteString(src[at:])
	return out.String(), nil
}
