$ErrorActionPreference = "Stop"
New-Item -ItemType Directory -Force -Path dist | Out-Null

$env:CGO_ENABLED = "0"
$syso = "cmd/g15ctrl/rsrc_windows_amd64.syso"

try {
    go run ./tools/genrsrc -manifest packaging/g15ctrl.manifest -out $syso
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

    $env:GOOS = "windows"
    $env:GOARCH = "amd64"
    go build -trimpath -o dist/g15ctrl-windows-amd64.exe ./cmd/g15ctrl
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
} finally {
    Remove-Item $syso -ErrorAction SilentlyContinue
}

$env:GOOS = "linux"
$env:GOARCH = "amd64"
go build -trimpath -o dist/g15ctrl-linux-amd64 ./cmd/g15ctrl
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Remove-Item Env:GOOS, Env:GOARCH -ErrorAction SilentlyContinue
Write-Host "Built dist/g15ctrl-windows-amd64.exe and dist/g15ctrl-linux-amd64"
