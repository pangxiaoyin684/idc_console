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

type SecurityController struct {
	driverFactory *driver.DriverFactory
}

func NewSecurityController(df *driver.DriverFactory) *SecurityController {
	return &SecurityController{driverFactory: df}
}

// List 获取安全组列表
func (ctrl *SecurityController) List(c *gin.Context) {
	appMode := ctrl.driverFactory.GetAppMode()

	if appMode == "mock" {
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": []model.SecurityGroup{
				{
					ID: 1, UUID: "sec-01", Name: "[MOCK-沙箱] Web 生产标准安全组", Description: "放行 80, 443, 22 端口，全端口阻断非法扫描",
					CreatedAt: time.Now().Add(-72 * time.Hour),
					Rules: []model.SecurityGroupRule{
						{ID: 1, GroupID: 1, Direction: "inbound", Action: "accept", Protocol: "tcp", PortRange: "80", CIDRIP: "0.0.0.0/0", Priority: 10, Description: "HTTP服务"},
						{ID: 2, GroupID: 1, Direction: "inbound", Action: "accept", Protocol: "tcp", PortRange: "443", CIDRIP: "0.0.0.0/0", Priority: 10, Description: "HTTPS服务"},
						{ID: 3, GroupID: 1, Direction: "inbound", Action: "accept", Protocol: "tcp", PortRange: "22", CIDRIP: "0.0.0.0/0", Priority: 20, Description: "SSH远程管理"},
						{ID: 4, GroupID: 1, Direction: "inbound", Action: "drop", Protocol: "all", PortRange: "1-65535", CIDRIP: "0.0.0.0/0", Priority: 100, Description: "默认拦截"},
					},
				},
				{
					ID: 2, UUID: "sec-02", Name: "[MOCK-沙箱] 数据库内网互通安全组", Description: "仅允许内网网段访问 3306, 6379",
					CreatedAt: time.Now().Add(-48 * time.Hour),
				},
			},
		})
		return
	}

	var list []model.SecurityGroup
	if repository.DB != nil {
		repository.DB.Preload("Rules").Find(&list)
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": list})
}

// GetRules 获取单个安全组下的规则列表
func (ctrl *SecurityController) GetRules(c *gin.Context) {
	groupID, _ := strconv.Atoi(c.Param("id"))
	appMode := ctrl.driverFactory.GetAppMode()

	if appMode == "mock" {
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": []model.SecurityGroupRule{
				{ID: 1, GroupID: uint64(groupID), Direction: "inbound", Action: "accept", Protocol: "tcp", PortRange: "80", CIDRIP: "0.0.0.0/0", Priority: 10, Description: "HTTP服务"},
				{ID: 2, GroupID: uint64(groupID), Direction: "inbound", Action: "accept", Protocol: "tcp", PortRange: "443", CIDRIP: "0.0.0.0/0", Priority: 10, Description: "HTTPS服务"},
				{ID: 3, GroupID: uint64(groupID), Direction: "inbound", Action: "accept", Protocol: "tcp", PortRange: "22", CIDRIP: "0.0.0.0/0", Priority: 20, Description: "SSH远程管理"},
				{ID: 4, GroupID: uint64(groupID), Direction: "inbound", Action: "drop", Protocol: "all", PortRange: "1-65535", CIDRIP: "0.0.0.0/0", Priority: 100, Description: "默认拦截其他"},
			},
		})
		return
	}

	var rules []model.SecurityGroupRule
	if repository.DB != nil {
		repository.DB.Where("group_id = ?", groupID).Order("priority asc").Find(&rules)
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": rules})
}

// CreateGroup 创建安全组
func (ctrl *SecurityController) CreateGroup(c *gin.Context) {
	var g model.SecurityGroup
	if err := c.ShouldBindJSON(&g); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	g.UUID = uuid.New().String()
	g.CreatedAt = time.Now()
	g.UpdatedAt = time.Now()

	if repository.DB != nil {
		repository.DB.Create(&g)
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "安全组创建成功", "data": g})
}

// CreateRule 添加安全组规则
func (ctrl *SecurityController) CreateRule(c *gin.Context) {
	groupID, _ := strconv.Atoi(c.Param("id"))
	var r model.SecurityGroupRule
	if err := c.ShouldBindJSON(&r); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	r.GroupID = uint64(groupID)
	r.CreatedAt = time.Now()

	if repository.DB != nil {
		repository.DB.Create(&r)
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "规则添加成功", "data": r})
}

// DeleteRule 删除安全组规则
func (ctrl *SecurityController) DeleteRule(c *gin.Context) {
	ruleID, _ := strconv.Atoi(c.Param("ruleId"))
	if repository.DB != nil {
		repository.DB.Delete(&model.SecurityGroupRule{}, ruleID)
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "规则删除成功"})
}
