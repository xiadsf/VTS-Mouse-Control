# 从 Go 源码启动（开发用）
param(
    [switch]$Headless,
    [string]$Page = ''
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

$runArgs = @()
if ($Headless) { $runArgs += '--headless' }
if ($Page) { $runArgs += "--page=$Page" }
go run ./cmd/vtsmc @runArgs
