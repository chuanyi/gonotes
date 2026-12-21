# Markdown 编辑交互规则与 Typora 对照结论

> 历史记录。文中的版本、测量结果与待办仅对应当时的环境。当前行为请查阅[文档索引](../README.md)。

## 段首换行与续行复测

- 本机 Typora 在文件首段和后续非空段首按 Enter，光标随原文下移。在 Alpha 前操作后输入 1 得到 1Alpha。二级标题的 Enter 和 Shift+Enter 都保持在标题文字前。引用首段 Enter 在引用内增加空段。
- 在 Beta 前按 Shift+Enter，文字下移一个行高，键入 2 得到 2Beta。保存为三个连续换行，另开副本后只显示普通段距。空段上 Shift+Enter 再输入 3 时位置稳定。
- 无序项 Beta 开头 Shift+Enter 后，项目符号仍在上行，Beta 跟随光标移到续行。再按 Enter 得到一个空项和一个 Beta 项。有序项和任务项开头 Enter 后，光标都在原文前，有序项沿用源码编号。
- Gamma 和 Delta 之间原有单换行，在 Delta 行首 Enter 后保存为两个换行。不要把自动折行当成物理换行。


## 空段删除与光标位置复测

- 在 hello、空段、world 三段中，world 开头退格后仍停在 world 开头。在空段退格回到 hello 末尾，Delete 前进到 world 开头。
- 文件开头空段按 Backspace 或 Delete 都移至首段文字开头。文末空段 Delete 后仍在原处，保存确认 End 后两个换行保留。Backspace 则返回上一段末尾。
- 二级标题后的空段退格落在标题末尾。围栏代码或表格后的正文开头退格只移除空段，表格样本继续键入 1 得到 1Next。引用内空段 Delete 停在后段文字前。两列表项隔着空段时，第二项开头退格先去除列表标记，光标保持在该项文字前。


## 连续空行复测（取代旧记录中关于全部折叠的描述）

本机 Typora 打开独立 Markdown 样本。正文间 1 至 6 个换行对应约 25、38、38、76、76、113 px。五个换行处连续两次 Enter，光标每次下移约 38 px，保存后为九个换行。
文件首尾各放 1、2、3、4 个换行，首行位置和文末光标分别多出 0、1、1、2 个段落。二级标题和表格后四个换行均有额外留白。两列表项间四个换行、同一引用内三个仅含引用标记的行均多出一个段落。围栏代码中三个空行全部显示。


## 历史对照（仅适用于当时的短分隔样本）

对照日期 2026-12-11。对象是 [markdown-editor-interaction-rules.md](../specifications/markdown-editor-interaction-rules.md)。结论以本机 Typora 实测为准，方向是按 Typora 收敛：所见即所得模式不逐行显示源码分隔符。

## 结论

规范 14 条描述里有 11 处与 Typora 不一致。根因只有一个：**规范把 Typora 源码模式的空行行为，写成了所见即所得模式的验收标准**。其余几处是独立差异（软换行处 Enter、有序列表编号、行首空格可见性、撤销粒度）。

按 Typora 收敛后，实现侧要放弃「空白源码行是可点击、可输入、可逐行删除的编辑行」这一设计；普通分隔只影响段距，额外的完整空段落按复测结论处理。

## 验证方法

- 环境：Windows，Typora 1.0.4，本机配置 `strict_mode=true`、`line_ending_crlf=true`。
- 每个场景：按字节写入测试文件（LF）→ 启动 Typora 打开 → 注入键盘或鼠标操作 → 截图 → Ctrl+S → 读回磁盘字节。共 90 多个场景。
- 输入方式：键盘用虚拟键注入，文字用 Unicode 注入以绕开本机中文输入法的候选窗；点击按窗口矩形换算屏幕坐标。
- 未覆盖：CRLF 文件、关闭严格模式、真实输入法上屏、表格与图片等本规范范围外的内容。

## Typora 的空行模型

这是理解全部差异的前提。

- 所见即所得模式下，段落之间的一到两个物理空行**不渲染、不可点击、方向键直接跳过**。三个及以上物理空行见复测。
- 引用内和列表项内单个分隔空行同样不可见、不可定位，输入一律落到下一个可见行。
- **文末两个换行**渲染成一个空段落，可以点击、可以输入。
- 源码模式（Ctrl+/）下空行才是可编辑行：光标能停在空行上，输入填入该行，Backspace 一次删一个空行，Enter 只写一个 LF。

