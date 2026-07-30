# Build SpendPCTime as a Windows GUI app (no console window).
$ErrorActionPreference = "Stop"
$env:Path = [System.Environment]::GetEnvironmentVariable("Path","Machine") + ";" + [System.Environment]::GetEnvironmentVariable("Path","User") + ";" + (Join-Path $env:USERPROFILE "go\bin")
Set-Location $PSScriptRoot
New-Item -ItemType Directory -Force -Path build\bin | Out-Null

# Keep embedded SVG in sync with root icon.svg, then rasterize for Windows PE icon.
Copy-Item -Force icon.svg internal\assets\icon.svg
go run ./tools/genicon .
$gopathBin = Join-Path (go env GOPATH) "bin"
$rsrc = Join-Path $gopathBin "rsrc.exe"
if (-not (Test-Path $rsrc)) {
    $rsrc = Join-Path $env:USERPROFILE "go\bin\rsrc.exe"
}
if (-not (Test-Path $rsrc)) {
    Write-Host "Installing rsrc..."
    go install github.com/akavel/rsrc@latest
    $rsrc = Join-Path $gopathBin "rsrc.exe"
}
if (-not (Test-Path $rsrc)) { throw "rsrc not found; install: go install github.com/akavel/rsrc@latest" }
& $rsrc -ico assets\icon.ico -o rsrc_windows_amd64.syso
if ($LASTEXITCODE -ne 0) { throw "rsrc failed" }

go build -ldflags="-H=windowsgui -s -w" -o build\bin\SpendPCTime.exe .
Write-Host "Built build\bin\SpendPCTime.exe (GUI, no console, custom icon)"
