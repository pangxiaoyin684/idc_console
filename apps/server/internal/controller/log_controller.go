package controller

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"idc_console/internal/driver"
	"idc_console/internal/model"
	"idc_console/internal/repository"
)

type LogController struct {
	driverFactory *driver.DriverFactory
}

func NewLogController(df *driver.DriverFactory) *LogController {
	return &LogController{driverFactory: df}
}

// UserOperations 获取终端用户业务操作日志
func (ctrl *LogController) UserOperations(c *gin.Context) {
	appMode := ctrl.driverFactory.GetAppMode()

	if appMode == "mock" {
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": []model.UserOperationLog{
				{ID: 1, Username: "admin", Action: "开机", TargetType: "VM", TargetID: "100", ClientIP: "103.21.10.15", Status: 1, Details: "开通并启动云主机 hk-prod-gateway-01", CreatedAt: time.Now().Add(-15 * time.Minute)},
				{ID: 2, Username: "admin", Action: "规格升降配", TargetType: "VM", TargetID: "101", ClientIP: "180.168.22.8", Status: 1, Details: "热调整规格为 8C 16384MB", CreatedAt: time.Now().Add(-2 * time.Hour)},
				{ID: 3, Username: "ops_zhang", Action: "磁盘扩容", TargetType: "VM", TargetID: "100", ClientIP: "103.21.10.15", Status: 1, Details: "系统盘 scsi0 在线扩容 +20GB", CreatedAt: time.Now().Add(-5 * time.Hour)},
				{ID: 4, Username: "admin", Action: "创建快照", TargetType: "VM", TargetID: "100", ClientIP: "103.21.10.15", Status: 1, Details: "创建热快照 pre_upgrade (含RAM)", CreatedAt: time.Now().Add(-12 * time.Hour)},
				{ID: 5, Username: "auditor_li", Action: "重置密码", TargetType: "VM", TargetID: "102", ClientIP: "198.51.100.42", Status: 1, Details: "重置 Root 登录密码", CreatedAt: time.Now().Add(-24 * time.Hour)},
			},
		})
		return
	}

	var logs []model.UserOperationLog
	if repository.DB != nil {
		repository.DB.Order("id desc").Limit(100).Find(&logs)
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": logs})
}

// AuditLogs 获取管理员操作审计流水
func (ctrl *LogController) AuditLogs(c *gin.Context) {
	appMode := ctrl.driverFactory.GetAppMode()

	if appMode == "mock" {
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": []model.AuditLog{
				{ID: 1, OperatorName: "admin", Action: "更新节点存储池", ResourceType: "Node", ResourceID: "1", ClientIP: "127.0.0.1", Status: 1, Details: `{"storage": "local-lvm"}`, CreatedAt: time.Now().Add(-10 * time.Minute)},
				{ID: 2, OperatorName: "admin", Action: "批量生成 IP 地址", ResourceType: "IPAM", ResourceID: "Subnet-1", ClientIP: "127.0.0.1", Status: 1, Details: `{"count": 5, "start_ip": "103.21.10.100"}`, CreatedAt: time.Now().Add(-30 * time.Minute)},
				{ID: 3, OperatorName: "admin", Action: "上架新规格套餐", ResourceType: "Plan", ResourceID: "4", ClientIP: "127.0.0.1", Status: 1, Details: `{"name": "旗舰型 8C16G"}`, CreatedAt: time.Now().Add(-3 * time.Hour)},
				{ID: 4, OperatorName: "ops_zhang", Action: "修改安全组规则", ResourceType: "Firewall", ResourceID: "1", ClientIP: "127.0.0.1", Status: 1, Details: `{"rule": "ACCEPT TCP 80/443"}`, CreatedAt: time.Now().Add(-8 * time.Hour)},
			},
		})
		return
	}

	var logs []model.AuditLog
	if repository.DB != nil {
		repository.DB.Order("id desc").Limit(100).Find(&logs)
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": logs})
}

// PVETasks 获取物理宿主机异步作业执行日志
func (ctrl *LogController) PVETasks(c *gin.Context) {
	appMode := ctrl.driverFactory.GetAppMode()

	if appMode == "mock" {
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": []model.TaskLog{
				{ID: 1, TaskUPID: "UPID:pve:00001A2B:0034CD5E:64B12345:qmstart:100:root@pam:", NodeName: "pve", Type: "qmstart", Status: "ok", User: "root@pam", LogOutput: "Task starting...\nVirtual machine 100 started successfully.", StartTime: time.Now().Add(-15 * time.Minute)},
				{ID: 2, TaskUPID: "UPID:pve:00001A2C:0034CD60:64B12350:qmresize:100:root@pam:", NodeName: "pve", Type: "qmresize", Status: "ok", User: "root@pam", LogOutput: "Resizing scsi0 disk image...\nDisk enlarged to 80G.", StartTime: time.Now().Add(-5 * time.Hour)},
				{ID: 3, TaskUPID: "UPID:pve:00001A2D:0034CD62:64B12355:qmsnapshot:100:root@pam:", NodeName: "pve", Type: "qmsnapshot", Status: "ok", User: "root@pam", LogOutput: "Saving VM RAM state...\nSnapshot pre_upgrade complete.", StartTime: time.Now().Add(-12 * time.Hour)},
			},
		})
		return
	}

	var logs []model.TaskLog
	if repository.DB != nil {
		repository.DB.Order("id desc").Limit(100).Find(&logs)
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": logs})
}
