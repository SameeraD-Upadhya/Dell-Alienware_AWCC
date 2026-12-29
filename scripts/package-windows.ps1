param(
    [string]$Version = "dev"
)
$ErrorActionPreference = "Stop"

$stage = "dist/pkg-win"
$zipPath = "dist/g15ctrl-$Version-windows-amd64.zip"
$syso = "cmd/g15ctrl/rsrc_windows_amd64.syso"

Remove-Item -Recurse -Force $stage -ErrorAction SilentlyContinue
Remove-Item -Force $zipPath -ErrorAction SilentlyContinue
New-Item -ItemType Directory -Force -Path $stage | Out-Null

$env:CGO_ENABLED = "0"
try {
    go run ./tools/genrsrc -manifest packaging/g15ctrl.manifest -out $syso
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

    $env:GOOS = "windows"
    $env:GOARCH = "amd64"
    go build -trimpath -ldflags "-s -w -X main.version=$Version" -o "$stage/g15ctrl.exe" ./cmd/g15ctrl
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
} finally {
    Remove-Item -Force $syso -ErrorAction SilentlyContinue
    Remove-Item Env:GOOS, Env:GOARCH -ErrorAction SilentlyContinue
}

Copy-Item LICENSE "$stage/LICENSE"
if (Test-Path README.md) {
    Copy-Item README.md "$stage/README.md"
}

Compress-Archive -Path "$stage/*" -DestinationPath $zipPath -Force
Remove-Item -Recurse -Force $stage
Write-Host "Packaged $zipPath"
