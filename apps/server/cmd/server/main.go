package main

import (
	"embed"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"idc_console/internal/config"
	"idc_console/internal/controller"
	"idc_console/internal/driver"
	"idc_console/internal/middleware"
	"idc_console/internal/repository"
	"idc_console/internal/service"
	"idc_console/internal/ws"
)

//go:embed all:dist
var staticFS embed.FS

func main() {
	cfg := config.LoadConfig()
	log.Printf("Starting IDC Console in [%s] mode on port :%s...", cfg.AppMode, cfg.Port)

	// 初始化数据库连接 (自动迁移全量表)
	_ = repository.InitDB(cfg)

	// 初始化驱动工厂与业务服务
	driverFactory := driver.NewDriverFactory(cfg)
	vmService := service.NewVMService(driverFactory)

	// 全量控制器初始化
	authCtrl := controller.NewAuthController(cfg)
	vmCtrl := controller.NewVMController(vmService)
	nodeCtrl := controller.NewNodeController(driverFactory)
	ipamCtrl := controller.NewIPAMController(driverFactory)
	isoCtrl := controller.NewISOController(driverFactory)
	secCtrl := controller.NewSecurityController(driverFactory)
	pkgCtrl := controller.NewPackageController(driverFactory)
	logCtrl := controller.NewLogController(driverFactory)
	userCtrl := controller.NewUserController(driverFactory)
	sysCtrl := controller.NewSystemController(cfg, driverFactory)

	r := gin.Default()
	r.Use(middleware.CORSMiddleware())

	// API 路由组
	api := r.Group("/api/v1")
	{
		api.POST("/auth/login", authCtrl.Login)

		// 需登录认证接口
		authRequired := api.Group("")
		authRequired.Use(middleware.JWTAuth(cfg))
		{
			authRequired.GET("/auth/user", authCtrl.GetUserInfo)

			// 1. 虚拟机生命周期 & 硬件热调 & 磁盘扩容 & 快照 & 回收站
			authRequired.GET("/vms", vmCtrl.List)
			authRequired.GET("/vms/:vmid", vmCtrl.GetDetails)
			authRequired.POST("/vms", vmCtrl.Create)
			authRequired.PUT("/vms/:vmid/hardware", vmCtrl.UpdateHardware)
			authRequired.POST("/vms/:vmid/disks/resize", vmCtrl.ResizeDisk)
			authRequired.POST("/vms/:vmid/disks", vmCtrl.AttachDisk)
			authRequired.POST("/vms/:vmid/reset-password", vmCtrl.ResetPassword)
			authRequired.POST("/vms/:vmid/control", vmCtrl.Control)
			authRequired.POST("/vms/:vmid/recycle", vmCtrl.MoveToRecycle)
			authRequired.GET("/recycle/vms", vmCtrl.ListRecycle)
			authRequired.POST("/recycle/vms/:vmid/restore", vmCtrl.RestoreRecycle)
			authRequired.DELETE("/recycle/vms/:vmid", vmCtrl.DestroyPermanently)
			authRequired.GET("/vms/:vmid/snapshots", vmCtrl.ListSnapshots)
			authRequired.POST("/vms/:vmid/snapshots", vmCtrl.CreateSnapshot)
			authRequired.DELETE("/vms/:vmid/snapshots/:name", vmCtrl.DeleteSnapshot)
			authRequired.GET("/vms/:vmid/metrics", vmCtrl.Metrics)
			authRequired.GET("/vms/:vmid/vnc", vmCtrl.VncTicket)

			// 2. 节点与机房区域
			authRequired.GET("/nodes", nodeCtrl.List)
			authRequired.GET("/nodes/:id", nodeCtrl.GetDetails)
			authRequired.POST("/nodes", nodeCtrl.Create)
			authRequired.POST("/nodes/test-connection", nodeCtrl.TestConnection)
			authRequired.GET("/areas", nodeCtrl.ListAreas)
			authRequired.POST("/areas", nodeCtrl.CreateArea)
			authRequired.DELETE("/areas/:id", nodeCtrl.DeleteArea)
			authRequired.GET("/node-groups", nodeCtrl.ListNodeGroups)
			authRequired.POST("/node-groups", nodeCtrl.CreateNodeGroup)
			authRequired.DELETE("/node-groups/:id", nodeCtrl.DeleteNodeGroup)
			authRequired.GET("/overview", nodeCtrl.Overview)

			// 3. 网络与 IPAM (支持二级详情页、批量生成、IP分组)
			authRequired.GET("/ipam/subnets", ipamCtrl.ListSubnets)
			authRequired.GET("/ipam/subnets/:id", ipamCtrl.GetSubnetDetails)
			authRequired.GET("/ipam/subnets/:id/ips", ipamCtrl.ListSubnetIPs)
			authRequired.POST("/ipam/subnets/:id/ips", ipamCtrl.AddSingleIP)
			authRequired.PUT("/ipam/ips/:id", ipamCtrl.UpdateIP)
			authRequired.POST("/ipam/subnets/:id/batch-generate", ipamCtrl.BatchGenerate)
			authRequired.POST("/ipam/subnets", ipamCtrl.CreateSubnet)
			authRequired.GET("/ipam/groups", ipamCtrl.ListGroups)
			authRequired.POST("/ipam/groups", ipamCtrl.CreateGroup)
			authRequired.DELETE("/ipam/groups/:id", ipamCtrl.DeleteGroup)
			authRequired.DELETE("/ipam/ips/:id", ipamCtrl.DeleteIP)

			// 4. ISO 与操作系统镜像库 (节点同步矩阵 & 远程拉取)
			authRequired.GET("/iso", isoCtrl.List)
			authRequired.POST("/iso", isoCtrl.Create)
			authRequired.POST("/iso/:id/download-node", isoCtrl.DownloadToNode)
			authRequired.POST("/iso/:id/toggle-status", isoCtrl.ToggleStatus)
			authRequired.DELETE("/iso/:id", isoCtrl.Delete)

			// 5. 安全组与防火墙规则
			authRequired.GET("/security-groups", secCtrl.List)
			authRequired.POST("/security-groups", secCtrl.CreateGroup)
			authRequired.GET("/security-groups/:id/rules", secCtrl.GetRules)
			authRequired.POST("/security-groups/:id/rules", secCtrl.CreateRule)
			authRequired.DELETE("/security-rules/:ruleId", secCtrl.DeleteRule)

			// 6. 套餐规格管理
			authRequired.GET("/packages", pkgCtrl.List)
			authRequired.POST("/packages", pkgCtrl.Create)
			authRequired.DELETE("/packages/:id", pkgCtrl.Delete)

			// 7. 日志与操作审计 (用户操作日志、管理员审计、PVE任务)
			authRequired.GET("/logs/user-operations", logCtrl.UserOperations)
			authRequired.GET("/logs/audit", logCtrl.AuditLogs)
			authRequired.GET("/logs/tasks", logCtrl.PVETasks)

			// 8. 用户与角色权限
			authRequired.GET("/users", userCtrl.ListUsers)
			authRequired.POST("/users", userCtrl.CreateUser)
			authRequired.DELETE("/users/:id", userCtrl.DeleteUser)

			// 9. 系统设置、生态对接、数据库备份
			authRequired.GET("/system/config", sysCtrl.GetConfig)
			authRequired.POST("/system/config", sysCtrl.SaveConfig)
			authRequired.POST("/system/test/lark", sysCtrl.TestLark)
			authRequired.POST("/system/test/email", sysCtrl.TestEmail)
			authRequired.GET("/system/backups", sysCtrl.ListBackups)
			authRequired.POST("/system/backups/trigger", sysCtrl.TriggerBackup)
		}
	}

	// WebSocket 路由 (Web VNC / SSH 终端)
	r.GET("/ws/vnc", ws.HandleVncWebSocket())

	// 嵌入式前端静态资源服务 (支持 SPA 客户端路由回退)
	sub, err := fs.Sub(staticFS, "dist")
	if err == nil {
		fileServer := http.FileServer(http.FS(sub))
		r.NoRoute(func(c *gin.Context) {
			path := c.Request.URL.Path

			// 检查请求的具体静态文件是否存在
			cleanPath := strings.TrimPrefix(path, "/")
			if cleanPath != "" {
				if f, err := sub.Open(cleanPath); err == nil {
					_ = f.Close()
					fileServer.ServeHTTP(c.Writer, c.Request)
					return
				}
			}

			// 其余所有前端页面路由 (如 /login, /dashboard 等) 回退返回 index.html
			indexFile, err := sub.Open("index.html")
			if err != nil {
				c.String(http.StatusNotFound, "404 page not found")
				return
			}
			defer indexFile.Close()

			content, err := io.ReadAll(indexFile)
			if err != nil {
				c.String(http.StatusInternalServerError, "Failed to read index.html")
				return
			}

			c.Data(http.StatusOK, "text/html; charset=utf-8", content)
		})
	}

	addr := fmt.Sprintf(":%s", cfg.Port)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Server failed to run: %v", err)
	}
}
