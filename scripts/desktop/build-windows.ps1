$ErrorActionPreference = 'Stop'
$Root = [System.IO.Path]::GetFullPath((Join-Path $PSScriptRoot '../..'))

function Invoke-Checked {
    param([string]$Command, [string[]]$Arguments)
    & $Command @Arguments
    if ($LASTEXITCODE -ne 0) { throw "$Command failed with exit code $LASTEXITCODE" }
}

$oldDesktop = $env:VITE_DESKTOP
$oldGOOS = $env:GOOS
$oldGOARCH = $env:GOARCH
$oldCGO = $env:CGO_ENABLED
Push-Location $Root
try {
    Push-Location (Join-Path $Root 'frontend')
    try {
        Invoke-Checked 'npm.cmd' @('ci')
        $env:VITE_DESKTOP = '1'
        Invoke-Checked 'npm.cmd' @('run', 'build')
    } finally { Pop-Location }

    New-Item -ItemType Directory -Force -Path 'dist/desktop/windows' | Out-Null
    $env:GOOS = 'windows'
    $env:GOARCH = 'amd64'
    $env:CGO_ENABLED = '0'
    Invoke-Checked 'go' @('build', '-trimpath', '-tags', 'desktop,production', '-o', 'dist/desktop/windows/stocks-calculator.exe', './cmd/desktop')
    Write-Host "Built $(Join-Path $Root 'dist/desktop/windows/stocks-calculator.exe')"
} finally {
    $env:VITE_DESKTOP = $oldDesktop
    $env:GOOS = $oldGOOS
    $env:GOARCH = $oldGOARCH
    $env:CGO_ENABLED = $oldCGO
    Pop-Location
}
