# IDC Console 架构深度重构与业务全景设计方案

## 一、系统重构定位与原则

1. **原汁原味还原业务底座，消除伪 Demo 简化**：
   - 全量继承 `idc-lark` 与 `idc_lark_php` 中的所有核心业务参数（网络、存储、Cloud-Init、镜像分发、在线硬件热调整、多周期计费等）；
   - 彻底去除拼音混杂命名（如 `ccwz` ➜ `system_storage`、`dk` ➜ `disk_gb`、`nbwl` ➜ `private_network`、`isoxz` ➜ `os_template_id` 等），重构为标准化工程模型；
2. **纯粹的环境变量驱动机制**：
   - 消除界面上任何花哨突兀的 `[🟣 MOCK 演示沙箱]` 徽标与前端随意热切换按钮；
   - 严格通过服务端环境变量 `APP_MODE=mock`（演示沙箱）或 `APP_MODE=real`（生产物理机）控制，前端呈现统一、严谨、专业的生产级云控制台；
3. **多虚拟化平台驱动兼容契约 (Proxmox VE + VMware ESXi)**：
   - PVE：基于 REST API (`/api2/json/...`) + Ticket/Token + QEMU Guest Agent + VirtIO SCSI；
   - ESXi：基于 vSphere REST / pyVmomi SOAP API + Datastore + VMDK 存储池 + MHz 独占频率算力分配。

---

## 二、7 大核心业务领域详尽重构方案

### 1. IPAM 网络与 IP 端二级页架构
- **一级页面 (网段列表 / 分组管理)**：
  - **IPv4 / IPv6 网段列表**：展示网段名称、网关/掩码、总量、已用、锁定、空闲、所属分组、关联物理节点；
  - **点击网段名称 ➜ 路由跳转至二级详情页 (`/ipam/subnets/:id`)**；
  - **IP 分组管理**：支持创建分组（名称、描述、多选关联绑定多个 IP 段），并统计分组下的 IP 资源水位。
- **二级详情页面 (`/ipam/subnets/:id` / IP 明细池)**：
  - 顶部展示当前网段详细元数据（CIDR、网关、掩码、DNS1/2、VLAN Tag、利用率进度条）；
  - **IP 列表表格**：IP 地址、状态徽标（🟢 空闲 / 🔵 已分配 / 🟡 锁定 / 🟣 保留网关）、绑定云主机名（点击可直接跳到实例详情）、MAC 地址、分配租户、所属宿主机、VLAN Tag、备注；
  - **按 IP 模糊搜索与状态下拉筛选**；
  - **单条添加 IP / 批量连续生成 IP 弹窗**（起始 IP、数量/结束 IP、自动排除网络号与网关）；
  - **单条/批量编辑与释放删除**。

---

### 2. 系统镜像库 (ISO & Cloud-Init) 与节点同步矩阵
- **多平台镜像库管理**：
  - Cloud-Init 官方母盘快速克隆模板（Ubuntu、Debian、CentOS、Rocky、Windows Server）；
  - ISO 原生光盘镜像；
- **镜像下载与节点分发调度**：
  - 支持在控制台点击 **【下载镜像到节点】**，选择目标宿主机节点，下发后台异步拉取作业；
- **节点同步状态矩阵 (Node Sync Matrix)**：
  - 在镜像列表中按**机房区域与宿主机节点**以矩阵形式直观展示同步状态：
    - 🟢 **已就绪 (Ready)**：该物理机节点已完成下载并存在对应 VM 模板/ISO；
    - 🔵 **正在同步 (Downloading)**：显示当前节点拉取进度百分比；
    - ⚪ **未同步 (Not Downloaded)**：该节点暂无镜像，支持一键点击下发拉取；
    - 🔴 **同步失败 (Failed)**：Hover 悬浮查看失败报错原因并支持重试。

---

### 3. 云实例管理 (VM Lifecycle) 与全参数 Tab 分页编辑
- **开通云主机全参数向导**：
  - 硬件算力：Cores、Sockets、CPU 类型 (`host`/`kvm64`)、RAM、系统盘 NVMe、存储池 (`local-lvm`/`local-zfs`/`datastore1`)、SCSI 驱动、QEMU Agent、自启动、嵌套虚拟化；
  - 网络与 IPAM：主公网 IP 自动分配 vs 手动自选、IPv6 原生双栈、内网 NAT 私有子网绑定、峰值带宽与月流量限额；
  - Cloud-Init：镜像模板、主机名、初始 Root 密码、SSH 端口 (默认 22)；
