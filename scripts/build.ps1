$ErrorActionPreference = "Stop"
New-Item -ItemType Directory -Force -Path dist | Out-Null

$env:CGO_ENABLED = "0"

$env:GOOS = "windows"
$env:GOARCH = "amd64"
go build -trimpath -o dist/g15ctrl-windows-amd64.exe ./cmd/g15ctrl
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

$env:GOOS = "linux"
$env:GOARCH = "amd64"
go build -trimpath -o dist/g15ctrl-linux-amd64 ./cmd/g15ctrl
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Remove-Item Env:GOOS, Env:GOARCH -ErrorAction SilentlyContinue
Write-Host "Built dist/g15ctrl-windows-amd64.exe and dist/g15ctrl-linux-amd64"
