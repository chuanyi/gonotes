# Windows 打包与 GitHub 发布

当前目标为 Windows x64。GitHub 发布 Windows x64 未签名安装程序和便携包，手动升级。工作流不需要更新密钥，不生成自动更新清单。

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

## 从标签到发布

1. 在 [mygo.json](../../go-notes-app/mygo.json)、桌面 package.json 和变更记录中对齐版本。确认 main 的 [CI](../../.github/workflows/ci.yml) 通过，复核许可、个人信息和发布范围。
2. 在目标提交创建与桌面版本完全匹配的标签（如 `v0.9.1`），只推送该标签。[发布流程](../../.github/workflows/release.yml) 会重跑 CI，构建扩展和桌面包，再比对安装器与便携版中的程序和许可文件。只有最后的草稿作业获得仓库内容写权限。
3. 核对 GitHub Releases 草稿中的说明、附件和 SHA256SUMS.txt。使用隔离配置启动解压后的程序，检查安装、升级与卸载。确认后发布草稿，预发布版本不可设为 latest。
4. 验证两份 README 的下载链接和公开下载文件的哈希。Windows 可能提示未知发布者。升级前退出托盘中的 GoNotes，安装新版或另行解压便携包，保留笔记和附件。

GitHub 使用固定附件名 `GoNotes-Setup-x64.exe` 和 `GoNotes-Portable-x64.zip`，扩展包仍保留版本号。用下列命令在本地复核同一打包模式，版本参数应与目标标签一致。

~~~powershell
./go-notes-app/scripts/package.ps1 -StableNames -Output ./build/assets
python go-notes-app/scripts/check-packages.py ./build/assets 0.9.1 --stable-names
~~~

脚本保留独立的签名更新包验证能力。GitHub 的无签名发布不使用该模式，也不改变客户端的更新验签逻辑。
