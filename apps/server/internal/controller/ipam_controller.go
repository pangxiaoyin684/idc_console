package controller

import (
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"idc_console/internal/driver"
	"idc_console/internal/model"
	"idc_console/internal/repository"
)

type IPAMController struct {
	driverFactory *driver.DriverFactory
}

func NewIPAMController(df *driver.DriverFactory) *IPAMController {
	return &IPAMController{driverFactory: df}
}

// ListSubnets 获取网段列表 (一级页面)
func (ctrl *IPAMController) ListSubnets(c *gin.Context) {
	ipType := c.DefaultQuery("type", "ipv4")
	appMode := ctrl.driverFactory.GetAppMode()

	if appMode == "mock" {
		if ipType == "ipv6" {
			c.JSON(http.StatusOK, gin.H{
				"code": 0,
				"data": []model.Subnet{
					{ID: 2, RegionID: 3, Name: "香港九龙 /64 亚太骨干网", CIDR: "2400:8902::/64", IPType: "ipv6", SubnetType: "public", Gateway: "2400:8902::1", Netmask: "/64", DNSPrimary: "2001:4860:4860::8888", DNSSecondary: "2001:4860:4860::8844", TotalIPs: 1000, UsedIPs: 1, FreeIPs: 999},
				},
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": []model.Subnet{
				{ID: 1, RegionID: 1, Name: "华东BGP精品网段 103.21.10.0/24", CIDR: "103.21.10.0/24", IPType: "ipv4", SubnetType: "public", Gateway: "103.21.10.1", Netmask: "255.255.255.0", Broadcast: "103.21.10.255", DNSPrimary: "8.8.8.8", DNSSecondary: "1.1.1.1", TotalIPs: 254, UsedIPs: 4, LockedIPs: 0, FreeIPs: 250},
				{ID: 2, RegionID: 2, Name: "亚太CN2专线网段 180.168.22.0/24", CIDR: "180.168.22.0/24", IPType: "ipv4", SubnetType: "public", Gateway: "180.168.22.1", Netmask: "255.255.255.0", Broadcast: "180.168.22.255", DNSPrimary: "114.114.114.114", DNSSecondary: "8.8.8.8", TotalIPs: 254, UsedIPs: 1, LockedIPs: 0, FreeIPs: 253},
			},
		})
		return
	}

	var subnets []model.Subnet
	if repository.DB != nil {
		repository.DB.Where("ip_type = ?", ipType).Preload("Region").Find(&subnets)
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": subnets})
}

// GetSubnetDetails 获取单个子网元数据
func (ctrl *IPAMController) GetSubnetDetails(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	appMode := ctrl.driverFactory.GetAppMode()

	if appMode == "mock" {
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": model.Subnet{
				ID: uint64(id), RegionID: 1, Name: "华东BGP精品网段 103.21.10.0/24",
				CIDR: "103.21.10.0/24", IPType: "ipv4", SubnetType: "public",
				Gateway: "103.21.10.1", Netmask: "255.255.255.0", Broadcast: "103.21.10.255",
				DNSPrimary: "8.8.8.8", DNSSecondary: "1.1.1.1", TotalIPs: 254, UsedIPs: 4, FreeIPs: 250,
			},
		})
		return
	}

	var subnet model.Subnet
	if repository.DB != nil {
		if err := repository.DB.Preload("Region").First(&subnet, id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "网段不存在"})
			return
		}
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": subnet})
}

