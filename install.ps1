# OpenPeach Windows installer — downloads the correct platform binary from
# GitHub releases. No npm, no Node.js runtime, no compile step needed.
#
# Usage:
#   irm https://raw.githubusercontent.com/svanikhansh/OpenPeach/main/install.ps1 | iex

param(
  [string]$Version = "v1.0.0",
  [string]$InstallDir = "$env:LOCALAPPDATA\OpenPeach"
)

$Repo = "svanikhansh/OpenPeach"
$Binary = "peach-windows-amd64.exe"
$Url = "https://github.com/$Repo/releases/download/$Version/$Binary"

Write-Host "OpenPeach installer" -ForegroundColor Cyan
Write-Host "  Platform: windows/amd64"
Write-Host "  Install to: $InstallDir"

New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null

Write-Host "  Downloading $Url..."
$TempFile = "$env:TEMP\peach.exe"

# Prefer Invoke-WebRequest, fall back to curl
try {
  Invoke-WebRequest -Uri $Url -OutFile $TempFile -ErrorAction Stop
} catch {
  Write-Host "  Invoke-WebRequest failed, trying curl.exe..." -ForegroundColor Yellow
  curl.exe -fsSL $Url -o $TempFile
}

Copy-Item -Force $TempFile "$InstallDir\peach.exe"
Copy-Item -Force $TempFile "$InstallDir\openpeach.exe"
Remove-Item -Force $TempFile -ErrorAction SilentlyContinue

Write-Host "  Installed: $InstallDir\peach.exe"
Write-Host "  Copied:    $InstallDir\openpeach.exe"

# Add to PATH if not already present
if ($env:PATH -notlike "*$InstallDir*") {
  $userPath = [Environment]::GetEnvironmentVariable("PATH", "User")
  [Environment]::SetEnvironmentVariable("PATH", "$userPath;$InstallDir", "User")
  $env:PATH += ";$InstallDir"
  Write-Host "  Added $InstallDir to PATH."
}

& "$InstallDir\peach.exe" --version

Write-Host ""
Write-Host "OpenPeach installed successfully! Run 'peach' to launch the TUI." -ForegroundColor Green