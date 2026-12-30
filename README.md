# GoNotes

**一个原生 Markdown 编辑器，从随手记到项目交付。**

**[Windows x64 安装包 (.exe)](https://github.com/chuanyi/gonotes/releases/latest/download/GoNotes-Setup-x64.exe) · [免安装便携版 (.zip)](https://github.com/chuanyi/gonotes/releases/latest/download/GoNotes-Portable-x64.zip) · [全部版本与剪藏扩展](https://github.com/chuanyi/gonotes/releases/latest)**

[English](README.en.md) · [源码构建](#在-windows-上运行) · [打开示例库](docs/examples/城市声音地图) · [上手指南](docs/user/README.md) · [Chrome 剪藏](go-notes-web-clipper/README.md) · [更新记录](CHANGELOG.md)

打开一个文件夹，它就是你的知识库。用 GoNotes 写长文、收集便签、拖动看板卡片、梳理脑图、画白板，再把成果做成幻灯片。**每种视图都直接编辑磁盘上的 Markdown 文件**，图片跟着文件夹走。你也可以在同一个窗口读写代码。

![GoNotes 原生编辑器中，左侧是城市声音地图的文件树，右侧是带晨渡插画、引用和任务清单的采风笔记](docs/images/zh/notes.png)

如果你喜欢 Typora 的所见即所得写作，或习惯像在 Obsidian 里那样用文件夹管理笔记，可以直接打开已有的 Markdown 目录。写作时在正文里排版，按 **Ctrl+/** 切到源码，再按一次回到原来的视图。两种模式共用撤销记录。

## 跟着「城市声音地图」做一个小项目

截图里的[示例库](docs/examples/城市声音地图)随源码提供。复制整个文件夹，用 GoNotes 打开副本，试试从渡口的一条灵感做到一场展映。

### 把路上听见的、网上读到的都留下来

用 Windows 全局快记记下一句话，或直接粘贴照片。一天里的碎片集中在一个 `.sticky.md` 文件中，按时间浏览，点 **#江岸** 也能找到它下面的 **#江岸/雨天**。

装上可选的 [Chrome 扩展](go-notes-web-clipper/README.md)，整页文章可以预览、修改后存成独立笔记。只想摘一句？选中文字，右键把它和来源一起送到默认便签集。

![灵感收集便签集按时间排列，左侧分层标签可筛选江岸、采访和剪辑记录](docs/images/zh/sticky.png)

### 从一串想法到一张脑图

打开 `声音线索.mind.md`，把江岸、早市和巷子连到中心主题。按 **Tab** 添子主题，按 **Enter** 添同级主题，拖动分支重新归类。习惯用 XMind 构思提纲的人，可以在这里试试左右布局。切到源码，整张图就是标题和缩进列表。

![城市声音地图的双侧脑图，六条分支从采录地点延伸到人物、录音与呈现](docs/images/zh/mind.png)

### 个人待办用清单，小项目用看板

一篇笔记里的几件事，勾选任务框就够了。等到要跟进采访、剪辑和试听，打开 `制作进度.kanban.md`。双击卡片原位编辑，把「第一班渡轮」从「制作中」拖到「待确认」，再按 **Ctrl+/** 看列表项怎样移到了另一个二级标题下。

![制作看板中的选题池、制作中、待确认和已完成四列](docs/images/zh/board.png)

### 在白板上排动线，在幻灯片里讲故事

**白板** · 在 `.whiteboard.md` 上自由画线、放图片、贴便签。把渡口、早市和老街排成一条参观路线，用箭头标出先后顺序。

![展览动线白板，三个展区分别配有听众互动便签](docs/images/zh/canvas.png)

**幻灯片** · 打开 `晨光展映.slides.md`，双击预览中的段落就能编辑这一页。拖动缩略图调整顺序，设置图文版式，写好演讲备注，点播放直接全屏演示。整套幻灯片保存在一份 Marp Markdown 文件里。

![深色模式中的幻灯片编辑器，封面左侧是标题，右侧是晨光中的渡轮](docs/images/zh/slides.png)

### 脚本也放在项目旁边

用文件树、快速打开和大纲在资料间穿梭，查找替换可以直接在文档内完成。打开 `soundwalk.py`，就能查看高亮的 Python 源码，修改每段录音的时长。脚本仍是普通的 `.py` 文件。

![GoNotes 深色代码编辑器显示生成声音时间轴的 Python 脚本](docs/images/zh/code.png)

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

打开文件夹后，按 **Ctrl+P** 新建看板、脑图、幻灯片、白板或便签集。迁移笔记时请一起复制附件目录。打开远程图片可能访问图片服务器，网页剪藏通过系统剪贴板传递内容。

[桌面端与文件格式](go-notes-app/README.md) · [文档索引](docs/README.md) · [开发路线](docs/roadmap.md) · [架构](docs/development/architecture.md) · [贡献指南](CONTRIBUTING.md) · [开发约定](AGENTS.md) · [发布指南](docs/development/release.md) · [隐私](PRIVACY.md) · [安全反馈](SECURITY.md)

## 致谢

GoNotes 桌面端基于 Carl Chen（CarlOpenLab）的 [Muse 0.6.0](https://github.com/CarlOpenLab/muse/tree/9cb4552) 继续开发。感谢 MyGo、godraw、Defuddle 等项目的贡献者。示例库为虚构项目，晨渡插画由 AI 生成，截图来自 Windows 原生应用。

[原作 MIT 许可](go-notes-app/LICENSE) · [致谢](NOTICE.md) · [第三方声明](THIRD_PARTY_NOTICES.md)
