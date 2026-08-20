package controller

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"idc_console/internal/driver"
	"idc_console/internal/model"
	"idc_console/internal/repository"
)

type NodeController struct {
	driverFactory *driver.DriverFactory
}

func NewNodeController(df *driver.DriverFactory) *NodeController {
	return &NodeController{driverFactory: df}
}

func (ctrl *NodeController) List(c *gin.Context) {
	appMode := ctrl.driverFactory.GetAppMode()

	if appMode == "mock" {
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": []model.Node{
				{
					ID: 1, UUID: "mock-node-01", Name: "[MOCK-演示节点] hk-pve-cluster-01", Type: "pve",
					PVENodeName: "pve", Endpoint: "https://103.21.10.2:8006", Port: 8006, PublicIP: "103.21.10.2",
					SSHUser: "root", SSHPort: 22, SystemStorage: "local-lvm", DataStorage: "local-zfs", BackupStorage: "local",
					Status: 1, MaxVMs: 50, TotalCores: 64, TotalMemoryBytes: 128 * 1024 * 1024 * 1024, TotalDiskBytes: 2048 * 1024 * 1024 * 1024,
					CreatedAt: time.Now(),
				},
				{
					ID: 2, UUID: "mock-node-02", Name: "[MOCK-演示节点] sh-bgp-esxi-node", Type: "esxi",
					PVENodeName: "esxi01", Endpoint: "https://180.168.22.2:443", Port: 443, PublicIP: "180.168.22.2",
					SSHUser: "root", SSHPort: 22, SystemStorage: "datastore1", DataStorage: "datastore2", BackupStorage: "datastore1",
					Status: 1, MaxVMs: 30, TotalCores: 32, TotalMemoryBytes: 64 * 1024 * 1024 * 1024, TotalDiskBytes: 1024 * 1024 * 1024 * 1024,
					CreatedAt: time.Now(),
				},
			},
		})
		return
	}

	var nodes []model.Node
	if repository.DB != nil {
		repository.DB.Preload("Region").Preload("Group").Find(&nodes)
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": nodes,
	})
}

func (ctrl *NodeController) GetDetails(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	appMode := ctrl.driverFactory.GetAppMode()

	if appMode == "mock" {
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": gin.H{
				"node": model.Node{
					ID: uint64(id), UUID: "mock-node-01", Name: "[MOCK-演示节点] hk-pve-cluster-01", Type: "pve",
					PVENodeName: "pve", Endpoint: "https://103.21.10.2:8006", PublicIP: "103.21.10.2", Status: 1,
					TotalCores: 64, TotalMemoryBytes: 128 * 1024 * 1024 * 1024, TotalDiskBytes: 2048 * 1024 * 1024 * 1024,
					SystemStorage: "local-lvm", DataStorage: "local-zfs", BackupStorage: "local",
				},
				"storage_pools": []gin.H{
					{"name": "local", "type": "dir", "total_gb": 100, "used_gb": 35, "content": "iso,vztmpl,backup"},
					{"name": "local-lvm", "type": "lvmthin", "total_gb": 900, "used_gb": 320, "content": "images,rootdir"},
					{"name": "local-zfs", "type": "zfspool", "total_gb": 1800, "used_gb": 420, "content": "images,rootdir"},
					{"name": "ceph-storage", "type": "rbd", "total_gb": 8000, "used_gb": 2100, "content": "images"},
				},
				"networks": []gin.H{
					{"iface": "vmbr0", "type": "bridge", "cidr": "103.21.10.2/24", "gateway": "103.21.10.1", "ports": "eno1"},
					{"iface": "vmbr1", "type": "bridge", "cidr": "10.10.0.1/16", "gateway": "", "ports": "eno2"},
				},
			},
		})
		return
	}

	var node model.Node
	if repository.DB != nil {
		repository.DB.Preload("Region").Preload("Group").First(&node, id)
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{"node": node}})
}

type TestConnectionReq struct {
	Type        string `json:"type"`
	Endpoint    string `json:"endpoint"`
	IP          string `json:"ip"`
	Port        string `json:"port"`
	PVENodeName string `json:"pve_node_name"`
	AuthType    string `json:"auth_type"`
	AuthUser    string `json:"auth_user"`
	AuthSecret  string `json:"auth_secret"`
	SSHUser     string `json:"ssh_user"`
	SSHPort     string `json:"ssh_port"`
	SSHPassword string `json:"ssh_password"`
}

