# Isolated upgrade check. The app's go.mod, lockfiles and UI stay intact.
[CmdletBinding()]
param([string]$Version, [switch]$Native, [switch]$CheckClient)
$ErrorActionPreference = 'Stop'
$previousWork = $env:GOWORK
Push-Location (Join-Path $PSScriptRoot '../../../..')
try {
    $env:GOWORK = 'off'
    $targetVersion = & bun scripts/mygo-version.ts beta $Version
    if ($LASTEXITCODE -or !$targetVersion) { throw 'Cannot resolve a MyGo beta. Use -Version for an explicit version.' }
    $pkg = './internal/nativeui/testdata/mygo1'
    $out = New-Item -ItemType Directory -Path ".mygo/mygo1-$([guid]::NewGuid().ToString('N'))"
    Write-Host "MyGo $targetVersion experiment: $($out.FullName)"
    $mod = Join-Path $out.FullName 'beta.mod'
    $modFlag = "-modfile=$mod"
    Copy-Item -LiteralPath go.mod -Destination $mod
    Copy-Item -LiteralPath go.sum -Destination (Join-Path $out.FullName 'beta.sum')
    go mod edit $modFlag "-require=github.com/egoist/mygo@$targetVersion"
    if ($LASTEXITCODE) { throw 'Cannot prepare the alternate module file.' }
    go mod tidy $modFlag
    if ($LASTEXITCODE) { throw 'Cannot resolve the beta dependencies.' }
    $resolved = go list $modFlag -mod=readonly -m -f '{{.Version}}' github.com/egoist/mygo
    if ($LASTEXITCODE -or $resolved -ne $targetVersion) { throw "Unexpected MyGo version: $resolved" }

    # A failed interaction in one beta must not hide its native window or
    # client build result. Report every requested check and fail at the end.
    $failed = @()
    go vet $modFlag -mod=readonly $pkg
    if ($LASTEXITCODE) { $failed += 'probe vet' }
    go test $modFlag -mod=readonly -count=1 -timeout 1m -v $pkg
    if ($LASTEXITCODE) { $failed += 'probe tests' }
    if ($Native) {
        go run $modFlag -mod=readonly $pkg -out $out.FullName
        if ($LASTEXITCODE) { $failed += 'native window' }
        go test $modFlag -mod=readonly -tags kinpage_native -count=1 -timeout 1m -run '^TestDesktopNativeWindow$' .
        if ($LASTEXITCODE) { $failed += 'native desktop app' }
    }
    if ($CheckClient) {
        go build $modFlag -mod=readonly '-gcflags=windows/...=-e' -o (Join-Path $out.FullName 'client.exe') .
        if ($LASTEXITCODE) { $failed += 'full client build' } else { Write-Host 'Direct client build passed' }
        go test $modFlag -mod=readonly -count=1 -timeout 3m ./internal/nativeui
        if ($LASTEXITCODE) { $failed += 'native UI tests' }
    }
    if ($failed.Count) { throw "MyGo $targetVersion failed: $($failed -join ', ')." }
} finally {
    $env:GOWORK = $previousWork
    Pop-Location
}
