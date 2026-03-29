# 部署说明（一键启动 / 外网访问）

## 方式一：Docker（推荐）

### 前置条件

- 服务器已安装 [Docker](https://docs.docker.com/get-docker/) 与 [Docker Compose 插件](https://docs.docker.com/compose/install/)（`docker compose` 命令可用）。

### 步骤

1. 将本项目完整拷贝到服务器某目录。
2. 复制环境变量模板并编辑：

   ```bash
   cp .env.deploy.example .env
   ```

   至少设置：

   - **`JWT_SECRET`**：长随机字符串（生产环境不要使用默认值）。
   - **`PUBLIC_BASE_URL`**：用户浏览器访问站点时使用的地址，例如 `http://你的公网IP:8080` 或 `https://域名`（不要末尾斜杠）。用于邮件验证链接等。
   - **`DEPLOY_PORT`**（可选）：宿主机映射端口，默认 `8080`，与防火墙/安全组放行端口一致。

3. 一键部署：

   **Linux / macOS**

   ```bash
   chmod +x scripts/deploy.sh
   ./scripts/deploy.sh
   ```

   **Windows（PowerShell）**

   ```powershell
   .\scripts\deploy.ps1
   ```

   或手动：

   ```bash
   docker compose up -d --build
   ```

4. **外网访问**：在云平台安全组/本机防火墙中放行 **`DEPLOY_PORT`**（默认 8080）的 **入站 TCP**。浏览器访问 `http://公网IP:端口` 即可。

5. 常用命令：

   ```bash
   docker compose logs -f    # 日志
   docker compose down       # 停止
   docker compose up -d --build   # 更新代码后重新构建
   ```

数据与上传文件保存在项目目录下的 **`data/`**（SQLite）与 **`uploads/`**，已通过卷挂载持久化。

---

## 方式二：本机直接运行（无 Docker）

1. 安装 Go 1.22+、Node 20+。
2. 构建前端：`npm ci && npm run build`。
3. 设置环境变量（同上 `JWT_SECRET`、`PUBLIC_BASE_URL` 等），并确保：

   ```bash
   set APP_ADDR=0.0.0.0:8080
   ```

   默认配置已监听 `0.0.0.0:8080`，可接受来自局域网 / 公网（若防火墙放行）的连接。

4. 运行：`go run ./cmd/server` 或先 `go build -o app ./cmd/server` 再执行 `./app`。

---

## HTTPS 与域名

生产环境建议在容器前使用 **Nginx / Caddy** 反向代理，配置 TLS 证书，并将 `PUBLIC_BASE_URL` 设为 `https://你的域名`。

---

## 故障排查

- **本机能访问、外网不能**：检查云厂商安全组、服务器防火墙（如 `ufw allow 8080/tcp`）、以及 `DEPLOY_PORT` 是否与访问端口一致。
- **邮件验证链接错误**：确认 `PUBLIC_BASE_URL` 与浏览器实际访问地址一致（含协议与端口）。
