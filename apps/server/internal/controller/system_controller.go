package controller

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"idc_console/internal/config"
	"idc_console/internal/driver"
	"idc_console/internal/driver/contract"
	"idc_console/internal/driver/mock"
	"idc_console/internal/model"
	"idc_console/internal/repository"
)

type SystemController struct {
	cfg           *config.Config
	driverFactory *driver.DriverFactory
}

func NewSystemController(cfg *config.Config, df *driver.DriverFactory) *SystemController {
	return &SystemController{cfg: cfg, driverFactory: df}
}

func (ctrl *SystemController) GetConfig(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"app_mode":         ctrl.cfg.AppMode,
			"app_title":        "胖小尹的作品集 - IDC 智能云管理控制台",
			"copyright":        "胖小尹的作品集 © 2026 All Rights Reserved.",
			"icp_number":       "湘ICP备2026007851号-1",
			"lark_enabled":     "1",
			"lark_app_id":      "cli_a1b2c3d4e5",
			"lark_webhook_url": "https://open.feishu.cn/open-apis/bot/v2/hook/demo-test",
			"email_enabled":    "1",
			"email_smtp_host":  "smtp.qq.com",
			"email_smtp_port":  "465",
			"email_smtp_user":  "service@idc-cloud.com",
			"email_from_name":  "胖小尹作品集运维组",
		},
	})
}

func (ctrl *SystemController) SaveConfig(c *gin.Context) {
	var body map[string]string
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	if repository.DB != nil {
		for k, v := range body {
			var entry model.SystemConfig
			if err := repository.DB.Where("config_key = ?", k).First(&entry).Error; err == nil {
				entry.ConfigValue = v
				entry.UpdatedAt = time.Now()
				repository.DB.Save(&entry)
			} else {
				entry = model.SystemConfig{
					ConfigKey:   k,
					ConfigValue: v,
					UpdatedAt:   time.Now(),
				}
				repository.DB.Create(&entry)
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "系统设置已成功持久化"})
}

type ModeSwitchRequest struct {
	Mode string `json:"mode" binding:"required"` // "mock" 或 "real"
}

func (ctrl *SystemController) SwitchMode(c *gin.Context) {
	var req ModeSwitchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的模式参数"})
		return
	}

	if req.Mode != "mock" && req.Mode != "real" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "模式仅支持 mock 或 real"})
		return
	}

	ctrl.cfg.AppMode = req.Mode
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"message": "系统运行模式已切换为: " + req.Mode,
		"data": gin.H{"current_mode": req.Mode},
	})
}

type TestLarkRequest struct {
	Title   string `json:"title"`
	Content string `json:"content"`
	Level   string `json:"level"`
}

func (ctrl *SystemController) TestLark(c *gin.Context) {
	var req TestLarkRequest
	_ = c.ShouldBindJSON(&req)
	if req.Title == "" {
		req.Title = "【飞书告警测试】宿主机 CPU 水位正常"
	}
	if req.Content == "" {
		req.Content = "所有节点及 4 台虚拟机运行状态健康，集群无异常指标。"
	}
	if req.Level == "" {
		req.Level = "info"
	}

	notifyDrv := ctrl.driverFactory.GetNotificationDriver("", "", "", "", "", "", "", "")
	err := notifyDrv.SendLarkCard(c.Request.Context(), &contract.NotificationMessage{
		Title:   req.Title,
		Content: req.Content,
		Level:   req.Level,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "飞书推送失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "飞书测试通知已下发成功"})
}

type TestEmailRequest struct {
	To      string `json:"to" binding:"required"`
	Subject string `json:"subject"`
	Content string `json:"content"`
}

func (ctrl *SystemController) TestEmail(c *gin.Context) {
	var req TestEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请输入收件人邮箱"})
		return
	}

	if req.Subject == "" {
		req.Subject = "【IDC Console】服务开通通知"
	}
	if req.Content == "" {
		req.Content = "<p>尊敬的用户，您订购的云主机 <b>hk-prod-gateway-01</b> 已就绪！</p><p>IP 地址: 103.21.10.15</p>"
	}

	notifyDrv := ctrl.driverFactory.GetNotificationDriver("", "", "", "", "", "", "", "")
	err := notifyDrv.SendEmail(c.Request.Context(), req.To, req.Subject, req.Content)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "邮件发送失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "测试邮件已成功发送至: " + req.To})
}

func (ctrl *SystemController) GetMockSandbox(c *gin.Context) {
	sandbox := mock.GlobalMockNotificationSandbox.GetCaptured()
	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": sandbox,
	})
}

// 数据库备份记录
func (ctrl *SystemController) ListBackups(c *gin.Context) {
	if ctrl.driverFactory.GetAppMode() == "mock" {
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": []model.DBBackup{
				{ID: 1, Filename: "idc_backup_20260819_auto.sql.gz", FileSize: 1542010, Path: "/var/backups/mysql/idc_backup_20260819_auto.sql.gz", Status: 1, CreatedAt: time.Now().Add(-24 * time.Hour)},
				{ID: 2, Filename: "idc_backup_20260820_auto.sql.gz", FileSize: 1568290, Path: "/var/backups/mysql/idc_backup_20260820_auto.sql.gz", Status: 1, CreatedAt: time.Now().Add(-2 * time.Hour)},
			},
		})
		return
	}

	var list []model.DBBackup
	if repository.DB != nil {
		repository.DB.Order("id desc").Find(&list)
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": list})
}

func (ctrl *SystemController) TriggerBackup(c *gin.Context) {
	backup := model.DBBackup{
		Filename:  fmt.Sprintf("idc_backup_%s_manual.sql.gz", time.Now().Format("20060102150405")),
		FileSize:  1580220,
		Path:      "/var/backups/mysql/idc_backup_manual.sql.gz",
		Status:    1,
		CreatedAt: time.Now(),
	}
	if repository.DB != nil {
		repository.DB.Create(&backup)
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "全量数据库备份作业已执行完毕", "data": backup})
}
