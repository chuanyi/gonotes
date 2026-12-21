# Typora 与 GoNotes 原生 Markdown 编辑体验对比

> 历史记录。文中的版本、测量结果与待办仅对应当时的环境。当前行为请查阅[文档索引](../README.md)。

评审日期 2026-12-01。GoNotes 以 Windows 工作区代码为准，应用基线为 `eaac8f8`，本地 MyGo 基线为 `82dc5fb`，测试包含两边已有的本地改动。范围为普通 `.md` 正文从输入、渲染、选区、结构编辑直到落盘的完整过程。Typora 对照采用官方支持文档及其中的交互示例。本机 Typora 安装版本为 1.0.4，未用该旧版验证现行文档描述。GoNotes 的行为证据来自源码、现有测试和本次无窗口定向测试。Windows 系统输入法、跨应用剪贴板和 Explorer 拖放仍需桌面验收。

GoNotes 已经具备单编辑区内的实时渲染、光标附近显露标记、列表续写、表格单元格编辑、图文粘贴和随时切换源码的能力。下一轮优先修复会造成错误 Markdown、部分替换或误导性撤销的路径，再补上表格操作、链接和图片编辑的入口。保留空行和共享源码是目前值得延续的产品行为。

## 2026-12-02 修订结论

修订位于 `fix/markdown-editing` 独立工作树，从应用 `eaac8f8` 创建。原表保留 Typora 和 GoNotes 当时的行为对照，新增「标准对比状态」以便验收本轮行为。**已对齐本项核心操作**表示所列操作和效果已验证，**已完善**表示主要路径已实现且仍可能有细节差距，**基线通过**表示沿用已有行为并通过回归，**部分完成**表示仅部分交付，**待完善**表示能力仍缺失或需要桌面验证。状态针对该行列出的动作和效果。

优先修复了表格结构误操作、全部替换漏掉后续命中、选区回车拆成两次撤销、局部格式复制和包含反引号的行内代码。新增表格工具条、行列重排、查找选项、脚注返回、格式范围选择、同行级列表批量缩进、链接／图片原位入口及普通笔记附件另存。修订与验证结果见各行状态及文末记录。

## 核心交互对比

证据列中，**测试**表示现有无窗口测试覆盖所述行为，**复现**表示本次追加了临时探测，**源码**表示可从当前路径读出，**待验**表示仍需复核体验或兼容性。状态针对 GoNotes 主编辑器。键位按 Windows 描述。

### 写作、导航与文本编辑

