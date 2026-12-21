package whiteboard

import (
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"go-notes-app/internal/whiteboard/godraw/doc"
)

// ReadAttachment resolves an image relative to the whiteboard directory. The
// resolved file must stay inside the workspace, including through symlinks.
func ReadAttachment(boardPath, workspace, src string) ([]byte, error) {
	if _, valid := v2ImageSource(src); !valid || strings.HasPrefix(src, "data:") || strings.HasPrefix(src, "https://") {
		return nil, fmt.Errorf("attachment %q is not a relative path", src)
	}
	if boardPath == "" {
		return nil, fmt.Errorf("whiteboard must have a file path to resolve %q", src)
	}
	dir := filepath.Dir(boardPath)
	if workspace == "" {
		workspace = dir
	}
	resolved, err := filepath.EvalSymlinks(workspace)
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(resolved)
	if err != nil {
		return nil, err
	}
	defer root.Close()

	target, err := filepath.Rel(workspace, filepath.Join(dir, filepath.FromSlash(src)))
	if err != nil || !filepath.IsLocal(target) {
		return nil, fmt.Errorf("attachment %q lies outside the workspace", src)
	}
	f, err := root.Open(target)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	const limit = doc.MaxImageBytes
	if info.Mode()&fs.ModeType != 0 || info.Size() > limit {
		return nil, fmt.Errorf("attachment %q must be a regular file up to 25 MiB", src)
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || len(data) > limit {
		return nil, fmt.Errorf("could not read attachment %q within 25 MiB", src)
	}
	if !strings.HasPrefix(http.DetectContentType(data), "image/") {
		return nil, fmt.Errorf("attachment %q is not a recognized image", src)
	}
	return data, nil
}
