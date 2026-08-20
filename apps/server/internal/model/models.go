package model

import (
	"time"
	"gorm.io/gorm"
)

// User 系统管理员及后台运维用户
type User struct {
	ID           uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	UUID         string         `gorm:"type:varchar(36);uniqueIndex;not null" json:"uuid"`
	Username     string         `gorm:"type:varchar(64);uniqueIndex;not null" json:"username"`
	PasswordHash string         `gorm:"type:varchar(255);not null" json:"-"`
	RealName     string         `gorm:"type:varchar(64)" json:"real_name"`
	Email        string         `gorm:"type:varchar(128)" json:"email"`
	Phone        string         `gorm:"type:varchar(32)" json:"phone"`
	Role         string         `gorm:"type:varchar(32);default:'operator'" json:"role"` // super_admin, admin, operator, auditor
	CompanyName  string         `gorm:"type:varchar(128)" json:"company_name"`
	Balance      float64        `gorm:"type:decimal(12,2);default:0.00" json:"balance"`
	CreditLimit  float64        `gorm:"type:decimal(12,2);default:0.00" json:"credit_limit"`
	Status       int8           `gorm:"default:1" json:"status"` // 1-启用, 0-禁用
	LastLoginAt  *time.Time     `json:"last_login_at"`
	LastLoginIP  string         `gorm:"type:varchar(45)" json:"last_login_ip"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

func (User) TableName() string { return "idc_users" }

// Customer 终端客户/租户表
type Customer struct {
	ID           uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	UUID         string         `gorm:"type:varchar(36);uniqueIndex;not null" json:"uuid"`
	Username     string         `gorm:"type:varchar(64);uniqueIndex;not null" json:"username"`
	PasswordHash string         `gorm:"type:varchar(255);not null" json:"-"`
	CompanyName  string         `gorm:"type:varchar(128)" json:"company_name"`
	ContactName  string         `gorm:"type:varchar(64)" json:"contact_name"`
	Email        string         `gorm:"type:varchar(128)" json:"email"`
	Phone        string         `gorm:"type:varchar(32)" json:"phone"`
	Balance      float64        `gorm:"type:decimal(12,2);default:0.00" json:"balance"`
	CreditLimit  float64        `gorm:"type:decimal(12,2);default:0.00" json:"credit_limit"`
	Status       int8           `gorm:"default:1" json:"status"` // 1-启用, 0-禁用
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Customer) TableName() string { return "idc_customers" }

// Region 数据中心区域
type Region struct {
	ID          uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	Code        string    `gorm:"type:varchar(32);uniqueIndex;not null" json:"code"`
	Name        string    `gorm:"type:varchar(64);not null" json:"name"`
	CountryCode string    `gorm:"type:varchar(8);default:'CN'" json:"country_code"`
	City        string    `gorm:"type:varchar(64)" json:"city"`
	Status      int8      `gorm:"default:1" json:"status"`
	SortOrder   int       `gorm:"default:0" json:"sort_order"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (Region) TableName() string { return "idc_regions" }

// NodeGroup 节点分组/算力池
type NodeGroup struct {
	ID          uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	Name        string    `gorm:"type:varchar(64);not null" json:"name"`
	RegionID    uint64    `gorm:"not null" json:"region_id"`
	Description string    `gorm:"type:varchar(255)" json:"description"`
	Status      int8      `gorm:"default:1" json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Region      *Region   `gorm:"foreignKey:RegionID" json:"region,omitempty"`
}

func (NodeGroup) TableName() string { return "idc_node_groups" }

// Node 宿主机物理/虚拟化节点
type Node struct {
	ID               uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	UUID             string         `gorm:"type:varchar(36);uniqueIndex;not null" json:"uuid"`
	Name             string         `gorm:"type:varchar(64);not null" json:"name"`
	Type             string         `gorm:"type:varchar(16);default:'pve'" json:"type"` // pve, esxi
	RegionID         uint64         `gorm:"not null" json:"region_id"`
	GroupID          *uint64        `json:"group_id"`
	PVENodeName      string         `gorm:"type:varchar(64);default:'pve'" json:"pve_node_name"` // PVE 内部节点名
	Endpoint         string         `gorm:"type:varchar(255);not null" json:"endpoint"`          // API 地址 (如 https://ip:8006)
	Port             int            `gorm:"default:8006" json:"port"`
	AuthType         string         `gorm:"type:varchar(16);default:'token'" json:"auth_type"`   // token, password
	AuthUser         string         `gorm:"type:varchar(64);default:'root@pam'" json:"auth_user"`
	AuthSecret       string         `gorm:"type:varchar(512);not null" json:"-"`
	PublicIP         string         `gorm:"type:varchar(45)" json:"public_ip"`
	
	// SSH 运维配置
	SSHHost          string         `gorm:"type:varchar(128)" json:"ssh_host"`
	SSHPort          int            `gorm:"default:22" json:"ssh_port"`
	SSHUser          string         `gorm:"type:varchar(64);default:'root'" json:"ssh_user"`
	SSHPassword      string         `gorm:"type:varchar(255)" json:"-"`

	// 底层存储规划
	SystemStorage    string         `gorm:"type:varchar(64);default:'local-lvm'" json:"system_storage"` // 系统盘存储池
	DataStorage      string         `gorm:"type:varchar(64);default:'local-lvm'" json:"data_storage"`   // 数据盘存储池
	BackupStorage    string         `gorm:"type:varchar(64);default:'local'" json:"backup_storage"`     // 备份存储池
	EFIStorage       string         `gorm:"type:varchar(64);default:'local-lvm'" json:"efi_storage"`    // EFI 存储位置
	ISODir           string         `gorm:"type:varchar(255);default:'/var/lib/vz/template/iso'" json:"iso_dir"`
	LXCDir           string         `gorm:"type:varchar(255);default:'/var/lib/vz/template/cache'" json:"lxc_dir"`

	// SOCKS5 代理中继
	ProxyEnabled     int8           `gorm:"default:0" json:"proxy_enabled"`
	ProxyAddress     string         `gorm:"type:varchar(128)" json:"proxy_address"`
	ProxyPort        string         `gorm:"type:varchar(16)" json:"proxy_port"`
	ProxyUser        string         `gorm:"type:varchar(64)" json:"proxy_user"`
	ProxyPassword    string         `gorm:"type:varchar(128)" json:"-"`

	MaxVMs           int            `gorm:"default:100" json:"max_vms"`
	TotalCores       int            `gorm:"default:0" json:"total_cores"`
	TotalMemoryBytes uint64         `gorm:"default:0" json:"total_memory_bytes"`
	TotalDiskBytes   uint64         `gorm:"default:0" json:"total_disk_bytes"`
	Status           int8           `gorm:"default:1" json:"status"` // 1-在线 0-离线
	Notes            string         `gorm:"type:text" json:"notes"`
	LastPingAt       *time.Time     `json:"last_ping_at"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"index" json:"-"`
	
	Region           *Region        `gorm:"foreignKey:RegionID" json:"region,omitempty"`
	Group            *NodeGroup     `gorm:"foreignKey:GroupID" json:"group,omitempty"`
}

func (Node) TableName() string { return "idc_nodes" }

// Subnet 子网网段 (IPv4 / IPv6 / 公网 / 内网 NAT)
type Subnet struct {
	ID            uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	RegionID      uint64    `gorm:"not null;index" json:"region_id"`
	Name          string    `gorm:"type:varchar(64);not null" json:"name"`
	CIDR          string    `gorm:"type:varchar(45);uniqueIndex;not null" json:"cidr"`
	IPType        string    `gorm:"type:varchar(8);default:'ipv4'" json:"ip_type"` // ipv4, ipv6
	SubnetType    string    `gorm:"type:varchar(16);default:'public'" json:"subnet_type"` // public-公网, nat-内网NAT, private-私有
	Gateway       string    `gorm:"type:varchar(45);not null" json:"gateway"`
	Netmask       string    `gorm:"type:varchar(45);not null" json:"netmask"`
	Broadcast     string    `gorm:"type:varchar(45)" json:"broadcast"`
	DNSPrimary    string    `gorm:"type:varchar(45);default:'8.8.8.8'" json:"dns_primary"`
	DNSSecondary  string    `gorm:"type:varchar(45);default:'1.1.1.1'" json:"dns_secondary"`
	VlanID        *int      `json:"vlan_id"`
	TotalIPs      int       `gorm:"default:0" json:"total_ips"`
	UsedIPs       int       `gorm:"default:0" json:"used_ips"`
	LockedIPs     int       `gorm:"default:0" json:"locked_ips"`
	FreeIPs       int       `gorm:"default:0" json:"free_ips"`
	GroupID       *uint64   `json:"group_id"`
	Status        int8      `gorm:"default:1" json:"status"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	Region        *Region   `gorm:"foreignKey:RegionID" json:"region,omitempty"`
}

func (Subnet) TableName() string { return "idc_subnets" }

// IPGroup IP 分组管理 (将多个 IP 段归入某个逻辑业务池)
type IPGroup struct {
	ID          uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	Name        string    `gorm:"type:varchar(64);not null" json:"name"`
	Description string    `gorm:"type:varchar(255)" json:"description"`
	SubnetIDs   string    `gorm:"type:varchar(255)" json:"subnet_ids"` // 逗号分隔的 subnet id
	TotalIPs    int       `gorm:"default:0" json:"total_ips"`
	UsedIPs     int       `gorm:"default:0" json:"used_ips"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (IPGroup) TableName() string { return "idc_ip_groups" }

// IPPool IP 地址池明细
type IPPool struct {
	ID           uint64     `gorm:"primaryKey;autoIncrement" json:"id"`
	SubnetID     uint64     `gorm:"not null;index" json:"subnet_id"`
	IPAddress    string     `gorm:"type:varchar(45);uniqueIndex;not null" json:"ip_address"`
	IPType       string     `gorm:"type:varchar(8);default:'ipv4'" json:"ip_type"`
	MACAddress   string     `gorm:"type:varchar(17)" json:"mac_address"`
	VlanTag      *int       `json:"vlan_tag"`
	Status       int8       `gorm:"default:0" json:"status"` // 0-空闲, 1-已绑定VM, 2-保留网关, 3-锁定
	AssignedVMID *uint64    `gorm:"index" json:"assigned_vm_id"`
	AssignedHost string     `gorm:"type:varchar(128)" json:"assigned_host"`
	AssignedUser string     `gorm:"type:varchar(64)" json:"assigned_user"`
	AssignedAt   *time.Time `json:"assigned_at"`
	TrafficIn    uint64     `gorm:"default:0" json:"traffic_in"`
	TrafficOut   uint64     `gorm:"default:0" json:"traffic_out"`
	Notes        string     `gorm:"type:varchar(255)" json:"notes"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`

	Subnet       *Subnet    `gorm:"foreignKey:SubnetID" json:"subnet,omitempty"`
}

func (IPPool) TableName() string { return "idc_ip_pools" }

// OSGroup 操作系统大类
type OSGroup struct {
	ID        uint64 `gorm:"primaryKey;autoIncrement" json:"id"`
	Name      string `gorm:"type:varchar(64);not null" json:"name"`
	IconSVG   string `gorm:"type:varchar(128);not null" json:"icon_svg"`
	SortOrder int    `gorm:"default:0" json:"sort_order"`
}

func (OSGroup) TableName() string { return "idc_os_groups" }

// OSTemplate 操作系统镜像模板 / Cloud-Init 模版
type OSTemplate struct {
	ID                uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	UUID              string         `gorm:"type:varchar(36);uniqueIndex;not null" json:"uuid"`
	OSGroupID         uint64         `gorm:"not null" json:"os_group_id"`
	Name              string         `gorm:"type:varchar(128);not null" json:"name"`
	Platform          string         `gorm:"type:varchar(32);default:'Linux'" json:"platform"`
	Type              string         `gorm:"type:varchar(16);default:'cloud_init'" json:"type"` // cloud_init, iso, custom_snapshot
	SourceFile        string         `gorm:"type:varchar(255);not null" json:"source_file"`     // 镜像文件名或母盘模板文件名
	TemplateVMID      *int           `json:"template_vmid"`                                     // PVE 模板母盘 VMID
	Arch              string         `gorm:"type:varchar(16);default:'x86_64'" json:"arch"`     // x86_64, aarch64
	SizeGB            float64        `gorm:"type:decimal(6,2);default:2.50" json:"size_gb"`
	MinDiskGB         int            `gorm:"default:10" json:"min_disk_gb"`
	MinMemoryMB       int            `gorm:"default:512" json:"min_memory_mb"`
	DefaultUser       string         `gorm:"type:varchar(32);default:'root'" json:"default_user"`
	DefaultPassword   string         `gorm:"type:varchar(128)" json:"-"`
	IsCloudInitReady  int8           `gorm:"default:1" json:"is_cloud_init_ready"`
	SystemType        int8           `gorm:"default:0" json:"system_type"` // 0-官方推荐, 1-用户上传
	Status            int8           `gorm:"default:1" json:"status"`      // 1-激活, 0-隐藏
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
	
	OSGroup           *OSGroup       `gorm:"foreignKey:OSGroupID" json:"os_group,omitempty"`
	NodeSyncs         []ISONodeSync  `gorm:"foreignKey:OSTemplateID" json:"node_syncs,omitempty"`
}

func (OSTemplate) TableName() string { return "idc_os_templates" }

// ISONodeSync 镜像在物理宿主机节点上的同步状态矩阵
type ISONodeSync struct {
	ID           uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	OSTemplateID uint64    `gorm:"not null;index" json:"os_template_id"`
	NodeID       uint64    `gorm:"not null;index" json:"node_id"`
	Status       string    `gorm:"type:varchar(16);default:'not_downloaded'" json:"status"` // ready, downloading, failed, not_downloaded
	Progress     int       `gorm:"default:0" json:"progress"`                               // 0-100%
	ErrorMsg     string    `gorm:"type:varchar(255)" json:"error_msg"`
	LastSyncAt   *time.Time `json:"last_sync_at"`

	Node         *Node     `gorm:"foreignKey:NodeID" json:"node,omitempty"`
}

func (ISONodeSync) TableName() string { return "idc_iso_node_syncs" }

// Plan 预设规格套餐方案 (带多周期计费与弹性单价)
type Plan struct {
	ID              uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UUID            string    `gorm:"type:varchar(36);uniqueIndex;not null" json:"uuid"`
	Name            string    `gorm:"type:varchar(64);not null" json:"name"`
	Cores           int       `gorm:"default:1" json:"cores"`
	Sockets         int       `gorm:"default:1" json:"sockets"`
	MemoryMB        int       `gorm:"default:1024" json:"memory_mb"`
	DiskGB          int       `gorm:"default:20" json:"disk_gb"`
	ExtraDiskGB     int       `gorm:"default:0" json:"extra_disk_gb"`
	BandwidthMbps   int       `gorm:"default:10" json:"bandwidth_mbps"`
	TrafficLimitGB  int64     `gorm:"default:0" json:"traffic_limit_gb"`
	IPv4Count       int       `gorm:"default:1" json:"ipv4_count"`
	IPv6Count       int       `gorm:"default:0" json:"ipv6_count"`
	
	// 多周期计费体系
	PriceMonthly    float64   `gorm:"type:decimal(10,2);default:0.00" json:"price_monthly"`
	PriceQuarterly  float64   `gorm:"type:decimal(10,2);default:0.00" json:"price_quarterly"`
	PriceYearly     float64   `gorm:"type:decimal(10,2);default:0.00" json:"price_yearly"`
	ExtraIPPrice    float64   `gorm:"type:decimal(10,2);default:10.00" json:"extra_ip_price"`
	ExtraDiskPrice  float64   `gorm:"type:decimal(10,2);default:0.50" json:"extra_disk_price"`
	
	Description     string    `gorm:"type:varchar(255)" json:"description"`
	Status          int8      `gorm:"default:1" json:"status"` // 1-上架, 0-下架
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func (Plan) TableName() string { return "idc_plans" }

// VirtualMachine 虚拟机实例全量业务实体
type VirtualMachine struct {
	ID                    uint64         `gorm:"primaryKey;autoIncrement" json:"id"`
	UUID                  string         `gorm:"type:varchar(36);uniqueIndex;not null" json:"uuid"`
	NodeID                uint64         `gorm:"not null;index" json:"node_id"`
	VMID                  int            `gorm:"not null;index" json:"vmid"`
	Hostname              string         `gorm:"type:varchar(128);not null" json:"hostname"`
	CustomerID            *uint64        `gorm:"index" json:"customer_id"`
	PlanID                *uint64        `json:"plan_id"`
	OSTemplateID          *uint64        `json:"os_template_id"`
	
	// 硬件算力与虚拟化特性
	Cores                 int            `gorm:"default:1" json:"cores"`
	Sockets               int            `gorm:"default:1" json:"sockets"`
	CPUType               string         `gorm:"type:varchar(32);default:'host'" json:"cpu_type"` // host, kvm64
	MemoryMB              int            `gorm:"default:1024" json:"memory_mb"`
	DiskGB                int            `gorm:"default:20" json:"disk_gb"`
	SystemStorage         string         `gorm:"type:varchar(64);default:'local-lvm'" json:"system_storage"`
	BiosType              string         `gorm:"type:varchar(16);default:'seabios'" json:"bios_type"` // seabios, ovmf
	MachineType           string         `gorm:"type:varchar(16);default:'q35'" json:"machine_type"`
	ScsiHw                string         `gorm:"type:varchar(32);default:'virtio-scsi-single'" json:"scsi_hw"`
	EnableQemuAgent       int8           `gorm:"default:1" json:"enable_qemu_agent"`
	EnableNestedVirt      int8           `gorm:"default:0" json:"enable_nested_virt"`
	AutoStart             int8           `gorm:"default:1" json:"auto_start"`
	BootOrder             string         `gorm:"type:varchar(64);default:'order=scsi0;ide2;net0'" json:"boot_order"`
	
	// 网络与 IP 绑定
	IPMode                string         `gorm:"type:varchar(16);default:'auto'" json:"ip_mode"` // auto-自动分配, manual-指定IP
	PrimaryIPv4           string         `gorm:"type:varchar(45);index" json:"primary_ipv4"`
	PrimaryIPv6           string         `gorm:"type:varchar(45)" json:"primary_ipv6"`
	PrivateIPv4           string         `gorm:"type:varchar(45)" json:"private_ipv4"`
	EnablePrivateNet      int8           `gorm:"default:0" json:"enable_private_net"`
	BandwidthMbps         int            `gorm:"default:10" json:"bandwidth_mbps"`
	TrafficLimitBytes     uint64         `gorm:"default:0" json:"traffic_limit_bytes"`
	TrafficUsedBytes      uint64         `gorm:"default:0" json:"traffic_used_bytes"`
	TrafficResetDay       int8           `gorm:"default:1" json:"traffic_reset_day"`
	
	// 安全凭据
	SSHPort               int            `gorm:"default:22" json:"ssh_port"`
	RootPasswordEncrypted string         `gorm:"type:varchar(512)" json:"-"`
	
	Status                string         `gorm:"type:varchar(32);default:'stopped'" json:"status"` // running, stopped, paused, in_recycle
	ExpiredAt             *time.Time     `json:"expired_at"`
	Notes                 string         `gorm:"type:text" json:"notes"`
	CreatedAt             time.Time      `json:"created_at"`
	UpdatedAt             time.Time      `json:"updated_at"`
	DeletedAt             gorm.DeletedAt `gorm:"index" json:"-"` // 软删除对应回收站
	
	Node                  *Node          `gorm:"foreignKey:NodeID" json:"node,omitempty"`
	OSTemplate            *OSTemplate    `gorm:"foreignKey:OSTemplateID" json:"os_template,omitempty"`
	Plan                  *Plan          `gorm:"foreignKey:PlanID" json:"plan,omitempty"`
	Customer              *Customer      `gorm:"foreignKey:CustomerID" json:"customer,omitempty"`
	Disks                 []VMDisk       `gorm:"foreignKey:VMID;references:VMID" json:"disks,omitempty"`
}

func (VirtualMachine) TableName() string { return "idc_virtual_machines" }

// VMDisk 虚拟机挂载的磁盘（系统盘与额外数据盘）
type VMDisk struct {
	ID          uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	VMID        int       `gorm:"not null;index" json:"vmid"`
	DiskName    string    `gorm:"type:varchar(32);not null" json:"disk_name"` // scsi0, scsi1, virtio0
	DiskSizeGB  int       `gorm:"not null" json:"disk_size_gb"`
	StoragePool string    `gorm:"type:varchar(64);default:'local-lvm'" json:"storage_pool"`
	IsSystem    int8      `gorm:"default:0" json:"is_system"` // 1-系统盘, 0-数据盘
	ReadBps     int64     `gorm:"default:0" json:"read_bps"`  // 限速 (Bytes/s, 0为不限)
	WriteBps    int64     `gorm:"default:0" json:"write_bps"`
	IOPS        int       `gorm:"default:0" json:"iops"`
	CreatedAt   time.Time `json:"created_at"`
}

func (VMDisk) TableName() string { return "idc_vm_disks" }

// VMSnapshot 虚拟机快照
type VMSnapshot struct {
	ID          uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	VMID        int       `gorm:"not null;index" json:"vmid"`
	Name        string    `gorm:"type:varchar(64);not null" json:"name"`
	Description string    `gorm:"type:varchar(255)" json:"description"`
	IncludeRAM  int8      `gorm:"default:0" json:"include_ram"`
	CreatedAt   time.Time `json:"created_at"`
}

func (VMSnapshot) TableName() string { return "idc_vm_snapshots" }

// SecurityGroup 安全组
type SecurityGroup struct {
	ID          uint64               `gorm:"primaryKey;autoIncrement" json:"id"`
	UUID        string               `gorm:"type:varchar(36);uniqueIndex;not null" json:"uuid"`
	CustomerID  *uint64              `json:"customer_id"`
	Name        string               `gorm:"type:varchar(64);not null" json:"name"`
	Description string               `gorm:"type:varchar(255)" json:"description"`
	CreatedAt   time.Time            `json:"created_at"`
	UpdatedAt   time.Time            `json:"updated_at"`
	Rules       []SecurityGroupRule  `gorm:"foreignKey:GroupID" json:"rules,omitempty"`
}

func (SecurityGroup) TableName() string { return "idc_security_groups" }

// SecurityGroupRule 安全组规则明细
type SecurityGroupRule struct {
	ID          uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	GroupID     uint64    `gorm:"not null;index" json:"group_id"`
	Direction   string    `gorm:"type:varchar(8);default:'inbound'" json:"direction"` // inbound, outbound
	Action      string    `gorm:"type:varchar(8);default:'accept'" json:"action"`     // accept, drop, reject
	Protocol    string    `gorm:"type:varchar(8);default:'tcp'" json:"protocol"`       // tcp, udp, icmp, all
	PortRange   string    `gorm:"type:varchar(32);default:'1-65535'" json:"port_range"`
	CIDRIP      string    `gorm:"type:varchar(45);default:'0.0.0.0/0'" json:"cidr_ip"`
	Priority    int       `gorm:"default:100" json:"priority"` // 1-100
	LogEnabled  int8      `gorm:"default:0" json:"log_enabled"`
	Description string    `gorm:"type:varchar(255)" json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

func (SecurityGroupRule) TableName() string { return "idc_security_group_rules" }

// SystemConfig 系统配置表
type SystemConfig struct {
	ID          uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	ConfigKey   string    `gorm:"type:varchar(64);uniqueIndex;not null" json:"config_key"`
	ConfigValue string    `gorm:"type:text;not null" json:"config_value"`
	Category    string    `gorm:"type:varchar(32);default:'general'" json:"category"`
	IsSecret    int8      `gorm:"default:0" json:"is_secret"`
	Description string    `gorm:"type:varchar(255)" json:"description"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (SystemConfig) TableName() string { return "idc_system_configs" }

// AuditLog 管理员操作审计日志流水
type AuditLog struct {
	ID           uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	OperatorID   *uint64   `json:"operator_id"`
	OperatorName string    `gorm:"type:varchar(64);default:'System'" json:"operator_name"`
	Action       string    `gorm:"type:varchar(64);not null" json:"action"`
	ResourceType string    `gorm:"type:varchar(32);not null" json:"resource_type"`
	ResourceID   string    `gorm:"type:varchar(64)" json:"resource_id"`
	ClientIP     string    `gorm:"type:varchar(45)" json:"client_ip"`
	UserAgent    string    `gorm:"type:varchar(255)" json:"user_agent"`
	Status       int8      `gorm:"default:1" json:"status"`
	Details      string    `gorm:"type:json" json:"details"`
	CreatedAt    time.Time `json:"created_at"`
}

func (AuditLog) TableName() string { return "idc_audit_logs" }

// UserOperationLog 终端用户真实业务操作日志
type UserOperationLog struct {
	ID           uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	CustomerID   *uint64   `gorm:"index" json:"customer_id"`
	Username     string    `gorm:"type:varchar(64);not null" json:"username"`
	Action       string    `gorm:"type:varchar(64);not null" json:"action"` // 开机, 关机, 重启, 重装系统, 重置密码, 扩容
	TargetType   string    `gorm:"type:varchar(32);not null" json:"target_type"`
	TargetID     string    `gorm:"type:varchar(64)" json:"target_id"`
	ClientIP     string    `gorm:"type:varchar(45)" json:"client_ip"`
	Status       int8      `gorm:"default:1" json:"status"`
	Details      string    `gorm:"type:text" json:"details"`
	CreatedAt    time.Time `json:"created_at"`
}

func (UserOperationLog) TableName() string { return "idc_user_operation_logs" }

// TaskLog 宿主机底层异步任务执行日志
type TaskLog struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	TaskUPID  string    `gorm:"type:varchar(128);uniqueIndex;not null" json:"task_upid"`
	NodeName  string    `gorm:"type:varchar(64);not null" json:"node_name"`
	Type      string    `gorm:"type:varchar(32);not null" json:"type"`
	Status    string    `gorm:"type:varchar(32);default:'running'" json:"status"` // running, stopped, ok, err
	User      string    `gorm:"type:varchar(64)" json:"user"`
	LogOutput string    `gorm:"type:text" json:"log_output"`
	StartTime time.Time `json:"start_time"`
	EndTime   *time.Time `json:"end_time"`
}

func (TaskLog) TableName() string { return "idc_task_logs" }

// DBBackup 数据库备份记录
type DBBackup struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	Filename  string    `gorm:"type:varchar(128);not null" json:"filename"`
	FileSize  int64     `json:"file_size"`
	Path      string    `gorm:"type:varchar(255);not null" json:"path"`
	Status    int8      `gorm:"default:1" json:"status"` // 1-成功, 0-失败
	CreatedAt time.Time `json:"created_at"`
}

func (DBBackup) TableName() string { return "idc_db_backups" }