## 差异清单

| 规范位置 | 规范说法 | Typora 实测 | 结论 |
| --- | --- | --- | --- |
| 第 9 行 正文中按 Enter | 已有换行可以复用；`alpha\nbeta` 行尾 Enter 后输入 x 得 `alpha\n\nx\nbeta`，beta 仍是新段的后续行 | Enter 把软换行升级为段落分隔：`alpha\nbeta` → `alpha\n\nbeta`，光标紧贴 beta，输入 x 得 `alpha\n\nxbeta` | 相反 |
| 第 9 行 | 一次 Enter 只增加一个可见的空白输入位置 | 软换行处 Enter 不新增可见行；两段之间 Enter 源码净增两个换行（`alpha\n\nbeta` → `alpha\n\n\n\nbeta`） | 可见行 +1 成立，「复用」不成立 |
| 第 11 行 点击已有空行后输入 | 光标落到该行源码位置；`alpha\n\nbeta` 输入 x 得 `alpha\nx\nbeta`；`alpha\n\n` 填入 x 得 `alpha\nx\n` | 没有空行落点。点击段间落到最近文本行，输入得 `alpha\n\nxbeta` 或 `alpha\n\nbetax`；文末空行是空段落，输入得 `alpha\n\nx\n` | 整条不成立，实为源码模式行为 |
| 第 12 行 文末按 Enter | 新段输入位与「点中已有空行」是两种编辑操作，光标位置应能体现区别 | 不存在第二种操作 | 前提不成立 |
| 第 16 行 引用或列表项自己的空行 | 在该空行输入沿用该层标记或缩进 | 引用内 `>` 空行、列表项内空行不可见，方向键和点击都到不了；输入落到下一可见行 | 整条不成立 |
| 第 17 行 引用或列表外的空行 | 空行输入得 `> alpha\n\nx\nbeta` | 无空行输入位；段首输入得 `> alpha\n\nxbeta`。块归属（引用只含 alpha）正确 | 结果形态不符 |
| 第 18 行 空行手输或粘贴块标记 | 后续文字保持原有归属，`alpha\n\n- item\n\nbeta` | 在空段落里成立；在已有段落段首输入或粘贴会吸收该段并吞掉一个空行（`alpha\n\n- xbeta`） | 只在空段落成立 |
| 第 20 行 列表项尾 Enter | 有序列表继续编号 | 源码不递增：`1. item` → `1. item\n1. x`，`3. item` 连续两次 Enter 得 `3. item\n3. x\n3. y`；序号递增只发生在渲染层 | 相反 |
| 第 24 行 空行边界删除 | 光标在空行边界时 Backspace 或 Delete 一次删除该空行 | 没有空行光标位；段首 Backspace 或段尾 Delete 一次合并两块并消掉全部空行（`alpha\n\n\nbeta` → `alphabeta`） | 整条不成立，实为源码模式行为 |
| 第 26 行 行首空格 | 行首空格在编辑视图中可见，光标随输入移动 | 空格写进源码但视图不显示，文本仍贴左边距，光标不右移 | 相反 |
| 第 27 行 撤销 | 一次结构命令可用一步撤销 | Enter、粘贴、选区回车、模式切换都是一步还原；输入 `> ` 或 `- ` 触发块转换后再输入字符不是一步，要两到三次才还原，中间会留下 `>beta` | 部分不成立 |
| 第 28 行 验收 | 保存重开时核对实际空行能否定位 | 所见即所得模式空行不可定位 | 验收点不成立 |

## 按 Typora 收敛的改写建议

以下措辞可直接替换规范对应条目。