| 场景 | Typora 的触发与效果 | GoNotes 基线的触发与效果 | 原评审与验收点 | 标准对比状态 |
| --- | --- | --- | --- | --- |
| 单区实时编辑与显隐 | 完成行内标记即渲染，部分块在输入或回车时变成排版。进入行内格式范围可展开标记，离开后收起。 [快速开始](https://support.typora.io/Quick-Start/) | 源码经解析后映射到可见文本。光标进入粗体、链接等范围时显露标记，拖选期间冻结显露位置，失焦隐藏。 | **具备**。测试／源码。测嵌套边界左右各一步、拖过标记、行末换行时光标是否跳动。 [display.go](../../go-notes-app/internal/mdedit/display.go#L403) · [input.go](../../go-notes-app/internal/mdedit/input.go#L360) | **基线通过**。保留原实现。原有显隐、光标和跨块选区用例通过。 |
| 段落与软换行 | Enter 创建段落，Shift+Enter 插入单个换行。默认编辑时保留单换行与连续空白，导出可采用另一套设置。两空格或 `<br/>` 可表达可移植的硬换行。 [空白与换行](https://support.typora.io/Line-Break/) | 正文中间 Enter 插入段落分隔，段尾和连续 Enter 写入可保存的空行。正文 Shift+Enter 插入单个 LF，`<br>` 有单独的显示映射。 | **具备，语义需验收**。测试／复现。覆盖 LF、两个尾随空格、`<br>`、标题和嵌套容器里的 Enter，以及保存重开后的空行。 [edit.go](../../go-notes-app/internal/mdedit/edit.go#L702) · [e2e_flow_test.go](../../go-notes-app/internal/nativeui/e2e_flow_test.go#L133) | **已完善**。Enter／Shift+Enter 替换选区为一次事务。Windows 正式构建验证 Enter 写两个 LF、源码模式写一个 LF，富文本软换行仍使用单 LF。 |
| 光标、选区与删除 | 提供按词、行／句、格式范围等选择或删除命令。表格中行／单元格命令相应改变，代码块和公式块按代码行操作。 [快捷键](https://support.typora.io/Shortcut-Keys/) · [删除范围](https://support.typora.io/Delete-Range/) | 支持方向键、Home/End、PageUp/PageDown、Shift 扩展、双击词、三击块、跨块拖选与自动滚动。边界 Backspace 可转换标题、提起列表或引用。未见专用格式范围、按句、选整行或选整列命令。 | **部分**。测试／源码。测跨嵌套格式和对象的选区、反向选区、跨块删除、撤销后的方向和范围。 [input.go](../../go-notes-app/internal/mdedit/input.go#L118) · [edit.go](../../go-notes-app/internal/mdedit/edit.go#L451) | **已完善**。新增格式范围选择，反向选区一次撤销可恢复。按句、块内专项删除与表格范围选择仍有差距。 |
| 行内格式与清除 | 粗体、斜体、下划线、删除线、行内代码可通过标记或命令编辑。可清除格式。高亮、上下标通过 Markdown 选项启用。 [Markdown 参考](https://support.typora.io/Markdown-Reference/) · [快捷键](https://support.typora.io/Shortcut-Keys/) | 支持粗斜体、`<u>`、删除线、反引号、`==高亮==`。有对应菜单或键位，命令可对词、选区或已有格式操作。`<sup>`、`<sub>` 有 HTML 显示，未见 Typora 式上下标简写和通用清除格式。 | **部分**。测试／复现。带反引号的选区格式化有错，见 R04。 [format.go](../../go-notes-app/internal/mdedit/format.go#L20) · [html.go](../../go-notes-app/internal/mdedit/html.go#L113) | **已完善**。行内代码使用比正文中反引号更长的边界，必要时为边界补空格。Ctrl+\ 可清除完整范围的粗斜体、删除线、下划线和高亮，保留部分重叠范围。Typora 式上下标简写仍有差距。 |
| 自动配对、标点与补全 | 括号／引号和 Markdown 符号可分别启用配对，部分符号只包裹现有选区。支持 emoji 名称补全、可选智能引号／破折号，并可选择只在渲染时转换。 [自动配对](https://support.typora.io/Auto-Pair/) · [智能标点](https://support.typora.io/SmartyPants/) · [Markdown 参考](https://support.typora.io/Markdown-Reference/) | 支持中英文括号、双引号等配对、跳过结束符及选区包裹。代码中还有单引号或反引号配对规则。源码模式按字面输入。未见配对设置、emoji 名称提示或智能标点入口。 | **部分**。测试／源码。中文输入优先测全角标点、组合上屏、一字多键和退格，避免强制增加自动转换。 [edit.go](../../go-notes-app/internal/mdedit/edit.go#L86) · [edit_test.go](../../go-notes-app/internal/mdedit/edit_test.go#L361) | **待完善**。原有配对和模拟组字用例通过。配对配置、Emoji 补全和智能标点仍有差距。Windows 拼音上屏和撤销已通过，候选窗定位及组字中点按钮切换仍需桌面复核。 |
| 撤销、重做与模式切换 | Ctrl+/ 切换整篇源码与编辑视图。源码模式按纯文本粘贴。官方文档给出操作入口，跨模式撤销及选区映射的细节待桌面采样。 [快捷键](https://support.typora.io/Shortcut-Keys/) · [复制粘贴](https://support.typora.io/Copy-and-Paste/) | Ctrl+/、文档头按钮和命令面板切换。共享正文、历史、大纲与搜索，按源码偏移定位并延迟到 IME 结束。连续输入与删除可按位置／时间合并，结构命令通常单独记录。 | **具备，有缺陷**。测试／复现。原位回车替换选区分成两步撤销，见 R03。 [source_test.go](../../go-notes-app/internal/mdedit/source_test.go#L12) · [history.go](../../go-notes-app/internal/mdedit/history.go#L95) | **已对齐本项核心操作**。选区回车只有一个历史步骤和一次正文通知。正式构建中一次 Ctrl+Z 恢复原文并保存；切到源码后的 Enter 语义也通过实测。 |
| 文内查找替换 | Ctrl+F/H 打开查找或查找替换，可大小写、全词、正则和分组替换。 [查找](https://support.typora.io/Search/) · [快捷键](https://support.typora.io/Shortcut-Keys/) | 应用侧栏按源码搜索，命中后高亮并定位，可逐处或全部替换。结果最多 500 项，查询去掉首尾空白，大小写采用全文小写且字节长度不变时的路径。 | **有缺陷**。测试／复现。分析见 R02、R08。 [app.go](../../go-notes-app/internal/nativeui/search.go#L99) · [e2e_flow_test.go](../../go-notes-app/internal/nativeui/e2e_flow_test.go#L348) | **已完善**。不限 500 条，搜索原样保留空白和 Unicode 源偏移。支持区分大小写、全词、正则、捕获组替换，以及从普通 Markdown 命中打开源码位置。 |
| 大纲与写作视野 | 标题按层级排列，支持跟随当前标题、筛选和平铺／折叠。专注模式淡化其他内容，打字机模式通过滚动保持光标位置。另有拼写检查与选区字数。 [大纲](https://support.typora.io/Outline/) · [专注与打字机](https://support.typora.io/Focus-and-Typewriter-Mode/) · [拼写](https://support.typora.io/Spellcheck/) · [字数](https://support.typora.io/Word-Count/) | 侧栏大纲按标题定位，高亮当前项。编辑器还有原生标题定位轨道和悬浮预览。未见等同的大纲筛选、写作专注／打字机、拼写或选区字数入口。 | **部分**。测试／源码。先保证缩放、视口和键盘导航可靠，再考虑写作辅助。 [app.go](../../go-notes-app/internal/nativeui/app.go#L752) · [rail.go](../../go-notes-app/internal/mdedit/rail.go#L51) | **待完善**。大纲、定位轨道和原有跳转用例通过。大纲筛选、专注／打字机、拼写及字数统计仍是产品差距。 |

### 块结构与扩展语法

| 场景 | Typora 的触发与效果 | GoNotes 基线的触发与效果 | 原评审与验收点 | 标准对比状态 |
| --- | --- | --- | --- | --- |
| 标题与分隔线 | 输入 ATX 标题或用 Ctrl+1–6，Ctrl+0 转正文，另可升降级。空行输入 `---` 或 `***` 后回车生成分隔线。 [Markdown 参考](https://support.typora.io/Markdown-Reference/) · [快捷键](https://support.typora.io/Shortcut-Keys/) | ATX、Setext 标题可解析进大纲。支持标题级别快捷键、标题首位退格还原正文和分隔线操作。空白新文档有标题占位，输入标题正文会生成一级标题。 | **具备，有产品差异**。测试／源码。覆盖 Setext 与分隔线歧义、标题首中尾回车、普通正文起写。 [format.go](../../go-notes-app/internal/mdedit/format.go#L304) · [editor_test.go](../../go-notes-app/internal/mdedit/editor_test.go#L410) | **基线通过**。保留标题占位和源码实际空行的 GoNotes 规则。标题、分隔线及源码切换的原有用例通过。 |
| 引用与多级列表 | 引用自动补前缀，支持嵌套。无序支持三种常见标记，有序可输入编号。Tab/Shift+Tab 缩进或退缩，Strict Mode 会改变列表续段缩进规则。 [Markdown 参考](https://support.typora.io/Markdown-Reference/) · [快捷键](https://support.typora.io/Shortcut-Keys/) · [严格模式](https://support.typora.io/Strict-Mode/) | 有序列表回车递增，空项可退出，Tab/Shift+Tab 操作光标所在列表项／子树。引用支持续段、退格退出及粘贴续行。段落命令主要按光标所在块处理，多选列表项统一缩进待验。 | **核心具备**。测试／源码。覆盖 `9.`→`10.`、多段列表项、列表与引用混排、深层空项退出、选中相邻项缩进。 [edit.go](../../go-notes-app/internal/mdedit/edit.go#L890) · [edit.go](../../go-notes-app/internal/mdedit/edit.go#L1276) | **已完善**。可将相邻同层列表项整体缩进或将多选的嵌套子项整体退回。不同列表容器或跨普通段落的选区保留原结构。 |
| 任务列表 | 输入 GFM 任务语法即显示复选框，鼠标点击或菜单切换状态。主题可给已完成项添加划线等效果。 [任务列表](https://support.typora.io/Task-List/) | 原位点击复选框改变源码，Enter 续建未完成任务，有任务列表菜单。 | **具备**。测试。验收键盘入口、嵌套任务、勾选后焦点和一次撤销。 [editor_test.go](../../go-notes-app/internal/mdedit/editor_test.go#L388) · [edit_test.go](../../go-notes-app/internal/mdedit/edit_test.go#L353) | **基线通过**。保留鼠标勾选、回车生成待办、快捷键创建任务列表，原有回归通过。勾选状态的专用键盘命令未增加。 |
| 表格创建与逐格编辑 | 输入表头后按 Enter 或从菜单创建，焦点在表内时可使用工具条。Tab 可续行，Ctrl+Enter 在当前行下插入。 [表格编辑](https://support.typora.io/Table-Editing/) | 输入表头后 Enter 或菜单／Ctrl+Alt+T 建表，菜单固定插入三行三列。Tab/Shift+Tab 选中相邻单元格内容，尾格 Tab 续行，Enter 前往下一行同列，Ctrl+Enter 在下方加行。 | **具备**。测试／源码。复核首尾格、Tab 续行、连续操作的选区、箭头离开表格及空单元格。 [edit.go](../../go-notes-app/internal/mdedit/edit.go#L1060) · [editor_test.go](../../go-notes-app/internal/mdedit/editor_test.go#L338) | **已完善**。Ctrl+T 新增 3×3 快捷入口，右键提供 2×2、3×3、4×4 预设。原有 Tab、Shift+Tab、Enter、Ctrl+Enter 行为继续通过测试。 |
| 表格结构编辑 | 工具条设行列数、列对齐和删除表格，右键加删行列；可拖行列边缘重排，有删除行等快捷操作。 [表格编辑](https://support.typora.io/Table-Editing/) | 右键有增删行列、列对齐和删表。当前逻辑按源码竖线计列。未见行列尺寸选取、可见工具条、拖动重排或结构范围选择工具。 | **有缺陷**。复现。先修导入表格的结构兼容，再补快捷入口，见 R01。 [input.go](../../go-notes-app/internal/mdedit/table_commands.go#L202) · [format.go](../../go-notes-app/internal/mdedit/table_commands.go#L11) | **已完善**。已有合法 GFM 表格支持结构操作，新增原位工具条、菜单式行列重排和 Ctrl+Shift+Backspace 删除行。拖拽重排及任意尺寸选择仍有差距。 |
| 围栏代码 | 输入三个反引号加 Enter 或用菜单。语言控件支持改语言和高亮，可显示行号，选中／复制代码内容以及自动缩进。 [代码围栏](https://support.typora.io/Code-Fences/) | 成对围栏、语言标签和语法高亮，点击标签可进入语言源码。Enter 延续当前行缩进，Tab/Shift+Tab 处理缩进，Go/Makefile 用 Tab。未见专用语言选择器、复制代码命令或可配置行号入口。 | **部分**。测试／源码。测语言未知或切换、嵌套围栏、带选区多行缩进和只复制块内代码。 [layout.go](../../go-notes-app/internal/mdedit/layout.go#L532) · [edit.go](../../go-notes-app/internal/mdedit/edit.go#L1237) | **已完善**。右键可复制块内代码、选择并编辑语言标签。行号、自定义默认语言和语言候选器未增加。 |
| 行内及独立公式 | `$$` 加 Enter 创建公式块。独立输入区可用方向键、Ctrl+Enter、勾选或点击别处结束。可开启行内数学，MathJax 支持编号、交叉引用和部分扩展。 [数学公式](https://support.typora.io/Math/) | 支持 `$…$`、`$$` 和部分 `\\[…\\]` 场景。行内和块在焦点附近显源码，失焦原生排版或回退显示，有插入公式块命令。未见公式专用提交、编号引用入口。 | **部分**。测试／源码。按公式兼容样本验证矩阵、对齐、多行、货币符号、错误回退和 IME 候选窗。 [display.go](../../go-notes-app/internal/mdedit/display.go#L502) · [layout.go](../../go-notes-app/internal/mdedit/layout.go#L625) | **已完善**。公式块内 Ctrl+Enter 结束就地编辑并将光标移到块外。公式编号、交叉引用和完整 MathJax 扩展仍有差距。 |
| Mermaid 与图表 | 启用后从 `mermaid`、`flow` 或 `sequence` 围栏生成图，支持多种 Mermaid 图形、配置及保存／复制。 [图表](https://support.typora.io/Draw-Diagrams-With-Markdown/) | Mermaid 原生支持流程、时序、状态、类、饼和甘特图子集。图块有源码切换，宽图支持拖动／滑动条。无法解析时保留代码编辑。 | **部分**。测试／源码。优先测错误内容、超宽图、源码开关与撤销，避免按图种数量代替交互验收。 [diagram.go](../../go-notes-app/internal/mdoc/diagram.go#L25) · [input.go](../../go-notes-app/internal/mdedit/input.go#L517) | **基线通过**。原生图表子集、局部源码切换与既有测试通过，图种及导出操作维持原基线。 |
| 脚注 | 官方语法示例支持标号引用与定义，参考页展示可跟随的脚注链接。 [Markdown 参考](https://support.typora.io/Markdown-Reference/#footnotes) | 渲染小字号引用和定义容器，光标进入显示 `[^…]`。点击分发仅检索普通链接，未见脚注跳转和返回路径。 | **部分**。测试／源码。先覆盖编号、重复引用、无定义和跳转返回。 [display.go](../../go-notes-app/internal/mdedit/display.go#L551) · [input.go](../../go-notes-app/internal/mdedit/input.go#L729) | **已完善**。Ctrl+点击或右键可跳到定义，右键可返回最近的有效引用。定义缺失仍可保留源码。 |
| YAML、文内目录和告警 | 文件头 YAML 可编辑并被图片／导出配置读取。`[toc]` 在 Enter 后变成随标题更新的目录。启用 GitHub 告警后，引用里的五种标记渲染为专用样式。 [YAML](https://support.typora.io/YAML/) · [文内目录](https://support.typora.io/TOC/) · [告警](https://support.typora.io/What%27s-New-1.8/#github-style-alert--callouts) | 识别文件头 YAML、以原文块编辑并隔离其正文解析。大纲和导航轨道存在，未见跟随标题更新的文内 `[toc]` 或告警块专用转换。 | **部分**。测试／源码。对迁移笔记优先验证原文往返，再按实际使用量扩展。 [doc.go](../../go-notes-app/internal/mdedit/doc.go#L212) · [editor.go](../../go-notes-app/internal/mdedit/editor.go#L407) | **待完善**。继续保留 YAML 原文。文内 TOC 和 GitHub 五类告警仍有差距。 |
| HTML、转义与嵌入 | 行内 HTML 可在关闭标签输入后渲染，受支持的块可切换源与预览。部分媒体／嵌入有专门呈现。 [HTML 支持](https://support.typora.io/HTML/) | 有限制地原生显示常用标签、样式、实体、图片和部分块结构，焦点内可见原文。已验证覆盖标准语法和混合示例，媒体嵌入及标签级交互需单独验证。 | **部分**。测试／源码。留意显示为空但源码存在的标签、跨标签选择及 `&amp;`、反斜线转义的删除行为。 [htmlblock.go](../../go-notes-app/internal/mdedit/htmlblock.go#L82) · [fullsyntax_test.go](../../go-notes-app/internal/mdedit/fullsyntax_test.go#L14) | **基线通过**。兼容测试通过。媒体和更广的 HTML 交互仍有差距。 |

### 链接、图片与交换

| 场景 | Typora 的触发与效果 | GoNotes 基线的触发与效果 | 原评审与验收点 | 标准对比状态 |
| --- | --- | --- | --- | --- |
| 创建／编辑／打开链接 | 支持行内、引用、裸 URL、相对／绝对文件路径。点击进入编辑，Ctrl+点击打开外链、文件或标题。同名标题可加编号后缀，支持跨文件锚点，缺失文件可提示创建。 [链接](https://support.typora.io/Links/) · [Markdown 参考](https://support.typora.io/Markdown-Reference/#links) | 普通点击进入链接范围时可显露地址。Ctrl+K 创建或选地址，Ctrl+点击和右键可以打开。已支持文内按标题文本构造锚点，跨文档打开前会丢弃片段。 | **有缺陷**。测试／复现／源码。带空格地址选区、跨文件和重名目标见 R05、R06。 [format.go](../../go-notes-app/internal/mdedit/format.go#L189) · [app.go](../../go-notes-app/internal/nativeui/app.go#L1926) | **已完善**。Ctrl+K 选中完整行内目标，右键提供编辑入口。跨文件锚点、重名标题后缀及 Unicode 路径有回归。引用链接 Ctrl+K 可改引用标签，定义地址仍从源码编辑。 |
| 图片插入／附件 | 可手写、快捷键或选文件、批量拖放、位图粘贴。可设复制目录、相对路径或上传策略。 [图片](https://support.typora.io/Images/) | 支持 Markdown 图片、位图及图片文件粘贴／拖放。已保存笔记写入相邻 `assets`，未保存时写临时目录并引用绝对路径。拖入文本文件走打开文件，拖目录走切换库。 | **具备，失败反馈待补**。测试／源码。图片保存失败、异名文件的路径写法、另存后的附件可移植性见 R07。 [format.go](../../go-notes-app/internal/mdedit/format.go#L638) · [app.go](../../go-notes-app/internal/nativeui/note_images.go#L19) | **已完善**。Ctrl+Shift+I 插入图片语法，拖放和粘贴复用同一路径及替代文本转义，部分失败有提示。普通笔记首存及跨目录另存复制 GoNotes 管理的内联图片。 |
| 调整／管理图片 | 点击可改源码，有移动、复制、重命名与删除入口。HTML `img` 可设宽高及缩放。 [图片](https://support.typora.io/Images/) · [图片尺寸](https://support.typora.io/Resize-Image/) | 图片原位预览，进入其范围后可编辑地址和替代文本。支持部分 `img` 尺寸写法。未见可视尺寸、替换文件、定位附件或针对图片的右键操作。 | **部分**。测试／源码。先保证替代文本、路径、缩放和撤销，再评估附件管理入口。 [display.go](../../go-notes-app/internal/mdedit/display.go#L526) · [assets.go](../../go-notes-app/internal/mdedit/assets.go#L56) | **部分完成**。右键可以直接选中图片地址进行编辑。自由拖缩、附件移动／重命名工具仍有差距。 |
| 复制、剪切与粘贴 | 默认复制可同时写 HTML、RTF、纯文本，纯文本可配置为 Markdown。Ctrl+Shift+C 复制 Markdown，Ctrl+Shift+V 原样粘贴。普通粘贴优先 HTML，无 HTML 时使用纯文本或 Markdown。 [复制粘贴](https://support.typora.io/Copy-and-Paste/) | 复制使用选区源片段作为文本和 Markdown，并重解析该片段生成 HTML。粘贴按 Markdown、PNG／图片文件、富 HTML、文本的顺序尝试。支持纯文本与源码模式粘贴。 | **有缺陷**。测试／复现。只选格式内部会丢样式，表格和图片粘贴也需按上下文校验，见 R04、R07。 [format.go](../../go-notes-app/internal/mdedit/format.go#L594) · [format.go](../../go-notes-app/internal/mdedit/format.go#L771) | **已完善**。局部粗体、斜体、删除线、代码和链接的富文本片段保留格式，Ctrl+Shift+C 显式复制 Markdown。已转义竖线和 CRLF 粘贴得到正确单元格文本。RTF 及跨应用剪贴板待验。 |
| 保存、重开与冲突 | Windows/Linux 有自动保存及草稿恢复入口。 [自动保存](https://support.typora.io/Auto-Save/) · [版本和恢复](https://support.typora.io/Version-Control/) | 正文落盘为 Markdown，编辑器报告变更，应用跟踪版本、检查外部修改并保存草稿。测试覆盖保存重开、空行、较新改动仍保持待保存。 | **具备**。测试。后续结构操作应与保存确认、外部修改冲突、LF／CRLF 回写联测。 [save.go](../../go-notes-app/internal/nativeui/save.go#L59) · [save_test.go](../../go-notes-app/internal/nativeui/save_test.go#L13) | **已完善**。普通笔记另存时处理 GoNotes 管理的图片并保留更晚编辑，目标存在同名异内容图片时拒绝覆盖。Windows 正式构建确认编辑和撤销后均可落盘。 |

## GoNotes 代码评审

以下 P1 影响日常编辑的正确性或结果完整性。P2 为常见边界和交互一致性。现有测试通过与定向复现并存，新增回归时应断言最终源码、重新解析后的结构及光标／选区。

| 编号 | 优先级与证据 | 用户可见问题和根因 | 修复验收 | 本轮修订状态 |
| --- | --- | --- | --- | --- |
| R01 | P1 · 复现 | 对合法表格 `AA &#124; BB`、`--- &#124; ---`、`CC &#124; DD`，第一列左右插列结果相同，均变成 `AA &#124;   &#124; BB`。删除首列和设首列左对齐均无变化。`splitRow` 只返回竖线偏移，三种列操作都把竖线下标当列下标，隐含存在外侧竖线。在短行上也会把缺省格与实体格混在同一套插入逻辑里。 [format.go](../../go-notes-app/internal/mdedit/table_commands.go#L96) | 用解析所得单元格及虚拟边界计算列操作。带／不带左右边线、稀疏行、转义竖线、引用内表格及最后一列均保持其余内容和列对齐。操作一次撤销，重开后列数和内容正确。 | **已修复**。按解析器源行拆出真实单元格，重写受影响的表格行并保留容器前缀及原单元格内容。测试覆盖有／无外侧竖线、转义竖线、引用表格，以及列移动和一次撤销。 [table_commands.go](../../go-notes-app/internal/mdedit/table_commands.go#L81) |
| R02 | P1 · 复现＋源码 | 501 个相同词只产生 500 个命中。替换全部复用这批结果，完成提示只报已替换数，剩下的命中仍留在文档。`findHits` 用同一个上限约束 UI 和实际替换。 [app.go](../../go-notes-app/internal/nativeui/search.go#L211) · [app.go](../../go-notes-app/internal/nativeui/search.go#L264) | 结果列表可分批显示，计数和全部替换覆盖所有命中。用 499、500、501、数千处验证，且一次撤销全部变更。 | **已修复**。完整匹配偏移供计数和替换使用，片段预览仅为可见行构建。1200 个命中全部替换，一次撤销恢复。 [search.go](../../go-notes-app/internal/nativeui/search.go#L211) · [search_test.go](../../go-notes-app/internal/nativeui/search_test.go) |
| R03 | P1 · 复现 | 在 `甲乙丙` 选中 `乙` 后 Enter，源码为 `甲\\n\\n丙`。第一次撤销只回到 `甲丙`，第二次才恢复文本。`enter` 先调用已经提交的 `deleteSelection`，再提交换行或块编辑。应用的变更监听也会看到中间文档。 [edit.go](../../go-notes-app/internal/mdedit/edit.go#L322) · [edit.go](../../go-notes-app/internal/mdedit/edit.go#L702) | 一次操作只产生一条撤销记录和一个已提交的文档变更。一次 Undo 恢复原文和原选区方向，Redo 完整重放。覆盖 Shift+Enter、列表、引用和跨块选区。 | **已修复**。选区删除和后续块操作可以内部重新解析，外部只接收一次变更通知。覆盖反向选区、列表、跨段、Shift+Enter、Undo 和 Redo。 [history.go](../../go-notes-app/internal/mdedit/history.go#L152) · [interaction_regression_test.go](../../go-notes-app/internal/mdedit/interaction_regression_test.go) |
| R04 | P1 · 复现 | 选中 `这是 **粗体** 文本` 里的 `粗体`，复制的 HTML 为 `<p>粗体</p>`，粗体丢失。另一个独立复现是选中含一个反引号的 `a&#96;b` 再切换行内代码，输出的单反引号边界只把 `a` 显成代码。前者对选区的裸源码独立解析，后者用固定长度边界包选区。 [format.go](../../go-notes-app/internal/mdedit/format.go#L60) · [format.go](../../go-notes-app/internal/mdedit/format.go#L594) | 分别修复复制投影和行内标记构造。富文本复制保留局部粗体、嵌套和链接，并明确纯文本与 Markdown 的剪贴板语义。行内代码按内容选择边界长度及所需填充，要求重新解析后整个选区是一个代码跨度。 | **已修复复现用例**。复制恢复跨越两个选区边界的常见 Markdown 行内格式，新增复制为 Markdown。行内代码边界随正文中连续反引号的最大长度变化。HTML 内联特殊样式、完整引用定义复制和系统级剪贴板兼容继续单独验证。 [clipboard_selection.go](../../go-notes-app/internal/mdedit/clipboard_selection.go) · [format.go](../../go-notes-app/internal/mdedit/format.go) |
| R05 | P2 · 复现 | 在 `[图片](<./a b.png> "title")` 内按 Ctrl+K，仅选中 `<./a`。快捷键从最后一个 `](` 后按空格／双引号截断，无法识别角括号路径、转义和合法可选标题。 [format.go](../../go-notes-app/internal/mdedit/format.go#L189) | 从链接语法计算目标范围，测试空格、转义、括号、单双引号及引用定义。改地址后保留标签、标题和其他字符。 | **已修复行内目标，引用编辑部分完成**。以链接文本的解析范围为起点，区分尖括号地址、裸地址、平衡括号与可选标题。完整引用可选中引用标签，定义地址仍在源码中编辑。 [format.go](../../go-notes-app/internal/mdedit/format.go#L220) |
| R06 | P2 · 源码 | `other.md#section` 会打开文件，但当前路径在打开前截去 `#` 片段。文内锚点逐标题比简单 slug，重名标题没有按顺序分配后缀，百分号编码的中文片段也缺少解码步骤。 [app.go](../../go-notes-app/internal/nativeui/app.go#L1926) | 文内及跨文件共用锚点解析，打开回调完成后跳到对应标题。验收中文、编码空格、重复标题、锚点缺失、取消打开及文件保存冲突。 | **已修复**。跨文件异步打开成功后跳转，文内与跨文件共用锚点匹配。测试打开含空格及井号的文件名并跳到第二个重名中文标题。未找到标题时提示。 [markdown_links_images_test.go](../../go-notes-app/internal/nativeui/markdown_links_images_test.go#L11) |
| R07 | P2 · 源码 | 位图或图片文件粘贴失败会继续尝试其他剪贴板格式，却没有图片失败提示。拖放保存失败会回退到绝对路径。`InsertImage` 和拖放存在不同的路径／替代文本拼装，文件名含括号、方括号、百分号、`#` 时值得检查。对单元格粘贴一律替换管道并压平 LF，已转义管道及 CRLF 需要覆盖。 [format.go](../../go-notes-app/internal/mdedit/format.go#L280) · [format.go](../../go-notes-app/internal/mdedit/format.go#L638) · [format.go](../../go-notes-app/internal/mdedit/format.go#L771) | 统一序列化图片链接与附件失败提示。验证多图部分失败、重名、另存与重开、文件名特殊字符、单元格内粘贴。决定是否支持 TSV 多格粘贴，并明确单格换行和视觉效果。 | **已修复主要路径**。统一附件转义及失败反馈，单格仅转义未转义的竖线，CRLF 只变一个空格。首存与跨目录另存迁移受管附件，保留后续编辑及磁盘和附件冲突处理。引用式图片、任意手写路径与 TSV 多格粘贴仍有差距。 [note_images.go](../../go-notes-app/internal/nativeui/note_images.go) · [image_paths.go](../../go-notes-app/internal/mdedit/image_paths.go) |
| R08 | P2 · 复现 | 搜索两个空格返回零条。源码 `中文 ABC K` 搜索 `abc` 返回零条，改掉 `K` 后命中一条。原因是查询先 TrimSpace，全文小写产生长度变化时整体退回区分大小写。源码搜索还能命中隐藏标记，视觉选区和替换范围可能不清楚。 [app.go](../../go-notes-app/internal/nativeui/search.go#L264) · [editor.go](../../go-notes-app/internal/mdedit/editor.go#L698) | 保留用户输入的空白，大小写折叠保持原始 UTF-8 偏移。对隐藏标记和链接目标命中提供明确定位方式。按需补全词、大小写和正则，不阻塞正确性修复。 | **已修复**。保留空白查询，并用 Unicode 正则匹配保持源字节偏移。增加可选大小写、全词及正则。命中隐藏标记时可跳到源码。 [search.go](../../go-notes-app/internal/nativeui/search.go#L251) · [search_test.go](../../go-notes-app/internal/nativeui/search_test.go) |
| R09 | P2 · 源码＋微基准 | 解析器可增量更新单次改动，可见区也已虚拟化，但 `replace` 每次拼接源字符串，富文本同步仍重建整篇叶节点列表。多范围操作或 Undo 还会退回整篇解析。开启查找时，文档变化又会触发全文查询。 [history.go](../../go-notes-app/internal/mdedit/history.go#L56) · [editor.go](../../go-notes-app/internal/mdedit/editor.go#L407) · [app.go](../../go-notes-app/internal/nativeui/search.go#L99) | 先测 480 KB 和 1 MiB 文档中段打字、连按退格、跨块格式化、查找打开时输入及 IME 上屏，记录延迟和分配。用实测定位最重步骤，复用可见布局与未受影响的解析结果。 | **部分完成**。避免预构建所有搜索预览，绘制以有序匹配范围定位可见文段。输入仍会拼接源码和重建富文本叶节点，打开搜索时仍需匹配全文。本轮保留原编辑器架构，用同机构建采样核对滚动与工作集。 [search.go](../../go-notes-app/internal/nativeui/search.go#L301) · [paint.go](../../go-notes-app/internal/mdedit/paint.go#L96) |

## 原始验收计划

| 顺序 | 需求 | 完成条件 |
| --- | --- | --- |
| 1 | 可靠编辑与可恢复的源码变更 | R01–R04 的复现用例变为回归测试。对表格、选区替换、富文本交换逐项断言源文和显示。一条用户命令只需一次撤销。另加原文往返样本，检查 CRLF、末尾换行、原有列表编号、未知块和未操作区域。 |
| 2 | 链接、图片、查找的原位闭环 | 同一份样本作 Ctrl+K 改地址、Ctrl+点击跳转、贴图／拖图、图像失踪和全文替换，检查反馈、定位、撤销、保存重开。台架分别使用 Explorer、浏览器、记事本和 Word 或其他富文本编辑器，直接检查系统剪贴板和落盘的 Markdown。 |
| 3 | 键盘优先与平台验证 | 在 Windows 以同一合成文档走键鼠操作。覆盖 100% 与高 DPI、宽窄窗口、嵌套列表、最后一行表格续写、多个图块间导航、中文与英文混输、emoji／组合字符、选择后切到源码、组字期间用按钮切换以及候选窗定位。对 Typora 现行版本仅补采官方未说明的关键边界，例如空项退出、跨块选择、格式范围、撤销和模式切换。 |
| 4 | 交互性能门槛 | 在相同数据、构建和默认渲染后端下比较前后。遵循仓库规则，480 KB 连续滚动 7 秒至少三个进程，每次平均 CPU ≤8%，另记峰值。30 次混合文档切换和 50 张不同图片用五个新进程测 5 秒和 30 秒稳定工作集 ≤100 MiB，另记 Private Bytes。键入延迟补采中位数与 P95，尤其记录打开查找后的输入。 [仓库性能约定](../../AGENTS.md) |
| 5 | 高价值体验补齐 | 结构安全后再评估表格原位工具条和行列重排、可编辑链接／图片入口。按真实文档的使用频率决定目录、告警、脚注跳转、清除格式和代码语言选择，避免一次扩大编辑语法范围。 |

## 基线验证记录

- 在 Windows amd64、Go 1.27.3、`CGO_ENABLED=0` 下运行 `go test ./internal/mdedit ./internal/mdoc ./internal/nativeui -count=1`，三个包通过。现有测试覆盖 CommonMark 示例、混合语法显示、虚拟布局、原位编辑、源码模式、模拟 IME 和保存重开。MyGo `ui.Tester` 在无窗口环境中驱动应用，不覆盖系统窗口事件和实际跨应用剪贴板。 [spec_test.go](../../go-notes-app/internal/mdedit/spec_test.go) · [source_test.go](../../go-notes-app/internal/mdedit/source_test.go) · [e2e_flow_test.go](../../go-notes-app/internal/nativeui/e2e_flow_test.go)
- 查看了 GoNotes 无窗口渲染截图。混合样本可见标题、嵌套列表、任务勾选、引用、代码高亮及公式。单元格样本可见格内光标，代码样本可见语言标签和代码内光标。 [editor_test.go](../../go-notes-app/internal/mdedit/editor_test.go#L135)
- 临时 Go overlay 测得 R01–R05 的复现数据、R08 的搜索行为和正文 Shift+Enter 的 LF 输出。R02 直接测得 500 命中，全部替换影响根据调用路径判定。临时测试打印或断言观察值，测试通过表示成功捕捉现状。R06、R07 保留源码级证据，待桌面复测。
- 约 1 MiB 合成长文、Windows i5-10210U，现有微基准各执行 3 次。增量同步约 7.07 ms／5.39 MB 分配每次，修改并重布局约 8.23 ms／5.39 MB，编辑并推进无窗口一帧约 11.51 ms／7.69 MB。数值用于定位下一轮测量，桌面延迟、滚动 CPU 与稳定工作集仍按上述门槛单独测。 [sync_bench_test.go](../../go-notes-app/internal/mdedit/sync_bench_test.go)

## 本轮验证记录

- Windows amd64、Go 1.27.3、`CGO_ENABLED=0`。`go test ./... -count=1`、`go vet ./...` 和 `pwsh -NoProfile -File scripts/build.ps1` 通过。主编辑器通过原有语法、IME 模拟、模式切换、视口与保存回归。新增用例覆盖导入表格、原位菜单、反向选区回车、局部格式复制、行内代码、重复中文锚点、附件迁移、最新编辑防丢失和 1200 个命中全部替换。
- 正式 Windows 构建在隔离配置下打开合成 Markdown。键盘选中正文中间的汉字后按 Enter，保存得到两个 LF 和正确正文。按一次 Ctrl+Z 后保存恢复原文。Ctrl+/ 切换至源码后在同一段内按 Enter，保存只写一个 LF。该验证读取实际磁盘文件。
- `ui.Tester` 验证表格工具条和脚注返回菜单可用，覆盖源码定位时对隐藏链接目标的准确选区。正式 EXE 另在 Windows 中文布局中输入拼音，上屏「你好」后保存，一次 Ctrl+Z 恢复原文。组字中切换按钮由模拟 IME 用例覆盖。候选窗位置、跨应用剪贴板和 Explorer 拖放仍需桌面复核。对照继续使用已有 Typora 官方资料。

### Windows 同机工作集

使用同一台机器、同一版 MyGo 与相同默认渲染后端，通过 `scripts/build.ps1` 生成基线和修订版。每个版本在各场景使用 5 个新进程。混合场景切换 30 次，图像场景切换 50 张不同图像，保持最后一篇打开并自然回收。表中为各组最大值，单位 MiB。

| 构建 | 场景 | 5 秒工作集 | 30 秒工作集 | 稳定 Private Bytes | 过程工作集峰值 |
| --- | --- | ---: | ---: | ---: | ---: |
| 基线 `eaac8f8` | 混合笔记 | 96.71 | 95.73 | 100.94 | 97.08 |
| 修订版 | 混合笔记 | 96.86 | 96.09 | 101.06 | 97.19 |
| 基线 `eaac8f8` | 50 张不同图像 | 98.73 | 98.43 | 102.38 | 105.31 |
| 修订版 | 50 张不同图像 | 98.77 | 98.46 | 102.80 | 103.75 |

修订版 5 秒与 30 秒工作集都在 100 MiB 门槛内。50 张图像场景的过程峰值超过 100 MiB，稳定采样仍达标。

### Windows 同机滚动 CPU

正式构建在 96 DPI、1184×780 窗口下运行，渲染后端沿用应用默认设置。480,000 字节长文连续滚动 7 秒，共发送 210 个滚轮刻度。每个构建启动 3 个新进程测长文。普通文本和图文各加一个新进程。平均值以进程 CPU 时间差除以墙钟时间及 8 个逻辑处理器数。

| 场景 | 基线平均 CPU | 修订版平均 CPU | 基线 250 ms 峰值 | 修订版 250 ms 峰值 |
| --- | --- | --- | ---: | ---: |
| 480 KB 长文，3 轮 | 3.93%、3.57%、3.88% | 4.38%、3.82%、3.74% | 7.00% | 8.58% |
| 普通文本，1 轮 | 2.87% | 2.59% | 6.23% | 4.69% |
| 图文，1 轮 | 2.40% | 2.34% | 3.93% | 3.93% |

修订版长文每轮平均低于 8%。最高 250 ms 峰值为 8.58%，按约定单独记录。各场景结束 2 秒后，余下采样窗的进程 CPU 读数为 0%。文档切换另以实际文件打开、5 秒和 30 秒工作集验证。

### 长文键入延迟

用相同的混合 Markdown 和 `ui.Tester` 测普通正文中段，从输入一个字符到处理完一帧。每行丢弃 4 次预热，取 30 次，查找开启时每篇有一处命中。以下为单轮结果，单位 ms。真实桌面呈现延迟、跨块格式化、连续退格和组字期间的延迟仍需分别测量。

| 文档与查找状态 | 基线中位数 / P95 | 修订版中位数 / P95 |
| --- | ---: | ---: |
| 约 480 KiB，关闭查找 | 10.07 / 12.85 | 11.48 / 15.00 |
| 约 480 KiB，开启查找 | 13.83 / 14.98 | 12.42 / 17.53 |
| 约 1 MiB，关闭查找 | 24.17 / 29.44 | 25.32 / 29.70 |
| 约 1 MiB，开启查找 | 29.68 / 34.67 | 24.20 / 30.92 |

开启查找的 1 MiB 场景此次下降，约 480 KiB 两种状态的 P95 均升高。该测量支持本轮按「部分完成」保留 R09。滚动与稳定工作集验收通过，键入测试仍有波动，全文解析／布局路径还需进一步定位。
