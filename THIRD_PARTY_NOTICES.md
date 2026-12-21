# GoNotes 第三方组件与声明

此清单对应 Windows x64 桌面构建和 Chrome 扩展。原作与派生关系见[项目致谢](NOTICE.md)。各组件保留各自的许可。

## 画布、字体与图标

- **godraw License 与权利归属**　原始画布源码的著作权及授权权利归 [godraw 原项目权利人](https://github.com/egoist/godraw) 所有。GoNotes 保留原项目的权利归属，未对这部分源码另行授予 MIT 许可。
- [godraw 移植说明](go-notes-app/internal/whiteboard/godraw/UPSTREAM.md)记录了基线、来源和本地修改。引用的 [0371738](https://github.com/egoist/godraw/tree/03717388cddebd320b4d4949011340e74c9091cf) 版本中仅核实到以下资产许可，画布源码授权范围待确认。
- Shantell Sans 字体采用 [SIL OFL](go-notes-app/internal/whiteboard/godraw/assets/fonts/OFL.txt)。
- Lucide 图标及 Feather 来源说明见[图标许可](go-notes-app/internal/whiteboard/godraw/assets/icons/LICENSE)。

## 浏览器扩展

Defuddle 0.19.2，Copyright (c) 2025 Steph Ango (@kepano)，MIT。构建脚本根据实际打包结果将第三方声明写入 dist/THIRD_PARTY_NOTICES.txt，分发时保留该文件。

## Windows 桌面端

安装版、更新包和便携版均附带 DEPENDENCY_LICENSES.txt，收录 Go、所链接模块、字体和图标的许可文本与附加声明。此汇编不解决上文所述 godraw 源码授权问题。下表按构建产物的 go version -m 输出整理，列出模块根目录的许可及附加声明。更新版本时请同步核对二进制依赖与嵌入资源。

| Go 模块 | 版本 | 声明文件 |
| --- | --- | --- |
| [git.sr.ht/~sbinet/gg](https://pkg.go.dev/git.sr.ht/~sbinet/gg@v0.5.0) | v0.5.0 | LICENSE.md |
| [github.com/ebitengine/purego](https://pkg.go.dev/github.com/ebitengine/purego@v0.11.1) | v0.11.1 | LICENSE |
| [github.com/egoist/mygo](https://pkg.go.dev/github.com/egoist/mygo@v0.11.1) | v0.11.1 | LICENSE |
| [github.com/fsnotify/fsnotify](https://pkg.go.dev/github.com/fsnotify/fsnotify@v1.9.0) | v1.9.0 | LICENSE |
| [github.com/go-latex/latex](https://pkg.go.dev/github.com/go-latex/latex@v0.0.0-20250304174226-2790903426af) | v0.0.0-20250304174226-2790903426af | LICENSE |
| [github.com/go-text/typesetting](https://pkg.go.dev/github.com/go-text/typesetting@v0.3.5) | v0.3.5 | LICENSE |
| [github.com/golang/freetype](https://pkg.go.dev/github.com/golang/freetype@v0.0.0-20170609003504-e2365dfdc4a0) | v0.0.0-20170609003504-e2365dfdc4a0 | LICENSE |
| [github.com/yuin/goldmark](https://pkg.go.dev/github.com/yuin/goldmark@v1.8.6) | v1.8.6 | LICENSE |
| [go.yaml.in/yaml/v3](https://pkg.go.dev/go.yaml.in/yaml/v3@v3.0.4) | v3.0.4 | LICENSE, NOTICE |
| [golang.org/x/image](https://pkg.go.dev/golang.org/x/image@v0.46.0) | v0.46.0 | LICENSE, PATENTS |
| [golang.org/x/net](https://pkg.go.dev/golang.org/x/net@v0.59.0) | v0.59.0 | LICENSE, PATENTS |
| [golang.org/x/sys](https://pkg.go.dev/golang.org/x/sys@v0.48.0) | v0.48.0 | LICENSE, PATENTS |
| [golang.org/x/text](https://pkg.go.dev/golang.org/x/text@v0.43.0) | v0.43.0 | LICENSE, PATENTS |
