# Go Notes 剪藏协议 v1

状态：Chrome 扩展发送端和 Windows 桌面接收端已实现。

## 传输

1. 用户在扩展中预览当前 HTTP / HTTPS 网页并点击 Add to GoNotes，或选中文字后在网页右键菜单点击「添加到GoNotes便签」。
2. 扩展生成 UUID，将完整封装以 UTF-8 文本写入系统剪贴板，必须等待写入成功。
3. 打开 `go-notes://clip?clipboard=true&id=<UUID>`。URI 不包含正文或保存目录。
4. 系统通过注册的协议启动 `go-notes-app.exe handle-uri "<URI>"`。
5. 接收端立即读取剪贴板并校验标记、版本和 ID。新建笔记写入全局剪藏目录并交给编辑器打开。追加便签由桌面主实例写入本机的全局便签集。

无需 HTTP、轮询或常驻进程。浏览器可能要求确认打开外部应用；扩展没有保存回执，唤起请求成功不能当作落盘成功。

## 剪贴板格式

第一行固定为 `GO_NOTES_CLIP_V1`。扩展使用 LF 换行，接收端也接受 CRLF。下面分别是整页剪藏和选区追加的载荷。

```text
GO_NOTES_CLIP_V1
{"version":1,"id":"d0a2d557-667a-4a9b-b95b-3a8675d2f16a","title":"文章标题","source":"https://example.com/article","created":"2026-11-16T21:30:00+08:00","markdown":"# 正文\n\n内容"}
```

```text
GO_NOTES_CLIP_V1
{"version":1,"id":"0d348bda-1760-42b4-aa16-c02f806eb197","target":"sticky","title":"","source":"https://example.com/article","created":"2026-11-30T09:30:00+08:00","markdown":"网页中选中的文字"}
```

- `version`：数字 `1`。
- `id`：本次发送生成的 UUID，与 URI 查询参数一致。
- `target` 可省略。省略时为新建笔记，`"sticky"` 表示追加到默认便签集。
- `title` 为新建笔记的非空标题。追加便签时允许为空。
- `source` 为 HTTP 或 HTTPS URL。整页剪藏使用页面 URL，选区追加优先使用选区所在框架的 HTTP 或 HTTPS URL，再回退到页面 URL。
- `created` 为采集时带时区的 RFC 3339 时间。对同一次整页采集重新点击发送会沿用该时间。
- `markdown` 为非空正文。整页剪藏来自用户确认的 Markdown 预览，选区追加直接使用浏览器提供的选中文本。
- 整段剪贴板封装最多 8 MiB，以 UTF-8 编码后的字节数计。

浏览器或 Windows 可能把地址规范化为 `go-notes://clip/?...`；接收端接受空路径与单个 `/`，其他路径均拒绝。

## 接收端行为

- Windows 主实例启动时初始化协议。**设置 → 快记与剪藏** 和协议接收读取同一配置。未配置目录时使用 `~/Documents/GoNotes/Clippings/`，桌面启动和整页接收都可按需创建。CLI 仍支持 `go-notes-app.exe register --dir "D:\Notes\Clippings"`、`unregister` 注销，以及 `status` 查看配置与最近结果。
- URI 仅接受协议 `go-notes`、主机 `clip`、`clipboard=true` 和合法 ID，不能执行 URI 中的任意命令。
- 限制输入长度、校验 JSON 字段和 ID，不匹配时拒绝保存，避免把其他剪贴板内容误写为笔记。
- ID 用于关联剪藏请求及整页剪藏去重。
- 保存目录和全局便签集都由本机配置或对应的默认值决定。剪贴板协议只接收剪藏内容和请求标识。
- 根据标题生成安全文件名，限制路径长度，重名增加序号；正文落盘时生成 `title`、`source`、`created` 三个 YAML 属性，正确转义。
- 多进程并发保存使用排他创建或原子操作；记录已处理 ID，避免同一请求重复保存。
- 接收后不清空剪贴板，以免覆盖用户之后复制的新内容。剪贴板可能在外部应用启动前被改写，ID 不符时明确报错。
- 当前不下载图片，正文中的远程图片链接不代表附件已保存到本地。
- 新建笔记采用临时文件刷新后硬链接发布，需要目标文件系统支持硬链接。接收记录位于目标目录 `.go-notes/receipts/`。
- 追加便签时，接收进程读取并校验剪贴板后，将请求暂存并交给桌面主实例。主实例把精确到秒的本地采集时间和网页来源写入便签的起始注释。目标集合已包含时间、正文和来源相同的便签时，重复投递只保留一条。打开的集合合入当前编辑缓冲区并使用保存队列，其他集合使用磁盘版本校验。保存成功、重复投递或失败会在桌面端提示并更新最近接收结果。 [便签集格式](sticky-notes-spec.md)

## 参考

- [Obsidian 的剪贴板与协议发送实现](https://github.com/obsidianmd/obsidian-clipper/blob/main/src/utils/obsidian-note-creator.ts)
- [Chrome scripting / activeTab](https://developer.chrome.com/docs/extensions/reference/api/scripting)