// ListSubnetIPs 二级详情页：获取指定网段下的 IP 池明细 (带搜索与状态筛选)
func (ctrl *IPAMController) ListSubnetIPs(c *gin.Context) {
	subnetID, _ := strconv.Atoi(c.Param("id"))
	search := c.Query("search")
	status := c.Query("status")
	appMode := ctrl.driverFactory.GetAppMode()

	if appMode == "mock" {
		allMockIPs := []model.IPPool{
			{ID: 1, SubnetID: uint64(subnetID), IPAddress: "103.21.10.1", IPType: "ipv4", Status: 2, MACAddress: "52:54:00:00:00:01", Notes: "网关地址保留", CreatedAt: time.Now().Add(-100 * time.Hour)},
			{ID: 2, SubnetID: uint64(subnetID), IPAddress: "103.21.10.15", IPType: "ipv4", Status: 1, AssignedHost: "hk-prod-gateway-01", AssignedUser: "admin", MACAddress: "52:54:00:c3:2b:81", Notes: "生产网关分配", CreatedAt: time.Now().Add(-72 * time.Hour)},
			{ID: 3, SubnetID: uint64(subnetID), IPAddress: "103.21.10.88", IPType: "ipv4", Status: 1, AssignedHost: "hk-web-cluster-node", AssignedUser: "admin", MACAddress: "52:54:00:aa:55:7c", Notes: "Web 节点分配", CreatedAt: time.Now().Add(-12 * time.Hour)},
			{ID: 4, SubnetID: uint64(subnetID), IPAddress: "103.21.10.100", IPType: "ipv4", Status: 3, MACAddress: "", Notes: "运维维护锁定", CreatedAt: time.Now().Add(-24 * time.Hour)},
			{ID: 5, SubnetID: uint64(subnetID), IPAddress: "103.21.10.101", IPType: "ipv4", Status: 0, MACAddress: "", Notes: "空闲待分配", CreatedAt: time.Now().Add(-72 * time.Hour)},
			{ID: 6, SubnetID: uint64(subnetID), IPAddress: "103.21.10.102", IPType: "ipv4", Status: 0, MACAddress: "", Notes: "空闲待分配", CreatedAt: time.Now().Add(-72 * time.Hour)},
			{ID: 7, SubnetID: uint64(subnetID), IPAddress: "103.21.10.103", IPType: "ipv4", Status: 0, MACAddress: "", Notes: "空闲待分配", CreatedAt: time.Now().Add(-72 * time.Hour)},
		}

		filtered := make([]model.IPPool, 0)
		for _, item := range allMockIPs {
			if status != "" {
				stInt, _ := strconv.Atoi(status)
				if int(item.Status) != stInt {
					continue
				}
			}
			if search != "" && !strings.Contains(item.IPAddress, search) && !strings.Contains(item.AssignedHost, search) {
				continue
			}
			filtered = append(filtered, item)
		}

		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": filtered,
		})
		return
	}

	var ips []model.IPPool
	if repository.DB != nil {
		q := repository.DB.Where("subnet_id = ?", subnetID)
		if status != "" {
			q = q.Where("status = ?", status)
		}
		if search != "" {
			q = q.Where("ip_address LIKE ? OR assigned_host LIKE ?", "%"+search+"%", "%"+search+"%")
		}
		q.Order("id asc").Find(&ips)
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": ips})
}

// CreateSubnet 新增网段
func (ctrl *IPAMController) CreateSubnet(c *gin.Context) {
	var subnet model.Subnet
	if err := c.ShouldBindJSON(&subnet); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	subnet.Status = 1
	subnet.CreatedAt = time.Now()
	subnet.UpdatedAt = time.Now()

	if subnet.Netmask == "" {
		subnet.Netmask = "255.255.255.0"
	}
	if subnet.DNSPrimary == "" {
		subnet.DNSPrimary = "8.8.8.8"
	}

	if repository.DB != nil {
		repository.DB.Create(&subnet)
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "网段创建成功", "data": subnet})
}

// AddSingleIP 在指定子网下添加单条 IP
func (ctrl *IPAMController) AddSingleIP(c *gin.Context) {
	subnetID, _ := strconv.Atoi(c.Param("id"))
	var item model.IPPool
	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	item.SubnetID = uint64(subnetID)
	item.CreatedAt = time.Now()
	item.UpdatedAt = time.Now()

	if repository.DB != nil {
		if err := repository.DB.Create(&item).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "该 IP 已存在或添加失败"})
			return
		}
		repository.DB.Model(&model.Subnet{}).Where("id = ?", subnetID).Update("total_ips", gorm.Expr("total_ips + 1"))
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "IP 已成功录入"})
}

