# 参与 GoNotes

先读[架构](docs/development/architecture.md)和[仓库约定](AGENTS.md)。提交 PR 时，从最新 main 创建独立分支，围绕一个问题修改，使用合成笔记复现。维护者的分支与同步流程见[日常维护](docs/development/README.md#日常维护)。涉及文件格式时，请提供旧文件打开、编辑、保存和重新打开的测试。

## 在仓库根目录使用 PowerShell 验证

```powershell
$env:GOWORK = 'off'
$env:CGO_ENABLED = '0'
python -X utf8 .github/check-docs.py
Push-Location go-notes-app
go mod download
go mod verify
go test ./...
go vet ./...
# Windows x64
pwsh -NoProfile -File ./scripts/build.ps1
Pop-Location

Push-Location go-notes-web-clipper
npm ci
npm run typecheck
npm test
Pop-Location
```

首次构建请先按[桌面说明](go-notes-app/README.md)下载模块。仅修改其中一个子项目时可只跑对应检查。浏览器扩展与桌面协议变动需同时验证两端。

界面改动请检查中英文、浅深色、小窗口和键盘交互，附脱敏截图。涉及滚动、缓存或大文档时按仓库约定补充性能实测。提交前运行 `git diff --check`，同步更新使用说明。PR 中列出验证环境、结果和未测项。安全问题请走[私密反馈](SECURITY.md)。
