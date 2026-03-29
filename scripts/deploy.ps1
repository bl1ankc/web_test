# 一键构建并启动（需已安装 Docker Desktop 或 Docker Engine + Compose 插件）
$ErrorActionPreference = "Stop"
$Root = Split-Path -Parent $PSScriptRoot
Set-Location $Root

if (-not (Get-Command docker -ErrorAction SilentlyContinue)) {
    Write-Host "未找到 docker，请先安装 Docker Desktop。" -ForegroundColor Red
    exit 1
}

docker compose version 2>$null | Out-Null
if ($LASTEXITCODE -ne 0) {
    Write-Host "未找到 docker compose，请安装 Compose 插件。" -ForegroundColor Red
    exit 1
}

if (-not (Test-Path -Path ".env")) {
    Write-Host "未找到 .env，正在从 .env.deploy.example 复制，请编辑 .env 设置 JWT_SECRET 与 PUBLIC_BASE_URL 后重新运行。" -ForegroundColor Yellow
    Copy-Item ".env.deploy.example" ".env" -Force
    exit 1
}

Write-Host "构建并启动容器…"
docker compose up -d --build

Write-Host "完成。查看日志: docker compose logs -f --tail=100"
Write-Host "浏览器访问端口见 .env 中的 DEPLOY_PORT（默认 8080）。"
