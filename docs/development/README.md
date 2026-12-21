# 从便签集理解桌面扩展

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
