# safe-git one-command installer (Windows / PowerShell).
#
# Usage:
#   irm https://raw.githubusercontent.com/0rionix/safe-git/main/install.ps1 | iex
#
# Options (env vars):
#   $env:VERSION   = specific tag (default: latest release)
#   $env:BINDIR    = install directory (default: $env:USERPROFILE\.local\bin)
#   $env:REPO      = github owner/repo (default: 0rionix/safe-git)
#
# Prefers a prebuilt release archive (no Go required). Falls back to
# `go install` of all four binaries if Go is available and no asset is found.

$ErrorActionPreference = "Stop"

$Repo    = if ($env:REPO)    { $env:REPO }    else { "0rionix/safe-git" }
$Version = if ($env:VERSION) { $env:VERSION } else { "latest" }
$BinDir  = if ($env:BINDIR)  { $env:BINDIR }  else { Join-Path $env:USERPROFILE ".local\bin" }

function Note($m)  { Write-Host "install: $m" }
function Fail($m)  { Write-Host "install: $m" -ForegroundColor Red; exit 1 }

# --- platform detection -------------------------------------------------------
$Arch = switch ($env:PROCESSOR_ARCHITECTURE) {
  "AMD64" { "amd64" }
  "ARM64" { "arm64" }
  default { Fail "unsupported arch: $env:PROCESSOR_ARCHITECTURE" }
}

New-Item -ItemType Directory -Force -Path $BinDir | Out-Null
$Asset = "safe-git_${Version}_windows_${Arch}.zip"
$Url   = "https://github.com/$Repo/releases/latest/download/$Asset"

function Try-Download {
  Note "downloading $Url"
  try {
    $tmp = New-Item -ItemType Directory -Path (Join-Path $env:TEMP "sgit-install-$(Get-Random)")
    $zip = Join-Path $tmp $Asset
    Invoke-WebRequest -Uri $Url -OutFile $zip -UseBasicParsing
    Expand-Archive -Path $zip -DestinationPath $tmp -Force
    foreach ($name in @("safe-git","safe-gh","sgit","sgh")) {
      $src = Join-Path $tmp "$name.exe"
      if (Test-Path $src) { Copy-Item $src (Join-Path $BinDir "$name.exe") -Force }
    }
    Remove-Item -Recurse -Force $tmp
    return $true
  } catch {
    return $false
  }
}

function Fallback-Go {
  $go = Get-Command go -ErrorAction SilentlyContinue
  if ($go) { $goPath = $go.Source }
  elseif (Test-Path "C:\Program Files\Go\bin\go.exe") { $goPath = "C:\Program Files\Go\bin\go.exe" }
  else { Fail "no release asset for windows/$Arch and Go not found; cannot install." }
  $env:GOOS = "windows"; $env:GOARCH = $Arch
  # Build from a local checkout if we're inside one; otherwise go install.
  if (Test-Path "./cmd/safe-git/main.go") {
    Note "building from local source."
    foreach ($cmd in @("safe-git","safe-gh","sgit","sgh")) {
      & $goPath build -trimpath -o (Join-Path $BinDir "$cmd.exe") "./cmd/$cmd"
      if ($LASTEXITCODE -ne 0) { Fail "go build $cmd failed." }
    }
    return
  }
  Note "no prebuilt asset found; building with Go."
  $target = "github.com/$Repo/cmd/"
  & $goPath install "${target}safe-git@latest" "${target}safe-gh@latest" "${target}sgit@latest" "${target}sgh@latest"
  if ($LASTEXITCODE -ne 0) { Fail "go install failed." }
}

if (-not (Try-Download)) { Fallback-Go }

Note "installed to $BinDir"
$pathOk = ($env:Path -split ";") -contains $BinDir
if (-not $pathOk) {
  Note "NOTE: add $BinDir to your PATH (User environment variable)."
}
Note "safe-git is ready. Open a new shell if needed."
