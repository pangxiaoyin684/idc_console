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

type ISOController struct {
	driverFactory *driver.DriverFactory
}

func NewISOController(df *driver.DriverFactory) *ISOController {
	return &ISOController{driverFactory: df}
}

// List 获取镜像列表
func (ctrl *ISOController) List(c *gin.Context) {
	appMode := ctrl.driverFactory.GetAppMode()

	if appMode == "mock" {
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": []model.OSTemplate{
				{
					ID: 1, UUID: "iso-01", OSGroupID: 1, Name: "Ubuntu 22.04 LTS (Jammy) x86_64",
					Platform: "Ubuntu", Type: "cloud_init", SourceFile: "ubuntu-22.04-server-cloudimg-amd64.img",
					SizeGB: 2.36, MinDiskGB: 20, MinMemoryMB: 1024, DefaultUser: "root", IsCloudInitReady: 1,
					SystemType: 0, Status: 1, CreatedAt: time.Now().Add(-180 * 24 * time.Hour),
					NodeSyncs: []model.ISONodeSync{
						{ID: 1, OSTemplateID: 1, NodeID: 1, Status: "ready", Progress: 100},
						{ID: 2, OSTemplateID: 1, NodeID: 2, Status: "ready", Progress: 100},
					},
				},
				{
					ID: 2, UUID: "iso-02", OSGroupID: 1, Name: "Debian 12 (Bookworm) x86_64",
					Platform: "Debian", Type: "cloud_init", SourceFile: "debian-12-genericcloud-amd64.qcow2",
					SizeGB: 2.10, MinDiskGB: 20, MinMemoryMB: 1024, DefaultUser: "root", IsCloudInitReady: 1,
					SystemType: 0, Status: 1, CreatedAt: time.Now().Add(-120 * 24 * time.Hour),
					NodeSyncs: []model.ISONodeSync{
						{ID: 3, OSTemplateID: 2, NodeID: 1, Status: "ready", Progress: 100},
						{ID: 4, OSTemplateID: 2, NodeID: 2, Status: "downloading", Progress: 68},
					},
				},
				{
					ID: 3, UUID: "iso-03", OSGroupID: 2, Name: "Windows Server 2022 Datacenter (VirtIO 驱动集成)",
					Platform: "Windows", Type: "iso", SourceFile: "zh-cn_windows_server_2022_updated_virtio.iso",
					SizeGB: 5.42, MinDiskGB: 40, MinMemoryMB: 4096, DefaultUser: "Administrator", IsCloudInitReady: 0,
					SystemType: 0, Status: 1, CreatedAt: time.Now().Add(-60 * 24 * time.Hour),
					NodeSyncs: []model.ISONodeSync{
						{ID: 5, OSTemplateID: 3, NodeID: 1, Status: "ready", Progress: 100},
						{ID: 6, OSTemplateID: 3, NodeID: 2, Status: "not_downloaded", Progress: 0},
					},
				},
			},
		})
		return
	}

	var list []model.OSTemplate
	if repository.DB != nil {
		repository.DB.Preload("OSGroup").Preload("NodeSyncs.Node").Find(&list)
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": list})
}

// DownloadToNode 向指定物理节点下发镜像下载任务
type DownloadToNodeReq struct {
	NodeID uint64 `json:"node_id" binding:"required"`
}

func (ctrl *ISOController) DownloadToNode(c *gin.Context) {
	isoID, _ := strconv.Atoi(c.Param("id"))
	var req DownloadToNodeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "目标节点 ID 必填"})
		return
	}

	if repository.DB != nil {
		var syncRecord model.ISONodeSync
		err := repository.DB.Where("os_template_id = ? AND node_id = ?", isoID, req.NodeID).First(&syncRecord).Error
		if err != nil {
			syncRecord = model.ISONodeSync{
				OSTemplateID: uint64(isoID),
				NodeID:       req.NodeID,
				Status:       "downloading",
				Progress:     15,
			}
			repository.DB.Create(&syncRecord)
		} else {
			repository.DB.Model(&syncRecord).Updates(map[string]interface{}{
				"status":   "downloading",
				"progress": 15,
				"error_msg": "",
			})
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "已成功向目标宿主机下发镜像后台拉取任务！",
	})
}

func (ctrl *ISOController) Create(c *gin.Context) {
	var item model.OSTemplate
	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	item.UUID = uuid.New().String()
	item.Status = 1
	item.CreatedAt = time.Now()
	item.UpdatedAt = time.Now()

	if repository.DB != nil {
		repository.DB.Create(&item)
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "镜像模板录入成功", "data": item})
}

func (ctrl *ISOController) ToggleStatus(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if repository.DB != nil {
		var item model.OSTemplate
		if err := repository.DB.First(&item, id).Error; err == nil {
			newStatus := int8(1)
			if item.Status == 1 {
				newStatus = 0
			}
			repository.DB.Model(&item).Update("status", newStatus)
		}
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "状态切换成功"})
}

func (ctrl *ISOController) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if repository.DB != nil {
		repository.DB.Delete(&model.OSTemplate{}, id)
		repository.DB.Where("os_template_id = ?", id).Delete(&model.ISONodeSync{})
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "镜像删除成功"})
}
