package handler

import (
	"time"

	"github.com/emqx/dataops-backend/internal/gateway/dal"
	"github.com/emqx/dataops-backend/internal/gateway/model"
	"github.com/emqx/dataops-backend/pkg/httpresponse"
	"github.com/emqx/dataops-backend/pkg/jwt"
	"github.com/emqx/dataops-backend/pkg/logger"
	"github.com/emqx/dataops-backend/pkg/password"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// AuthHandler 认证处理器
type AuthHandler struct{}

// NewAuthHandler 创建认证处理器
func NewAuthHandler() *AuthHandler {
	return &AuthHandler{}
}

// LoginRequest 登录请求
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// LoginResponse 登录响应
type LoginResponse struct {
	Token     string    `json:"token"`
	User      UserInfo  `json:"user"`
	ExpiresIn int64     `json:"expiresIn"` // 秒
}

// UserInfo 用户信息
type UserInfo struct {
	ID       string   `json:"id"`
	Username string   `json:"username"`
	Email    string   `json:"email,omitempty"`
	Roles    []string `json:"roles"`
}

// Login 用户登录
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpresponse.Fail(c, httpresponse.CodeInvalidParams, err.Error())
		return
	}

	db := dal.DB()

	// 查询用户
	var user model.User
	if err := db.Where("username = ? AND enabled = ?", req.Username, true).First(&user).Error; err != nil {
		logger.Warnf("Login failed: user not found or disabled: %s", req.Username)
		httpresponse.Fail(c, httpresponse.CodeUnauthorized, "Invalid username or password")
		return
	}

	// 验证密码
	if !password.CheckPassword(req.Password, user.Password) {
		logger.Warnf("Login failed: invalid password for user: %s", req.Username)
		httpresponse.Fail(c, httpresponse.CodeUnauthorized, "Invalid username or password")
		return
	}

	// 生成 token
	token, err := jwt.GenerateToken(user.ID, user.Username, user.Role)
	if err != nil {
		logger.Errorf("Failed to generate token: %v", err)
		httpresponse.Fail(c, httpresponse.CodeInternalError, "Failed to generate token")
		return
	}

	// 更新最后登录时间和 IP
	now := time.Now()
	user.LastLoginAt = &now
	user.LastLoginIP = c.ClientIP()
	db.Save(&user)

	// 构建响应
	roles := []string{user.Role}
	if user.Role == "admin" {
		roles = append(roles, "user")
	}

	response := LoginResponse{
		Token: token,
		User: UserInfo{
			ID:       user.ID,
			Username: user.Username,
			Email:    user.Email,
			Roles:    roles,
		},
		ExpiresIn: 24 * 3600, // 24小时，单位：秒
	}

	httpresponse.Succeed(c, response)
}

// Logout 用户登出
func (h *AuthHandler) Logout(c *gin.Context) {
	// 当前实现中，JWT token 是无状态的，登出操作主要是客户端删除 token
	// 如果需要服务端撤销 token，可以实现 token 黑名单机制
	httpresponse.Succeed(c, nil)
}

// GetCurrentUser 获取当前用户信息
func (h *AuthHandler) GetCurrentUser(c *gin.Context) {
	// 从 context 中获取用户信息（由认证中间件设置）
	userID, exists := c.Get("user_id")
	if !exists {
		httpresponse.Fail(c, httpresponse.CodeUnauthorized, "User not authenticated")
		return
	}

	db := dal.DB()

	var user model.User
	if err := db.Where("id = ?", userID).First(&user).Error; err != nil {
		httpresponse.Fail(c, httpresponse.CodeNotFound, "User not found")
		return
	}

	roles := []string{user.Role}
	if user.Role == "admin" {
		roles = append(roles, "user")
	}

	userInfo := UserInfo{
		ID:       user.ID,
		Username: user.Username,
		Email:    user.Email,
		Roles:    roles,
	}

		httpresponse.Succeed(c, userInfo)
}

