# GoNotes

**One native Markdown editor for everything from a passing thought to a finished presentation.**

**[Windows x64 installer (.exe)](https://github.com/chuanyi/gonotes/releases/latest/download/GoNotes-Setup-x64.exe) · [Portable edition (.zip)](https://github.com/chuanyi/gonotes/releases/latest/download/GoNotes-Portable-x64.zip) · [Releases and Chrome clipper](https://github.com/chuanyi/gonotes/releases/latest)**

[简体中文](README.md) · [Build from source](#run-on-windows) · [Sample workspace](docs/examples/City%20Sound%20Atlas) · [User guide](docs/user/README.md) · [Chrome clipper](go-notes-web-clipper/README.md) · [Changelog](CHANGELOG.md)

Open a folder and you have a knowledge base. Write articles, collect snippets, move cards across a Kanban board, map out ideas, sketch on a whiteboard and present your work. **Each view edits a Markdown file on disk.** Keep images alongside your notes and edit source code in the same window.

![The native GoNotes editor with a folder tree, an illustrated field note, a quotation and a checklist](docs/images/en/notes.png)

If you like writing in Typora or organizing a folder of notes in Obsidian, start with the Markdown directory you already use. Format text right on the page. Press **Ctrl+/** to see the source and again to go back. Both modes share an undo history.

## A project you can open and edit

The [City Sound Atlas](docs/examples/City%20Sound%20Atlas) workspace comes with the source. Copy the whole folder, open the copy in GoNotes and follow a sound from the riverbank to a small exhibition.

### Capture a thought or clip a passage

Use the Windows global shortcut to jot down a line or paste a photo. One `.sticky.md` file holds a chronological collection. Select **#River** to see notes filed under **#River/Rain** and **#River/Bridge** together.

The optional [Chrome clipper](go-notes-web-clipper/README.md) lets you preview and edit a full article before saving it as a new note. For a single quote, select the passage and right-click to send it and its source to your default sticky collection.

![Observations organized by time, with a nested tag tree for audio, editing, interviews and the river](docs/images/en/sticky.png)

### Turn an outline into a mind map

Open `Sound map.mind.md`. Press **Tab** for a child topic or **Enter** for a sibling. Drag a branch to move it to a different parent. If you sketch ideas in XMind, try the two-sided layout here. Switch to source and the whole map is a heading and a nested list.

![A two-sided mind map connecting places, people, recording techniques and exhibit ideas](docs/images/en/mind.png)

### Keep a checklist or run a project board

Tick off small tasks in an ordinary note. When interviews, edits and listening sessions need their own workflow, open `Production.kanban.md`. Double-click a card to edit it in place. Drag the first ferry edit from **In progress** to **Review**, then press **Ctrl+/** to see the list item under its new heading.

![Four columns in the production board, from Backlog to Done](docs/images/en/board.png)

### Plan the exhibit and present it

**Whiteboard** · Sketch, add images and place sticky notes on a `.whiteboard.md` canvas. Connect the pier, market and old town with arrows to plan a route through the exhibit.

![A whiteboard showing three stops and an activity for visitors at each one](docs/images/en/canvas.png)

**Slides** · Open `Dawn.slides.md` and double-click a paragraph in the preview to edit that slide. Drag thumbnails to reorder the deck, adjust the layout, add speaker notes and press Play to present full screen. The whole deck stays in one Marp Markdown file.

![The slide editor in dark mode showing the illustrated cover of City Sound Atlas](docs/images/en/slides.png)

### Keep the script with the research

Navigate a large folder with the file tree, quick open and document outline. Find and replace text within a document. Open `soundwalk.py` to read the syntax-highlighted Python source and adjust the duration of each recording. The script stays a regular `.py` file.

![Python syntax highlighting in the native editor, showing a script that builds a sound walk timeline](docs/images/en/code.png)

## Native desktop performance

GoNotes uses Go and MyGo. These Windows x64 measurements depend on the hardware, document structure and images.

- **Memory** · In a [release build check](docs/archive/mygo-migration.md), the process working set after 30 seconds idle was **90.28 MiB** after 30 switches between notes with text, tables, code and images. After opening 50 notes with distinct images, the same measurement was **90.76 MiB**.
- **Long documents** · Three fresh GoNotes 0.9.1 processes each opened a 1.03 MB synthetic Markdown file containing 10,000 headings and 10,000 paragraphs. Launch, first-screen capture and exit took **2.03–2.30 seconds** per run, including a 700 ms capture delay and PNG encoding.

## Run on Windows

Run the installer or extract the entire portable archive and launch `GoNotes.exe`. These builds are unsigned. Windows may report an unknown publisher. Download updates manually from [GitHub Releases](https://github.com/chuanyi/gonotes/releases/latest). Check file hashes against [SHA256SUMS.txt](https://github.com/chuanyi/gonotes/releases/latest/download/SHA256SUMS.txt).

Install Go 1.27.3 and open PowerShell at the repository root. The first build downloads the pinned modules, including MyGo.

~~~powershell
cd go-notes-app
$env:GOWORK = 'off'
$env:CGO_ENABLED = '0'
go mod download
go mod verify
.\scripts\build.ps1
.\build\go-notes-app.exe
~~~

Open a folder and press **Ctrl+P** to create a board, mind map, slide deck, whiteboard or sticky collection. Move attachments with your notes. Loading remote images can contact their hosts. The clipper transfers content through the system clipboard.

Most project guides are in Chinese. [Desktop app and formats](go-notes-app/README.md) · [Documentation](docs/README.md) · [Roadmap](docs/roadmap.md) · [Architecture](docs/development/architecture.md) · [Contributing](CONTRIBUTING.md) · [Development conventions](AGENTS.md) · [Releases](docs/development/release.md) · [Privacy](PRIVACY.md) · [Security](SECURITY.md)

## Credits

GoNotes builds on [Muse 0.6.0 by Carl Chen](https://github.com/CarlOpenLab/muse/tree/9cb4552). Thanks to the contributors to MyGo, godraw and Defuddle. The sample project is fictional. The ferry illustration is AI-generated. All screenshots show the native Windows app.

[Original MIT license](go-notes-app/LICENSE) · [Acknowledgements](NOTICE.md) · [Third-party notices](THIRD_PARTY_NOTICES.md)