- **实例详情页规范化 Tab 架构 (拒绝拥挤，清晰分层)**：
  - **Tab 1: 概览与基础操作 (Overview & Basic)**：
    - 状态徽标、实时运行时间、快捷电源控制、重置 Root 密码、修改备注、修改 SSH 端口、重装系统、克隆虚拟机；
  - **Tab 2: 硬件配置在线调整 (Hardware Settings)**：
    - **CPU 核心数与插槽在线调整**；
    - **内存 RAM 在线扩容与热插拔**；
    - 启动顺序 (Boot Order)、CPU 虚拟化架构类型、QEMU Guest Agent 开关；
  - **Tab 3: 磁盘与存储池管理 (Disks & Storage)**：
    - **系统盘容量在线扩容 (Resize Disk)**；
    - **挂载新增数据盘 (Attach Extra Disk)**；
    - 磁盘 IOPS 限速与读写吞吐上限调节 (`disk_read_bps` / `disk_write_bps`)；
  - **Tab 4: IP 与网络接口 (Network & IPAM)**：
    - 绑定/新增额外 IP、修改主 IP、解绑释放 IP；
    - 安全组防火墙规则关联绑定；
  - **Tab 5: 实时性能监控 (Live Metrics)**：
    - CPU 利用率、RAM 内存占用、磁盘 IOPS、公网出入流量波形图；
  - **Tab 6: 快照管理 (Snapshots)**：
    - 创建快照 (含内存 RAM)、快照回滚、删除快照；
  - **Tab 7: 实例操作与任务日志 (Audit & Task Logs)**：
    - 针对当前 VM 的管理员/用户操作流水与底层 PVE/ESXi 异步任务终端日志。

---

### 4. 规格套餐管理 (Packages & Pricing)
- 预设计算套餐：Cores、Sockets、RAM、系统盘、赠送数据盘、公网带宽、月流量限制、包含 IPv4/IPv6 数量；
- **多周期计费体系**：月付单价、季付优惠价、年付优惠价；
- **弹性扩容单价**：额外增加单个 IPv4 单价、额外扩容磁盘每 GB 单价。

---

### 5. 全链路日志与审计体系 (Audit & Operation Logs)
- **用户/租户操作日志**：
  - 记录租户登录、开机、关机、重启、密码重置、重装系统、配置升降配、费用扣缴；
- **管理员审计流水**：
  - 包含操作人、动作类型、影响资源、请求 IP、UserAgent、操作结果详情；
- **底层虚拟化任务日志 (Task Logs)**：
  - 记录 PVE UPID / ESXi Task 异步执行流水、底层命令终端输出与起止时间。

---

### 6. 生态与系统设置 (System Configuration)
- **Tab 1: 基础系统设置**（站点名称、Logo、备案信息、默认语言、注册开关）；
- **Tab 2: 告警通知设置**（飞书卡片机器人 Webhook/AppId/Secret、QQ 邮箱 SMTP SSL 465 配置）；
- **Tab 3: 流量与 QoS 设置**（全局月度流量重置日、超额自动停机/限速策略、默认带宽限制）；
- **Tab 4: 访问入口设置**（控制台域名、VNC WebSocket 代理域名与端口）；
- **Tab 5: 回收站与生命周期设置**（到期未续费自动移入回收站天数、回收站保留天数、彻底粉碎销毁策略）；
- **Tab 6: 多平台虚拟化驱动管理**（PVE 驱动配置、ESXi 驱动配置、数据库全量备份与还原）。

---

### 7. 宿主机节点与集群监控 (Node Cluster)
- **节点列表与详情**：
  - PVE / ESXi 驱动支持；
  - 存储池（`local`, `local-lvm`, `local-zfs`, `ceph`, `datastore1`）容量分配；
  - 网桥（`vmbr0`, `vmbr1`, `vSwitch0`）与物理网卡映射；
  - 宿主机 CPU、内存、存储水位实时仪表盘。

---

## 三、重构实施步骤规划

1. **第一阶段：后端数据模型与底层驱动全面升级**：
   - 完善 GORM 实体（增加子网关联、镜像节点同步表 `idc_iso_node_syncs`、磁盘挂载表 `idc_vm_disks`、硬件调整方法）；
   - 实现 PVE 与 ESXi 差异化驱动适配；
2. **第二阶段：IPAM 网段二级详情页与批量管理开发**；
3. **第三阶段：系统镜像库节点同步矩阵与远程下载功能开发**；
4. **第四阶段：实例详情页 7 大 Tab 体系与硬件/磁盘在线热调整开发**；
5. **第五阶段：系统设置 6 大 Tab 与全量用户操作日志流补齐**；
6. **第六阶段：清理所有突兀的 MOCK 标签，环境变量静默驱动，编译上线验证**。
