# GoNotes 开发指南

## 日常维护

桌面端、Chrome 剪藏扩展和文档共用 [chuanyi/gonotes](https://github.com/chuanyi/gonotes) 的 main 分支。直接在同一份检出中开发。以下命令从仓库根目录运行。

1. 开始时用 `git status -sb` 和 `git remote -v` 核对分支和远端。需要同步时，在干净的 main 上运行 `git pull --ff-only origin main`。若分支已分叉，先查看双方提交，保留本地工作。
2. 维护者的小修复可直接在 main 完成。较大功能先用 `git switch -c feat/功能名` 开分支。未公开实验可只保存在本地，完成验证后再合入 main。
3. 使用合成笔记，在已忽略的 `local-data/` 下放本机测试数据。联调框架用仓库外的 go.work，交付验证时关闭工作区。按[贡献指南](../../CONTRIBUTING.md)检查相关子项目及文档。
4. 用 `git add -p` 选择已有文件的改动，逐个添加新文件。用 `git diff --cached --check` 和 `git diff --cached` 核对内容，再执行 `git commit`。本地开发可在此结束。
5. 准备公开同步时先运行 `git fetch origin`，检查 `git log --oneline origin/main..main` 和 `git diff --stat origin/main...main`，确认所有待推提交都适合公开且已包含远端更新，再执行 `git push origin main`。检查 [CI](../../.github/workflows/ci.yml) 结果。

推送分支会触发检查。推送匹配 `v*` 的标签会触发 [Windows 发布草稿工作流](../../.github/workflows/release.yml)。版本发布单独按[发布指南](release.md)执行，日常同步无需打标签。

## 从便签集理解桌面扩展

先读[架构](architecture.md)和[贡献指南](../../CONTRIBUTING.md)。用空文件夹新建一个示例便签集，添加两条不同时间的便签，编辑其中一条，切到源码观察变化。

| 操作 | 源码入口与检查点 |
| --- | --- |
| 新建、打开 | 在 [命令面板](../../go-notes-app/internal/nativeui/commandpalette.go)和 [App](../../go-notes-app/internal/nativeui/app.go) 搜索 newStickyIn、sticky.IsPath，分别跟踪菜单创建和文件打开后的分支。 |
| 读取与写回 | [模型](../../go-notes-app/internal/sticky/sticky.go)中 IsPath 识别后缀，Parse 解析集合，Encode 编码单条记录，Append 负责追加。结合[格式规范](../specifications/sticky-notes-spec.md)检查时间冲突、正文转义和标签。 |
| 展示与编辑 | 从 [MyGo 视图](../../go-notes-app/internal/nativeui/sticky_view.go)进入[草稿逻辑](../../go-notes-app/internal/nativeui/sticky.go)。finishStickyDraft 更新已有记录时保留元数据，用正文范围替换原记录。切换视图追踪 toggleStickySource。 |
| 撤销、保存、外部修改 | 编辑后依次撤销、重做、关闭重开，比较源码。阅读[保存逻辑](../../go-notes-app/internal/nativeui/save.go)和[工作区监听](../../go-notes-app/internal/nativeui/workspace_watch.go)，分别测试无本地改动与有待保存改动时的外部写入。 |
| 系统入口 | [快记](../../go-notes-app/internal/nativeui/sticky_capture.go)和[设置](../../go-notes-app/internal/nativeui/settings_capture.go)共用默认集合。修改菜单时同步维护[简体中文](../../go-notes-app/locales/zh-Hans.json)与[英文](../../go-notes-app/locales/en.json)。 |

在 go-notes-app 目录运行以下命令。先看[模型测试](../../go-notes-app/internal/sticky/sticky_test.go)与[界面测试](../../go-notes-app/internal/nativeui/sticky_test.go)，之后执行完整检查。

~~~powershell
$env:GOWORK = 'off'
$env:CGO_ENABLED = '0'
go test ./internal/sticky -count=1
go test ./internal/nativeui -run Sticky -count=1
go test ./...
~~~

新增文档类型时先确定旧版和无效输入如何处理，再增加视图。至少覆盖往返保存、取消草稿、源码切换、撤销、冲突与重新打开。安装包和更新的计划见[发布指南](release.md)。
