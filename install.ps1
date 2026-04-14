# install.ps1 — Install ccm (Claude Code Manager) on Windows
# Usage: irm https://raw.githubusercontent.com/Sriram-PR/ccm/main/install.ps1 | iex

$ErrorActionPreference = "Stop"

$repo = "Sriram-PR/ccm"
$apiUrl = "https://api.github.com/repos/$repo/releases/latest"

# Detect architecture
$arch = switch ($env:PROCESSOR_ARCHITECTURE) {
    "AMD64" { "amd64" }
    "ARM64" { "arm64" }
    default {
        Write-Error "Unsupported architecture: $env:PROCESSOR_ARCHITECTURE"
        exit 1
    }
}

Write-Host "Fetching latest release..." -ForegroundColor Cyan

try {
    $release = Invoke-RestMethod -Uri $apiUrl -Headers @{ Accept = "application/vnd.github+json" }
} catch {
    Write-Error "Failed to fetch release info: $_"
    exit 1
}

$version = $release.tag_name
$assetName = "ccm_$($version.TrimStart('v'))_windows_$arch.zip"
$asset = $release.assets | Where-Object { $_.name -eq $assetName }

if (-not $asset) {
    Write-Error "Asset not found: $assetName"
    exit 1
}

Write-Host "Downloading ccm $version for windows/$arch..." -ForegroundColor Cyan

$tmpDir = Join-Path $env:TEMP "ccm-install-$(Get-Random)"
New-Item -ItemType Directory -Path $tmpDir -Force | Out-Null
$zipPath = Join-Path $tmpDir $assetName

try {
    Invoke-WebRequest -Uri $asset.browser_download_url -OutFile $zipPath
} catch {
    Write-Error "Download failed: $_"
    Remove-Item -Recurse -Force $tmpDir
    exit 1
}

# Extract
Expand-Archive -Path $zipPath -DestinationPath $tmpDir -Force

$binary = Get-ChildItem -Path $tmpDir -Filter "ccm.exe" -Recurse | Select-Object -First 1
if (-not $binary) {
    Write-Error "ccm.exe not found in archive"
    Remove-Item -Recurse -Force $tmpDir
    exit 1
}

# Install to user-local directory
$installDir = Join-Path $env:LOCALAPPDATA "Programs\ccm"
New-Item -ItemType Directory -Path $installDir -Force | Out-Null
Copy-Item -Path $binary.FullName -Destination (Join-Path $installDir "ccm.exe") -Force

# Add to PATH if not already present
$userPath = [Environment]::GetEnvironmentVariable("Path", "User")
if ($userPath -notlike "*$installDir*") {
    [Environment]::SetEnvironmentVariable("Path", "$userPath;$installDir", "User")
    $env:Path = "$env:Path;$installDir"
    Write-Host "Added $installDir to user PATH" -ForegroundColor Yellow
}

# Cleanup
Remove-Item -Recurse -Force $tmpDir

Write-Host "ccm $version installed to $installDir\ccm.exe" -ForegroundColor Green
Write-Host ""
Write-Host "Restart your terminal, then run:" -ForegroundColor Cyan
Write-Host "  ccm setup" -ForegroundColor White
Write-Host ""
Write-Host "The setup wizard will walk you through creating profiles and logging in." -ForegroundColor Cyan
