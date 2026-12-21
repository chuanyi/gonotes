param(
    [Parameter(Mandatory=$true)][string]$Config,
    [Parameter(Mandatory=$true)][string]$Directory
)
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Windows.Forms
$appRoot = Split-Path -Parent $PSScriptRoot
$exe = Join-Path $appRoot 'build\go-notes-app.exe'
function Get-GoNotesProcess {
    Get-Process -Name go-notes-app -ErrorAction SilentlyContinue |
        Where-Object { $_.Path -eq $exe }
}

if (Get-GoNotesProcess) { throw 'Exit GoNotes from its tray menu before testing cold startup.' }

$Config = [IO.Path]::GetFullPath($Config)
$Directory = [IO.Path]::GetFullPath($Directory)
New-Item -ItemType Directory -Path (Split-Path -Parent $Config) -Force | Out-Null
$protocol = 'HKCU\Software\Classes\go-notes'
$registryBackup = Join-Path (Split-Path -Parent $Config) ('protocol-' + [Guid]::NewGuid() + '.reg')
if (Test-Path -LiteralPath 'HKCU:\Software\Classes\go-notes') {
    reg.exe export $protocol $registryBackup | Out-Null
    if ($LASTEXITCODE -ne 0) { throw 'Could not back up the protocol registration.' }
}
$oldConfigOverride = $env:GONOTES_CONFIG_DIR
$env:GONOTES_CONFIG_DIR = Join-Path (Split-Path -Parent $Config) 'app-state'
$oldUserProfile = $env:USERPROFILE
$env:USERPROFILE = Join-Path (Split-Path -Parent $Config) 'profile'
New-Item -ItemType Directory -Path $env:USERPROFILE -Force | Out-Null


# Materialize every original clipboard format before changing the clipboard.
$original = [Windows.Forms.Clipboard]::GetDataObject()
$snapshot = [Windows.Forms.DataObject]::new()
if ($null -ne $original) {
    foreach ($format in $original.GetFormats($false)) {
        $value = $original.GetData($format, $false)
        if ($null -eq $value) { throw "Cannot preserve clipboard format: $format" }
        if ($value -is [IO.Stream]) {
            $copy = [IO.MemoryStream]::new()
            $position = $value.Position
            $value.Position = 0
            $value.CopyTo($copy)
            $value.Position = $position
            $copy.Position = 0
            $value = $copy
        } elseif ($value -is [ICloneable]) { $value = $value.Clone() }
        $snapshot.SetData($format, $false, $value)
    }
}
$lastPath = $Config + '.last-result.json'
$watcher = [IO.FileSystemWatcher]::new((Split-Path -Parent $Config))
$eventPrefix = 'GoNotesSmoke-' + [Guid]::NewGuid().ToString('N')
foreach ($eventName in @('Created','Changed','Renamed')) {
    Register-ObjectEvent -InputObject $watcher -EventName $eventName -SourceIdentifier ($eventPrefix + $eventName) | Out-Null
}
$watcher.EnableRaisingEvents = $true
$payloadText = $null
$registered = $false

function Wait-Result([string]$ExpectedID, [string]$ExpectedState) {
    # One-minute guard only detects a hung activation; success depends on output.
    $deadline = [DateTime]::UtcNow.AddMinutes(1)
    while ($true) {
        if (Test-Path -LiteralPath $lastPath) {
            try {
                $result = Get-Content -LiteralPath $lastPath -Raw | ConvertFrom-Json -AsHashtable
            } catch { }
            if ($null -ne $result -and $result['id'] -eq $ExpectedID) {
                if ($ExpectedState -eq 'saved' -and $result['path'] -and -not $result['error']) { return $result }
                if ($ExpectedState -eq 'duplicate' -and $result['duplicate']) { return $result }
                if ($ExpectedState -eq 'error' -and $result['error']) { return $result }
                if ($result['error']) { throw $result['error'] }
            }
        }
        $remaining = [int]($deadline - [DateTime]::UtcNow).TotalMilliseconds
        if ($remaining -le 0) { throw 'Protocol activation did not produce the expected result.' }
        # Events are queued before the condition is checked, preventing a
        # file-publication race between checking and starting to wait.
        $event = Wait-Event -Timeout ([Math]::Ceiling($remaining / 1000))
        if ($null -ne $event) { Remove-Event -EventIdentifier $event.EventIdentifier }
    }
}

