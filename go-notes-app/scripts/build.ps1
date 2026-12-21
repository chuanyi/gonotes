$ErrorActionPreference = 'Stop'
$appRoot = Split-Path -Parent $PSScriptRoot
$previousCGO = $env:CGO_ENABLED
Push-Location -LiteralPath $appRoot
try {
    $env:CGO_ENABLED = '0'
    go tool mygo build -platform windows/amd64 -skip-installer -o build
    if ($LASTEXITCODE -ne 0) { throw 'GoNotes build failed.' }

    # Keep the registered clipper command pointing at the same executable.
    $exe = Join-Path $appRoot 'build/go-notes-app.exe'
    Copy-Item -LiteralPath 'build/windows-amd64/GoNotes.exe' -Destination $exe -Force
    Write-Host "Built: $exe"
} finally {
    Pop-Location
    $env:CGO_ENABLED = $previousCGO
}
