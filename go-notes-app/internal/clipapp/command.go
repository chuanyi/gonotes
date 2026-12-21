package clipapp

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go-notes-app/internal/appenv"
	"go-notes-app/internal/clip"
	"go-notes-app/internal/platform"
)

const (
	desktopFileSwitch  = "--clipped-file="
	desktopErrorSwitch = "--clip-error="
)

func DesktopFileArgument(path string) string { return desktopFileSwitch + path }

func DesktopErrorArgument(err error) string { return desktopErrorSwitch + err.Error() }

func DesktopResult(args []string) (path, problem string) {
	if len(args) != 1 {
		return "", ""
	}
	if value, ok := strings.CutPrefix(args[0], desktopFileSwitch); ok {
		return value, ""
	}
	if value, ok := strings.CutPrefix(args[0], desktopErrorSwitch); ok {
		return "", value
	}
	return "", ""
}

type config struct {
	Directory string `json:"directory"`
}
type lastResult struct {
	ID        string `json:"id,omitempty"`
	Time      string `json:"time"`
	Path      string `json:"path,omitempty"`
	Duplicate bool   `json:"duplicate,omitempty"`
	Error     string `json:"error,omitempty"`
}

func defaultConfig() string {
	if dir := appenv.Get("CONFIG_DIR"); dir != "" {
		return filepath.Join(dir, "config.json")
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "go-notes-config.json"
	}
	return filepath.Join(dir, "GoNotes", "config.json")
}

func Run(args []string, openNote func(string)) error {
	flags := flag.NewFlagSet("go-notes-app", flag.ContinueOnError)
	configPath := flags.String("config", defaultConfig(), "配置文件路径（置于子命令之前）")
	if err := flags.Parse(args); err != nil {
		return err
	}
	absConfig, err := filepath.Abs(*configPath)
	if err != nil {
		return err
	}
	args = flags.Args()
	if len(args) == 0 || args[0] == "help" {
		fmt.Println("GoNotes — 桌面笔记与网页剪藏\n\n用法：\n  go-notes-app.exe [--config 文件] register --dir 保存目录\n  go-notes-app.exe [--config 文件] unregister\n  go-notes-app.exe [--config 文件] status\n  go-notes-app.exe [--config 文件] handle-uri <go-notes://clip?...>\n\n无需常驻运行。注册后在浏览器插件中点击 Add to GoNotes 即可保存并打开。")
		return nil
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	switch args[0] {
	case "register":
		f := flag.NewFlagSet("register", flag.ContinueOnError)
		dir := f.String("dir", "", "剪藏保存目录")
		if err = f.Parse(args[1:]); err != nil {
			return err
		}
		if *dir == "" || f.NArg() != 0 {
			return errors.New("请指定 register --dir 保存目录")
		}
		absolute, err := filepath.Abs(*dir)
		if err != nil {
			return err
		}
		if err = os.MkdirAll(absolute, 0700); err != nil {
			return err
		}
		if err = writeJSON(absConfig, config{Directory: absolute}); err != nil {
			return err
		}
		if err = registerProtocol(exe, absConfig); err != nil {
			return err
		}
		fmt.Printf("已注册 go-notes://\n保存目录：%s\n配置：%s\n", absolute, absConfig)
		return nil
	case "unregister":
		if len(args) != 1 {
			return errors.New("unregister 不接受额外参数")
		}
		if err = platform.Unregister(exe); err != nil {
			return err
		}
		if err = writeJSON(protocolDisabledPath(), true); err != nil {
			return err
		}
		fmt.Println("已注销 go-notes://，已有笔记和配置保留。")
		return nil
	case "status":
		if len(args) != 1 {
			return errors.New("status 不接受额外参数")
		}
		fmt.Println("配置：", absConfig)
		if dir, e := clippingDirectory(absConfig); e == nil {
			fmt.Println("保存目录：", dir)
		} else {
			fmt.Println("配置状态：", e)
		}
		command, e := platform.Registration()
		if e != nil {
			return e
		}
		if command == "" {
			fmt.Println("协议：未注册")
		} else {
			fmt.Println("协议：", command)
		}
		last, e := os.ReadFile(resultPath(absConfig))
		if e == nil {
			fmt.Println("最近接收结果：", string(last))
		} else if !errors.Is(e, os.ErrNotExist) {
			return e
		}
		return nil
	case "handle-uri":
		if len(args) != 2 {
			return errors.New("handle-uri 需要一个协议地址")
		}
		c, receiveErr := readClipboardClip(args[1])
		var result clip.Result
		if receiveErr == nil {
			if c.Target == clip.StickyTarget {
				var arg string
				arg, receiveErr = stageStickyRequest(absConfig, c)
				if receiveErr == nil {
					openNote(arg)
					return nil
				}
			} else {
				var dir string
				dir, receiveErr = clippingDirectory(absConfig)
				if receiveErr == nil {
					dir, receiveErr = ensureDirectory(dir)
				}
				if receiveErr == nil {
					result, receiveErr = clip.Save(dir, c)
				}
			}
		}
		id, _ := clip.ParseURI(args[1])
		last := lastResult{ID: id, Time: time.Now().Format(time.RFC3339), Path: result.Path, Duplicate: result.Duplicate}
		if receiveErr != nil {
			last.Error = receiveErr.Error()
		}
		if e := writeJSON(resultPath(absConfig), last); e != nil {
			fmt.Fprintln(os.Stderr, "记录接收结果失败：", e)
		}
		if receiveErr != nil {
			return receiveErr
		}
		if result.Duplicate {
			fmt.Println("已接收过，本次未重复保存：", result.Path)
		} else {
			fmt.Println("已保存：", result.Path)
		}
		openNote(result.Path)
		return nil
	default:
		return fmt.Errorf("未知命令 %q，请运行 help", args[0])
	}
}

func readClipboardClip(rawURI string) (clip.Clip, error) {
	id, err := clip.ParseURI(rawURI)
	if err != nil {
		return clip.Clip{}, err
	}
	text, err := platform.ClipboardText(clip.MaxBytes)
	if err != nil {
		return clip.Clip{}, err
	}
	return clip.Parse(text, id)
}

func readConfig(path string) (config, error) {
	var cfg config
	f, err := os.Open(path)
	if err != nil {
		return cfg, fmt.Errorf("读取剪藏配置 %s：%w", path, err)
	}
	defer f.Close()
	d := json.NewDecoder(io.LimitReader(f, 32768))
	if err = d.Decode(&cfg); err != nil {
		return cfg, err
	}
	cfg.Directory = strings.TrimSpace(cfg.Directory)
	if cfg.Directory != "" && !filepath.IsAbs(cfg.Directory) {
		return cfg, errors.New("配置中的保存目录必须为绝对路径")
	}
	return cfg, nil
}

func resultPath(configPath string) string { return configPath + ".last-result.json" }

func writeJSON(path string, value any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".go-notes-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}
