# GoNotes

**A WYSIWYG Markdown editor for your local folders.**

**[Windows x64 installer (.exe)](https://github.com/chuanyi/gonotes/releases/latest/download/GoNotes-Setup-x64.exe) · [Portable edition (.zip)](https://github.com/chuanyi/gonotes/releases/latest/download/GoNotes-Portable-x64.zip) · [Releases and Chrome clipper](https://github.com/chuanyi/gonotes/releases/latest)**

[简体中文](README.md) · [Build from source](#run-on-windows) · [User guide](docs/user/README.md) · [Chrome clipper](go-notes-web-clipper/README.md) · [Changelog](CHANGELOG.md)

GoNotes is a native desktop Markdown editor. Open a folder of notes and write directly on the formatted page, much as you would in Typora. Headings, quotes, tables and code take shape as you type. An outline on the left and heading previews on the right help you move through long documents. Your notes stay on disk as ordinary `.md` files.

![A photography note with a three-level outline, quotation, highlighted text, inline code, exposure table, Python block and checklist](docs/images/en/editor.png)

## Edit Markdown on the page

A photography guide can mix field observations, a table of camera settings and a small function to calculate exposure. Edit each part where it appears, without switching between an input pane and a preview.

- **Structure a draft.** Organize sections with six heading levels and set quotations apart with blockquotes. Press Enter to continue a numbered or bulleted list, then Enter on an empty item to leave it. Tick tasks off directly on the page.
- **Emphasize details.** Apply bold, italics, underline, strikethrough or highlights (`==important==`). Wrap a value like `ISO 100` in backticks for inline code. Add links and images alongside the text.
- **Work inside tables.** Click a cell to change a value. Insert rows above or below it, move rows, add or delete columns and set column alignment. The result is still a Markdown table.
- **Explain a calculation.** Choose a language for a fenced code block and edit multiple lines with syntax highlighting. Insert a display equation between paragraphs to show the underlying math.

**Press Ctrl+/ to inspect the source.** Check a table separator, link destination or code fence in syntax-highlighted Markdown, then press the shortcut again to return. The two modes share the same text and undo history. GoNotes keeps your selection, caret and reading position as you switch. Switching alone leaves the file untouched.

[Editing behavior](docs/specifications/markdown-editor-interaction-rules.md) · [Source mode](go-notes-app/README.md#源码编辑模式)

## Find a file, a section or a phrase

Press **Ctrl+Shift+O** to open an existing folder. Create subfolders, add notes and rename files from the file tree. GoNotes refreshes folders you have browsed when files change outside the app. You can resume with the previous workspace and document when you reopen GoNotes.

| Task | How to do it |
| --- | --- |
| Open a file by name | Press **Ctrl+O**, type a few characters from its name or relative path, choose a match with the arrow keys and press Enter. |
| See the structure | Open **Outline** in the sidebar. Browse headings by level and click one to jump to its section. |
| Peek ahead without losing your place | Hover over a tick on the right edge of a long document to preview the heading and its opening lines. Click to jump there. |
| Find or change text | **Ctrl+F** searches the current document. **Ctrl+H** opens find and replace. Match case, whole words or regular expressions, then replace one match or all of them. |
| Look up a command | Press **Ctrl+P** and type the name of an action, such as switching themes or creating a folder. |

![Dark mode with the sidebar closed and a preview of the Bracketing section next to the heading rail](docs/images/en/navigation.png)

## More ways to use a folder of notes

Start with an ordinary `.md` file. When you need a collection, a visual outline or a project board, press **Ctrl+P** to create a dedicated document. GoNotes picks the view from the filename suffix. **Ctrl+/** takes you to the underlying Markdown.

| Sticky notes · `.sticky.md` | Mind maps · `.mind.md` |
| --- | --- |
| Double-click to edit a formatted note. Browse by time or filter by keyword and nested tags. On Windows, **Ctrl+Alt+N** opens quick capture by default. | A heading becomes the central topic and nested lists become branches. Press **Tab** for a child, **Enter** for a sibling, or drag a branch to a new parent. |
| ![Notes with nested tags](docs/images/en/sticky.png) | ![Two-sided mind map](docs/images/en/mind.png) |
| **Kanban · `.kanban.md`** | **Whiteboards · `.whiteboard.md`** |
| Double-click to edit a card. Drag cards or whole columns to reorder them. In Markdown, columns are level-two headings and cards are list items. | Sketch, paste images, place sticky notes and connect objects with arrows. Images stay in the adjacent `assets/` directory. |
| ![Project board with four columns](docs/images/en/board.png) | ![Whiteboard with a route and sticky notes](docs/images/en/canvas.png) |
| **Slides · `.slides.md`** | **Source files · e.g. `.py`** |
| Double-click a paragraph to edit it on the slide. Reorder thumbnails, adjust layouts, add speaker notes and present a Marp Markdown deck full screen. | Open a script alongside your notes, read it with syntax highlighting and edit it in place. It stays in its original file format. |
| ![Slide editor and presentation controls](docs/images/en/slides.png) | ![Editing Python source](docs/images/en/code.png) |

**Web clipping.** The optional [Chrome extension](go-notes-web-clipper/README.md) lets you preview and edit a full article before saving it as a note. To capture a passage instead, right-click a selection and send it with the source link to your default sticky collection.

**Try the examples.** The gallery uses the [City Sound Atlas](docs/examples/City%20Sound%20Atlas) workspace. Copy the folder, open `First ferry.md` to see an [illustrated note](docs/images/en/notes.png), then explore the map, board and slides alongside it.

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

Move attachments with your notes. Loading remote images can contact their hosts. The clipper transfers content through the system clipboard.

Most project guides are in Chinese. [Desktop app and formats](go-notes-app/README.md) · [Documentation](docs/README.md) · [Roadmap](docs/roadmap.md) · [Architecture](docs/development/architecture.md) · [Contributing](CONTRIBUTING.md) · [Development conventions](AGENTS.md) · [Releases](docs/development/release.md) · [Privacy](PRIVACY.md) · [Security](SECURITY.md)

## Credits

GoNotes builds on [Muse 0.6.0 by Carl Chen](https://github.com/CarlOpenLab/muse/tree/9cb4552). Thanks to the contributors to MyGo, godraw and Defuddle. The sample project is fictional. The ferry illustration is AI-generated. All screenshots show the native Windows app.

[Original MIT license](go-notes-app/LICENSE) · [Acknowledgements](NOTICE.md) · [Third-party notices](THIRD_PARTY_NOTICES.md)
