# GoNotes

[简体中文](README.md) · [Documentation in Chinese](docs/README.md) · [Changelog](CHANGELOG.md)

GoNotes is a native Go and MyGo desktop app for local Markdown folders. Open a folder you own, edit visually, and press **Ctrl+/** to see the Markdown. Use **Ctrl+P** to create a board, mind map, slide deck, whiteboard or sticky collection. Each view works on its own file.

![Native Windows appearance settings](docs/images/settings.png)

## Run from source on Windows

Install Go 1.27.3 and open PowerShell at the repository root. The first build downloads the pinned modules, including official MyGo v0.11.1.

```powershell
cd go-notes-app
$env:GOWORK = 'off'
$env:CGO_ENABLED = '0'
go mod download
go mod verify
.\scripts\build.ps1
.\build\go-notes-app.exe
```

Keep the folder and its attachments together when moving or backing up notes. Local files can reference online images. Opening them can contact the image host. The optional [Chrome extension](go-notes-web-clipper/README.md) transfers clips through the system clipboard. Full pages become new notes and selections go to the default sticky collection.

## Contributing

See the [contribution guide](CONTRIBUTING.md), [privacy notes](PRIVACY.md) and [security reporting instructions](SECURITY.md). These guides are currently in Chinese.

The desktop app builds on [Muse by Carl Chen](https://github.com/CarlOpenLab/muse/tree/9cb4552). See the [original MIT license](go-notes-app/LICENSE), [credits](NOTICE.md) and [third-party notices](THIRD_PARTY_NOTICES.md).
