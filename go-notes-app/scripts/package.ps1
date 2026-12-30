#requires -Version 7.2
[CmdletBinding()]
param(
    [string]$Repository,
    [string]$PublicKey,
    [string]$Tag,
    [switch]$StableNames,
    [string]$Output
)
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
# Bundle the licenses from the modules linked into this desktop target.
function Write-DependencyNotices([string]$Destination) {
    $text = [Text.StringBuilder]::new()
    function Add-Notice([string]$Label, [string]$Path) {
        if (!(Test-Path -LiteralPath $Path -PathType Leaf)) { throw "Missing license for $Label" }
        $body = [IO.File]::ReadAllText($Path).Trim()
        if (!$body) { throw "Empty license for $Label" }
        [void]$text.AppendLine("===== $Label =====").AppendLine($body).AppendLine()
    }
    $goroot = go env GOROOT
    Add-Notice 'Go runtime and standard library' "$goroot/LICENSE"
    Add-Notice 'Shantell Sans' "$PWD/internal/whiteboard/godraw/assets/fonts/OFL.txt"
    Add-Notice 'Lucide / Feather' "$PWD/internal/whiteboard/godraw/assets/icons/LICENSE"
    $modules = go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}}|{{.Version}}|{{.Dir}}{{end}}{{end}}' .
    if ($LASTEXITCODE -or !$modules) { throw 'Failed to list desktop dependencies' }
    foreach ($row in ($modules | Where-Object { $_ } | Sort-Object -Unique)) {
        $name, $version, $dir = $row.Split('|')
        $files = Get-ChildItem -LiteralPath $dir -File | Where-Object { $_.Name -match '^(LICENSE(\.md|\.txt)?|NOTICE|PATENTS|AUTHORS)$' }
        if (!($files.Name -match '^LICENSE')) { throw "Review license for $name" }
        foreach ($file in $files) { Add-Notice "$name@$version / $($file.Name)" $file.FullName }
        if ($name -eq 'github.com/golang/freetype') {
            foreach ($file in 'ftl.txt','gpl.txt') { Add-Notice "$name / $file" "$dir/licenses/$file" }
        }
    }
    [IO.File]::WriteAllText($Destination, $text.ToString())
}

