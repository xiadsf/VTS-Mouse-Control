# 打包 Go 版 VTS 无面捕插件（替代原 PyInstaller + build.ps1）
#
# 用法：
#   .\build.ps1              # 打便携版 exe（不打安装包，避免依赖 NSIS）
#   .\build.ps1 -Installer   # 额外打 Windows 安装包（mygo 会自动下载 NSIS）
param(
    [switch]$Installer,
    [string]$Out = 'build'
)
$ErrorActionPreference = 'Stop'

$here = Split-Path -Parent $MyInvocation.MyCommand.Path
$envScript = Join-Path (Split-Path -Parent $here) '.toolchain\env.ps1'
if (Test-Path $envScript) {
    . $envScript
} elseif (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    throw '未找到 go：请安装 Go 1.27.5 并加入 PATH，或先在仓库根目录准备 .toolchain\env.ps1。'
}
Set-Location $here

Write-Host '==> go vet' -ForegroundColor Cyan
go vet ./...
if ($LASTEXITCODE -ne 0) { throw 'go vet 失败' }

Write-Host '==> go build' -ForegroundColor Cyan
go build ./...
if ($LASTEXITCODE -ne 0) { throw 'go build 失败' }

$mygoArgs = @('build', '-o', $Out)
if (-not $Installer) { $mygoArgs += '-skip-installer' }

Write-Host "==> mygo $($mygoArgs -join ' ')" -ForegroundColor Cyan
go tool mygo @mygoArgs
if ($LASTEXITCODE -ne 0) { throw 'mygo build 失败' }

# 控制台版：--calibrate / --diag 这些交互命令需要真正的控制台。
# MyGo 打出来的是窗口程序（windowsgui），命令行里看不到输出、也读不到 stdin。
$cliDir = Join-Path $here "$Out\windows-amd64"
New-Item -ItemType Directory -Force -Path $cliDir | Out-Null
Write-Host '==> 控制台版 VTS-Mouse-Control-CLI.exe' -ForegroundColor Cyan
go build -o (Join-Path $cliDir 'VTS-Mouse-Control-CLI.exe') ./cmd/vtsmc
if ($LASTEXITCODE -ne 0) { throw 'CLI 构建失败' }

Write-Host "完成：$cliDir" -ForegroundColor Green
Get-ChildItem $cliDir -File | Select-Object Name, Length | Format-Table -AutoSize | Out-String | Write-Host
