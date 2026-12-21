# GoNotes Web Clipper

GoNotes 的 Chrome 网页剪藏扩展。点击工具栏图标可预览和编辑整页 Markdown，并保存为新笔记。在网页上选中文字后，也可用右键菜单将选区直接追加到默认便签集。两种操作都先写入剪贴板，再打开 `go-notes://clip` 唤起 Windows 桌面端。

## 目录

- `src/`：弹窗、正文提取、选区右键菜单和剪贴板传输的 TypeScript / HTML / CSS。
- `manifest.json`：Manifest V3 配置。
- `scripts/build.mjs`：esbuild 打包脚本。
- `tests/`：验证文章转换、编辑发送、右键选区传输和错误处理。
- `dist/`：构建生成的可加载扩展，不提交 Git。

## 构建与加载

需要 Node.js 与 npm，在本目录执行：

```powershell
npm ci
npm run typecheck
npm run build
```

1. 打开 Chrome 的 `chrome://extensions`。
2. 打开“开发者模式”，点击“加载已解压的扩展程序”。
3. 选择本项目的 **`dist` 目录**，将插件固定到工具栏。
4. 在普通文章网页点击插件，等待 Markdown 生成。
5. 点击 **Add to GoNotes** 将整页保存为新笔记。如浏览器提示，确认打开 GoNotes。
6. 要添加便签，先在 GoNotes 打开目标 `.sticky.md` 文件，在 **设置 → 快记与剪藏** 点击「设当前集合为默认」。在网页上选中文字并右键点击 **添加到GoNotes便签**。

修改源码后重新运行构建，并在扩展管理页点击刷新。

## 功能范围

- 仅保留 `title`、`source`、`created` 三项属性，正文是可编辑的原始 Markdown 预览。
- 使用 Defuddle 提取当前主框架页面，不重新请求网页；禁用其异步外部提取，无 AI 服务。
- 整页剪藏使用 `activeTab`、`scripting` 和 `clipboardWrite`，按用户点击注入。选区追加使用 `contextMenus` 注册菜单，后台用 `offscreen` 写入剪贴板。扩展无需常驻网络服务或全站访问权限。
- 普通 HTTP / HTTPS 页面可用；浏览器内部页面、扩展商店和浏览器禁止注入的页面不可用。
- 页面只采集当时已加载的内容，不绕过登录、付费墙或跨域框架限制。
- 不下载图片，不支持模板、高亮、标签、AI、阅读模式或多笔记库。
- 右键菜单仅在 HTTP / HTTPS 网页选中文字时提供。它直接发送选区原文、采集时间和网页来源。有选区所在框架的有效 URL 时，会优先记录该地址。
- 不存储剪藏历史；重新打开弹窗会重新采集，未发送的编辑不会保留。
- 发送会覆盖系统剪贴板。自定义协议在新标签页触发，以保留原网页；Chrome 可能留下空白唤起标签页。

## 接收端状态

首次使用前启动 Windows GoNotes 桌面端，以初始化系统剪藏协议。可在桌面端的 **设置 → 快记与剪藏** 查看和更改保存目录，默认使用 `~/Documents/GoNotes/Clippings/`。 [桌面端剪藏说明](../go-notes-app/README.md#使用网页剪藏)

弹窗状态仅确认已请求打开 GoNotes。桌面接收端读取剪贴板后，将整页剪藏保存为新笔记并打开，或将选区追加到默认便签集。选区剪藏的结果由桌面端提示。运行桌面端的 `status` 可查看最近接收结果。 [剪藏协议](../docs/specifications/clip-protocol.md) · [便签集用法](../go-notes-app/README.md#markdown-便签集)

## 测试

```powershell
npm test
```

测试在真实无头 Chromium 中运行提取代码。弹窗和右键选区测试模拟 Chrome 扩展 API、剪贴板和协议唤起，不操作个人剪贴板或注册系统协议。Windows 自动查找 Chrome / Edge，也可设置 `CHROME_PATH` 为浏览器绝对路径。其他环境可通过 `npx playwright install chromium` 准备测试浏览器。

测试截图输出到 `test-results/`。这些检查不等同于真实扩展加载和接收端联调。

Windows 测试结束时通过 Playwright 持有的 PID 终止专用测试浏览器进程树，避免已安装浏览器的退出挂起；不会关闭用户的日常浏览器实例。

整页剪藏的 Windows 接收端曾用合成数据验证协议唤起、剪贴板落盘、冷启动和已有窗口打开、去重及 ID 不匹配拒绝。真实加载 Chrome 扩展后的整页与选区剪藏联调见开发路线。 [开发路线](../docs/roadmap.md#后续事项)

## 开源依赖

正文提取使用 [Defuddle](https://github.com/kepano/defuddle)，MIT 许可。构建输出附带第三方许可说明；本项目未复制 Obsidian 的品牌素材。
