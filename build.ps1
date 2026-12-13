# Build the router binaries into .\dist
#   xray-linux-*         VLESS over raw (tcp)
#   xray-xhttp-linux-*   VLESS over XHTTP
$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot
New-Item -ItemType Directory -Force dist | Out-Null

$env:CGO_ENABLED = '0'
$env:GOOS = 'linux'
$env:GOMIPS = 'softfloat'
$targets = @(
    @('arm64', 'raw', 'xray-linux-arm64'),
    @('mipsle', 'raw', 'xray-linux-mipsle-softfloat'),
    @('arm64', 'xhttp', 'xray-xhttp-linux-arm64'),
    @('mipsle', 'xhttp', 'xray-xhttp-linux-mipsle-softfloat')
)
foreach ($t in $targets) {
    $env:GOARCH = $t[0]
    Write-Host "building $($t[2])"
    go build -o "dist/$($t[2])" -tags $t[1] -trimpath -buildvcs=false -ldflags "-X github.com/xtls/xray-core/core.build=mini-$($t[1]) -s -w -buildid=" ./main
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
}
Get-ChildItem dist | Select-Object Name, Length