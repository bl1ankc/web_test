#!/usr/bin/env bash
# 一键构建并启动（需已安装 Docker 与 Docker Compose 插件）
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

if ! command -v docker >/dev/null 2>&1; then
  echo "未找到 docker，请先安装 Docker：https://docs.docker.com/get-docker/"
  exit 1
fi

if ! docker compose version >/dev/null 2>&1; then
  echo "未找到 docker compose，请安装 Docker Compose 插件或使用 docker-compose"
  exit 1
fi

if [[ ! -f .env ]]; then
  cp .env.deploy.example .env
  echo "已从 .env.deploy.example 创建 .env，请编辑 JWT_SECRET 与 PUBLIC_BASE_URL 后重新执行本脚本。"
  exit 1
fi

echo "构建并启动容器…"
docker compose up -d --build

echo "完成。查看日志: docker compose logs -f --tail=100"
echo "访问: ${PUBLIC_BASE_URL:-http://localhost:${DEPLOY_PORT:-8080}}（请与 .env 中 PUBLIC_BASE_URL 一致）"
