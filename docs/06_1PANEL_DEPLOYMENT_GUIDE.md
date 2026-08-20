# IDC Console - 1Panel 现代化面板生产部署与运维指南

本文档介绍如何在 **1Panel** 现代化 Linux 服务器运维管理面板中，无缝对接阿里云容器镜像服务（ACR），一键拉取部署 **IDC Console (胖小尹的作品集)** 并配置域名反向代理与自动化热更新。

---

## 一、部署前置准备

在进行 1Panel 部署前，请确保满足以下条件：
1. **服务器环境**：已安装并正常运行 1Panel 面板（Linux x86_64 / arm64）；
2. **防火墙与安全组**：服务器提供商（如阿里云/腾讯云）安全组已放行 **1314**（应用服务默认端口）及 **80/443**（Web 访问端口）；
3. **阿里云 ACR 凭据**：
   - 镜像仓库地址：`crpi-vrso5s2zv7dk1hk1.cn-wulanchabu.personal.cr.aliyuncs.com`
   - 镜像全路径：`crpi-vrso5s2zv7dk1hk1.cn-wulanchabu.personal.cr.aliyuncs.com/pangxiaoyin/idc-console:mock`
   - 访问账号：阿里云 ACR 用户名
   - 访问密码：阿里云 ACR 独立访问密码

---

## 二、在 1Panel 中配置阿里云私有镜像仓库

为了让 1Panel 具备从您的私有 ACR 仓库极速拉取镜像的权限，只需在面板中配置一次凭据：

1. 登录 1Panel 管理面板；
2. 点击左侧导航栏的 **`容器`** ➔ **`镜像仓库`** ➔ 点击 **`创建`**（或添加镜像仓库）：
   - **名称**：`阿里云ACR-乌兰察布`（自定义名称即可）
   - **镜像服务器**：`crpi-vrso5s2zv7dk1hk1.cn-wulanchabu.personal.cr.aliyuncs.com`
   - **用户名**：填入您的阿里云 ACR 用户名
   - **密码**：填入您的阿里云 ACR 独立访问密码
3. 点击 **保存**，并在列表右侧点击 **测试连接**，确保状态显示为“连接成功”。

---

## 三、创建容器编排项目 (Docker Compose 一键部署)

1Panel 提供了强大的 Compose 容器编排能力，可同时管理应用、MySQL 8.0 数据库与 Redis 缓存。

1. 进入 1Panel 左侧菜单：**`容器`** ➔ **`编排`** ➔ 点击右上角 **`创建编排`**；
2. **基本信息**：
   - **编排名称**：`idc-console`
3. **编排内容**（直接将下方 YAML 复制粘贴至编辑器中）：

```yaml
version: '3.8'

networks:
  idc-network:
    driver: bridge

volumes:
  mysql_data:
  redis_data:

services:
  # ==========================================
  # 1. 核心应用服务 (Go 1.23 + Vue 3.5 内嵌一体化)
  # ==========================================
  idc-app:
    image: crpi-vrso5s2zv7dk1hk1.cn-wulanchabu.personal.cr.aliyuncs.com/pangxiaoyin/idc-console:mock
    container_name: idc-console-app
    restart: unless-stopped
    ports:
      - "1314:1314"
    environment:
      - APP_MODE=mock                 # mock: 演示模式, real: 真实生产模式
      - PORT=1314
      - DB_HOST=idc-db
      - DB_PORT=3306
      - DB_USER=idc_user
      - DB_PASSWORD=IdcPassword123!
      - DB_NAME=idc_console
      - REDIS_HOST=idc-redis:6379
      - JWT_SECRET=idc_console_jwt_secure_secret_2026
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

  # ==========================================
  # 2. 规范化 MySQL 8.0 数据库
  # ==========================================
  idc-db:
    image: mysql:8.0.36
    container_name: idc-console-db
    restart: unless-stopped
    command: 
      - --default-authentication-plugin=mysql_native_password
      - --character-set-server=utf8mb4
      - --collation-server=utf8mb4_unicode_ci
      - --innodb-buffer-pool-size=256M
    environment:
      MYSQL_ROOT_PASSWORD: RootPassword123!
      MYSQL_DATABASE: idc_console
      MYSQL_USER: idc_user
      MYSQL_PASSWORD: IdcPassword123!
    volumes:
      - mysql_data:/var/lib/mysql
    ports:
      - "33066:3306"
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

  # ==========================================
  # 3. Redis 缓存服务
  # ==========================================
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

4. 点击 **确认** 启动编排，1Panel 将自动拉取阿里云 ACR 镜像并依次拉起数据库、缓存与主控制台应用。

---

## 四、访问验证与默认管理员凭据

- **直接访问**：打开浏览器输入 `http://<服务器公网IP>:1314`
- **默认登录凭据**：
  - **管理员账号**：`admin`
  - **登录密码**：`Admin@123456`
- **版权声明**：登录页与主控台底部均常驻展示 `胖小尹的作品集 © 2026 All Rights Reserved. [湘ICP备2026007851号-1]`。

---

## 五、域名绑定与 HTTPS SSL 证书配置 (1Panel 反向代理)

如果您希望使用自定义域名访问（例如 `https://console.yourdomain.com`）：

1. 在 1Panel 左侧菜单点击 **`网站`** ➔ **`创建网站`** ➔ 选择 **`反向代理`**；
2. **主域名**：填写您的域名（如 `console.yourdomain.com`，需提前将 DNS A 记录解析到服务器 IP）；
3. **代理地址**：填写 `http://127.0.0.1:1314`；
4. 创建成功后，点击该网站右侧的 **`配置`** ➔ **`HTTPS`** ➔ 选择 **`申请证书`**（支持 Let's Encrypt / ACME 免费自动续签证书）；
5. 开启“强制 HTTPS”，保存生效即可通过安全链接访问控制台。

---

## 六、日常版本自动热更新流程

当您在 GitHub 的 `mock` 分支推送了新代码后，GitHub Actions 会自动编译并将新镜像推送到阿里云 ACR。您在 1Panel 中更新只需两步：

1. 打开 1Panel ➔ **`容器`** ➔ **`编排`** ➔ 找到 `idc-console`；
2. 点击右侧的 **`更多`** ➔ **`拉取镜像`**（或点击 **`重新构建/重启`**）；
3. 1Panel 会在 10 秒内自动完成镜像下载与容器平滑重启，业务数据保存在 `mysql_data` 卷中不受任何影响！
