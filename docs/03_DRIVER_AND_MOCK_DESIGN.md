# 03 - 虚拟化驱动与 Mock/Real 双目录隔离设计规范

## 一、 为什么必须坚持严格的“双目录物理隔离”？

在许多系统中，模拟逻辑（Mock）与生产逻辑（Real）往往通过 `if (isMock) { ... } else { ... }` 硬编码在同一个业务函数中，导致代码极其臃肿、容易误触发生产操作、且难以维护。

IDC Console 采用**面向接口编程（Interface-based Design）**与**依赖倒置原则（DIP）**：
1. **业务逻辑层（Service）**只与抽象契约接口通信，对底层是真实宿主机还是模拟器完全无感知；
2. **模拟实现（Mock）**与**真实实现（Real）**置于完全独立的物理文件夹下；
3. 系统的启动模式由环境变量 `APP_MODE=mock` / `APP_MODE=real` 决定，由驱动工厂（`DriverFactory`）统一实例化注入。

```mermaid
graph TD
    Service["核心业务层 (internal/service/vm_service.go)"]
    
    subgraph "驱动契约层 (internal/driver/contract/)"
        IHyp["HypervisorDriver (虚拟化操作契约接口)"]
        INotify["NotificationDriver (通知网关契约接口)"]
    end

    subgraph "📁 模拟驱动文件夹 (internal/driver/mock/)"
        MockPVE["pve_mock.go (PVE 内存状态机仿真器)"]
        MockESXi["esxi_mock.go (ESXi 仿真器)"]
        MockVNC["vnc_mock.go (Web VNC 仿真动态画面)"]
        MockLark["lark_mock.go (飞书消息捕获回显器)"]
        MockMail["mail_mock.go (邮件沙箱捕获器)"]
    end

    subgraph "📁 真实生产驱动文件夹 (internal/driver/real/)"
        RealPVE["pve_real.go (基于 go-proxmox 直连 PVE)"]
        RealESXi["esxi_real.go (基于 govmomi 直连 ESXi)"]
        RealSSH["ssh_real.go (Go 原生 SSH 连接池)"]
        RealLark["lark_real.go (飞书官方 SDK oapi-sdk-go)"]
        RealMail["mail_real.go (QQ 邮箱 SMTP TLS 驱动)"]
    end

    Service -->|只调用接口| IHyp
    Service -->|只调用接口| INotify

    IHyp -.->|APP_MODE=mock 注入| MockPVE
    IHyp -.->|APP_MODE=mock 注入| MockESXi
    IHyp -.->|APP_MODE=real 注入| RealPVE
    IHyp -.->|APP_MODE=real 注入| RealESXi

    INotify -.->|APP_MODE=mock 注入| MockLark
    INotify -.->|APP_MODE=mock 注入| MockMail
    INotify -.->|APP_MODE=real 注入| RealLark
    INotify -.->|APP_MODE=real 注入| RealMail
```

---

## 二、 核心驱动接口契约定义 (`contract/hypervisor.go`)

```go
package contract

import (
    "context"
    "time"
)

// VMStatus 虚拟机状态枚举
type VMStatus string

const (
    VMStatusRunning   VMStatus = "running"
    VMStatusStopped   VMStatus = "stopped"
    VMStatusPaused    VMStatus = "paused"
    VMStatusCreating  VMStatus = "creating"
    VMStatusRebuilding VMStatus = "rebuilding"
    VMStatusError     VMStatus = "error"
)

// VMConfig 创建/配置虚拟机的参数结构体
type VMConfig struct {
    VMID        int      `json:"vmid"`
    Hostname    string   `json:"hostname"`
    Cores       int      `json:"cores"`
    MemoryMB    int      `json:"memory_mb"`
    DiskGB      int      `json:"disk_gb"`
    Template    string   `json:"template"`
    RootPassword string  `json:"root_password"`
    IPv4        string   `json:"ipv4"`
    GatewayV4   string   `json:"gateway_v4"`
    MACAddress  string   `json:"mac_address"`
    AutoStart   bool     `json:"auto_start"`
}

// RrdMetricPoint 监控指标采样点
type RrdMetricPoint struct {
    Timestamp  time.Time `json:"timestamp"`
    CPUUsage   float64   `json:"cpu_usage"`   // 0.0 ~ 100.0 %
    MemUsage   float64   `json:"mem_usage"`   // 0.0 ~ 100.0 %
    NetInBps   uint64    `json:"net_in_bps"`  // 入网带宽 bps
    NetOutBps  uint64    `json:"net_out_bps"` // 出网带宽 bps
    DiskReadBps uint64   `json:"disk_read_bps"`
    DiskWriteBps uint64  `json:"disk_write_bps"`
}

// VncTicketResponse VNC 控制台凭证
type VncTicketResponse struct {
    Port     int    `json:"port"`
    Ticket   string `json:"ticket"`
    User     string `json:"user"`
    Cert     string `json:"cert"`
    WSProxyURL string `json:"ws_proxy_url"`
}

// HypervisorDriver 统一虚拟化底层操作接口
type HypervisorDriver interface {
    // 节点健康检查
    Ping(ctx context.Context) error
    // 获取宿主机硬件水位 (CPU/内存/磁盘/运行VM数)
    GetNodeMetrics(ctx context.Context) (*NodeMetrics, error)
    
    // 虚拟机生命周期控制
    CreateVM(ctx context.Context, cfg *VMConfig) error
    StartVM(ctx context.Context, vmid int) error
    StopVM(ctx context.Context, vmid int, force bool) error
    RebootVM(ctx context.Context, vmid int, force bool) error
    PauseVM(ctx context.Context, vmid int) error
    ResumeVM(ctx context.Context, vmid int) error
    DestroyVM(ctx context.Context, vmid int) error
    
    // 配置变更与重装
    ResizeVM(ctx context.Context, vmid int, cores int, memoryMB int, diskGB int) error
    ResetPassword(ctx context.Context, vmid int, newPassword string) error
    RebuildOS(ctx context.Context, vmid int, template string, rootPassword string) error
    
    // 控制台与监控
    GetVncTicket(ctx context.Context, vmid int) (*VncTicketResponse, error)
    GetRrdMetrics(ctx context.Context, vmid int, timeRange string) ([]RrdMetricPoint, error)
}
```

