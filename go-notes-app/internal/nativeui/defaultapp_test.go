package nativeui

import (
	"path/filepath"
	"testing"
)

// TestAppBundleFromExecutable 认出正在运行的 GoNotes 属于哪个 .app。设置里那个
// 「设为默认」按钮只能把一个真实的应用包交给 macOS；`go run` 出来的裸二进制
// 没有 bundle 可交给系统，这时必须认成空，按钮不能出现。
func TestAppBundleFromExecutable(t *testing.T) {
	tests := []struct {
		name string
		exe  string
		want string
	}{
		{
			name: "installed app",
			exe:  "/Applications/GoNotes.app/Contents/MacOS/GoNotes",
			want: "/Applications/GoNotes.app",
		},
		{
			name: "dev app with spaces",
			exe:  "/Users/dev/go-notes/.mygo/dev/GoNotes Dev.app/Contents/MacOS/GoNotes",
			want: "/Users/dev/go-notes/.mygo/dev/GoNotes Dev.app",
		},
		{
			name: "plain binary",
			exe:  "/usr/local/bin/gonotes",
			want: "",
		},
		{
			name: "not inside a .app",
			exe:  "/Applications/GoNotes/Contents/MacOS/GoNotes",
			want: "",
		},
		{
			name: "resources helper of the app",
			exe:  "/Applications/GoNotes.app/Contents/Resources/GoNotes",
			want: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want := filepath.FromSlash(tt.want)
			if got := appBundleFromExecutable(tt.exe); got != want {
				t.Fatalf("appBundleFromExecutable(%q) = %q, want %q", tt.exe, got, want)
			}
		})
	}
}

// TestSameAppAcceptsAnotherCopyOfTheSameBundle 系统记的是应用，不是某一份
// 拷贝的路径：装好的 GoNotes 已经是默认时，从 dist 里运行的那一份再点「设为
// 默认」，系统读回来的仍是 /Applications/GoNotes.app。按路径比会把这次成功
// 说成失败；同一个 bundle id 就是同一个应用，应该认成功。
func TestSameAppAcceptsAnotherCopyOfTheSameBundle(t *testing.T) {
	ids := map[string]string{
		"/Applications/GoNotes.app":                    "com.gonotes.app",
		"/Users/dev/go-notes/dist/gonotes/GoNotes.app": "com.gonotes.app",
		"/Applications/WorkBuddy.app":                  "com.workbuddy.app",
	}
	bundleID := func(path string) string { return ids[path] }
	tests := []struct {
		name        string
		defaultPath string
		appPath     string
		want        bool
	}{
		{name: "same path", defaultPath: "/Applications/GoNotes.app", appPath: "/Applications/GoNotes.app", want: true},
		{name: "another copy of the same bundle", defaultPath: "/Applications/GoNotes.app", appPath: "/Users/dev/go-notes/dist/gonotes/GoNotes.app", want: true},
		{name: "trailing slash", defaultPath: "/Applications/GoNotes.app/", appPath: "/Applications/GoNotes.app", want: true},
		{name: "different bundles", defaultPath: "/Applications/WorkBuddy.app", appPath: "/Applications/GoNotes.app", want: false},
		{name: "no default", defaultPath: "", appPath: "/Applications/GoNotes.app", want: false},
		{name: "no app", defaultPath: "/Applications/GoNotes.app", appPath: "", want: false},
		{name: "unknown bundle", defaultPath: "/Applications/GoNotes.app", appPath: "/tmp/GoNotes.app", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := sameApp(tt.defaultPath, tt.appPath, bundleID); got != tt.want {
				t.Fatalf("sameApp(%q, %q) = %v, want %v", tt.defaultPath, tt.appPath, got, tt.want)
			}
		})
	}
}
