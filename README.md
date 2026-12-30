# GoNotes

**所见即所得的 Markdown 编辑器，打开文件夹就是笔记库。**

**[Windows x64 安装包 (.exe)](https://github.com/chuanyi/gonotes/releases/latest/download/GoNotes-Setup-x64.exe) · [免安装便携版 (.zip)](https://github.com/chuanyi/gonotes/releases/latest/download/GoNotes-Portable-x64.zip) · [全部版本与剪藏扩展](https://github.com/chuanyi/gonotes/releases/latest)**

[English](README.en.md) · [源码构建](#在-windows-上运行) · [上手指南](docs/user/README.md) · [Chrome 剪藏](go-notes-web-clipper/README.md) · [更新记录](CHANGELOG.md)

GoNotes 是一款原生桌面 Markdown 编辑器。打开已有的笔记文件夹，就能像在 Typora 里一样直接在排好版的正文中写作。标题、引用、表格和代码随输入呈现，左侧是整篇文章的大纲，右侧可以快速预览和跳转章节。保存后，笔记仍是你熟悉的 `.md` 文件。

![浅色模式下编辑摄影笔记，左侧显示三级大纲，正文包含引用、高亮、行内代码、曝光参数表、Python 代码块和任务清单](docs/images/zh/editor.png)

## 在正文里直接编辑 Markdown

一篇摄影笔记可以同时容纳拍摄心得、曝光参数和计算快门时间的代码。写到哪一段，就在那一段修改，无需来回切换编辑区和预览区。

- **组织长文**　用一到六级标题分出章节，用引用块摘录原文。输入有序或无序列表后，按 Enter 继续下一项，在空项上再按一次退出。待办事项可以直接勾选。
- **标出重点**　用粗体、斜体、下划线、删除线和高亮（`==重点==`）区分信息。用反引号把 `ISO 100` 这样的参数写成行内代码，还可以在正文中插入链接和图片。
- **编辑表格**　直接点进单元格改数值，在当前行的上方或下方插入记录，增删列、移动行、调整列对齐。表格仍以 Markdown 保存在原文中。
- **写代码和公式**　为代码块指定语言，带着语法高亮编辑多行代码。推导计算过程时，可以在段落之间插入公式块。

**按 Ctrl+/ 查看源码。** 想核对表格分隔符、链接地址或代码围栏时，切到带语法高亮的 Markdown 源码，再按一次回到正文。两种模式共用同一份内容和撤销记录，切换时保留光标、选区和阅读位置。单纯切换视图不会改写文件。

[查看 Markdown 编辑规则](docs/specifications/markdown-editor-interaction-rules.md) · [了解源码模式](go-notes-app/README.md#源码编辑模式)

## 管理笔记库，快速定位长文中的段落

按 **Ctrl+Shift+O** 打开文件夹。在左侧文件树中新建目录、创建笔记或重命名文件。已有的目录结构可以直接沿用，文件在外部新增、改名或移除时，已浏览的目录会自动刷新。下次启动还可以恢复上次的工作区和文档。

| 想做什么 | 在 GoNotes 中怎么做 |
| --- | --- |
| 凭几个字找到文件 | 按 **Ctrl+O**，输入文件名或相对路径中的几个字符，用方向键选择，按 Enter 打开。 |
| 浏览文章结构 | 切到左侧**大纲**，按标题层级浏览，点击标题跳到对应章节。 |
| 不离开正文先看一眼 | 长文右侧的短线对应各级标题。悬停预览标题和段落开头，确认后点击跳转。 |
| 查找和批量修改 | **Ctrl+F** 在当前文档内查找，**Ctrl+H** 打开查找与替换。支持区分大小写、全词匹配和正则表达式，可逐处或全部替换。 |
| 找到一个操作 | **Ctrl+P** 打开命令面板，输入操作名称，例如「切换主题」或「新建文件夹」。 |

![深色模式下收起侧栏，鼠标悬停在右侧标题刻度上，预览包围曝光一节的标题和正文](docs/images/zh/navigation.png)

## 在同一个文件夹里扩展笔记的用途

日常写作使用普通 `.md`。需要集中收集片段、梳理思路或推进项目时，按 **Ctrl+P** 新建对应文档。GoNotes 根据文件后缀打开专用视图，按 **Ctrl+/** 仍能查看和编辑底层 Markdown。

| 便签集 · `.sticky.md` | 脑图 · `.mind.md` |
| --- | --- |
| 双击便签即可排版编辑，按时间浏览，按关键词和分层标签筛选。Windows 默认按 **Ctrl+Alt+N** 随手记。 | 一级标题是中心主题，缩进列表是分支。按 **Tab** 加子主题，按 **Enter** 加同级主题，拖动分支重新归类。 |
| ![按时间与标签整理便签](docs/images/zh/sticky.png) | ![左右布局的思维导图](docs/images/zh/mind.png) |
| **看板 · `.kanban.md`** | **白板 · `.whiteboard.md`** |
| 把待办分列管理，双击编辑，拖动卡片或整列排序。切回源码，列是二级标题，卡片是列表项。 | 自由绘图、粘贴图片、放置便签，用箭头连接对象。画布上的图片随文档保存在相邻的 `assets/` 目录中。 |
| ![按进度分列的项目看板](docs/images/zh/board.png) | ![用箭头和便签规划路线](docs/images/zh/canvas.png) |
| **幻灯片 · `.slides.md`** | **源码文件 · 例如 `.py`** |
| 双击幻灯片中的段落编辑，拖动缩略图调整顺序，设置版式和演讲备注，全屏播放 Marp Markdown 演示稿。 | 和笔记放在一起的脚本也可以直接打开，查看语法高亮并编辑。保存时沿用源码文件本身的格式。 |
| ![幻灯片编辑和播放入口](docs/images/zh/slides.png) | ![直接编辑 Python 源文件](docs/images/zh/code.png) |

**网页剪藏**　安装可选的 [Chrome 扩展](go-notes-web-clipper/README.md)，预览并编辑整页文章后保存为新笔记，或右键将选中文字及来源追加到默认便签集。

**试用示例库**　上面这些扩展截图来自[城市声音地图](docs/examples/城市声音地图)。复制整个示例文件夹，打开 `清晨的渡口.md` 阅读[图文笔记](docs/images/zh/notes.png)，再试试同目录下的脑图、看板和演示稿。

## 原生界面，大文档实测

GoNotes 桌面端使用 Go 和 MyGo 构建。以下是 Windows x64 上的实测，文档结构、图片和硬件都会影响结果。

- **内存** · [正式版复核](docs/archive/mygo-migration.md)中，轮换文本、表格、代码和图文笔记 30 次后，空闲 30 秒的进程工作集为 **90.28 MiB**。连续打开 50 份含不同图片的笔记后，同一指标为 **90.76 MiB**。
- **长文** · 在 GoNotes 0.9.1 中，三个新进程分别打开一份 1.03 MB、含一万个标题和一万段正文的合成 Markdown。每次从启动到截取首屏并退出共 **2.03–2.30 秒**，含 700 毫秒的截图等待和 PNG 编码。此项计时覆盖整个流程。

## 在 Windows 上运行

运行安装程序，或将便携包完整解压后启动 `GoNotes.exe`。当前版本未签名，Windows 可能提示未知发布者。请从 [GitHub Releases](https://github.com/chuanyi/gonotes/releases/latest) 获取新版并手动升级，下载文件的 SHA-256 校验值见 [SHA256SUMS.txt](https://github.com/chuanyi/gonotes/releases/latest/download/SHA256SUMS.txt)。

安装 Go 1.27.3，在仓库根目录打开 PowerShell。首次构建会下载固定版本的依赖，无需另行克隆 MyGo。

~~~powershell
cd go-notes-app
$env:GOWORK = 'off'
$env:CGO_ENABLED = '0'
go mod download
go mod verify
.\scripts\build.ps1
.\build\go-notes-app.exe
~~~

迁移笔记时请一起复制附件目录。打开远程图片可能访问图片服务器，网页剪藏通过系统剪贴板传递内容。

[桌面端与文件格式](go-notes-app/README.md) · [文档索引](docs/README.md) · [开发路线](docs/roadmap.md) · [架构](docs/development/architecture.md) · [贡献指南](CONTRIBUTING.md) · [开发约定](AGENTS.md) · [发布指南](docs/development/release.md) · [隐私](PRIVACY.md) · [安全反馈](SECURITY.md)

## 致谢

GoNotes 桌面端基于 Carl Chen（CarlOpenLab）的 [Muse 0.6.0](https://github.com/CarlOpenLab/muse/tree/9cb4552) 继续开发。感谢 MyGo、godraw、Defuddle 等项目的贡献者。示例库为虚构项目，晨渡插画由 AI 生成，截图来自 Windows 原生应用。

[原作 MIT 许可](go-notes-app/LICENSE) · [致谢](NOTICE.md) · [第三方声明](THIRD_PARTY_NOTICES.md)
