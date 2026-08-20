package mock

import (
	"context"
	"fmt"
	"math"
	"sync"
	"time"

	"idc_console/internal/driver/contract"
	"idc_console/internal/model"
)

type PVEMockDriver struct {
	mu        sync.RWMutex
	vmStates  map[int]string
	snapshots map[int][]model.VMSnapshot
}

func NewPVEMockDriver() *PVEMockDriver {
	drv := &PVEMockDriver{
		vmStates: map[int]string{
			100: "running",
			101: "running",
			102: "stopped",
			103: "running",
		},
		snapshots: make(map[int][]model.VMSnapshot),
	}
	drv.snapshots[100] = []model.VMSnapshot{
		{ID: 1, VMID: 100, Name: "init_backup", Description: "系统初始化基础备份", IncludeRAM: 0, CreatedAt: time.Now().Add(-48 * time.Hour)},
		{ID: 2, VMID: 100, Name: "pre_upgrade", Description: "升级内核前全量快照", IncludeRAM: 1, CreatedAt: time.Now().Add(-12 * time.Hour)},
	}
	return drv
}

func (d *PVEMockDriver) GetDriverType() string {
	return "pve"
}

func (d *PVEMockDriver) CreateVM(ctx context.Context, config *contract.VMConfig) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.vmStates[config.VMID] = "running"
	return nil
}

func (d *PVEMockDriver) StartVM(ctx context.Context, vmid int) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.vmStates[vmid] = "running"
	return nil
}

func (d *PVEMockDriver) StopVM(ctx context.Context, vmid int, force bool) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.vmStates[vmid] = "stopped"
	return nil
}

func (d *PVEMockDriver) RebootVM(ctx context.Context, vmid int, force bool) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.vmStates[vmid] = "running"
	return nil
}

func (d *PVEMockDriver) PauseVM(ctx context.Context, vmid int) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.vmStates[vmid] = "paused"
	return nil
}

func (d *PVEMockDriver) ResumeVM(ctx context.Context, vmid int) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.vmStates[vmid] = "running"
	return nil
}

func (d *PVEMockDriver) DestroyVM(ctx context.Context, vmid int) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.vmStates, vmid)
	delete(d.snapshots, vmid)
	return nil
}

func (d *PVEMockDriver) GetVMStatus(ctx context.Context, vmid int) (string, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	if st, ok := d.vmStates[vmid]; ok {
		return st, nil
	}
	return "stopped", nil
}

func (d *PVEMockDriver) UpdateHardware(ctx context.Context, vmid int, cores, sockets, memoryMB int) error {
	return nil
}

func (d *PVEMockDriver) ResizeDisk(ctx context.Context, vmid int, diskName string, sizeGB int) error {
	return nil
}

func (d *PVEMockDriver) AttachDisk(ctx context.Context, vmid int, diskName string, sizeGB int, storagePool string) error {
	return nil
}

func (d *PVEMockDriver) DownloadISO(ctx context.Context, sourceURL, targetStorage, filename string) error {
	return nil
}

func (d *PVEMockDriver) GetNodeMetrics(ctx context.Context) (*contract.NodeMetrics, error) {
	return &contract.NodeMetrics{
		TotalVMs:         4,
		RunningVMs:       3,
		StoppedVMs:       1,
		CPUUsagePercent:  28.5,
		MemoryTotalBytes: 128 * 1024 * 1024 * 1024,
		MemoryUsedBytes:  42 * 1024 * 1024 * 1024,
		DiskTotalBytes:   2048 * 1024 * 1024 * 1024,
		DiskUsedBytes:    680 * 1024 * 1024 * 1024,
	}, nil
}

func (d *PVEMockDriver) GetRrdMetrics(ctx context.Context, vmid int, timeRange string) ([]contract.RrdMetricPoint, error) {
	points := make([]contract.RrdMetricPoint, 24)
	now := time.Now().Unix()
	for i := 0; i < 24; i++ {
		t := now - int64((23-i)*300)
		sinVal := (math.Sin(float64(i)*0.4) + 1.0) / 2.0
		points[i] = contract.RrdMetricPoint{
			Timestamp: t,
			CPU:       math.Round((15.0+sinVal*35.0)*10) / 10,
			Memory:    math.Round((40.0+sinVal*20.0)*10) / 10,
			DiskRead:  math.Round(sinVal * 1024 * 1024 * 2.5),
			DiskWrite: math.Round((1.0-sinVal) * 1024 * 1024 * 1.8),
			NetIn:     math.Round(sinVal * 1024 * 1024 * 8.0),
			NetOut:    math.Round((1.0-sinVal) * 1024 * 1024 * 4.5),
		}
	}
	return points, nil
}

func (d *PVEMockDriver) GetVncTicket(ctx context.Context, vmid int) (*contract.VncTicketResponse, error) {
	return &contract.VncTicketResponse{
		Ticket: "PVE:vnc:demo-ticket-token-simulated",
		Port:   "5900",
		UPID:   fmt.Sprintf("UPID:pve:00001A2B:0034CD5E:64B12345:vncproxy:%d:root@pam:", vmid),
		Host:   "127.0.0.1",
		URL:    fmt.Sprintf("/vnc/index.html?vmid=%d&autoconnect=true", vmid),
	}, nil
}

func (d *PVEMockDriver) ListSnapshots(ctx context.Context, vmid int) ([]model.VMSnapshot, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.snapshots[vmid], nil
}

func (d *PVEMockDriver) CreateSnapshot(ctx context.Context, vmid int, name, description string, includeRAM bool) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	ramInt := int8(0)
	if includeRAM {
		ramInt = 1
	}
	d.snapshots[vmid] = append(d.snapshots[vmid], model.VMSnapshot{
		ID:          uint64(len(d.snapshots[vmid]) + 1),
		VMID:        vmid,
		Name:        name,
		Description: description,
		IncludeRAM:  ramInt,
		CreatedAt:   time.Now(),
	})
	return nil
}

func (d *PVEMockDriver) RollbackSnapshot(ctx context.Context, vmid int, name string) error {
	return nil
}

func (d *PVEMockDriver) DeleteSnapshot(ctx context.Context, vmid int, name string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	list := d.snapshots[vmid]
	filtered := make([]model.VMSnapshot, 0)
	for _, s := range list {
		if s.Name != name {
			filtered = append(filtered, s)
		}
	}
	d.snapshots[vmid] = filtered
	return nil
}
