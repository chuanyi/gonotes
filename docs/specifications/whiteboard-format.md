# GoNotes Markdown 白板格式 v2

GoNotes 白板使用 `.whiteboard.md` v2。页面、对象、连线和标签可在 Markdown 源码中直接阅读和修改。画布操作和源码编辑使用同一份文档，共用撤销、自动保存和磁盘版本检查。 [白板用法](../../go-notes-app/README.md#markdown-白板)

## 示例

```markdown
<!-- whiteboard:2 -->
# 发布流程

白板用于讨论上线步骤。

## page @release 主流程

### box @review
- at: 0,0
- color: blue
- fill: semi

> 提交评审
> 检查发布清单。

### box @deploy
- at: 400,0
- color: green
- fill: semi

> 发布上线

### edge @approval
- from: @review.e
- to: @deploy.w

> 评审通过
```

[双页可打开样例](../../go-notes-app/internal/whiteboard/testdata/release-v2.whiteboard.md)

## 文档语法

- 编码为 UTF-8，可以使用 LF 或 CRLF。第一行必须为 `<!-- whiteboard:2 -->`，第二行必须是非空的 `# 标题`。紧随其后的 `- grid: 数值` 可设置网格大小，默认 10。
- `## page @id 页面名` 声明页面。至少有一页，页面可以为空。`### 类型 @id` 声明最近一页中的对象。声明从第 1 列起，需要是顶层 Markdown 标题。围栏内、列表内和引用块内的类似文字保留为普通内容。
- ID 区分大小写，匹配 `[A-Za-z0-9][A-Za-z0-9_-]*`，整个文件唯一。引用加 `@`。允许先写引用后声明对象。改变标题和标签时保留 ID。
- 属性逐行紧跟声明，格式为 `- key: value`。同一个键只能写一次，`segment` 可以重复。数值为有限十进制数，可用科学计数法。布尔值为 `true` 或 `false`。未知或不适用于对象的属性报错。
- 对象属性后的直接相邻引用块是正文，前面允许一个空行。每行使用 `> 内容`，用单独的 `>` 表达正文中的空行。画布显示原始字符。普通 Markdown 阅读器按它自己的引用规则渲染。说明文字可以用单独的普通 Markdown 段落或标题，紧随声明的普通列表应先留一个空行。
- 页面按声明顺序排列。对象按同一父容器内的声明顺序从底到顶。允许用 `in: @容器` 指向同一页的 `frame` 或 `group`，父链不得成环。对象自动归属最近声明的页。
- `at: x,y` 使用父容器局部坐标，页顶层对象使用页面坐标。向右为正 x，向下为正 y。`size: w,h` 表示正宽高。`rotate` 是顺时针角度，默认 0。`opacity` 范围为 0 到 1，默认 1。`locked` 默认 false。

## 对象

| 类型 | 必填和默认值 | 其他属性和正文 |
|---|---|---|
| `box` | `at`。尺寸默认 `240,120`，形状默认 `rectangle` | `size`、`shape`、`scale`、`grow`、`url`、`flip-x/y`。引用块是标签 |
| `note` | `at`。颜色默认黄色，基准宽度为 200 | `scale`、`grow`、`font-adjust`、`url`。引用块是正文 |
| `text` | `at`。自动按文字宽度计算尺寸 | `width` 固定换行宽度，`scale` 缩放。引用块是正文 |
| `frame` | `at`、`size` | 引用块是框架名称 |
| `group` | `at`。边界从成员计算 | 成员用 `in` 指向群组 |
| `edge` | `from`、`to`。默认直线、尾端无标记、末端箭头 | 引用块是标签，端点及路由见下文 |
| `line` | `at`、`points`。至少两个点 | `curve: smooth` 生成平滑曲线，默认 `straight`。点在对象局部坐标中，例如 `0,0 40,20 100,0` |
| `stroke`、`highlight` | `at`、至少一个 `segment` | 格式如 `segment: free 0,0 8,4 15,5`，段型为 `free` 或 `straight`。点也可以附带 `0..1` 压力分量，同一段内维数一致。默认按有无三维点判定 `pen`，可显式设置。支持 `scale`、`scale-xy`，`stroke` 另支持 `closed` |
| `image` | `at`、`size`、`src` | `alt`、`url`、`flip-x/y`、`crop`、`crop-circle`。裁剪格式如 `0.1,0.1 0.9,0.9`，使用归一化左上角与右下角 |
| `link` | `at`、HTTP(S) `url`，尺寸默认 `240,120` | 引用块是卡片标题。链接卡片在画布上显示标题，网址仍可在源码中编辑 |

形状值采用画布工具栏的几何类型。颜色使用 godraw 调色板，例如 `black`、`blue`、`green`、`yellow`。普通有色对象默认黑色。`weight` 可取 `s`、`m`、`l`、`xl`，默认 `m`。`dash` 可取 `draw`、`solid`、`dashed`、`dotted`，默认 `draw`。`fill` 可取 `none`、`semi`、`solid`、`pattern`、`fill`、`lined-fill`，默认 `none`。

`box`、`note`、`text`、`edge` 可选 `font`，取 `draw`、`sans`、`serif`、`mono`，默认 `draw`。`box`、`note`、`edge` 可设 `label-color`。`box`、`note` 支持 `align` 和 `valign`，默认 `middle`。独立文本支持 `align`，默认 `start`。对齐可取 `start`、`middle`、`end`。默认正比例缩放为 1，额外文本高度 `grow` 默认 0。

### 连线

| 端点 | 意义 |
|---|---|
| `@review` | 自动依目标的边界计算端点 |
| `@review.e` | 固定在目标包围盒右侧中点，另有 `.n`、`.s`、`.w` |
| `@review(1,0.35)` | 指定目标局部包围盒内的归一化锚点 |
| `240,62` | 自由端点，坐标相对于连线的父容器 |

两端可以混用。引用必须指向同页上另一个对象，可以跨同页容器。可选 `at` 给出变换原点，默认 `0,0`。可选 `bend` 表达弧线弯曲量，或用 `route: elbow` 表达折角，两者互斥。通过 `heads: none,arrow` 指定首末标记，支持 `none`、`arrow`、`triangle`、`square`、`dot`、`diamond`、`inverted`、`bar`、`pipe`。

`label-at` 和 `elbow-at` 接受 0 到 1 的数值，默认 0.5。精细端点可以保留 `from-exact`、`to-exact`，以及 `from-snap`、`to-snap`。吸附类型默认 `none`。绑定展开时可用 `from-point`、`to-point` 保留原备用坐标，坐标同样属于连线父容器。普通手写图无需为这些值补默认值。

### 图片来源

在桌面端，附件路径相对于白板文件所在目录，例如 `../attachments/logo.png`。解析后的路径须在工作区内。通过选图、拖入或粘贴添加的图片保存到白板同级的 `assets/`，源码中的 `src` 记录相对路径，例如 `assets/whiteboard-….png`。白板另存或在侧栏移动到其他目录时，GoNotes 会复制这些图片。相对路径读取支持最大 25 MiB 的普通图片文件，本地图片在画布中异步解码。已有 `data:image/...;base64,...` 来源可以继续读取。HTTPS 图片链接可以保存在白板中，画布会显示占位。

## 在 GoNotes 中试用

在工作区打开上面的双页样例，点击「源码」查看或修改。切回白板时，GoNotes 校验页、对象和引用。格式有误时保留源码，并提示具体问题。

## 自动化编辑约定

按对象 ID 定位编辑。改文案更新引用块，移动常规对象更新 `at`，换容器更新 `in` 并按目标坐标系换算坐标。添加连接写一个 `edge` 声明。删除被引用对象时，在同一次修改中删掉对应的边或改用自由端点。切回白板时 GoNotes 会检查引用、页和容器。画布保存只改受影响的属性或结构，普通 Markdown 说明随文档保留。

格式借用了 JSON Canvas 的稳定节点 ID、显式位置和端点引用，也让 Mermaid 式的短连线表达能用于自由布局的白板。 [JSON Canvas 1.0](https://jsoncanvas.org/spec/1.0/) · [Mermaid 流程图语法](https://mermaid.js.org/syntax/flowchart.html) · [CommonMark 0.31.2](https://spec.commonmark.org/0.31.2/)
