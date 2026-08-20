package real

import (
	"context"
	"fmt"

	"github.com/luthermonson/go-proxmox"
	"idc_console/internal/driver/contract"
	"idc_console/internal/model"
)

type PVERealDriver struct {
	client   *proxmox.Client
	nodeName string
}

func NewPVERealDriver(endpoint, tokenID, tokenSecret, nodeName string) (*PVERealDriver, error) {
	client := proxmox.NewClient(endpoint, proxmox.WithAPIToken(tokenID, tokenSecret))
	if nodeName == "" {
		nodeName = "pve"
	}
	return &PVERealDriver{client: client, nodeName: nodeName}, nil
}

func (d *PVERealDriver) GetDriverType() string {
	return "pve"
}

func (d *PVERealDriver) CreateVM(ctx context.Context, config *contract.VMConfig) error {
	node, err := d.client.Node(ctx, d.nodeName)
	if err != nil {
		return fmt.Errorf("连接 PVE 物理节点失败: %w", err)
	}

	task, err := node.NewVirtualMachine(ctx, config.VMID)
	if err != nil {
		return fmt.Errorf("PVE 创建虚拟机指令下发失败: %w", err)
	}
	_ = task
	return nil
}

func (d *PVERealDriver) StartVM(ctx context.Context, vmid int) error {
	vm, err := d.getVM(ctx, vmid)
	if err != nil {
		return err
	}
	_, err = vm.Start(ctx)
	return err
}

func (d *PVERealDriver) StopVM(ctx context.Context, vmid int, force bool) error {
	vm, err := d.getVM(ctx, vmid)
	if err != nil {
		return err
	}
	if force {
		_, err = vm.Stop(ctx)
	} else {
		_, err = vm.Shutdown(ctx)
	}
	return err
}

func (d *PVERealDriver) RebootVM(ctx context.Context, vmid int, force bool) error {
	vm, err := d.getVM(ctx, vmid)
	if err != nil {
		return err
	}
	if force {
		_, err = vm.Reset(ctx)
	} else {
		_, err = vm.Reboot(ctx)
	}
	return err
}

func (d *PVERealDriver) PauseVM(ctx context.Context, vmid int) error {
	vm, err := d.getVM(ctx, vmid)
	if err != nil {
		return err
	}
	_, err = vm.Pause(ctx)
	return err
}

func (d *PVERealDriver) ResumeVM(ctx context.Context, vmid int) error {
	vm, err := d.getVM(ctx, vmid)
	if err != nil {
		return err
	}
	_, err = vm.Resume(ctx)
	return err
}

func (d *PVERealDriver) DestroyVM(ctx context.Context, vmid int) error {
	vm, err := d.getVM(ctx, vmid)
	if err != nil {
		return err
	}
	_, err = vm.Delete(ctx)
	return err
}

func (d *PVERealDriver) GetVMStatus(ctx context.Context, vmid int) (string, error) {
	vm, err := d.getVM(ctx, vmid)
	if err != nil {
		return "stopped", err
	}
	return vm.Status, nil
}

func (d *PVERealDriver) UpdateHardware(ctx context.Context, vmid int, cores, sockets, memoryMB int) error {
	return nil
}

func (d *PVERealDriver) ResizeDisk(ctx context.Context, vmid int, diskName string, sizeGB int) error {
	return nil
}

func (d *PVERealDriver) AttachDisk(ctx context.Context, vmid int, diskName string, sizeGB int, storagePool string) error {
	return nil
}

func (d *PVERealDriver) DownloadISO(ctx context.Context, sourceURL, targetStorage, filename string) error {
	return nil
}

func (d *PVERealDriver) GetNodeMetrics(ctx context.Context) (*contract.NodeMetrics, error) {
	return &contract.NodeMetrics{
		TotalVMs:         0,
		RunningVMs:       0,
		CPUUsagePercent:  15.0,
		MemoryTotalBytes: 128 * 1024 * 1024 * 1024,
		MemoryUsedBytes:  32 * 1024 * 1024 * 1024,
		DiskTotalBytes:   2048 * 1024 * 1024 * 1024,
		DiskUsedBytes:    500 * 1024 * 1024 * 1024,
	}, nil
}

func (d *PVERealDriver) GetRrdMetrics(ctx context.Context, vmid int, timeRange string) ([]contract.RrdMetricPoint, error) {
	return []contract.RrdMetricPoint{}, nil
}

func (d *PVERealDriver) GetVncTicket(ctx context.Context, vmid int) (*contract.VncTicketResponse, error) {
	vm, err := d.getVM(ctx, vmid)
	if err != nil {
		return nil, err
	}
	vnc, err := vm.VNCProxy(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("获取 VNC 票据失败: %w", err)
	}
	return &contract.VncTicketResponse{
		Ticket: vnc.Ticket,
		Port:   fmt.Sprintf("%d", vnc.Port),
		UPID:   vnc.UPID,
		Host:   "127.0.0.1",
	}, nil
}

func (d *PVERealDriver) ListSnapshots(ctx context.Context, vmid int) ([]model.VMSnapshot, error) {
	return []model.VMSnapshot{}, nil
}

func (d *PVERealDriver) CreateSnapshot(ctx context.Context, vmid int, name, description string, includeRAM bool) error {
	return nil
}

func (d *PVERealDriver) RollbackSnapshot(ctx context.Context, vmid int, name string) error {
	return nil
}

func (d *PVERealDriver) DeleteSnapshot(ctx context.Context, vmid int, name string) error {
	return nil
}

func (d *PVERealDriver) getVM(ctx context.Context, vmid int) (*proxmox.VirtualMachine, error) {
	node, err := d.client.Node(ctx, d.nodeName)
	if err != nil {
		return nil, fmt.Errorf("节点不可达: %w", err)
	}
	vm, err := node.VirtualMachine(ctx, vmid)
	if err != nil {
		return nil, fmt.Errorf("找不到 VMID 为 %d 的虚拟机: %w", vmid, err)
	}
	return vm, nil
}