---

## 三、 Mock 模拟器文件夹设计 (`internal/driver/mock/`)

### 1. `pve_mock.go` 仿真实现特性
Mock 驱动不仅仅是返回死数据，而是一个**全功能仿真状态机**：
- **状态持久化与流转**：点击“开机”，状态会在 1.5 秒后从 `stopped` 变为 `running`；点击“重装”，状态会经历 `rebuilding`（进度 0% -> 100%）最后回到 `running`；
- **拟真正态监控数据发生器**：生成平滑且带有合理业务波动的高清 RRD 曲线（非随机噪点），向客户演示时效果极其真实；
- **零真实依赖**：完全不需要任何物理 PVE 宿主机，甚至可在无网环境下完美演示所有功能。

### 2. `vnc_mock.go` 仿真控制台特性
- 当用户在演示模式下打开 Web VNC 时，模拟驱动会向 WebSocket 管道推送高仿真的 Linux 终端启动自检字符动画（Kernel Boot Logs -> Systemd Services OK -> Ubuntu Login Prompt），客户可以在浏览器内输入字符回显，极大提升商业演示的说服力。

### 3. `lark_mock.go` & `mail_mock.go` 仿真特性
- 发送的飞书富文本卡片和 QQ 验证码邮件会被自动捕获在系统的 **“演示通知沙箱（Demo Notification Sandbox）”** 中；
- 前端控制台右上角的铃铛图标会实时弹出 Toast：“【Mock 飞书推送】已成功渲染飞书卡片：实例 VM-102 CPU 水位超标告警”，并可点击预览卡片 JSON。

---

## 四、 Real 真实生产文件夹设计 (`internal/driver/real/`)

### 1. `pve_real.go`（基于 `luthermonson/go-proxmox`）
- **强类型调用**：封装 Proxmox VE REST API 2.0，涵盖 QEMU 配置、Cloud-Init 驱动挂载、ZFS/LVM 存储卷操作；
- **智能重试与连接池**：宿主机网络抖动时自动根据退避算法重试 3 次；
- **双通道兜底（API + SSH）**：常规生命周期走 PVE Token API，特殊批量磁盘格式化/网络桥接调试自动走 `ssh_real.go` 连接池。

### 2. `esxi_real.go`（基于 `vmware/govmomi`）
- 官方级 Go 客户端，直接与 VMware ESXi Hostd / vCenter 通信，告别老系统脆弱的 XML 拼装。

### 3. `lark_real.go` & `mail_real.go`
- 通过官方 OpenAPI 和 TLS 465 协议将报警卡片真实推送到企业飞书群与用户邮箱。

---

## 五、 工厂模式与一键切换实现 (`driver_factory.go`)

```go
package driver

import (
    "idc_console/internal/config"
    "idc_console/internal/driver/contract"
    "idc_console/internal/driver/mock"
    "idc_console/internal/driver/real"
)

type DriverFactory struct {
    cfg *config.AppConfig
}

func NewDriverFactory(cfg *config.AppConfig) *DriverFactory {
    return &DriverFactory{cfg: cfg}
}

// GetHypervisorDriver 根据配置获取对应目录下的虚拟化驱动实例
func (f *DriverFactory) GetHypervisorDriver(nodeType string, endpoint string, secret string) contract.HypervisorDriver {
    if f.cfg.AppMode == "mock" {
        return mock.NewPVEMockDriver()
    }
    
    switch nodeType {
    case "esxi":
        return real.NewESXiRealDriver(endpoint, secret)
    default:
        return real.NewPVERealDriver(endpoint, secret)
    }
}

// GetNotificationDriver 获取通知驱动
func (f *DriverFactory) GetNotificationDriver() contract.NotificationDriver {
    if f.cfg.AppMode == "mock" {
        return mock.NewMockNotificationDriver()
    }
    return real.NewRealNotificationDriver(f.cfg)
}
```
