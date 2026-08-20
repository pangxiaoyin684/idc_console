# 🚀 IDC Console 容器化极速启动与运维指南

本文档提供 **IDC Console** 基于 Docker 的一键构建、启动、运维排错及常用命令清单。

---

## ⚡ 一键构建与启动指令

在项目根目录 **`D:\projects\idc_console`** 下打开终端（PowerShell 或 CMD），直接运行：

```bash
docker compose -f docker/docker-compose.yml up -d --build
```

> **💡 说明**：该命令会自动完成前端 Vue 3.5 生产构建、Go 后端编译以及拉取轻量级 MySQL 8.0 与 Redis 容器，并在后台运行。全过程设置了严格的 CPU 和内存资源限制，不会导致本地电脑卡顿。

---

## 🌐 服务访问与默认凭据

容器启动成功后，即可直接在浏览器访问：

| 服务名称 | 访问地址 / 连接串 | 默认账号 / 凭据 | 备注说明 |
| :--- | :--- | :--- | :--- |
| **IDC Console 控制台** | **`http://localhost:1314`** | 账号: `admin`<br>密码: `Admin@123456` | 登录页提供了一键填入演示凭据按钮 |
| **MySQL 8.0 数据库** | `localhost:33066` | 用户名: `idc_user`<br>密码: `IdcPassword123!`<br>数据库: `idc_console` | 宿主机 33066 端口映射，防本地端口冲突 |
| **Redis 缓存** | `localhost:6379` (容器内互联) | 无密码 | 内存上限 100MB 保护 |

---

## 🛠️ 常用容器运维命令清单

### 1. 查看应用实时运行日志
```bash
# 查看主业务服务日志 (实时滚动跟踪)
docker compose -f docker/docker-compose.yml logs -f idc-app

# 查看 MySQL 数据库初始化与运行日志
docker compose -f docker/docker-compose.yml logs -f idc-db

# 查看所有容器组合日志
docker compose -f docker/docker-compose.yml logs -f
```

### 2. 检查容器资源开销 (确认轻量不卡顿)
```bash
docker stats idc-console-app idc-console-db idc-console-redis
```

### 3. 重启某个指定服务
```bash
# 重启主业务应用
docker compose -f docker/docker-compose.yml restart idc-app

# 重启数据库
docker compose -f docker/docker-compose.yml restart idc-db
```

### 4. 停止并关闭容器集群
```bash
# 停止容器但保留数据库数据卷
docker compose -f docker/docker-compose.yml down

# 停止容器并彻底清理数据卷 (重置所有数据)
docker compose -f docker/docker-compose.yml down -v
```

### 5. 进入容器内部 Shell 调试
```bash
# 进入 Go 应用 Alpine 容器
docker exec -it idc-console-app /bin/sh

# 进入 MySQL 容器并使用命令行连接数据库
docker exec -it idc-console-db mysql -uidc_user -pIdcPassword123! idc_console
```

---

## ❓ 常见问题与排错

### Q1: 提示端口冲突（如 1314 或 33066 已被占用）？
可在 `docker/docker-compose.yml` 中修改映射端口：
```yaml
ports:
  - "1314:1314"   # 前面的 1314 为宿主机访问端口，可改为其他未占用端口如 "1315:1314"
```

### Q2: 如何切换 Mock（模拟演示）与 Real（真实生产）模式？
1. **方式一（运行时热切换）**：登录控制台进入【生态与系统设置】页面，点击一键切换。
2. **方式二（容器环境变量固定）**：在 `docker/docker-compose.yml` 中将 `APP_MODE=mock` 改为 `APP_MODE=real`，并重新执行启动命令。
