# GoNotes

[English](README.en.md) · [上手指南](docs/user/README.md) · [文档索引](docs/README.md) · [更新记录](CHANGELOG.md) · [参与贡献](CONTRIBUTING.md) · [隐私](PRIVACY.md) · [安全反馈](SECURITY.md)

GoNotes 是基于 Go 和 MyGo 的本地笔记应用。笔记、看板、脑图、幻灯片、白板和便签集都保存在用户自己的 Markdown 文件中。

## 获取与上手

当前仓库提供源码构建方式。Windows 用户可按[构建说明](go-notes-app/README.md#构建与启动)启动桌面端。打开一个文件夹，用 Ctrl+P 新建看板，按 Ctrl+/ 查看底层 Markdown。需要网页剪藏时再[安装 Chrome 扩展](go-notes-web-clipper/README.md)。

![Windows 原生外观与编辑设置](docs/images/settings.png)

## 开源致谢

GoNotes 桌面端基于 [Muse 0.6.0](https://github.com/CarlOpenLab/muse/tree/9cb4552) 继续开发。感谢原作者 Carl Chen（CarlOpenLab）和 MyGo、godraw、Defuddle 等项目的贡献者。[原作 MIT 许可](go-notes-app/LICENSE) · [致谢](NOTICE.md) · [第三方声明](THIRD_PARTY_NOTICES.md)

## 两个子项目

| 目录 | 用途 |
| --- | --- |
| `go-notes-app/` | 使用 Go + MyGo 实现的桌面应用，负责笔记库、编辑、浏览和剪藏导入 |
| `go-notes-web-clipper/` | Chrome 浏览器扩展，负责网页内容采集、预览及发送或导出 |
| `docs/` | 两端共同的产品规划、架构决策和数据交换约定 |

本仓库同时管理两个子项目。桌面端通过 Go Modules 使用官方 MyGo，无需另行克隆框架。

## 当前状态

Windows 桌面端提供工作区文件树、快速打开、大纲、文档内查找替换和上次会话恢复。普通笔记支持所见即所得和源码编辑。Chrome 剪藏扩展可将整页保存为新笔记，也可通过网页右键菜单把选中文字及网页来源添加到默认便签集。 [源码编辑说明](go-notes-app/README.md#源码编辑模式) · [网页剪藏说明](go-notes-web-clipper/README.md)

| Markdown 文档类型 | 可以做什么 |
| --- | --- |
| [看板](go-notes-app/README.md#markdown-看板) `.kanban.md` | 按列管理卡片，原位编辑并跨列拖动。 |
| [脑图](go-notes-app/README.md#markdown-脑图) `.mind.md` | 组织层级主题，在树形和左右布局之间切换。 |
| [幻灯片](go-notes-app/README.md#markdown-幻灯片) `.slides.md` | 按页编辑 Marp Markdown、调整版式和备注，并全屏播放。 |
| [白板](go-notes-app/README.md#markdown-白板) `.whiteboard.md` | 自由绘图、放置便签和图片，用箭头连接对象。新建白板采用可直接阅读和修改的 Markdown v2。 |
| [便签集](go-notes-app/README.md#markdown-便签集) `.sticky.md` | 按时间浏览和编辑便签，用关键词与分层标签筛选。Windows 可用全局快捷键写入默认便签集。 |

这些文档都可从同一个笔记库打开，并在专用视图和 Markdown 源码之间切换。创建方法和功能边界见[桌面端文档扩展说明](go-notes-app/README.md#文档扩展)。项目进度见[开发路线](docs/roadmap.md)。

## 开发入口

- 桌面端说明：[go-notes-app/README.md](go-notes-app/README.md)。
- 扩展端说明：[go-notes-web-clipper/README.md](go-notes-web-clipper/README.md)。
- 修改前阅读 [AGENTS.md](AGENTS.md)。
- 在本目录执行 `git status`，在 go-notes-app 目录运行 Go 命令。
- 桌面端和剪藏扩展分别按各自 README 中的步骤构建。项目结构见[架构说明](docs/development/architecture.md)。
- [Windows 打包与更新](docs/development/release.md)。
