# 05 - Docker 容器化与本地开发编排指南

## 一、 为什么全容器化能解决“本地卡顿与环境污染”？

1. **资源精细隔离（Resource Quotas）**：
   - 可以在 `docker-compose.yml` 中严格限制各容器的最大 CPU 核数和内存占用（如 MySQL 限制 512MB，Go 服务限制 256MB），绝不会发生服务占满本地 CPU/内存导致电脑卡死的情况；
2. **零污染、一键起停**：
   - 本地主机无需安装 Go 编译器、Node.js 运行环境、MySQL 数据库或 Redis 服务，所有依赖完全封装在轻量级 Alpine Linux 容器中；
3. **环境 100% 一致**：
   - 开发环境、测试环境与最终生产机运行同一套 Docker 镜像，彻底告别“在我机器上是好的，部署就报错”的历史难题。

---

## 二、 容器编排架构设计

```mermaid
graph TD
    subgraph "Docker 容器网络 (idc-network)"
        subgraph "应用容器 (idc-console-app)"
            App["Go + Vue3 二进制一体化服务 (:8080)"]
        end
        subgraph "数据库容器 (idc-console-db)"
            MySQL["MySQL 8.0 (内存限额 512M) (:3306)"]
        end
        subgraph "缓存容器 (idc-console-redis)"
            Redis["Redis 7-Alpine (内存限额 128M) (:6379)"]
        end
    end

    HostPort["宿主机端口映射: http://localhost:8080"] --> App
    App --> MySQL
    App --> Redis
```

---

## 三、 多阶段构建 Dockerfile 示例 (`docker/Dockerfile`)

```dockerfile
# ==========================================
# 阶段一：前端静态资源构建 (Node 20 Alpine)
# ==========================================
FROM node:20-alpine AS web-builder
WORKDIR /app/web

# 利用 Docker 分层缓存加速 npm 安装
COPY apps/web/package.json apps/web/package-lock.json ./
RUN npm ci --registry=https://registry.npmmirror.com

COPY apps/web/ ./
RUN npm run build

# ==========================================
# 阶段二：Go 核心后端编译 (Go 1.23 Alpine)
# ==========================================
FROM golang:1.23-alpine AS server-builder
WORKDIR /app/server

# 安装基础编译工具
RUN apk add --no-cache git gcc musl-dev

# 缓存 Go 依赖
COPY apps/server/go.mod apps/server/go.sum ./
RUN GOPROXY=https://goproxy.cn,direct go mod download

# 将阶段一的前端构建结果复制到 Go embed 目录
COPY --from=web-builder /app/web/dist ./dist

# 编译生成极简静态二进制
COPY apps/server/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/idc-console ./cmd/server

# ==========================================
# 阶段三：生产超轻量运行镜像 (仅约 20MB)
# ==========================================
FROM alpine:3.20
WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata \
    && cp /usr/share/zoneinfo/Asia/Shanghai /etc/localtime \
    && echo "Asia/Shanghai" > /etc/timezone

# 从阶段二复制编译好的单文件应用
COPY --from=server-builder /app/idc-console /app/idc-console

# 暴露 Web 管理端口
EXPOSE 8080

# 默认以 Mock 模式启动 (可通过环境变量修改)
ENV APP_MODE=mock
ENV PORT=8080

ENTRYPOINT ["/app/idc-console"]
```

---

## 四、 Docker Compose 编排文件 (`docker/docker-compose.yml`)

```yaml
networks:
  idc-network:
    driver: bridge

volumes:
  mysql_data:
  redis_data:

services:
  # 1. 核心应用服务
  idc-app:
    build:
      context: ..
      dockerfile: docker/Dockerfile
    container_name: idc-console-app
    restart: unless-stopped
    ports:
      - "1314:1314"
    environment:
      - APP_MODE=mock              # 模式选择: mock(演示模拟) 或 real(真实生产)
      - DB_HOST=idc-db
      - DB_PORT=3306
      - DB_USER=idc_user
      - DB_PASSWORD=IdcPassword123!
      - DB_NAME=idc_console
      - REDIS_HOST=idc-redis:6379
    depends_on:
      idc-db:
        condition: service_healthy
      idc-redis:
        condition: service_started
    networks:
      - idc-network
    deploy:
      resources:
        limits:
          cpus: '1.0'
          memory: 256M

  # 2. 规范化 MySQL 8.0 数据库
  idc-db:
    image: mysql:8.0.36
    container_name: idc-console-db
    restart: unless-stopped
    command: 
      - --default-authentication-plugin=mysql_native_password
      - --character-set-server=utf8mb4
      - --collation-server=utf8mb4_unicode_ci
      - --innodb-buffer-pool-size=256M   # 严格限制内存占用，防止宿主机卡顿
    environment:
      MYSQL_ROOT_PASSWORD: RootPassword123!
      MYSQL_DATABASE: idc_console
      MYSQL_USER: idc_user
      MYSQL_PASSWORD: IdcPassword123!
    volumes:
      - mysql_data:/var/lib/mysql
      - ../docs/02_DATABASE_DESIGN.md:/docker-entrypoint-initdb.d/init.sql:ro
    ports:
      - "33066:3306"  # 映射到宿主机 33066，避免与宿主机现有 3306 端口冲突
    healthcheck:
      test: ["CMD", "mysqladmin", "ping", "-h", "localhost", "-u", "root", "-pRootPassword123!"]
      interval: 5s
      timeout: 3s
      retries: 10
    networks:
      - idc-network
    deploy:
      resources:
        limits:
          cpus: '1.0'
          memory: 512M

  # 3. Redis 缓存服务
  idc-redis:
    image: redis:7-alpine
    container_name: idc-console-redis
    restart: unless-stopped
    command: redis-server --maxmemory 100mb --maxmemory-policy allkeys-lru
    volumes:
      - redis_data:/data
    networks:
      - idc-network
    deploy:
      resources:
        limits:
          cpus: '0.5'
          memory: 128M
```

---

## 五、 本地一键启动与使用指令

在 `D:\projects\idc_console` 根目录下，只需在终端执行：

### 1. 启动全套容器环境（带资源上限保护）
```bash
# 启动所有服务并在后台运行
docker compose -f docker/docker-compose.yml up -d --build
```

### 2. 访问控制台
- 浏览器打开：`http://localhost:1314`
- 初始管理员账号：`admin`
- 初始管理员密码：`Admin@123456`

### 3. 查看运行日志与健康状态
```bash
# 查看主应用日志
docker compose -f docker/docker-compose.yml logs -f idc-app

# 检查各容器内存及 CPU 占用 (确认轻量不卡顿)
docker stats idc-console-app idc-console-db idc-console-redis
```
