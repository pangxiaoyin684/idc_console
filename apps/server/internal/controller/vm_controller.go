package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"idc_console/internal/service"
)

type VMController struct {
	vmService *service.VMService
}

func NewVMController(vmService *service.VMService) *VMController {
	return &VMController{vmService: vmService}
}

func (ctrl *VMController) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	keyword := c.Query("keyword")
	status := c.Query("status")

	vms, total, err := ctrl.vmService.ListVMs(c.Request.Context(), page, pageSize, keyword, status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"list":      vms,
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		},
	})
}

func (ctrl *VMController) GetDetails(c *gin.Context) {
	vmid, err := strconv.Atoi(c.Param("vmid"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的 VMID"})
		return
	}

	vm, err := ctrl.vmService.GetVMDetails(c.Request.Context(), vmid)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "data": vm})
}

func (ctrl *VMController) Create(c *gin.Context) {
	var req service.CreateVMRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数格式错误: " + err.Error()})
		return
	}

	vm, err := ctrl.vmService.CreateVM(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "虚拟机开通指令已成功下发", "data": vm})
}

type UpdateHardwareReq struct {
	Cores    int `json:"cores"`
	Sockets  int `json:"sockets"`
	MemoryMB int `json:"memory_mb"`
}

func (ctrl *VMController) UpdateHardware(c *gin.Context) {
	vmid, _ := strconv.Atoi(c.Param("vmid"))
	var req UpdateHardwareReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	err := ctrl.vmService.UpdateHardware(c.Request.Context(), vmid, req.Cores, req.Sockets, req.MemoryMB)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "硬件规格已成功热调整！"})
}

type ResizeDiskReq struct {
	DiskName string `json:"disk_name"`
	AddGB    int    `json:"add_gb"`
}

func (ctrl *VMController) ResizeDisk(c *gin.Context) {
	vmid, _ := strconv.Atoi(c.Param("vmid"))
	var req ResizeDiskReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	err := ctrl.vmService.ResizeDisk(c.Request.Context(), vmid, req.DiskName, req.AddGB)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "磁盘容量扩容成功！"})
}

type AttachDiskReq struct {
	DiskName    string `json:"disk_name"`
	SizeGB      int    `json:"size_gb"`
	StoragePool string `json:"storage_pool"`
}

func (ctrl *VMController) AttachDisk(c *gin.Context) {
	vmid, _ := strconv.Atoi(c.Param("vmid"))
	var req AttachDiskReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	err := ctrl.vmService.AttachDisk(c.Request.Context(), vmid, req.DiskName, req.SizeGB, req.StoragePool)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "新数据盘挂载成功！"})
}

type ResetPasswordReq struct {
	NewPassword string `json:"new_password" binding:"required"`
}

func (ctrl *VMController) ResetPassword(c *gin.Context) {
	vmid, _ := strconv.Atoi(c.Param("vmid"))
	var req ResetPasswordReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	err := ctrl.vmService.ResetPassword(c.Request.Context(), vmid, req.NewPassword)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "Root 密码已成功重置"})
}

type ControlReq struct {
	Action string `json:"action" binding:"required"`
}

func (ctrl *VMController) Control(c *gin.Context) {
	vmid, err := strconv.Atoi(c.Param("vmid"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的 VMID"})
		return
	}

	var req ControlReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "动作参数缺失"})
		return
	}

	if err := ctrl.vmService.ControlVM(c.Request.Context(), vmid, req.Action); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "指令下发成功"})
}

func (ctrl *VMController) MoveToRecycle(c *gin.Context) {
	vmid, _ := strconv.Atoi(c.Param("vmid"))
	_ = ctrl.vmService.MoveToRecycle(c.Request.Context(), vmid)
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "实例已移入回收站"})
}

func (ctrl *VMController) ListRecycle(c *gin.Context) {
	vms, _ := ctrl.vmService.ListRecycleVMs(c.Request.Context())
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": vms})
}

func (ctrl *VMController) RestoreRecycle(c *gin.Context) {
	vmid, _ := strconv.Atoi(c.Param("vmid"))
	_ = ctrl.vmService.RestoreFromRecycle(c.Request.Context(), vmid)
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "实例已成功还原"})
}

func (ctrl *VMController) DestroyPermanently(c *gin.Context) {
	vmid, _ := strconv.Atoi(c.Param("vmid"))
	_ = ctrl.vmService.DestroyPermanently(c.Request.Context(), vmid)
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "实例已彻底粉碎销毁"})
}

func (ctrl *VMController) ListSnapshots(c *gin.Context) {
	vmid, _ := strconv.Atoi(c.Param("vmid"))
	list, _ := ctrl.vmService.ListSnapshots(c.Request.Context(), vmid)
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": list})
}

type SnapshotReq struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	IncludeRAM  bool   `json:"include_ram"`
}

func (ctrl *VMController) CreateSnapshot(c *gin.Context) {
	vmid, _ := strconv.Atoi(c.Param("vmid"))
	var req SnapshotReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "快照名称必填"})
		return
	}
	_ = ctrl.vmService.CreateSnapshot(c.Request.Context(), vmid, req.Name, req.Description, req.IncludeRAM)
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "快照已成功创建"})
}

func (ctrl *VMController) DeleteSnapshot(c *gin.Context) {
	vmid, _ := strconv.Atoi(c.Param("vmid"))
	name := c.Param("name")
	_ = ctrl.vmService.DeleteSnapshot(c.Request.Context(), vmid, name)
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "快照删除成功"})
}

func (ctrl *VMController) Metrics(c *gin.Context) {
	vmid, _ := strconv.Atoi(c.Param("vmid"))
	timeRange := c.DefaultQuery("time_range", "hour")
	pts, _ := ctrl.vmService.GetRrdMetrics(c.Request.Context(), vmid, timeRange)
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": pts})
}

func (ctrl *VMController) VncTicket(c *gin.Context) {
	vmid, _ := strconv.Atoi(c.Param("vmid"))
	ticket, err := ctrl.vmService.GetVncTicket(c.Request.Context(), vmid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": ticket})
}
