# Build Orbit for all supported desktop platforms into dist\.
param([string]$Version = "1.0.0")
$ErrorActionPreference = "Stop"
Set-Location (Split-Path -Parent $PSScriptRoot)
$out = "dist"
New-Item -ItemType Directory -Force -Path $out | Out-Null
$ldflags = "-s -w -X orbit/internal/orbit.Version=$Version"
$targets = @(
  @("windows", "amd64", ".exe"),
  @("linux", "amd64", ""),
  @("linux", "arm64", ""),
  @("darwin", "amd64", ""),
  @("darwin", "arm64", "")
)
foreach ($t in $targets) {
  $goos, $goarch, $ext = $t
  $file = Join-Path $out "orbit-$Version-$goos-$goarch$ext"
  Write-Host "building $file"
  $env:CGO_ENABLED = "0"; $env:GOOS = $goos; $env:GOARCH = $goarch
  go build -trimpath -ldflags $ldflags -o $file .
  if ($LASTEXITCODE -ne 0) { throw "build failed for $goos/$goarch" }
}
Remove-Item Env:CGO_ENABLED, Env:GOOS, Env:GOARCH -ErrorAction SilentlyContinue
Write-Host "done: $out"
