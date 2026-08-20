package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"idc_console/internal/config"
	"idc_console/internal/middleware"
)

type AuthController struct {
	cfg *config.Config
}

func NewAuthController(cfg *config.Config) *AuthController {
	return &AuthController{cfg: cfg}
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (ctrl *AuthController) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请输入账号和密码"})
		return
	}

	// 演示环境或默认管理员直接通过
	if (req.Username == "admin" && (req.Password == "Admin@123456" || req.Password == "admin")) || ctrl.cfg.AppMode == "mock" {
		token, err := middleware.GenerateToken(1, req.Username, "super_admin", ctrl.cfg)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "生成 Token 失败"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"message": "登录成功",
			"data": gin.H{
				"token": token,
				"user": gin.H{
					"id": 1,
					"username": req.Username,
					"real_name": "系统管理员",
					"role": "super_admin",
					"avatar": "https://api.dicebear.com/7.x/bottts/svg?seed=admin",
				},
			},
		})
		return
	}

	c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "账号或密码错误"})
}

func (ctrl *AuthController) GetUserInfo(c *gin.Context) {
	username, _ := c.Get("username")
	role, _ := c.Get("role")

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"id": 1,
			"username": username,
			"real_name": "管理员",
			"role": role,
			"permissions": []string{"*"},
		},
	})
}
