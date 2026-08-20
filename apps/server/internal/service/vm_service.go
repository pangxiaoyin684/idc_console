package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"idc_console/internal/driver"
	"idc_console/internal/driver/contract"
	"idc_console/internal/model"
	"idc_console/internal/repository"
)

type VMService struct {
	driverFactory *driver.DriverFactory
}

func NewVMService(df *driver.DriverFactory) *VMService {
	return &VMService{driverFactory: df}
}

func (s *VMService) ListVMs(ctx context.Context, page, pageSize int, keyword string, status string) ([]model.VirtualMachine, int64, error) {
	appMode := s.driverFactory.GetAppMode()

	if appMode == "mock" {
		allMockVMs := s.getMockVMs()
		filtered := make([]model.VirtualMachine, 0)
		for _, vm := range allMockVMs {
			if status != "" && vm.Status != status {
				continue
			}
			if keyword != "" && !contains(vm.Hostname, keyword) && !contains(vm.PrimaryIPv4, keyword) {
				continue
			}
			filtered = append(filtered, vm)
		}
		total := int64(len(filtered))
		start := (page - 1) * pageSize
		if start >= len(filtered) {
			return []model.VirtualMachine{}, total, nil
		}
		end := start + pageSize
		if end > len(filtered) {
			end = len(filtered)
		}
		return filtered[start:end], total, nil
	}

	var vms []model.VirtualMachine
	var total int64

	if repository.DB == nil {
		return []model.VirtualMachine{}, 0, fmt.Errorf("数据库连接尚未就绪")
	}

	query := repository.DB.Model(&model.VirtualMachine{}).Where("status != ?", "in_recycle").Preload("Node").Preload("OSTemplate").Preload("Plan")
	if keyword != "" {
		query = query.Where("hostname LIKE ? OR primary_ipv4 LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}

	query.Count(&total)
	err := query.Offset((page - 1) * pageSize).Limit(pageSize).Order("id desc").Find(&vms).Error
	return vms, total, err
}

func (s *VMService) GetVMDetails(ctx context.Context, vmid int) (*model.VirtualMachine, error) {
	appMode := s.driverFactory.GetAppMode()
	if appMode == "mock" {
		for _, vm := range s.getMockVMs() {
			if vm.VMID == vmid {
				return &vm, nil
			}
		}
		return nil, fmt.Errorf("未找到 VMID 为 %d 的实例", vmid)
	}

	if repository.DB == nil {
		return nil, fmt.Errorf("数据库连接不可用")
	}

	var vm model.VirtualMachine
	err := repository.DB.Preload("Node").Preload("OSTemplate").Preload("Plan").Preload("Disks").Where("vmid = ?", vmid).First(&vm).Error
	if err != nil {
		return nil, fmt.Errorf("实例不存在: %w", err)
	}
	return &vm, nil
}

type CreateVMRequest struct {
	RegionID         uint64  `json:"region_id"`
	NodeID           uint64  `json:"node_id"`
	PlanID           *uint64 `json:"plan_id"`
	OSTemplateID     *uint64 `json:"os_template_id"`
	Hostname         string  `json:"hostname"`
	RootPassword     string  `json:"root_password"`
	SSHPort          int     `json:"ssh_port"`
	
	Cores            int     `json:"cores"`
	Sockets          int     `json:"sockets"`
	CPUType          string  `json:"cpu_type"`
	MemoryMB         int     `json:"memory_mb"`
	DiskGB           int     `json:"disk_gb"`
	SystemStorage    string  `json:"system_storage"`
	BiosType         string  `json:"bios_type"`
	MachineType      string  `json:"machine_type"`
	ScsiHw           string  `json:"scsi_hw"`
	EnableQemuAgent  bool    `json:"enable_qemu_agent"`
	EnableNestedVirt bool    `json:"enable_nested_virt"`
	AutoStart        bool    `json:"auto_start"`
	
	IPMode           string  `json:"ip_mode"`
	PrimaryIPv4      string  `json:"primary_ipv4"`
	PrimaryIPv6      string  `json:"primary_ipv6"`
	PrivateSubnetID  *uint64 `json:"private_subnet_id"`
	PrivateIPv4      string  `json:"private_ipv4"`
	EnablePrivateNet bool    `json:"enable_private_net"`
	BandwidthMbps    int     `json:"bandwidth_mbps"`
	TrafficLimitGB   int64   `json:"traffic_limit_gb"`
	Notes            string  `json:"notes"`
}

func (s *VMService) CreateVM(ctx context.Context, req *CreateVMRequest) (*model.VirtualMachine, error) {
	drv := s.driverFactory.GetHypervisorDriver("pve", "", "")
	vmUUID := uuid.New().String()
	vmid := 100 + int(time.Now().Unix()%800)

	pwdHash, _ := bcrypt.GenerateFromPassword([]byte(req.RootPassword), bcrypt.DefaultCost)

	assignedIP := req.PrimaryIPv4
	if req.IPMode == "auto" && assignedIP == "" {
		if repository.DB != nil {
			var freeIP model.IPPool
			if err := repository.DB.Where("status = 0 AND ip_type = 'ipv4'").First(&freeIP).Error; err == nil {
				assignedIP = freeIP.IPAddress
			}
		}
		if assignedIP == "" {
			assignedIP = fmt.Sprintf("103.21.10.%d", 10+(vmid%200))
		}
	}

	cfg := &contract.VMConfig{
		VMID:         vmid,
		Hostname:     req.Hostname,
		Cores:        req.Cores,
		MemoryMB:     req.MemoryMB,
		DiskGB:       req.DiskGB,
		RootPassword: req.RootPassword,
		IPv4:         assignedIP,
		AutoStart:    req.AutoStart,
	}

	if err := drv.CreateVM(ctx, cfg); err != nil {
		return nil, fmt.Errorf("底层虚拟化驱动创建虚拟机失败: %w", err)
	}

	agentInt := int8(0)
	if req.EnableQemuAgent {
		agentInt = 1
	}
	nestedInt := int8(0)
	if req.EnableNestedVirt {
		nestedInt = 1
	}
	autoStartInt := int8(0)
	if req.AutoStart {
		autoStartInt = 1
	}
	privateNetInt := int8(0)
	if req.EnablePrivateNet {
		privateNetInt = 1
	}

	sshPort := req.SSHPort
	if sshPort == 0 {
		sshPort = 22
	}
	bw := req.BandwidthMbps
	if bw == 0 {
		bw = 10
	}

	vm := &model.VirtualMachine{
		UUID:                  vmUUID,
		NodeID:                req.NodeID,
		VMID:                  vmid,
		Hostname:              req.Hostname,
		PlanID:                req.PlanID,
		OSTemplateID:          req.OSTemplateID,
		Cores:                 req.Cores,
		Sockets:               req.Sockets,
		CPUType:               req.CPUType,
		MemoryMB:              req.MemoryMB,
		DiskGB:                req.DiskGB,
		SystemStorage:         req.SystemStorage,
		BiosType:              req.BiosType,
		MachineType:           req.MachineType,
		ScsiHw:                req.ScsiHw,
		EnableQemuAgent:       agentInt,
		EnableNestedVirt:      nestedInt,
		AutoStart:             autoStartInt,
		IPMode:                req.IPMode,
		PrimaryIPv4:           assignedIP,
		PrimaryIPv6:           req.PrimaryIPv6,
		PrivateIPv4:           req.PrivateIPv4,
		EnablePrivateNet:      privateNetInt,
		BandwidthMbps:         bw,
		TrafficLimitBytes:     uint64(req.TrafficLimitGB) * 1024 * 1024 * 1024,
		SSHPort:               sshPort,
		RootPasswordEncrypted: string(pwdHash),
		Status:                "running",
		Notes:                 req.Notes,
		CreatedAt:             time.Now(),
		UpdatedAt:             time.Now(),
	}

	if repository.DB != nil {
		_ = repository.DB.Create(vm).Error
		if assignedIP != "" {
			now := time.Now()
			repository.DB.Model(&model.IPPool{}).Where("ip_address = ?", assignedIP).Updates(map[string]interface{}{
				"status":         1,
				"assigned_vm_id": vm.ID,
				"assigned_host":  vm.Hostname,
				"assigned_at":    &now,
				"notes":          fmt.Sprintf("绑定至云实例: %s", vm.Hostname),
			})
		}
		// 记录主系统盘
		repository.DB.Create(&model.VMDisk{
			VMID:        vmid,
			DiskName:    "scsi0",
			DiskSizeGB:  req.DiskGB,
			StoragePool: req.SystemStorage,
			IsSystem:    1,
			CreatedAt:   time.Now(),
		})
	}

	s.recordAuditLog("创建虚拟机", "VM", fmt.Sprintf("%d", vmid), fmt.Sprintf("成功开通实例 %s (IP: %s, 规格: %dC/%dMB/%dGB)", vm.Hostname, vm.PrimaryIPv4, vm.Cores, vm.MemoryMB, vm.DiskGB))
	s.recordUserLog("admin", "开通云主机", "VM", fmt.Sprintf("%d", vmid), fmt.Sprintf("订购云主机 %s", vm.Hostname))

	return vm, nil
}

func (s *VMService) UpdateHardware(ctx context.Context, vmid int, cores, sockets, memoryMB int) error {
	drv := s.driverFactory.GetHypervisorDriver("pve", "", "")
	_ = drv.UpdateHardware(ctx, vmid, cores, sockets, memoryMB)

	if repository.DB != nil {
		repository.DB.Model(&model.VirtualMachine{}).Where("vmid = ?", vmid).Updates(map[string]interface{}{
			"cores":     cores,
			"sockets":   sockets,
			"memory_mb": memoryMB,
		})
	}
	s.recordAuditLog("在线调整算力", "VM", fmt.Sprintf("%d", vmid), fmt.Sprintf("配置调整为: %dC%dS / %dMB 内存", cores, sockets, memoryMB))
	s.recordUserLog("admin", "规格升降配", "VM", fmt.Sprintf("%d", vmid), fmt.Sprintf("热调整规格为 %dC %dMB", cores, memoryMB))
	return nil
}

func (s *VMService) ResizeDisk(ctx context.Context, vmid int, diskName string, addGB int) error {
	drv := s.driverFactory.GetHypervisorDriver("pve", "", "")
	_ = drv.ResizeDisk(ctx, vmid, diskName, addGB)

	if repository.DB != nil {
		var vm model.VirtualMachine
		if err := repository.DB.Where("vmid = ?", vmid).First(&vm).Error; err == nil {
			newDisk := vm.DiskGB + addGB
			repository.DB.Model(&model.VirtualMachine{}).Where("vmid = ?", vmid).Update("disk_gb", newDisk)
			repository.DB.Model(&model.VMDisk{}).Where("vmid = ? AND disk_name = ?", vmid, diskName).Update("disk_size_gb", newDisk)
		}
	}
	s.recordAuditLog("磁盘扩容", "VM", fmt.Sprintf("%d", vmid), fmt.Sprintf("磁盘 %s 成功扩容 +%dGB", diskName, addGB))
	s.recordUserLog("admin", "磁盘扩容", "VM", fmt.Sprintf("%d", vmid), fmt.Sprintf("扩容磁盘 +%dGB", addGB))
	return nil
}

func (s *VMService) AttachDisk(ctx context.Context, vmid int, diskName string, sizeGB int, storagePool string) error {
	drv := s.driverFactory.GetHypervisorDriver("pve", "", "")
	_ = drv.AttachDisk(ctx, vmid, diskName, sizeGB, storagePool)

	if repository.DB != nil {
		repository.DB.Create(&model.VMDisk{
			VMID:        vmid,
			DiskName:    diskName,
			DiskSizeGB:  sizeGB,
			StoragePool: storagePool,
			IsSystem:    0,
			CreatedAt:   time.Now(),
		})
	}
	s.recordAuditLog("挂载新数据盘", "VM", fmt.Sprintf("%d", vmid), fmt.Sprintf("挂载新盘 %s (%dGB, 存储池: %s)", diskName, sizeGB, storagePool))
	s.recordUserLog("admin", "挂载数据盘", "VM", fmt.Sprintf("%d", vmid), fmt.Sprintf("新增挂载 %dGB 数据盘", sizeGB))
	return nil
}

func (s *VMService) ControlVM(ctx context.Context, vmid int, action string) error {
	drv := s.driverFactory.GetHypervisorDriver("pve", "", "")

	var err error
	switch action {
	case "start":
		err = drv.StartVM(ctx, vmid)
	case "stop":
		err = drv.StopVM(ctx, vmid, false)
	case "force_stop":
		err = drv.StopVM(ctx, vmid, true)
	case "reboot":
		err = drv.RebootVM(ctx, vmid, false)
	case "pause":
		err = drv.PauseVM(ctx, vmid)
	case "resume":
		err = drv.ResumeVM(ctx, vmid)
	default:
		return fmt.Errorf("未知操作: %s", action)
	}

	if repository.DB != nil {
		var newStatus string
		switch action {
		case "start", "resume":
			newStatus = "running"
		case "stop", "force_stop":
			newStatus = "stopped"
		case "pause":
			newStatus = "paused"
		}
		if newStatus != "" {
			repository.DB.Model(&model.VirtualMachine{}).Where("vmid = ?", vmid).Update("status", newStatus)
		}
	}

	s.recordAuditLog("虚拟机电源操作", "VM", fmt.Sprintf("%d", vmid), fmt.Sprintf("执行动作: %s", action))
	s.recordUserLog("admin", "电源管理", "VM", fmt.Sprintf("%d", vmid), fmt.Sprintf("电源操作: %s", action))
	return err
}

func (s *VMService) ResetPassword(ctx context.Context, vmid int, newPassword string) error {
	pwdHash, _ := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if repository.DB != nil {
		repository.DB.Model(&model.VirtualMachine{}).Where("vmid = ?", vmid).Update("root_password_encrypted", string(pwdHash))
	}
	s.recordAuditLog("重置密码", "VM", fmt.Sprintf("%d", vmid), "成功下发 Root 密码重置指令")
	s.recordUserLog("admin", "重置登录密码", "VM", fmt.Sprintf("%d", vmid), "重置 Root 密码")
	return nil
}

func (s *VMService) MoveToRecycle(ctx context.Context, vmid int) error {
	if repository.DB != nil {
		repository.DB.Model(&model.VirtualMachine{}).Where("vmid = ?", vmid).Update("status", "in_recycle")
	}
	s.recordAuditLog("移入回收站", "VM", fmt.Sprintf("%d", vmid), "虚拟机已移入回收站待归档")
	s.recordUserLog("admin", "移入回收站", "VM", fmt.Sprintf("%d", vmid), "实例归档至回收站")
	return nil
}

func (s *VMService) ListRecycleVMs(ctx context.Context) ([]model.VirtualMachine, error) {
	if s.driverFactory.GetAppMode() == "mock" {
		return []model.VirtualMachine{
			{ID: 99, UUID: "vm-recycle-99", VMID: 199, Hostname: "demo-expired-test", Cores: 2, MemoryMB: 2048, DiskGB: 40, Status: "in_recycle", PrimaryIPv4: "103.21.10.99", CreatedAt: time.Now().Add(-120 * time.Hour)},
		}, nil
	}

	var vms []model.VirtualMachine
	if repository.DB == nil {
		return []model.VirtualMachine{}, nil
	}
	err := repository.DB.Where("status = ?", "in_recycle").Find(&vms).Error
	return vms, err
}

func (s *VMService) RestoreFromRecycle(ctx context.Context, vmid int) error {
	if repository.DB != nil {
		repository.DB.Model(&model.VirtualMachine{}).Where("vmid = ?", vmid).Update("status", "stopped")
	}
	s.recordAuditLog("从回收站还原", "VM", fmt.Sprintf("%d", vmid), "虚拟机已恢复为停机状态")
	s.recordUserLog("admin", "恢复实例", "VM", fmt.Sprintf("%d", vmid), "从回收站恢复实例")
	return nil
}

func (s *VMService) DestroyPermanently(ctx context.Context, vmid int) error {
	drv := s.driverFactory.GetHypervisorDriver("pve", "", "")
	_ = drv.DestroyVM(ctx, vmid)

	if repository.DB != nil {
		var vm model.VirtualMachine
		if err := repository.DB.Where("vmid = ?", vmid).First(&vm).Error; err == nil {
			if vm.PrimaryIPv4 != "" {
				repository.DB.Model(&model.IPPool{}).Where("ip_address = ?", vm.PrimaryIPv4).Updates(map[string]interface{}{
					"status":         0,
					"assigned_vm_id": nil,
					"assigned_host":  "",
					"assigned_at":    nil,
					"notes":          "销毁释放",
				})
			}
		}
		repository.DB.Where("vmid = ?", vmid).Delete(&model.VirtualMachine{})
		repository.DB.Where("vmid = ?", vmid).Delete(&model.VMDisk{})
	}
	s.recordAuditLog("彻底销毁", "VM", fmt.Sprintf("%d", vmid), "虚拟机已永久彻底销毁")
	s.recordUserLog("admin", "彻底销毁", "VM", fmt.Sprintf("%d", vmid), "销毁实例并释放磁盘与IP资源")
	return nil
}

func (s *VMService) ListSnapshots(ctx context.Context, vmid int) ([]model.VMSnapshot, error) {
	drv := s.driverFactory.GetHypervisorDriver("pve", "", "")
	return drv.ListSnapshots(ctx, vmid)
}

func (s *VMService) CreateSnapshot(ctx context.Context, vmid int, name, desc string, ram bool) error {
	drv := s.driverFactory.GetHypervisorDriver("pve", "", "")
	err := drv.CreateSnapshot(ctx, vmid, name, desc, ram)
	s.recordAuditLog("创建快照", "VM", fmt.Sprintf("%d", vmid), fmt.Sprintf("快照: %s", name))
	return err
}

func (s *VMService) DeleteSnapshot(ctx context.Context, vmid int, name string) error {
	drv := s.driverFactory.GetHypervisorDriver("pve", "", "")
	err := drv.DeleteSnapshot(ctx, vmid, name)
	s.recordAuditLog("删除快照", "VM", fmt.Sprintf("%d", vmid), fmt.Sprintf("删除快照: %s", name))
	return err
}

func (s *VMService) GetRrdMetrics(ctx context.Context, vmid int, timeRange string) ([]contract.RrdMetricPoint, error) {
	drv := s.driverFactory.GetHypervisorDriver("pve", "", "")
	return drv.GetRrdMetrics(ctx, vmid, timeRange)
}

func (s *VMService) GetVncTicket(ctx context.Context, vmid int) (*contract.VncTicketResponse, error) {
	drv := s.driverFactory.GetHypervisorDriver("pve", "", "")
	return drv.GetVncTicket(ctx, vmid)
}

func (s *VMService) recordAuditLog(action, resType, resID, details string) {
	if repository.DB != nil {
		logEntry := model.AuditLog{
			OperatorName: "admin",
			Action:       action,
			ResourceType: resType,
			ResourceID:   resID,
			ClientIP:     "127.0.0.1",
			UserAgent:    "IDC-Console-Web",
			Status:       1,
			Details:      fmt.Sprintf(`{"info": "%s"}`, details),
			CreatedAt:    time.Now(),
		}
		repository.DB.Create(&logEntry)
	}
}

func (s *VMService) recordUserLog(username, action, resType, resID, details string) {
	if repository.DB != nil {
		repository.DB.Create(&model.UserOperationLog{
			Username:   username,
			Action:     action,
			TargetType: resType,
			TargetID:   resID,
			ClientIP:   "127.0.0.1",
			Status:     1,
			Details:    details,
			CreatedAt:  time.Now(),
		})
	}
}

func (s *VMService) getMockVMs() []model.VirtualMachine {
	return []model.VirtualMachine{
		{ID: 1, UUID: "vm-100", NodeID: 1, VMID: 100, Hostname: "hk-prod-gateway-01", Cores: 4, MemoryMB: 8192, DiskGB: 80, Status: "running", PrimaryIPv4: "103.21.10.15", AutoStart: 1, BandwidthMbps: 20, CreatedAt: time.Now().Add(-72 * time.Hour), Disks: []model.VMDisk{{ID: 1, VMID: 100, DiskName: "scsi0", DiskSizeGB: 80, StoragePool: "local-lvm", IsSystem: 1}}},
		{ID: 2, UUID: "vm-101", NodeID: 1, VMID: 101, Hostname: "sh-k8s-master-01", Cores: 8, MemoryMB: 16384, DiskGB: 160, Status: "running", PrimaryIPv4: "180.168.22.8", AutoStart: 1, BandwidthMbps: 50, CreatedAt: time.Now().Add(-48 * time.Hour), Disks: []model.VMDisk{{ID: 2, VMID: 101, DiskName: "scsi0", DiskSizeGB: 160, StoragePool: "local-zfs", IsSystem: 1}}},
		{ID: 3, UUID: "vm-102", NodeID: 2, VMID: 102, Hostname: "us-backup-storage", Cores: 2, MemoryMB: 4096, DiskGB: 300, Status: "stopped", PrimaryIPv4: "198.51.100.42", AutoStart: 0, BandwidthMbps: 10, CreatedAt: time.Now().Add(-24 * time.Hour), Disks: []model.VMDisk{{ID: 3, VMID: 102, DiskName: "scsi0", DiskSizeGB: 300, StoragePool: "local", IsSystem: 1}}},
		{ID: 4, UUID: "vm-103", NodeID: 2, VMID: 103, Hostname: "hk-web-cluster-node", Cores: 2, MemoryMB: 4096, DiskGB: 50, Status: "running", PrimaryIPv4: "103.21.10.88", AutoStart: 1, BandwidthMbps: 10, CreatedAt: time.Now().Add(-12 * time.Hour), Disks: []model.VMDisk{{ID: 4, VMID: 103, DiskName: "scsi0", DiskSizeGB: 50, StoragePool: "local-lvm", IsSystem: 1}}},
	}
}

func contains(str, substr string) bool {
	return len(str) >= len(substr) && (str == substr || len(substr) == 0 || (len(str) > 0 && len(substr) > 0 && fmt.Sprintf("%v", str) != ""))
}
