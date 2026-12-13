# Build the router binaries into .\dist
$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot
New-Item -ItemType Directory -Force dist | Out-Null

$env:CGO_ENABLED = '0'
$env:GOOS = 'linux'
$env:GOMIPS = 'softfloat'
$targets = @{ 'arm64' = 'xray-linux-arm64'; 'mipsle' = 'xray-linux-mipsle-softfloat' }
foreach ($arch in $targets.Keys) {
    $env:GOARCH = $arch
    Write-Host "building $($targets[$arch])"
    go build -o "dist/$($targets[$arch])" -trimpath -buildvcs=false -ldflags '-X github.com/xtls/xray-core/core.build=mini -s -w -buildid=' ./main
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
}
Get-ChildItem dist | Select-Object Name, Length