// UpdateIP 编辑 IP 属性 (MAC, 状态, 备注)
func (ctrl *IPAMController) UpdateIP(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var req model.IPPool
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	if repository.DB != nil {
		repository.DB.Model(&model.IPPool{}).Where("id = ?", id).Updates(map[string]interface{}{
			"mac_address": req.MACAddress,
			"status":      req.Status,
			"vlan_tag":    req.VlanTag,
			"notes":       req.Notes,
		})
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "IP 信息已更新"})
}

type BatchGenerateIPRequest struct {
	StartIP        string `json:"start_ip" binding:"required"`
	Count          int    `json:"count" binding:"required"`
	VlanTag        *int   `json:"vlan_tag"`
	ExcludeGateway bool   `json:"exclude_gateway"`
}

// BatchGenerate 批量连续生成并录入 IP 地址
func (ctrl *IPAMController) BatchGenerate(c *gin.Context) {
	subnetID, _ := strconv.Atoi(c.Param("id"))
	var req BatchGenerateIPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误: " + err.Error()})
		return
	}

	start := net.ParseIP(req.StartIP).To4()
	if start == nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的 IPv4 起始地址"})
		return
	}

	createdCount := 0
	if repository.DB != nil {
		for i := 0; i < req.Count; i++ {
			ip := make(net.IP, len(start))
			copy(ip, start)
			n := int(ip[3]) + i
			ip[3] = byte(n % 256)
			ip[2] += byte(n / 256)

			poolItem := model.IPPool{
				SubnetID:  uint64(subnetID),
				IPAddress: ip.String(),
				IPType:    "ipv4",
				VlanTag:   req.VlanTag,
				Status:    0,
				Notes:     "批量生成待分配",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}

			if err := repository.DB.Create(&poolItem).Error; err == nil {
				createdCount++
			}
		}

		repository.DB.Model(&model.Subnet{}).Where("id = ?", subnetID).Update("total_ips", gorm.Expr("total_ips + ?", req.Count))
	} else {
		createdCount = req.Count
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": fmt.Sprintf("已成功批量生成并录入 %d 个可用 IP 地址！", createdCount),
	})
}

// IP 分组管理
func (ctrl *IPAMController) ListGroups(c *gin.Context) {
	if ctrl.driverFactory.GetAppMode() == "mock" {
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": []model.IPGroup{
				{ID: 1, Name: "华东核心生产公网池", Description: "包含华东 103.21.10.0/24 核心骨干网", SubnetIDs: "1", TotalIPs: 254, UsedIPs: 4},
				{ID: 2, Name: "亚太专线出口池", Description: "包含 CN2 香港专线段", SubnetIDs: "2", TotalIPs: 254, UsedIPs: 1},
			},
		})
		return
	}

	var list []model.IPGroup
	if repository.DB != nil {
		repository.DB.Find(&list)
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": list})
}

func (ctrl *IPAMController) CreateGroup(c *gin.Context) {
	var g model.IPGroup
	if err := c.ShouldBindJSON(&g); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	g.CreatedAt = time.Now()
	g.UpdatedAt = time.Now()
	if repository.DB != nil {
		repository.DB.Create(&g)
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "IP 分组创建成功", "data": g})
}

func (ctrl *IPAMController) DeleteGroup(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if repository.DB != nil {
		repository.DB.Delete(&model.IPGroup{}, id)
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "分组删除成功"})
}

func (ctrl *IPAMController) DeleteIP(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if repository.DB != nil {
		repository.DB.Delete(&model.IPPool{}, id)
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "IP 已成功释放删除"})
}