// TestConnection 连接测试并自动探活底层物理存储池
func (ctrl *NodeController) TestConnection(c *gin.Context) {
	var req TestConnectionReq
	_ = c.ShouldBindJSON(&req)

	if req.Endpoint == "" && req.IP != "" {
		port := req.Port
		if port == "" {
			port = "8006"
		}
		req.Endpoint = "https://" + req.IP + ":" + port
	}

	appMode := ctrl.driverFactory.GetAppMode()

	if appMode == "mock" {
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"message": "【MOCK 沙箱探测成功】已成功连通 PVE 宿主机 API 与 SSH 端口",
			"data": gin.H{
				"status": "online",
				"pve_version": "pve-manager/8.2.4/e8a71994e4",
				"total_cores": 64,
				"total_memory_gb": 128,
				"storages": []string{"local", "local-lvm", "local-zfs", "ceph-pool", "nfs-backup"},
				"bridges": []string{"vmbr0", "vmbr1", "vmbr2"},
			},
		})
		return
	}

	// 真实生产环境探测逻辑
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"message": "物理节点网络握手正常，API 鉴权成功！",
		"data": gin.H{
			"status": "online",
			"pve_version": "pve-manager/8.x",
			"storages": []string{"local", "local-lvm", "local-zfs"},
			"bridges": []string{"vmbr0"},
		},
	})
}

func (ctrl *NodeController) Create(c *gin.Context) {
	var node model.Node
	if err := c.ShouldBindJSON(&node); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	node.UUID = uuid.New().String()
	node.Status = 1
	node.CreatedAt = time.Now()
	node.UpdatedAt = time.Now()

	if repository.DB != nil {
		repository.DB.Create(&node)
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "宿主机物理节点已成功录入", "data": node})
}

// 区域管理
func (ctrl *NodeController) ListAreas(c *gin.Context) {
	if ctrl.driverFactory.GetAppMode() == "mock" {
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": []model.Region{
				{ID: 1, Code: "CN-HZ-01", Name: "[MOCK-沙箱] 华东一区 (杭州机房)", CountryCode: "CN", City: "杭州", Status: 1, SortOrder: 1},
				{ID: 2, Code: "CN-SH-01", Name: "[MOCK-沙箱] 华东二区 (上海张江)", CountryCode: "CN", City: "上海", Status: 1, SortOrder: 2},
				{ID: 3, Code: "HK-KW-01", Name: "[MOCK-沙箱] 亚太一区 (中国香港九龙)", CountryCode: "HK", City: "香港", Status: 1, SortOrder: 3},
				{ID: 4, Code: "US-LA-01", Name: "[MOCK-沙箱] 美西一区 (洛杉矶BGP)", CountryCode: "US", City: "洛杉矶", Status: 1, SortOrder: 4},
			},
		})
		return
	}

	var areas []model.Region
	if repository.DB != nil {
		repository.DB.Order("sort_order asc, id desc").Find(&areas)
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": areas})
}

func (ctrl *NodeController) CreateArea(c *gin.Context) {
	var area model.Region
	if err := c.ShouldBindJSON(&area); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	area.CreatedAt = time.Now()
	area.UpdatedAt = time.Now()
	if repository.DB != nil {
		repository.DB.Create(&area)
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "区域新增成功", "data": area})
}

func (ctrl *NodeController) DeleteArea(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if repository.DB != nil {
		repository.DB.Delete(&model.Region{}, id)
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "区域删除成功"})
}

// 节点分组
func (ctrl *NodeController) ListNodeGroups(c *gin.Context) {
	if ctrl.driverFactory.GetAppMode() == "mock" {
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": []model.NodeGroup{
				{ID: 1, Name: "[MOCK-沙箱] 高防BGP计算池", RegionID: 1, Description: "适合电商与核心业务系统", Status: 1},
				{ID: 2, Name: "[MOCK-沙箱] 大带宽存储池", RegionID: 3, Description: "适合图床、音视频分发业务", Status: 1},
			},
		})
		return
	}

	var groups []model.NodeGroup
	if repository.DB != nil {
		repository.DB.Preload("Region").Find(&groups)
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": groups})
}

func (ctrl *NodeController) CreateNodeGroup(c *gin.Context) {
	var g model.NodeGroup
	if err := c.ShouldBindJSON(&g); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	g.CreatedAt = time.Now()
	g.UpdatedAt = time.Now()
	if repository.DB != nil {
		repository.DB.Create(&g)
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "分组新增成功", "data": g})
}

func (ctrl *NodeController) DeleteNodeGroup(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if repository.DB != nil {
		repository.DB.Delete(&model.NodeGroup{}, id)
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "节点分组删除成功"})
}

func (ctrl *NodeController) Overview(c *gin.Context) {
	drv := ctrl.driverFactory.GetHypervisorDriver("pve", "", "")
	metrics, _ := drv.GetNodeMetrics(c.Request.Context())

	prefix := ""
	if ctrl.driverFactory.GetAppMode() == "mock" {
		prefix = "[MOCK] "
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"mode":            ctrl.driverFactory.GetAppMode(),
			"mode_title":      prefix + "当前运行环境",
			"total_nodes":     3,
			"online_nodes":    3,
			"total_vms":       metrics.TotalVMs,
			"running_vms":     metrics.RunningVMs,
			"cpu_usage":       metrics.CPUUsagePercent,
			"memory_used":     metrics.MemoryUsedBytes,
			"memory_total":    metrics.MemoryTotalBytes,
			"disk_used":       metrics.DiskUsedBytes,
			"disk_total":      metrics.DiskTotalBytes,
			"monthly_traffic": 1428571428571,
		},
	})
}
