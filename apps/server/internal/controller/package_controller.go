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

type PackageController struct {
	driverFactory *driver.DriverFactory
}

func NewPackageController(df *driver.DriverFactory) *PackageController {
	return &PackageController{driverFactory: df}
}

// List 获取套餐列表
func (ctrl *PackageController) List(c *gin.Context) {
	appMode := ctrl.driverFactory.GetAppMode()

	if appMode == "mock" {
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": []model.Plan{
				{
					ID: 1, UUID: "plan-01", Name: "[MOCK-沙箱] 入门型 1C1G",
					Cores: 1, Sockets: 1, MemoryMB: 1024, DiskGB: 20, ExtraDiskGB: 0,
					BandwidthMbps: 5, TrafficLimitGB: 500, IPv4Count: 1, IPv6Count: 1,
					PriceMonthly: 28.00, PriceQuarterly: 79.00, PriceYearly: 280.00,
					ExtraIPPrice: 10.00, ExtraDiskPrice: 0.50,
					Description: "适合个人轻量开发、爬虫测试与反向代理", Status: 1,
				},
				{
					ID: 2, UUID: "plan-02", Name: "[MOCK-沙箱] 标准型 2C4G",
					Cores: 2, Sockets: 1, MemoryMB: 4096, DiskGB: 50, ExtraDiskGB: 20,
					BandwidthMbps: 10, TrafficLimitGB: 1000, IPv4Count: 1, IPv6Count: 1,
					PriceMonthly: 68.00, PriceQuarterly: 188.00, PriceYearly: 680.00,
					ExtraIPPrice: 10.00, ExtraDiskPrice: 0.50,
					Description: "适合中小企业官网、标准微服务与 API 后端", Status: 1,
				},
				{
					ID: 3, UUID: "plan-03", Name: "[MOCK-沙箱] 进阶型 4C8G",
					Cores: 4, Sockets: 1, MemoryMB: 8192, DiskGB: 100, ExtraDiskGB: 50,
					BandwidthMbps: 20, TrafficLimitGB: 2000, IPv4Count: 2, IPv6Count: 2,
					PriceMonthly: 158.00, PriceQuarterly: 438.00, PriceYearly: 1580.00,
					ExtraIPPrice: 10.00, ExtraDiskPrice: 0.50,
					Description: "适合高并发 Web 站点、Redis 缓存与大型业务系统", Status: 1,
				},
				{
					ID: 4, UUID: "plan-04", Name: "[MOCK-沙箱] 旗舰型 8C16G",
					Cores: 8, Sockets: 2, MemoryMB: 16384, DiskGB: 200, ExtraDiskGB: 100,
					BandwidthMbps: 50, TrafficLimitGB: 5000, IPv4Count: 4, IPv6Count: 4,
					PriceMonthly: 328.00, PriceQuarterly: 898.00, PriceYearly: 3280.00,
					ExtraIPPrice: 10.00, ExtraDiskPrice: 0.50,
					Description: "适合 K8s 集群主节点、大数据统计与重度数据库负载", Status: 1,
				},
			},
		})
		return
	}

	var list []model.Plan
	if repository.DB != nil {
		repository.DB.Order("id asc").Find(&list)
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": list})
}

// Create 新建规格套餐
func (ctrl *PackageController) Create(c *gin.Context) {
	var plan model.Plan
	if err := c.ShouldBindJSON(&plan); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	plan.UUID = uuid.New().String()
	plan.Status = 1
	plan.CreatedAt = time.Now()
	plan.UpdatedAt = time.Now()

	if repository.DB != nil {
		repository.DB.Create(&plan)
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "规格套餐已成功上架", "data": plan})
}

func (ctrl *PackageController) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if repository.DB != nil {
		repository.DB.Delete(&model.Plan{}, id)
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "套餐已成功删除"})
}