- **第 9 行**：在光标处把当前段落拆成两个段落，光标到后一段开头。段内的软换行会被升级为段落分隔：`alpha\nbeta` 在 alpha 行尾按 Enter 得到 `alpha\n\nbeta`，再输入 x 得到 `alpha\n\nxbeta`。在两个已有段落之间按 Enter 新建一个空段落，源码净增两个换行（`alpha\n\nbeta` → `alpha\n\n\n\nbeta`），界面上只多出一个空段落行。
- **第 10 行**：保持原文，Typora 行为一致。
- **第 11 行**：所见即所得模式没有可编辑的空行。点击段落之间的空白，光标落到最近的文本行（上一行行尾或下一行行首），输入进入该段落，`alpha\n\nbeta` 得到 `alpha\n\nxbeta` 或 `alpha\n\nbetax`。多余空行只保留在源码里，不渲染、不可定位。文末的空行是一个空段落，可以点击和输入，`alpha\n\n` 填入 x 得到 `alpha\n\nx\n`。同一套操作在源码模式下才落到空行本身，`alpha\n\nbeta` 得到 `alpha\nx\nbeta`。
- **第 12 行**：保留文末 Enter 的结果描述，删除「两种编辑操作应体现区别」一句。
- **第 16 行**：引用或列表项内部的空行在所见即所得模式不渲染、不可定位，方向键和点击都跳过它，输入落到下一个可见行（`> alpha\n>\n> beta` 输入 x 得到 `> alpha\n>\n> xbeta`，`- alpha\n\n  beta` 得到 `- alpha\n\n  xbeta`）。源码模式下才沿用该层的引用标记或缩进。
- **第 17 行**：引用或列表之后的空行不提供输入位。在后续段落段首输入时块边界保持不变，`> alpha\n\nbeta` 得到 `> alpha\n\nxbeta`，引用只包含 alpha。
- **第 18 行**：在空段落里输入或粘贴引用、列表时，后续段落保持在块外（`alpha\n\n- item\n\nbeta`）。在已有段落段首输入或粘贴块标记时，该段落整体并入新块，并可能吞掉一个相邻空行（`alpha\n\n\nbeta` → `alpha\n\n- xbeta`）。
- **第 19 行**：保持原文，Typora 行为一致。
- **第 20 行**：列表项尾部 Enter 继续生成同层列表项。有序列表的新项在源码里沿用当前编号（`1. item` → `1. item\n1. x`），序号递增只体现在渲染层。空列表项再按 Enter 退出列表。代码块内 Enter 沿用当前行缩进。
- **第 24 行**：光标在段落交界处按 Backspace 或 Delete 一次合并两个段落，并一次消掉它们之间的全部空行（`alpha\n\nbeta` 与 `alpha\n\n\nbeta` 都得到 `alphabeta`）。文末空段落按 Backspace 或 Delete 得到 `alpha\n`。源码模式下光标停在空行上时，一次只删一个空行。
- **第 25 行**：保持原文，补一句：代码块第一行行首按 Backspace 会拆掉围栏，代码转为普通文本。
- **第 26 行**：普通文本行首输入的空格写入源码但不显示，光标不右移。
- **第 27 行**：Enter、Shift+Enter、粘贴、选区替换、模式切换各占一步撤销，撤销恢复原源码和选区。输入块标记（`> `、`- `）触发的块转换与随后输入的字符分成多步，撤销过程中会留下 `>beta` 这类中间状态，需要两到三次才回到原文。
- **第 28 行**：验收检查源码、Markdown 块的数量和归属、光标或选区位置；保存重开时核对磁盘字节和换行格式。所见即所得模式不要求空行可定位。

## 与 Typora 一致、保持不变

- 段中 Enter 拆成两段，光标到后段开头；文末 Enter 后输入得 `alpha\n\nx`。
- Shift+Enter 在段中、段尾、文末都只插入一个换行。
- 列表项尾 Enter 续写同层列表项。
- 单独输入 `-` 保持段落分隔，再输入空格才成为列表项。
- 段落交界处 Backspace 或 Delete 一次合并成 `alphabeta`。
- 代码块新行 Backspace：一次删一个 Tab（空格缩进时一次删一个空格），再按一次删换行，之后逐字符删；围栏和上一行其余内容保持原样。
- 切换编辑模式不产生正文编辑和撤销记录。

## Typora 有、规范未覆盖

- 空列表项再按 Enter 退出列表（`- item` → `- item\n\nx`）；空引用行再按 Enter 退出引用（`> alpha` → `> alpha\n\nx`）。
- 代码块第一行行首按 Backspace 会拆掉围栏，代码转为普通文本并插入一个零宽空格（`` ```\n\tcode\n``` `` → `\tcode\n`）。
- 段首粘贴或输入块标记时可能吞掉一个相邻空行。

