# 01 - IDC Console 系统全局架构设计

## 一、 系统架构总览

IDC Console 采用**领域驱动分层架构（Layered Architecture）**与**接口驱动设计（Interface-Driven Design）**。在保证高性能并发、易维护性的同时，通过 Monorepo 实现前后端同仓协同。

```mermaid
graph TD
    subgraph "客户端 Client Layer"
        Browser["现代浏览器 (Chrome / Edge / Safari / Firefox)"]
        Mobile["移动端响应式视图 / 飞书工作台内置浏览器"]
    end

    subgraph "前端应用 (apps/web)"
        VueApp["Vue 3.5 + TypeScript + Vite"]
        UIComp["Arco Design / TailwindCSS / ECharts 5"]
        Terminal["Web Console (noVNC Canvas + xterm.js)"]
        Pinia["Pinia 状态管理 + 强类型 API Client"]
    end

    subgraph "网关与分发层"
        Gateway["Go 内置 HTTP/WS 路由器 (Gin/Fiber)"]
        EmbedFS["go:embed 嵌入式前端静态资源"]
        WSProxy["Gorilla WebSocket 动态流代理"]
    end

    subgraph "核心业务服务层 (apps/server/internal/service)"
        AuthSvc["鉴权服务 (JWT / 角色权限 / 飞书SSO)"]
        VMSvc["虚拟化实例全生命周期管理"]
        NodeSvc["宿主机集群与节点管理"]
        IPAMSvc["IPv4/IPv6 地址规划与分配"]
        SecSvc["安全组与防火墙规则引擎"]
        NotifySvc["通知网关 (飞书卡片 / QQ邮件)"]
        JobSvc["异步任务与定时监控调度"]
    end

    subgraph "驱动适配层 (apps/server/internal/driver)"
        direction TB
        subgraph "Mock 模拟器文件夹 (driver/mock)"
            MockPVE["PVE 仿真驱动 (内存状态机+拟真监控)"]
            MockESXi["ESXi 仿真驱动"]
            MockNotify["通知日志捕获驱动 (可回显)"]
            MockVNC["VNC 仿真图像流发生器"]
        end
        subgraph "Real 真实生产文件夹 (driver/real)"
            RealPVE["PVE 官方 SDK 驱动 (go-proxmox)"]
            RealESXi["VMware 官方驱动 (govmomi)"]
            RealSSH["原生 Go SSH 连接池驱动"]
            RealLark["飞书官方 SDK (oapi-sdk-go)"]
            RealMail["QQ 邮箱 SMTP TLS 驱动"]
        end
    end

    subgraph "基础设施与存储 (Docker 容器内)"
        MySQL["MySQL 8.0+ (InnoDB / B-Tree 索引)"]
        Redis["Redis 7.x (分布式锁 / 缓存 / 队列)"]
    end

    Browser --> VueApp
    Mobile --> VueApp
    VueApp -->|RESTful API| Gateway
    Terminal -->|WebSocket Stream| WSProxy
    Gateway --> EmbedFS
    Gateway --> AuthSvc
    Gateway --> VMSvc
    Gateway --> NodeSvc
    Gateway --> IPAMSvc
    Gateway --> SecSvc
    Gateway --> NotifySvc

    VMSvc & NodeSvc -->|统一抽象接口| MockPVE
    VMSvc & NodeSvc -->|统一抽象接口| RealPVE
    VMSvc & NodeSvc -->|统一抽象接口| RealSSH
    NotifySvc -->|统一抽象接口| MockNotify
    NotifySvc -->|统一抽象接口| RealLark
    NotifySvc -->|统一抽象接口| RealMail

    AuthSvc & VMSvc & NodeSvc & IPAMSvc --> MySQL
    JobSvc & WSProxy --> Redis
```

---

## 二、 Monorepo 目录结构规范

新工程 `D:\projects\idc_console` 采用统一单仓多模块组织：

