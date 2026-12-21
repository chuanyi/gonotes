package clipapp

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"go-notes-app/internal/clip"
	"go-notes-app/locales"
)

const stickySwitch = "--sticky-clip="

var stickyToken = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)

type StickyRequest struct {
	Clip       clip.Clip
	ConfigPath string
}

func StickyArgument(args []string) string {
	if len(args) == 1 && strings.HasPrefix(args[0], stickySwitch) {
		return args[0]
	}
	return ""
}

func stageStickyRequest(configPath string, c clip.Clip) (string, error) {
	// Pass a short opaque token across MyGo's single-instance bridge. Clipboard
	// contents are snapshotted before invoking that bridge and stay off argv.
	f, err := os.CreateTemp("", "gonotes-sticky-request-*")
	if err != nil {
		return "", err
	}
	encoder := json.NewEncoder(f)
	encoder.SetEscapeHTML(false)
	err = encoder.Encode(StickyRequest{Clip: c, ConfigPath: configPath})
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(f.Name())
		return "", err
	}
	return stickySwitch + strings.TrimPrefix(filepath.Base(f.Name()), "gonotes-sticky-request-"), nil
}

func TakeStickyRequest(arg string) (StickyRequest, error) {
	var req StickyRequest
	token, ok := strings.CutPrefix(arg, stickySwitch)
	if !ok || !stickyToken.MatchString(token) {
		return req, errors.New(locales.InvalidClipHandoffArg())
	}
	path := filepath.Join(os.TempDir(), "gonotes-sticky-request-"+token)
	info, err := os.Lstat(path)
	if err != nil {
		return req, err
	}
	if !info.Mode().IsRegular() {
		return req, errors.New(locales.InvalidClipHandoffFile())
	}
	f, err := os.Open(path)
	if err != nil {
		return req, err
	}
	err = json.NewDecoder(io.LimitReader(f, 2*clip.MaxBytes)).Decode(&req)
	_ = f.Close()
	_ = os.Remove(path)
	if err != nil {
		return StickyRequest{}, err
	}
	if !filepath.IsAbs(req.ConfigPath) || req.Clip.Target != clip.StickyTarget {
		return StickyRequest{}, errors.New(locales.InvalidClipRequest())
	}
	req.Clip, err = clip.Validate(req.Clip, req.Clip.ID)
	return req, err
}

func (r StickyRequest) Record(path string, duplicate bool, err error) error {
	result := lastResult{ID: r.Clip.ID, Time: time.Now().Format(time.RFC3339), Path: path, Duplicate: duplicate}
	if err != nil {
		result.Error = err.Error()
	}
	return writeJSON(resultPath(r.ConfigPath), result)
}
