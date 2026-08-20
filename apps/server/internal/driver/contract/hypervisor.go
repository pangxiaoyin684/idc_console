package contract

import (
	"context"
	"idc_console/internal/model"
)

// HypervisorDriver 多虚拟化平台统一契约 (适配 Proxmox VE 与 VMware ESXi)
type HypervisorDriver interface {
	// 驱动类型标识
	GetDriverType() string // pve, esxi

	// 虚拟机全生命周期
	CreateVM(ctx context.Context, config *VMConfig) error
	StartVM(ctx context.Context, vmid int) error
	StopVM(ctx context.Context, vmid int, force bool) error
	RebootVM(ctx context.Context, vmid int, force bool) error
	PauseVM(ctx context.Context, vmid int) error
	ResumeVM(ctx context.Context, vmid int) error
	DestroyVM(ctx context.Context, vmid int) error
	GetVMStatus(ctx context.Context, vmid int) (string, error)

	// 硬件在线热调整与规格升降配
	UpdateHardware(ctx context.Context, vmid int, cores, sockets, memoryMB int) error
	ResizeDisk(ctx context.Context, vmid int, diskName string, sizeGB int) error
	AttachDisk(ctx context.Context, vmid int, diskName string, sizeGB int, storagePool string) error

	// 宿主机硬件监控指标
	GetNodeMetrics(ctx context.Context) (*NodeMetrics, error)
	GetRrdMetrics(ctx context.Context, vmid int, timeRange string) ([]RrdMetricPoint, error)

	// Web VNC 控制台
	GetVncTicket(ctx context.Context, vmid int) (*VncTicketResponse, error)

	// 快照管理
	ListSnapshots(ctx context.Context, vmid int) ([]model.VMSnapshot, error)
	CreateSnapshot(ctx context.Context, vmid int, name, description string, includeRAM bool) error
	RollbackSnapshot(ctx context.Context, vmid int, name string) error
	DeleteSnapshot(ctx context.Context, vmid int, name string) error

	// 镜像管理与节点拉取
	DownloadISO(ctx context.Context, sourceURL, targetStorage, filename string) error
}

type VMConfig struct {
	VMID         int
	Hostname     string
	Cores        int
	Sockets      int
	CPUType      string
	MemoryMB     int
	DiskGB       int
	StoragePool  string
	RootPassword string
	IPv4         string
	IPv6         string
	AutoStart    bool
	OSImage      string
}

type NodeMetrics struct {
	TotalVMs         int
	RunningVMs       int
	StoppedVMs       int
	CPUUsagePercent  float64
	MemoryTotalBytes uint64
	MemoryUsedBytes  uint64
	DiskTotalBytes   uint64
	DiskUsedBytes    uint64
}

type RrdMetricPoint struct {
	Timestamp int64   `json:"timestamp"`
	CPU       float64 `json:"cpu"`
	Memory    float64 `json:"memory"`
	DiskRead  float64 `json:"disk_read"`
	DiskWrite float64 `json:"disk_write"`
	NetIn     float64 `json:"net_in"`
	NetOut    float64 `json:"net_out"`
}

type VncTicketResponse struct {
	Ticket string `json:"ticket"`
	Port   string `json:"port"`
	UPID   string `json:"upid"`
	Host   string `json:"host"`
	URL    string `json:"url"`
}
