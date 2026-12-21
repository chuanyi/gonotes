# Windows 打包与 GitHub 更新

当前目标为 Windows x64。普通构建、可分发包、带签名更新的发布包分别使用不同入口。仓库内不保存更新私钥。

## 本地构建

在仓库根目录使用 PowerShell 7.2 或以上版本。准备 Git、Go 1.27.3、Node.js 22、npm 和 NSIS。请使用独立的 Git 克隆打包，直接解压的源码 ZIP 缺少 Git 文件清单。先将新增源码纳入 Git 跟踪，打包脚本只从桌面端已跟踪的工作区文件创建临时构建目录。

```powershell
Push-Location go-notes-web-clipper
npm ci
npm run typecheck
npm test
Pop-Location
./go-notes-app/scripts/package.ps1
```

扩展的测试命令会重新构建 dist。包输出到 `go-notes-app/build/packages/<版本>/`。已有同名目录时脚本会停止，可用 `-Output ./build/another-run` 指定新目录。开发时只需要 EXE 可使用[开发构建](../../go-notes-app/README.md#构建与启动)。

| 文件 | 用途 |
| --- | --- |
| go-notes-app-setup-版本-amd64.exe | MyGo 生成的当前用户安装程序。正式更新面向受支持的安装位置。 |
| GoNotes-版本-windows-amd64-portable.zip | 解压后运行 GoNotes.exe，保留随附的许可、声明和 DEPENDENCY_LICENSES.txt。用户配置仍位于系统配置目录。请手动升级。 |
| go-notes-web-clipper-版本.zip | 扩展按自己的 manifest 版本编号。解压后在 Chrome 扩展页加载含 manifest.json 的文件夹。 |
| SHA256SUMS.txt | 对照 `Get-FileHash -Algorithm SHA256 文件路径` 核对各资产。校验文件与下载包来自同一位置时，不能独立证明来源。 |

## 离线验收

在仓库根目录使用 Python 3.10 以上版本和 7-Zip，按实际版本号替换以下参数。脚本检查资产清单、SHA256SUMS.txt、扩展包结构、版本与许可，并解出安装器，对比便携包中的程序及声明文件。带有更新清单和归档的发布目录需追加 `--signed`，此时还会对比更新包内容。密码学验签由打包脚本执行。解包检查无法验证安装器执行时的注册表和卸载行为。

```powershell
python go-notes-app/scripts/check-packages.py go-notes-app/build/packages/0.9.1 0.9.1
```

## 发布前配置

1. 在 [mygo.json](../../go-notes-app/mygo.json) 中设置桌面版本，保持 package.json 同步，在[桌面变更记录](../../go-notes-app/CHANGELOG.md)增加同版本二级标题。保留原作历史版本。标签必须为 v 加桌面版本。
2. 在受信任的离线环境运行 `go tool mygo keygen -o <仓库外新目录>`。安全备份 mygo-update.key 和 mygo-update.pub。正式版本持续使用同一密钥对。已有用户依赖旧公钥时，直接换钥会令旧客户端无法接受更新。
3. 在 GitHub 创建 release 环境，限制可部署的版本标签、保护标签创建权限并配置审批。把私钥内容放入该环境的 Secret `MYGO_UPDATER_PRIVATE_KEY`，公钥内容放入环境变量 `MYGO_UPDATER_PUBLIC_KEY`。在可信提交上核对工作流、依赖和打包脚本后批准。普通 CI 不使用这些密钥。
4. 更新签名和 Windows Authenticode 各有用途。当前脚本没有使用 Windows 代码签名证书。安装时可能显示未知发布者警告。发布前需确定签名策略。

## 从标签到草稿

[CI](../../.github/workflows/ci.yml) 检查分支推送和 PR。[发布流程](../../.github/workflows/release.yml) 对 v 开头的标签重新执行 CI，成功后用临时配置注入当前 GitHub 仓库和公钥。默认关闭增量更新，使用完整归档。打包脚本检查版本、URL、文件大小及 Ed25519 签名。只有创建草稿的独立作业获得 contents 写权限。

发布草稿另含 MyGo 原始文件名的 `go-notes-app-版本-windows-amd64.tar.gz` 和 `update-windows-amd64.json`，请勿改名。手工核对附件和说明后再发布。含预发布后缀的标签标记为预发布，不能设为 latest。稳定客户端读取正式 latest 的平台清单，单独发布扩展时也要避免覆盖桌面 latest。

## 升级验收

- 本地默认包没有更新源。MyGo v0.11.1 的自动检查默认间隔为 24 小时，支持手动检查。正式运行时需验证首次调度、禁用开关、下载确认及未保存文档保护。
- 用隔离 Windows 用户和专用演练仓库验证旧安装版升级。草稿对普通客户端不可见，预发布也不应替换正式 latest。测试稳定通道时仅在演练仓库发布两次模拟正式版本。
- 核对安装目录、托盘退出、默认应用入口、剪藏协议实际指向和升级后启动。用模拟笔记检查离线、错误签名及取消更新时旧程序仍可用，卸载后保留笔记、附件和配置。检查协议项不会误删指向其他版本的注册。
- 发布前审查依赖许可、个人信息、版本和下载资产，记录未覆盖项。请勿将测试密钥生成的更新包用于正式发布。