```text
idc_console/
├── docs/                             # 系统全套设计与开发文档
│   ├── README.md                     # 文档导航总览
│   ├── 01_SYSTEM_ARCHITECTURE.md     # 系统架构设计
│   ├── 02_DATABASE_DESIGN.md         # 数据库设计与完整 DDL
│   ├── 03_DRIVER_AND_MOCK_DESIGN.md  # 虚拟化驱动与 Mock/Real 分离规范
│   ├── 04_INTEGRATIONS.md            # 飞书、QQ 邮箱与智简魔方集成
│   └── 05_DOCKER_CONTAINERIZATION.md # Docker 容器化与本地运行指南
├── docker/                           # 容器化配置文件
│   ├── Dockerfile                    # 多阶段构建 Dockerfile
│   ├── docker-compose.yml            # 生产级编排
│   ├── docker-compose.dev.yml        # 本地开发热重载编排
│   └── env.example                   # 环境变量示例
├── scripts/                          # 运维脚本 (迁移、构建、种子数据填充)
│   ├── migrate.sh / .bat
│   └── build.sh / .bat
├── apps/
│   ├── web/                          # 前端工程 (Vue 3.5 + Vite + TS)
│   │   ├── package.json
│   │   ├── vite.config.ts
│   │   ├── src/
│   │   │   ├── api/                  # 自动生成的强类型后端 API SDK
│   │   │   ├── assets/               # 矢量图标、操作系统 Logo
│   │   │   ├── components/           # 高复用原子业务组件
│   │   │   │   ├── console/          # Web VNC / SSH 终端弹窗
│   │   │   │   ├── status/           # 状态 Badge / 呼吸灯
│   │   │   │   └── charts/           # ECharts 监控折线图/仪表盘
│   │   │   ├── router/               # 路由配置 (支持动态权限过滤)
│   │   │   ├── stores/               # Pinia 状态管理 (User / App / Theme)
│   │   │   ├── views/                # 业务视图页面
│   │   │   │   ├── dashboard/        # 控制台首页仪表盘
│   │   │   │   ├── instance/         # 实例列表、创建向导、实例详情
│   │   │   │   ├── node/             # 宿主机节点、集群拓扑
│   │   │   │   ├── ipam/             # IPv4/IPv6 子网池管理
│   │   │   │   ├── template/         # 镜像模板与 ISO 管理
│   │   │   │   ├── security/         # 安全组防火墙
│   │   │   │   ├── plan/             # 套餐与定价管理
│   │   │   │   ├── user/             # 用户、租户、角色权限
│   │   │   │   └── system/           # 系统配置、飞书配置、邮件配置、备份
│   │   │   └── App.vue
│   │   └── tailwind.config.js
│   │
│   └── server/                       # 后端工程 (Go 1.23+)
│       ├── go.mod
│       ├── cmd/
│       │   └── server/               # 程序入口 main.go
│       └── internal/
│           ├── config/               # 配置加载器 (支持 .env / YAML / 环境变量)
│           ├── controller/           # HTTP API 控制器层
│           │   ├── v1/               # API v1 路由控制器
│           │   └── openapi/          # 智简魔方对接标准 API 控制器
│           ├── middleware/           # 中间件 (CORS / JWT Auth / RateLimit / AuditLog)
│           ├── model/                # GORM 数据实体定义
│           ├── repository/           # 数据访问层 (数据库 CRUD)
│           ├── service/              # 核心业务逻辑层
│           │
│           ├── driver/               # 🔌 驱动层 (核心：Mock 与 Real 严格物理隔离)
│           │   ├── contract/         # 驱动契约/接口定义 (Hypervisor, Notify, Storage)
│           │   ├── mock/             # 📁 模拟实现文件夹 (用于演示、测试、独立展示)
│           │   │   ├── pve_mock.go   # PVE 模拟器 (全状态机模拟)
│           │   │   ├── esxi_mock.go  # ESXi 模拟器
│           │   │   ├── lark_mock.go  # 飞书消息模拟器 (内存日志回显)
│           │   │   ├── mail_mock.go  # 邮件模拟器
│           │   │   └── vnc_mock.go   # VNC 模拟数据流
│           │   └── real/             # 📁 真实生产实现文件夹 (直连基础设施)
│           │       ├── pve_real.go   # 基于 go-proxmox 的真实 PVE 驱动
│           │       ├── esxi_real.go  # 基于 govmomi 的真实 ESXi 驱动
│           │       ├── ssh_real.go   # 原生 Go SSH 连接池与命令执行驱动
│           │       ├── lark_real.go  # 飞书官方 SDK 真实推送驱动
│           │       └── mail_real.go  # QQ 邮箱 SMTP 真实发信驱动
│           │
│           └── ws/                   # WebSocket 控制台代理 (noVNC 协议转接)
```

---

## 三、 “合在一起，方便拆开”的具体实现机制

### 1. 合在一起（单体化运行与分发）
Go 语言标准库原生提供了 `embed.FS` 能力：
```go
// cmd/server/main.go
package main

import (
    "embed"
    "io/fs"
    "net/http"
    "github.com/gin-gonic/gin"
)

//go:embed dist/*
var webStaticFS embed.FS

func RegisterStaticRoutes(r *gin.Engine) {
    // 将前端构建产物内嵌到二进制中
    distFS, _ := fs.Sub(webStaticFS, "dist")
    r.NoRoute(gin.WrapH(http.FileServer(http.FS(distFS))))
}
```
- **编译结果**：整个系统输出为一个 `idc-console` 二进制执行文件，包含所有前端 HTML/JS/CSS 及后端服务，直接在 Docker 镜像或宿主机中一行命令即可运行。

### 2. 方便拆开（微服务/独立部署解耦）
- 前端与后端之间完全通过标准 RESTful JSON API 和标准 WebSocket 通信；
- 前端配置 `VITE_API_BASE_URL` 即可随意指向远程独立后端集群；
- 后端无需改动一行代码，直接作为无状态 API Server 弹性扩容。

---

## 四、 核心安全与鉴权体系

1. **认证（Authentication）**：
   - 采用标准 **JWT (JSON Web Token)**，支持 Access Token (短效 2h) + Refresh Token (长效 7d)；
   - 密码哈希采用工业标准的 **Argon2id** 或 **Bcrypt**（耗费计算因子防止彩虹表破解，彻底淘汰老系统的明文/简单加密）。
2. **凭据安全加密存储（Credential Protection）**：
   - 宿主机 PVE 密码/API Token、SSH 私钥、飞书 AppSecret、QQ 邮箱授权码等敏感数据，入库前全部使用 **AES-256-GCM**（结合系统主密钥派生）进行加密存储，防范数据库泄露风险。
3. **细粒度权限控制（RBAC）**：
   - 支持多角色定义（超级管理员、机房运维人员、普通租户/客户）；
   - API 中间件统一拦截权限校验，前端路由按角色动态加载。
