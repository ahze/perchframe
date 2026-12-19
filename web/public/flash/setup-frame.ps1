<#
.SYNOPSIS
  One-command USB setup script for Android photo frames & tablets on Windows PowerShell
  (Walmart Onn 10.1" Frameo, Amazon Fire, Lenovo Tab, etc.).

.EXAMPLE
  .\setup-frame.ps1
  .\setup-frame.ps1 -ServerUrl "http://192.168.1.50:8082" -Timezone "America/New_York"
#>
param(
  [string]$ServerUrl = "",
  [string]$Timezone = "America/New_York",
  [ValidateSet("disable", "keep", "enable")]
  [string]$WifiAdb = "disable",
  [string]$ApkPath = "",
  [string]$ApkUrl = ""
)

$ErrorActionPreference = "Stop"
[Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12

# 1. Locate adb.exe or auto-download official Google platform-tools
$AdbCmd = Get-Command adb.exe -ErrorAction SilentlyContinue
if ($AdbCmd) {
  $AdbExe = $AdbCmd.Source
} else {
  $CacheDir = Join-Path $env:LOCALAPPDATA "PerchFrame"
  $CachedAdb = Join-Path $CacheDir "platform-tools\adb.exe"
  if (Test-Path $CachedAdb) {
    $AdbExe = $CachedAdb
  } else {
    Write-Host "adb.exe not found in PATH - downloading official Android platform-tools for Windows..." -ForegroundColor Cyan
    New-Item -ItemType Directory -Force -Path $CacheDir | Out-Null
    $ZipPath = Join-Path $CacheDir "platform-tools-windows.zip"
    Invoke-WebRequest -UseBasicParsing -Uri "https://dl.google.com/android/repository/platform-tools-latest-windows.zip" -OutFile $ZipPath
    Expand-Archive -Force -Path $ZipPath -DestinationPath $CacheDir
    Remove-Item -Force $ZipPath -ErrorAction SilentlyContinue
    $AdbExe = $CachedAdb
  }
}

# 2. Locate local perchframe-kiosk.apk or download automatically
$TempApk = $null
if (-not $ApkPath) {
  $ScriptDir = if ($PSScriptRoot) { $PSScriptRoot } else { (Get-Location).Path }
  foreach ($cand in @(
    (Join-Path (Get-Location).Path "perchframe-kiosk.apk"),
    (Join-Path $ScriptDir "perchframe-kiosk.apk"),
    (Join-Path $ScriptDir "build\perchframe-kiosk.apk")
  )) {
    if (Test-Path $cand) {
      $ApkPath = $cand
      break
    }
  }
}

if (-not $ApkPath -or -not (Test-Path $ApkPath)) {
  $TempApk = Join-Path ([System.IO.Path]::GetTempPath()) ("perchframe-kiosk-" + [guid]::NewGuid().ToString("N") + ".apk")
  $Urls = New-Object System.Collections.Generic.List[string]
  if ($ApkUrl) { $Urls.Add($ApkUrl) }
  if ($ServerUrl -match "^(https?://[^/?#]+)") {
    $Urls.Add($Matches[1] + "/flash/perchframe-kiosk.apk")
  }
  $Urls.Add("https://perchframe.org/flash/perchframe-kiosk.apk")
  $Urls.Add("https://github.com/ahze/perchframe/releases/latest/download/perchframe-kiosk.apk")

  $Downloaded = $false
  foreach ($u in $Urls) {
    try {
      Write-Host "Downloading signed perchframe-kiosk.apk from $u..." -ForegroundColor Cyan
      Invoke-WebRequest -UseBasicParsing -Uri $u -OutFile $TempApk
      if ((Get-Item $TempApk).Length -gt 4096) {
        $ApkPath = $TempApk
        $Downloaded = $true
        break
      }
    } catch {
      # Try next mirror
    }
  }
  if (-not $Downloaded) {
    throw "Could not download perchframe-kiosk.apk. Download it from /flash/perchframe-kiosk.apk and pass -ApkPath .\perchframe-kiosk.apk."
  }
}

try {
  Write-Host "Waiting for USB Android frame (make sure USB debugging is ON and tap 'Allow' on the frame screen)..." -ForegroundColor Yellow
  & $AdbExe wait-for-device
  & $AdbExe devices

  Write-Host "Installing PerchFrame Kiosk ($ApkPath)..." -ForegroundColor Cyan
  $InstallOut = (& $AdbExe install -r $ApkPath 2>&1 | Out-String)
  if ($LASTEXITCODE -ne 0 -or $InstallOut -notmatch "Success") {
    if ($InstallOut -match "INSTALL_FAILED_UPDATE_INCOMPATIBLE") {
      Write-Host "Replacing previous dev-signed APK with release-signed PerchFrame Kiosk..." -ForegroundColor Yellow
      & $AdbExe uninstall org.perchframe.kiosk | Out-Null
      & $AdbExe install -r $ApkPath
      if ($LASTEXITCODE -ne 0) { throw "adb install failed" }
    } else {
      throw "APK install failed: $InstallOut"
    }
  } else {
    Write-Host $InstallOut.Trim() -ForegroundColor Green
  }

  $CleanTz = if ($Timezone -match "^[A-Za-z0-9_+-]+(/[A-Za-z0-9_+-]+)*$") { $Timezone } else { "America/New_York" }

  if ($ServerUrl.Trim()) {
    & $AdbExe shell "pm clear org.perchframe.kiosk >/dev/null 2>&1 || true" | Out-Null
  }

  Write-Host "Granting backlight, return-pill & Wi-Fi update permissions and setting PerchFrame as Home launcher..." -ForegroundColor Cyan
  $ShellCmds = @(
    "appops set org.perchframe.kiosk WRITE_SETTINGS allow",
    "appops set --uid org.perchframe.kiosk WRITE_SETTINGS allow 2>/dev/null || true",
    "appops set org.perchframe.kiosk SYSTEM_ALERT_WINDOW allow",
    "appops set org.perchframe.kiosk REQUEST_INSTALL_PACKAGES allow",
    "appops set org.perchframe.kiosk RUN_IN_BACKGROUND allow 2>/dev/null || true",
    "appops set org.perchframe.kiosk RUN_ANY_IN_BACKGROUND allow 2>/dev/null || true",
    "cmd deviceidle whitelist +org.perchframe.kiosk >/dev/null 2>&1 || true",
    "settings put global stay_on_while_plugged_in 0",
    "settings put system screen_off_timeout 2147483647",
    "settings put system screen_brightness_mode 0",
    "service call alarm 3 s16 $CleanTz >/dev/null 2>&1 || true",
    "cmd deviceidle disable >/dev/null 2>&1 || true",
    "am force-stop xyz.wallpanel.app 2>/dev/null || true"
  )
  foreach ($c in $ShellCmds) {
    & $AdbExe shell $c | Out-Null
  }

  if ($ServerUrl.Trim()) {
    $CleanUrl = $ServerUrl.Trim()
    $QuotedUrl = "'" + ($CleanUrl -replace "'", "'`"\'`"'") + "'"
    Write-Host "Launching PerchFrame pointed at $CleanUrl..." -ForegroundColor Cyan
    & $AdbExe shell "am force-stop org.perchframe.kiosk && am start -W -n org.perchframe.kiosk/.MainActivity --es url $QuotedUrl"
  } else {
    Write-Host "Launching PerchFrame (auto-discovering _perchframe._tcp on Wi-Fi)..." -ForegroundColor Cyan
    & $AdbExe shell "am start -W -n org.perchframe.kiosk/.MainActivity"
  }

  foreach ($hc in @(
    "cmd package set-home-activity --user 0 org.perchframe.kiosk/.MainActivity 2>/dev/null || cmd package set-home-activity org.perchframe.kiosk/.MainActivity 2>/dev/null || true",
    "appops set net.frameo.frame RUN_IN_BACKGROUND ignore 2>/dev/null || true",
    "appops set net.frameo.frame RUN_ANY_IN_BACKGROUND ignore 2>/dev/null || true",
    "am force-stop net.frameo.frame 2>/dev/null || true"
  )) {
    & $AdbExe shell $hc | Out-Null
  }

  if ($WifiAdb -eq "disable") {
    Write-Host "Closing Wi-Fi ADB (port 5555) and locking ADB to USB-only..." -ForegroundColor Cyan
    & $AdbExe shell "settings put global adb_wifi_enabled 0 2>/dev/null || true; setprop persist.adb.tcp.port -1 2>/dev/null || true; setprop service.adb.tcp.port -1 2>/dev/null || true" | Out-Null
    try { & $AdbExe usb | Out-Null } catch {}
  } elseif ($WifiAdb -eq "enable") {
    Write-Host "Enabling Wi-Fi ADB on port 5555..." -ForegroundColor Cyan
    & $AdbExe shell "setprop persist.adb.tcp.port 5555 2>/dev/null || true" | Out-Null
    try { & $AdbExe tcpip 5555 | Out-Null } catch {}
  }

  Write-Host "Done! Unplug USB anytime - tap the top-left corner 5 times to open Frame Settings." -ForegroundColor Green
} finally {
  if ($TempApk -and (Test-Path $TempApk)) {
    Remove-Item -Force $TempApk -ErrorAction SilentlyContinue
  }
}
