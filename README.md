# IDC Console (云基础设施与虚拟化统一管理平台)

[![Docker](https://img.shields.io/badge/Docker-Ready-2496ED?logo=docker&logoColor=white)](./docker/docker-compose.yml)
[![Go](https://img.shields.io/badge/Backend-Go_1.23-00ADD8?logo=go&logoColor=white)](./apps/server)
[![Vue](https://img.shields.io/badge/Frontend-Vue_3.5_TypeScript-4FC08D?logo=vuedotjs&logoColor=white)](./apps/web)
[![Lark](https://img.shields.io/badge/Integration-Feishu_Lark-00D6B9?logo=feishu&logoColor=white)](./docs/04_INTEGRATIONS.md)

---

## 🌟 项目亮点与核心优势

1. **前后端一体化与可分拆 (Monorepo)**：
   - 默认利用 Go `embed` 特性将 Vue 3.5 前端打包为单个二进制，**一行命令即可分发与运行**；
   - 保持严格的 RESTful API 解耦，随时可拆分为独立前后端微服务部署。
2. **模拟（Mock）与真实（Real）双目录物理隔离**：
   - `internal/driver/mock/` 与 `internal/driver/real/` 完全独立物理隔离；
   - **Mock 模式**：内置全功能状态机、平滑正弦波监控曲线与模拟 Web VNC 终端流，无需物理机即可向客户展示；
   - **Real 模式**：直连物理 Proxmox VE (PVE API) 与 VMware ESXi 集群。
3. **全容器化保护**：
   - 提供多阶段极速编译 Dockerfile 与带 CPU/内存配额限制的 `docker-compose.yml`，绝不卡顿宿主机。
4. **企业级生态深度集成**：
   - **飞书 (Lark)**：官方 SDK 交互式富文本告警卡片 + 飞书扫码 SSO 统一免登；
   - **QQ 邮箱**：异步 TLS 465 发信队列 + HTML 交付账单单模板；
   - **智简魔方**：标准 OpenAPI 自动开通/暂停/重装回调接口。
5. **规范化数据库**：
   - 彻底重构老系统的 SQL，建立全套标准的 B-Tree 联合索引、自增主键 + UUID 体系与种子数据。

---

## 🚀 极速启动指南

### 方式一：容器化一键启动 (推荐，防卡顿、零污染)
确保本地已运行 Docker Desktop，在项目根目录双击执行 `run.bat` 或在终端运行：

```bash
docker compose -f docker/docker-compose.yml up -d --build
```

- **访问地址**：`http://localhost:1314`
- **默认管理员账号**：`admin`
- **默认管理员密码**：`Admin@123456`
- **数据库映射端口**：`localhost:33066`

---

## 📁 核心工程目录

```text
idc_console/
├── docs/                             # 📚 全套架构、数据库、驱动与集成文档
│   ├── 01_SYSTEM_ARCHITECTURE.md     # 系统架构设计
│   ├── 02_DATABASE_DESIGN.md         # 数据库设计与完整 DDL SQL
│   ├── 03_DRIVER_AND_MOCK_DESIGN.md  # 虚拟化驱动与 Mock/Real 隔离规范
│   ├── 04_INTEGRATIONS.md            # 飞书、QQ 邮箱与智简魔方集成规范
│   └── 05_DOCKER_CONTAINERIZATION.md # Docker 容器化指南
├── docker/                           # 🐳 容器化构建与编排配置
│   ├── Dockerfile                    # 多阶段极简构建 Dockerfile
│   ├── docker-compose.yml            # 生产编排 (带资源配额)
│   └── init.sql                      # 初始化数据库脚本
├── apps/
│   ├── server/                       # ⚡ Go 核心后端服务
│   │   ├── cmd/server/main.go        # 程序入口 (静态 embed 挂载)
│   │   ├── internal/driver/contract/ # 驱动契约接口
│   │   ├── internal/driver/mock/     # 📁 模拟驱动文件夹 (全功能仿真状态机)
│   │   ├── internal/driver/real/     # 📁 真实驱动文件夹 (PVE/ESXi/飞书/邮件)
│   │   └── internal/service/         # 业务逻辑层
│   └── web/                          # 🎨 Vue 3.5 + TS + TailwindCSS 现代化前端
│       ├── src/views/dashboard/      # 总览看板 (实时监控折线图/集群水位)
│       ├── src/views/instance/       # 实例管理 (卡片/表格视图、控制台)
│       ├── src/views/node/           # 宿主机集群拓扑
│       ├── src/views/system/         # 系统设置 (Mock/Real切换、飞书/邮件测试)
│       └── src/views/login/          # 登录页 (账号密码 + 飞书扫码 SSO)
├── run.bat                           # Windows 一键启动脚本
└── README.md
```