function Wait-NoteWindow([string]$Path) {
    $name = [IO.Path]::GetFileName($Path)
    $deadline = [DateTime]::UtcNow.AddSeconds(20)
    do {
        $window = Get-GoNotesProcess | Where-Object {
            $_.MainWindowHandle -ne 0 -and $_.Responding -and $_.MainWindowTitle.StartsWith($name + ' — ')
        } | Select-Object -First 1
        if ($window) { return $window }
        Start-Sleep -Milliseconds 150
    } while ([DateTime]::UtcNow -lt $deadline)
    throw "GoNotes did not display $name."
}

try {
    & $exe --config $Config register --dir $Directory | Out-Host
    if ($LASTEXITCODE -ne 0) { throw 'Test protocol registration failed.' }
    $registered = $true
    $id = [Guid]::NewGuid().ToString()
    $clip = [ordered]@{
        version = 1
        id = $id
        title = 'GoNotes 剪藏验证 ' + $id.Substring(0, 8)
        source = 'https://example.org/go-notes-smoke'
        created = [DateTimeOffset]::Now.ToString('yyyy-MM-ddTHH:mm:sszzz')
        markdown = "# 中文剪藏验证`n`n通过自定义协议唤起并保存。"
    }
    $payloadText = "GO_NOTES_CLIP_V1`n" + ($clip | ConvertTo-Json -Compress)
    [Windows.Forms.Clipboard]::SetText($payloadText)
    $uri = "go-notes://clip?clipboard=true&id=$id"
    Start-Process -FilePath $uri
    $saved = Wait-Result $id 'saved'
    $cold = Wait-NoteWindow $saved.path
    $note = Get-Content -LiteralPath $saved.path -Raw -Encoding UTF8
    if ($note -notmatch 'title:' -or $note -notmatch '中文剪藏验证') { throw 'Saved Markdown content is incorrect.' }

    Start-Process -FilePath $uri
    $duplicate = Wait-Result $id 'duplicate'
    if ($duplicate.path -ne $saved.path) { throw 'Duplicate activation created a different note.' }

    $nextID = [Guid]::NewGuid().ToString()
    $clip.id = $nextID
    $clip.title = 'GoNotes 已运行剪藏 ' + $nextID.Substring(0, 8)
    $payloadText = "GO_NOTES_CLIP_V1`n" + ($clip | ConvertTo-Json -Compress)
    [Windows.Forms.Clipboard]::SetText($payloadText)
    Start-Process -FilePath "go-notes://clip?clipboard=true&id=$nextID"
    $next = Wait-Result $nextID 'saved'
    $warm = Wait-NoteWindow $next.path
    if ($warm.Id -ne $cold.Id) { throw 'Clip opened a second editor process.' }

    $wrongID = [Guid]::NewGuid().ToString()
    Start-Process -FilePath "go-notes://clip?clipboard=true&id=$wrongID"
    $mismatch = Wait-Result $wrongID 'error'
    if ($mismatch.error -notmatch 'ID') { throw 'Expected clipboard ID mismatch rejection.' }
    [pscustomobject]@{
        ProtocolActivation = 'passed'
        ColdStartOpenedNote = 'passed'
        RunningEditorOpenedNote = 'passed'
        UnicodeClipboardAndMarkdown = 'passed'
        DuplicateActivation = 'passed'
        MismatchedIDRejected = 'passed'
        SavedPath = $saved.path
    } | ConvertTo-Json
} finally {
    $watcher.Dispose()
    foreach ($eventName in @('Created','Changed','Renamed')) {
        Unregister-Event -SourceIdentifier ($eventPrefix + $eventName) -ErrorAction SilentlyContinue
    }
    # The main window now hides on close. Stop only the executable this smoke owns.
    Get-GoNotesProcess | Stop-Process
    if ($registered) {
        & $exe --config $Config unregister | Out-Host
        if ($LASTEXITCODE -ne 0) { Write-Warning 'Could not unregister the test protocol.' }
    }
    $env:GONOTES_CONFIG_DIR = $oldConfigOverride
    $env:USERPROFILE = $oldUserProfile
    if (Test-Path -LiteralPath $registryBackup) {
        reg.exe import $registryBackup | Out-Null
        if ($LASTEXITCODE -eq 0) { Remove-Item -LiteralPath $registryBackup }
        else { Write-Warning "Could not restore the previous registration from $registryBackup." }
    }
    # Do not overwrite new clipboard content copied by the user during the test.
    if ($null -ne $payloadText -and [Windows.Forms.Clipboard]::GetText() -eq $payloadText) {
        if ($snapshot.GetFormats($false).Length -gt 0) { [Windows.Forms.Clipboard]::SetDataObject($snapshot, $true) }
        else { [Windows.Forms.Clipboard]::Clear() }
    }
}