// ChangePasswordRequest 修改密码请求
type ChangePasswordRequest struct {
	OldPassword string `json:"oldPassword" binding:"required"`
	NewPassword string `json:"newPassword" binding:"required,min=6"`
}

// ChangePassword 修改密码
func (h *AuthHandler) ChangePassword(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		httpresponse.Fail(c, httpresponse.CodeUnauthorized, "User not authenticated")
		return
	}

	var req ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpresponse.Fail(c, httpresponse.CodeInvalidParams, err.Error())
		return
	}

	db := dal.DB()

	var user model.User
	if err := db.Where("id = ?", userID).First(&user).Error; err != nil {
		httpresponse.Fail(c, httpresponse.CodeNotFound, "User not found")
		return
	}

	// 验证旧密码
	if !password.CheckPassword(req.OldPassword, user.Password) {
		httpresponse.Fail(c, httpresponse.CodeInvalidParams, "Invalid old password")
		return
	}

	// 加密新密码
	hashedPassword, err := password.HashPassword(req.NewPassword)
	if err != nil {
		logger.Errorf("Failed to hash password: %v", err)
		httpresponse.Fail(c, httpresponse.CodeInternalError, "Failed to hash password")
		return
	}

	// 更新密码
	user.Password = hashedPassword
	if err := db.Save(&user).Error; err != nil {
		logger.Errorf("Failed to update password: %v", err)
		httpresponse.Fail(c, httpresponse.CodeInternalError, "Failed to update password")
		return
	}

	httpresponse.Succeed(c, nil)
}

// RefreshTokenRequest 刷新 token 请求（可选，当前实现中 token 刷新逻辑可以简化）
type RefreshTokenRequest struct {
	Token string `json:"token"`
}

// RefreshToken 刷新 token
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	// 从 context 中获取用户信息
	userID, exists := c.Get("user_id")
	if !exists {
		username, _ := c.Get("username")
		role, _ := c.Get("user_role")
		if username == nil || role == nil {
			httpresponse.Fail(c, httpresponse.CodeUnauthorized, "User not authenticated")
			return
		}
		// 如果没有 userID，使用 username 作为 ID
		userID = username.(string)
		roleStr := role.(string)
		token, err := jwt.GenerateToken(userID.(string), username.(string), roleStr)
		if err != nil {
			httpresponse.Fail(c, httpresponse.CodeInternalError, "Failed to generate token")
			return
		}
		httpresponse.Succeed(c, gin.H{
			"token":     token,
			"expiresIn": 24 * 3600,
		})
		return
	}

	db := dal.DB()

	var user model.User
	if err := db.Where("id = ?", userID).First(&user).Error; err != nil {
		httpresponse.Fail(c, httpresponse.CodeNotFound, "User not found")
		return
	}

	// 生成新 token
	token, err := jwt.GenerateToken(user.ID, user.Username, user.Role)
	if err != nil {
		logger.Errorf("Failed to generate token: %v", err)
		httpresponse.Fail(c, httpresponse.CodeInternalError, "Failed to generate token")
		return
	}

	httpresponse.Succeed(c, gin.H{
		"token":     token,
		"expiresIn": 24 * 3600,
	})
}

// InitDefaultUser 初始化默认管理员用户（用于首次启动）
func InitDefaultUser() error {
	db := dal.DB()

	// 检查是否已存在用户
	var count int64
	db.Model(&model.User{}).Count(&count)
	if count > 0 {
		return nil // 已有用户，不需要初始化
	}

	// 创建默认管理员用户
	hashedPassword, err := password.HashPassword("admin123")
	if err != nil {
		return err
	}

	defaultUser := model.User{
		ID:       uuid.New().String(),
		Username: "admin",
		Password: hashedPassword,
		Role:     "admin",
		Enabled:  true,
	}

	if err := db.Create(&defaultUser).Error; err != nil {
		return err
	}

	logger.Info("Default admin user created: admin/admin123")
	return nil
}

