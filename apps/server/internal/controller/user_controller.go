package controller

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"idc_console/internal/driver"
	"idc_console/internal/model"
	"idc_console/internal/repository"
)

type UserController struct {
	driverFactory *driver.DriverFactory
}

func NewUserController(df *driver.DriverFactory) *UserController {
	return &UserController{driverFactory: df}
}

// ListUsers 获取用户/管理员列表
func (ctrl *UserController) ListUsers(c *gin.Context) {
	appMode := ctrl.driverFactory.GetAppMode()

	if appMode == "mock" {
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": []model.User{
				{
					ID: 1, UUID: "user-admin", Username: "admin", RealName: "[MOCK-沙箱] 系统超级管理员",
					Email: "admin@idc-console.dev", Phone: "13800000000", Role: "super_admin",
					CompanyName: "IDC 云基础设施运营部", Balance: 99999.00, CreditLimit: 50000.00, Status: 1,
					CreatedAt: time.Now().Add(-30 * 24 * time.Hour),
				},
				{
					ID: 2, UUID: "user-operator", Username: "ops_zhang", RealName: "[MOCK-沙箱] 运维主管-张伟",
					Email: "zhangw@idc-console.dev", Phone: "13911112222", Role: "operator",
					CompanyName: "华东网络运维中心", Balance: 5000.00, CreditLimit: 10000.00, Status: 1,
					CreatedAt: time.Now().Add(-15 * 24 * time.Hour),
				},
				{
					ID: 3, UUID: "user-audit", Username: "auditor_li", RealName: "[MOCK-沙箱] 安全合规审计-李敏",
					Email: "limin@idc-console.dev", Phone: "13733334444", Role: "auditor",
					CompanyName: "第三方安全风控组", Balance: 0.00, CreditLimit: 0.00, Status: 1,
					CreatedAt: time.Now().Add(-5 * 24 * time.Hour),
				},
			},
		})
		return
	}

	var users []model.User
	if repository.DB != nil {
		repository.DB.Order("id asc").Find(&users)
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": users})
}

type CreateUserReq struct {
	Username    string  `json:"username" binding:"required"`
	Password    string  `json:"password" binding:"required"`
	RealName    string  `json:"real_name"`
	Email       string  `json:"email"`
	Phone       string  `json:"phone"`
	Role        string  `json:"role"`
	CompanyName string  `json:"company_name"`
	Balance     float64 `json:"balance"`
	CreditLimit float64 `json:"credit_limit"`
}

func (ctrl *UserController) CreateUser(c *gin.Context) {
	var req CreateUserReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	hash, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	user := model.User{
		UUID:         uuid.New().String(),
		Username:     req.Username,
		PasswordHash: string(hash),
		RealName:     req.RealName,
		Email:        req.Email,
		Phone:        req.Phone,
		Role:         req.Role,
		CompanyName:  req.CompanyName,
		Balance:      req.Balance,
		CreditLimit:  req.CreditLimit,
		Status:       1,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if repository.DB != nil {
		repository.DB.Create(&user)
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "管理员/用户已成功录入", "data": user})
}

func (ctrl *UserController) DeleteUser(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if id == 1 {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "内置超级管理员账号禁止删除"})
		return
	}
	if repository.DB != nil {
		repository.DB.Delete(&model.User{}, id)
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "用户删除成功"})
}
