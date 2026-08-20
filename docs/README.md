# IDC Console (云基础设施管理控制台) 设计与重构文档体系

欢迎阅读 **IDC Console** 新一代云基础设施与虚拟化统一管理平台的技术架构与重构设计文档。

本项目是由原 `idc-lark`（前端）与 `idc_lark_php`（后端）两个老旧项目升级而来的全新架构。旨在打造一个**高性能、极简部署、全真 Mock/Real 隔离、支持公有云级现代 UI 与深度生态集成（飞书 + QQ 邮箱 + 智简魔方）**的云管理平台。

---

## 📚 文档目录索引

| 文档编号 | 文档名称 | 核心内容概述 | 链接 |
| :--- | :--- | :--- | :--- |
| **01** | **系统全局架构设计** | 技术栈选型（Go + Vue 3.5 TS）、Monorepo 一体化单体/可拆分设计、容器化架构体系 | [01_SYSTEM_ARCHITECTURE.md](./01_SYSTEM_ARCHITECTURE.md) |
| **02** | **数据库设计与完整 DDL** | 彻底重构的规范化数据模型、ER 关系图、带完备索引与外键约束的生产级 SQL DDL、初始化种子数据 | [02_DATABASE_DESIGN.md](./02_DATABASE_DESIGN.md) |
| **03** | **虚拟化驱动与 Mock/Real 双目录隔离** | `HypervisorDriver` 抽象接口、PVE/ESXi 真实驱动与全真演示仿真器驱动设计规范 | [03_DRIVER_AND_MOCK_DESIGN.md](./03_DRIVER_AND_MOCK_DESIGN.md) |
| **04** | **第三方生态对接设计** | 飞书（Lark）机器人卡片/告警/SSO、QQ 邮箱 SMTP 发信服务、智简魔方 DCIM API 对接 | [04_INTEGRATIONS.md](./04_INTEGRATIONS.md) |
| **05** | **Docker 容器化与本地开发编排** | 容器化方案、Docker Compose 多环境编排（Mock 演示容器 / Real 生产容器）、开发热重载 | [05_DOCKER_CONTAINERIZATION.md](./05_DOCKER_CONTAINERIZATION.md) |
| **06** | **1Panel 现代化运维面板生产部署** | 阿里云私有 ACR 授权、Docker Compose 生产编排、反向代理与 HTTPS 自动续签 | [06_1PANEL_DEPLOYMENT_GUIDE.md](./06_1PANEL_DEPLOYMENT_GUIDE.md) |
| **07** | **GitHub Actions 与分支自动发布指南** | 分支分流（Mock/Main 隔离）、打包合规校验工具、阿里云 ACR 自动推送 | [GITHUB_WORKFLOW_GUIDE.md](./GITHUB_WORKFLOW_GUIDE.md) |

---

## 🎯 重构核心原则

1. **结构清晰，物理隔离**：
   - 模拟环境（`mock/`）与真实生产（`real/`）严格置于不同独立目录，由控制层通过接口（Interface）统一注入，绝对杜绝逻辑混杂。
2. **前后端一体化与可分拆**：
   - 默认通过 Go 的 `go:embed` 将前端打包为单个二进制可执行文件，极简分发；
   - 前后端严格通过 RESTful API + WebSocket 通信，可瞬间拆分为独立的前后端微服务部署。
3. **原生全容器化运行**：
   - 本地无需安装复杂环境，统一由 Docker + Docker Compose 运行，避免污染本地系统。
4. **标准化与现代感**：
   - 数据库全小写蛇形命名，消除无索引、`FIND_IN_SET` 和 JSON 乱象；
   - UI 采用企业公有云控制台标准，支持明亮/暗黑自适应主题与无缝交互体验。
