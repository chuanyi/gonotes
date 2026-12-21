# godraw 引用说明

GoNotes 白板使用了 Egoist 的 [godraw](https://github.com/egoist/godraw)。移植基线是提交 [03717388cddebd320b4d4949011340e74c9091cf](https://github.com/egoist/godraw/commit/03717388cddebd320b4d4949011340e74c9091cf)。

**License 与权利归属**　原始画布代码的著作权及授权权利归 [godraw 原项目权利人](https://github.com/egoist/godraw) 所有。该版本未列明画布源码的独立许可条款。字体和图标按各自的许可使用。

本目录对应上游 `internal/`，包含画布、交互、图形模型、画布记录和剪贴板编解码、测试和嵌入资源。移植时替换了内部包导入路径。嵌入 GoNotes 所需的改动集中在 `app/embedded.go`、`app/app.go`、`app/keys.go`、`app/panels.go` 和 `editor/editor.go`，负责文档撤销、焦点与输入法、主题、异步资源和窄窗布局。Shantell Sans 字体和 Lucide 图标的声明随上游资产保存。

白板 v2 接入时，画布增加了由宿主提供的本地图片读取入口。GoNotes 用它解析工作区内的相对附件路径。白板 Markdown 解析及保存代码位于上一级白板包。 [白板格式](../../../../docs/specifications/whiteboard-format.md)

升级时可将上游新版 `internal/` 和本目录逐文件比对。更新后用 GoNotes 实际使用的 MyGo 运行 godraw 测试、白板 Markdown 往返测试和 Windows 窗口验证。
