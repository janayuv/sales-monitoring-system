param(
    [string]$Version = "2.0.0",
    [string]$BuildNumber = "1",
    [string]$UpdaterPublicKey = ""
)

$ErrorActionPreference = "Stop"
$Root = Split-Path -Parent $PSScriptRoot
Set-Location $Root

$BuildDate = (Get-Date).ToUniversalTime().ToString("yyyy-MM-ddTHH:mm:ssZ")
$GitCommit = "dev"
if (Test-Path "$Root\.git") {
    $GitCommit = (git rev-parse --short HEAD 2>$null)
    if (-not $GitCommit) { $GitCommit = "dev" }
}

Write-Host "1. Building React 19 production bundle..."
Push-Location "$Root\frontend"
npm run build
if ($LASTEXITCODE -ne 0) { throw "Frontend build failed" }
Pop-Location

Write-Host "2. Compiling production Go/Wails binary (v$Version, commit $GitCommit)..."
$env:CGO_ENABLED = "1"
$LdFlags = "-s -w -H windowsgui -X salesmonitor/backend/internal/config.AppVersion=$Version -X salesmonitor/backend/internal/config.BuildDate=$BuildDate -X salesmonitor/backend/internal/config.GitCommit=$GitCommit -X salesmonitor/backend/internal/config.BuildNumber=$BuildNumber -X salesmonitor/backend/internal/config.UpdaterPublicKey=$UpdaterPublicKey"
New-Item -ItemType Directory -Force -Path "$Root\bin" | Out-Null
go build -tags production -ldflags "$LdFlags" -o "$Root\bin\SalesMonitoringSystemNext.exe" ./backend/cmd/desktop
if ($LASTEXITCODE -ne 0) { throw "Go build failed" }

$MakeNsis = Get-Command makensis.exe -ErrorAction SilentlyContinue
if (-not $MakeNsis -and (Test-Path "C:\Program Files (x86)\NSIS\makensis.exe")) {
    $MakeNsis = Get-Item "C:\Program Files (x86)\NSIS\makensis.exe"
}
if ($MakeNsis) {
    Write-Host "3. Building NSIS .exe installer..."
    & $MakeNsis /DAPP_VERSION=$Version /DEXE_SOURCE="$Root\bin\SalesMonitoringSystemNext.exe" /DOUT_FILE="$Root\bin\SalesMonitoringSystemNext-$Version-setup.exe" "$Root\build\windows\installer.nsi"
    if ($LASTEXITCODE -ne 0) { throw "NSIS build failed" }
}

$Candle = Get-Command candle.exe -ErrorAction SilentlyContinue
$Light = Get-Command light.exe -ErrorAction SilentlyContinue
if (-not $Candle -and (Test-Path "C:\Program Files (x86)\WiX Toolset v3.14\bin\candle.exe")) {
    $Candle = Get-Item "C:\Program Files (x86)\WiX Toolset v3.14\bin\candle.exe"
    $Light = Get-Item "C:\Program Files (x86)\WiX Toolset v3.14\bin\light.exe"
}
if ($Candle -and $Light) {
    Write-Host "4. Building WiX v3.14 .msi installer..."
    $ObjDir = "$Root\bin\wixobj"
    New-Item -ItemType Directory -Force -Path $ObjDir | Out-Null
    & $Candle -nologo -arch x64 "-dAppVersion=$Version" "-dExeSource=$Root\bin\SalesMonitoringSystemNext.exe" -out "$ObjDir\product.wixobj" "$Root\build\windows\product.wxs"
    if ($LASTEXITCODE -ne 0) { throw "WiX candle failed" }
    & $Light -nologo -sice:ICE61 -out "$Root\bin\SalesMonitoringSystemNext-$Version-x64.msi" "$ObjDir\product.wixobj"
    if ($LASTEXITCODE -ne 0) { throw "WiX light failed" }
}

Write-Host "Build & packaging finished in $Root\bin"
Get-ChildItem "$Root\bin" | Select-Object Name, Length