$root = Split-Path $PSScriptRoot
$clip = Join-Path $root '../go-notes-web-clipper'
$config = Get-Content "$root/mygo.json" -Raw | ConvertFrom-Json
$v = $config.version
if ($v -cnotmatch '^\d+\.\d+\.\d+(-[a-zA-Z0-9.-]+)?$') { throw 'Invalid version' }
if ($Tag -and $Tag -cne "v$v") { throw "Tag must be v$v" }
if ((Get-Content "$root/package.json" -Raw | ConvertFrom-Json).version -cne $v) { throw 'Desktop version mismatch' }
$cv = (Get-Content "$clip/manifest.json" -Raw | ConvertFrom-Json).version
if ($cv -cne (Get-Content "$clip/package.json" -Raw | ConvertFrom-Json).version) { throw 'Clipper version mismatch' }
$signed = [bool]($Repository -or $PublicKey -or $Tag)
if ($signed -and (!$env:MYGO_UPDATER_PRIVATE_KEY -or !$PublicKey -or !$Tag -or $Repository -notmatch '^[\w.-]+/[\w.-]+$')) {
    throw 'Signed builds require repository, tag, public key and MYGO_UPDATER_PRIVATE_KEY'
}
if ($StableNames -and $signed) { throw 'Stable names are for unsigned releases only' }
$installerName = if ($StableNames) { 'GoNotes-Setup-x64.exe' } else { "$($config.slug)-setup-$v-amd64.exe" }
$portableName = if ($StableNames) { 'GoNotes-Portable-x64.zip' } else { "GoNotes-$v-windows-amd64-portable.zip" }
if (!$Output) { $Output = Join-Path $root "build/packages/$v" }
$Output = [IO.Path]::GetFullPath($Output, $PWD.Path)
if (Test-Path $Output) { throw "Choose a new output directory: $Output" }
$work = New-Item -ItemType Directory -Path (Join-Path ([IO.Path]::GetTempPath()) ("gonotes-" + [guid]::NewGuid()))
$oldWork = $env:GOWORK
$oldCGO = $env:CGO_ENABLED
$oldOS = $env:GOOS
$oldArch = $env:GOARCH
Push-Location $root
try {
    $env:GOWORK = 'off'
    $env:CGO_ENABLED = '0'
    $assets = "$work/assets"
    $portable = "$work/portable"
    $extension = "$work/extension"
    New-Item -ItemType Directory $assets,$portable,"$extension/icons" | Out-Null
    # Stage only the files produced by the clipper build, even if dist contains old files.
    foreach ($name in 'manifest.json','popup.html','popup.css','popup.js','content.js','background.js','offscreen.js','offscreen.html','THIRD_PARTY_NOTICES.txt','icons/icon16.png','icons/icon32.png','icons/icon48.png','icons/icon128.png') {
        Copy-Item -LiteralPath "$clip/dist/$name" -Destination "$extension/$name"
    }
    if ((Get-Content "$extension/manifest.json" -Raw | ConvertFrom-Json).version -cne $cv) { throw 'Rebuild the clipper' }
    [IO.Compression.ZipFile]::CreateFromDirectory($extension,"$assets/go-notes-web-clipper-$cv.zip")
    if ($config.updates) { throw 'Do not embed production updates in the local configuration' }
    # Build in a clean tree without rewriting tracked configuration.
    $src = "$work/source"
    $paths = git -c core.quotePath=false ls-files
    if ($LASTEXITCODE) { throw 'Cannot enumerate desktop sources' }
    foreach ($name in $paths) {
        [IO.Directory]::CreateDirectory([IO.Path]::GetDirectoryName("$src/$name")) | Out-Null
        [IO.File]::Copy("$root/$name","$src/$name")
    }
    New-Item -ItemType Directory "$src/resources" -Force | Out-Null
    Copy-Item "$root/LICENSE","$root/../NOTICE.md","$root/../THIRD_PARTY_NOTICES.md" "$src/resources"
    if ($signed) {
        $config | Add-Member updates @{github=$Repository; publicKey=$PublicKey.Trim(); deltas=0}
        $config | ConvertTo-Json -Depth 20 | Set-Content "$src/mygo.json" -Encoding utf8NoBOM
    }
    Set-Location $src
    $env:GOOS = 'windows'
    $env:GOARCH = 'amd64'
    Write-DependencyNotices "$src/resources/DEPENDENCY_LICENSES.txt"
    $env:GOOS = $oldOS
    $env:GOARCH = $oldArch
    go tool mygo build -platform windows/amd64 -o "$work/out"
    if ($LASTEXITCODE) { throw 'MyGo build failed' }
    $win = "$work/out/windows-amd64"
    Copy-Item "$win/$($config.slug)-setup-$v-amd64.exe" "$assets/$installerName"
    Copy-Item "$win/GoNotes.exe","$win/LICENSE","$win/NOTICE.md","$win/THIRD_PARTY_NOTICES.md","$win/DEPENDENCY_LICENSES.txt" $portable
    [IO.Compression.ZipFile]::CreateFromDirectory($portable,"$assets/$portableName")
    if ($signed) {
        $archive = "$($config.slug)-$v-windows-amd64.tar.gz"
        $manifest = "$win/update-windows-amd64.json"
        $m = Get-Content $manifest -Raw | ConvertFrom-Json
        if ($m.version -cne $v -or !$m.notes -or $m.url -cne "https://github.com/$Repository/releases/download/$Tag/$archive" -or $m.size -ne (Get-Item "$win/$archive").Length) {
            throw 'Unexpected update metadata'
        }
        go run "$root/scripts/verify-update/main.go" "$win/$archive" $PublicKey.Trim() $m.signature
        if ($LASTEXITCODE) { throw 'Update signature mismatch' }
        Copy-Item $manifest,"$win/$archive" $assets
    }
    Get-ChildItem $assets -File | Sort-Object Name | ForEach-Object {
        (Get-FileHash $_.FullName -Algorithm SHA256).Hash.ToLowerInvariant() + '  ' + $_.Name
    } | Set-Content "$work/SHA256SUMS.txt" -Encoding ascii
    Copy-Item "$work/SHA256SUMS.txt" $assets
    [IO.Directory]::CreateDirectory((Split-Path $Output)) | Out-Null
    Copy-Item -LiteralPath $assets -Destination $Output -Recurse
    Write-Host "Packages: $Output"
} finally {
    Pop-Location
    $env:GOOS = $oldOS
    $env:GOARCH = $oldArch
    $env:GOWORK = $oldWork
    $env:CGO_ENABLED = $oldCGO
    if ($work.Parent.FullName -eq (Get-Item ([IO.Path]::GetTempPath())).FullName.TrimEnd('\','/') -and $work.Name -match '^gonotes-[0-9a-f-]{36}$') {
        Remove-Item -LiteralPath $work.FullName -Recurse -Force
    }
}
