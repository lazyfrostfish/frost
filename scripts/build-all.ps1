# Build Orbit for all supported desktop platforms into dist/.
#
# Usage:
#   pwsh -File scripts/build-all.ps1                 # version from git describe
#   pwsh -File scripts/build-all.ps1 -Version 1.2.3  # explicit version
#   pwsh -File scripts/build-all.ps1 -Version 1.2.3 -SkipPackages
#   pwsh -File scripts/build-all.ps1 -Targets windows:amd64,linux:amd64
#
# Outputs:
#   dist/orbit-<ver>-<os>-<arch>[.exe]   raw binary
#   dist/orbit-<ver>-<os>-<arch>.zip     Windows archive (binary + README + docs/CONFIGURATION.md)
#   dist/orbit-<ver>-<os>-<arch>.tar.gz  Unix archive (binary + README + docs/CONFIGURATION.md)
#   dist/checksums.txt                   SHA256 sums for the archives produced here
#
# Safe to re-run: only same-named outputs are overwritten, other files under
# dist/ are left alone.
param(
  [string]$Version = "",
  # Comma-separated on the command line (-File passes it as one string).
  [string[]]$Targets = @("windows:amd64", "linux:amd64", "linux:arm64", "darwin:amd64", "darwin:arm64"),

  [switch]$SkipPackages,
  [switch]$NoRebuildSyso,
  [string]$OutDir = "dist"
)
$ErrorActionPreference = "Stop"
Set-Location (Split-Path -Parent $PSScriptRoot)

function Resolve-Version {
  param([string]$Requested)
  if ($Requested) {
    $v = $Requested
  } else {
    try {
      $v = (& git describe --tags --always --dirty 2>$null | Select-Object -First 1)
      if (-not $v) { $v = "dev" }
    } catch {
      $v = "dev"
    }
  }
  return $v
}

$Version = Resolve-Version $Version
$Targets = @($Targets | ForEach-Object { $_ -split "," } | Where-Object { $_.Trim() } | ForEach-Object { $_.Trim() })
$out = $OutDir
New-Item -ItemType Directory -Force -Path $out | Out-Null

Write-Host "version: $Version"

# Rebuild the Windows resource file from orbit.rc when windres is available so
# the icon matches assets/icons/app.ico. Without windres we fall back to the
# committed orbit_windows_amd64.syso (Go links it only for windows/amd64).
$windres = Get-Command windres -ErrorAction SilentlyContinue
if ($windres -and -not $NoRebuildSyso -and (Test-Path "orbit.rc")) {
  Write-Host "rebuilding orbit_windows_amd64.syso with windres ($($windres.Source))"
  & $windres.Source -i orbit.rc -o orbit_windows_amd64.syso -O coff --include-dir .
  if ($LASTEXITCODE -ne 0) {
    Write-Warning "windres failed; using the committed orbit_windows_amd64.syso"
  } else {
    Write-Host "note: orbit_windows_amd64.syso was regenerated; commit it if the icon changed"
  }
} else {
  Write-Host "windres not found or skipped; using the committed orbit_windows_amd64.syso for windows/amd64"
}

$ldflags = "-s -w -X orbit/internal/orbit.Version=$Version"
$saved = @{
  CGO_ENABLED = $env:CGO_ENABLED
  GOOS        = $env:GOOS
  GOARCH      = $env:GOARCH
}
$archivePaths = New-Object System.Collections.Generic.List[string]
$isWinHost = ($env:OS -eq "Windows_NT")

try {
  foreach ($t in $Targets) {
    $parts = $t.Split(":")
    if ($parts.Count -ne 2) { throw "invalid target '$t', expected os:arch" }
    $goos, $goarch = $parts
    if ($goos -eq "windows" -and $goarch -ne "amd64") {
      Write-Warning "skipping ${t}: only windows/amd64 has an embedded resource (.syso)"
      continue
    }
    $ext = if ($goos -eq "windows") { ".exe" } else { "" }
    $base = "orbit-$Version-$goos-$goarch"
    $exe = Join-Path $out "$base$ext"
    Write-Host "building $exe"
    $env:CGO_ENABLED = "0"; $env:GOOS = $goos; $env:GOARCH = $goarch
    & go build -trimpath -ldflags $ldflags -o $exe .
    if ($LASTEXITCODE -ne 0) { throw "build failed for $goos/$goarch" }
    if (-not (Test-Path $exe)) { throw "build did not produce $exe" }

    if ($SkipPackages) { continue }

    if ($goos -eq "windows") { $archive = Join-Path $out "$base.zip" } else { $archive = Join-Path $out "$base.tar.gz" }
    Write-Host "packaging $archive"
    $stageRoot = Join-Path ([IO.Path]::GetTempPath()) ("orbit-pkg-" + [Guid]::NewGuid().ToString("N"))
    $stage = Join-Path $stageRoot $base
    try {
      New-Item -ItemType Directory -Force -Path (Join-Path $stage "docs") | Out-Null
      Copy-Item -Force $exe (Join-Path $stage "orbit$ext")
      Copy-Item -Force "README.md" (Join-Path $stage "README.md")
      Copy-Item -Force "docs/CONFIGURATION.md" (Join-Path $stage "docs/CONFIGURATION.md")
      if (Test-Path $archive) { Remove-Item -Force $archive }
      if ($goos -eq "windows") {
        if ($isWinHost) {
          Compress-Archive -Path (Join-Path $stage "*") -DestinationPath $archive -CompressionLevel Optimal
        } else {
          # tar is present on Windows 10+ and carries zip support.
          & tar.exe -a -c -f $archive -C $stage .
          if ($LASTEXITCODE -ne 0) { throw "zip failed for $archive" }
        }
      } else {
        & tar -czf $archive -C $stageRoot $base
        if ($LASTEXITCODE -ne 0) { throw "tar.gz failed for $archive" }
      }
      $archivePaths.Add($archive)
    } finally {
      Remove-Item -Recurse -Force $stageRoot -ErrorAction SilentlyContinue
    }
  }
} finally {
  foreach ($k in $saved.Keys) {
    if ($null -eq $saved[$k]) { Remove-Item "Env:$k" -ErrorAction SilentlyContinue } else { Set-Item "Env:$k" $saved[$k] }
  }
}

if (-not $SkipPackages -and $archivePaths.Count -gt 0) {
  # Merge with any checksums.txt already in dist/ so repeated runs for a
  # subset of targets keep entries for archives built earlier.
  $sumFile = Join-Path $out "checksums.txt"
  $entries = @{}
  if (Test-Path $sumFile) {
    foreach ($line in Get-Content $sumFile) {
      if ($line -match '^([0-9a-fA-F]{64})\s+\*?(.+)$') {
        $entries[$Matches[2].Trim()] = $Matches[1].ToLowerInvariant()
      }
    }
  }
  foreach ($a in $archivePaths) {
    $hash = (Get-FileHash -Algorithm SHA256 $a).Hash.ToLowerInvariant()
    $entries[(Split-Path -Leaf $a)] = $hash
  }
  $lines = $entries.Keys | Sort-Object | ForEach-Object { "$($entries[$_])  $_" }
  [IO.File]::WriteAllLines((Join-Path (Get-Location) $sumFile), [string[]]$lines, (New-Object System.Text.UTF8Encoding($false)))
  Write-Host "checksums: $sumFile"
}

Write-Host "done: $out"