## 关键实测记录

| 场景 | 结果字节 |
| --- | --- |
| `alphabeta` 段中 Enter 后输入 x | `alpha\n\nxbeta` |
| `alpha\nbeta` 行尾 Enter 后输入 x | `alpha\n\nxbeta` |
| `alpha\n\nbeta` 行尾 Enter（不输入） | `alpha\n\n\n\nbeta` |
| `alpha\n\nbeta` 行尾 Enter 后输入 x | `alpha\n\nx\n\nbeta` |
| `alpha\n` 文末 Enter 后输入 x | `alpha\n\nx\n` |
| `alpha\n` 文末 Shift+Enter 后输入 x | `alpha\nx\n` |
| `alphabeta` 段中 Shift+Enter 后输入 x | `alpha\nxbeta` |
| `alpha\n\nbeta` 段尾 Shift+Enter 后输入 x | `alpha\nx\n\nbeta` |
| 源码模式 `alphabeta` 段中 Enter 后输入 x | `alpha\nxbeta` |
| 点击段间靠左后输入 x | `alpha\n\nxbeta` |
| 点击段间靠右后输入 x | `alpha\n\nbetax` |
| `alpha\n\n\nbeta` 段尾按两次 Right 后输入 x | `alpha\n\n\nbxeta` |
| `alpha\n\n` 文末空段落输入 x | `alpha\n\nx\n` |
| `> alpha\n>\n> beta` 方向键或点击后输入 x | `> alpha\n>\n> betax` |
| `- alpha\n\n  beta` 方向键或点击后输入 x | `- alpha\n\n  xbeta` |
| 源码模式 `alpha\n\nbeta` 空行上输入 x | `alpha\nx\nbeta` |
| 源码模式 `alpha\n\n\nbeta` 第一条空行输入 x | `alpha\nx\n\nbeta` |
| `alpha\n\nbeta` 段首 Backspace 或段尾 Delete | `alphabeta` |
| `alpha\n\n\nbeta` 段首 Backspace 或段尾 Delete | `alphabeta` |
| `alpha\n\n` 文末空段落 Backspace 或 Delete | `alpha\n` |
| 源码模式 `alpha\n\nbeta` 空行上 Backspace | `alpha\nbeta` |
| 代码块 Enter 后 Backspace 一次（Tab 缩进） | 删掉整个 Tab |
| 代码块 Enter 后 Backspace 两次 | 删掉换行，回到原状 |
| 代码块 Enter 后 Backspace 三次 | 上一行末字符被删 |
| 代码块 Enter 后 Backspace 一次（四个空格缩进） | 只删一个空格 |
| 代码块第一行行首 Backspace | 围栏被拆掉，插入零宽空格 |
| `- item` Enter 后输入 x | `- item\n- x` |
| `1. item` Enter 后输入 x | `1. item\n1. x` |
| `3. item` 连续两次 Enter 并输入 | `3. item\n3. x\n3. y` |
| 空列表项 Enter 后输入 x | `- item\n\nx` |
| 空引用行 Enter 后输入 x | `> alpha\n\nx` |
| 段首输入 `- x` 或 `> x` | `alpha\n\n- xbeta`、`alpha\n\n> xbeta` |
| 段首粘贴 `- item` | `alpha\n\n- itembeta` |
| 空段落输入 `- x`、`> x` 或粘贴 `- item` | `alpha\n\n- x\n\nbeta`、`alpha\n\n> x\n\nbeta`、`alpha\n\n- item\n\nbeta` |
| 空段落输入单独 `-` | `alpha\n\n-\n\nbeta` |
| 引用外段首输入 x | `> alpha\n\nxbeta` |
| 行首输入两个空格加 x | 源码 `  xalpha`，视图不显示空格 |
| Enter、输入字符、粘贴、选区回车后撤销一次 | 全部还原 |
| 输入 `> x` 后撤销一次、两次、三次 | 无变化、`>beta`、还原 |
| Enter 后输入 x 再撤销一次 | 只撤销输入，保留空段落 |
| 模式切换两次后撤销 | 无变化 |
| 所有场景保存后 | LF 保持不变，多余空行保留 |
