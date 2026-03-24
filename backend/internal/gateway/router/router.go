package router

import (
	"github.com/emqx/dataops-backend/internal/gateway/handler"
	"github.com/emqx/dataops-backend/internal/gateway/middleware"
	"github.com/emqx/dataops-backend/internal/gateway/proxy"
	"github.com/emqx/dataops-backend/pkg/config"
	"github.com/gin-gonic/gin"
)

// SetupRoutes 设置路由
func SetupRoutes(engine *gin.Engine, cfg *config.Config) {
	// 健康检查
	engine.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"data": gin.H{"status": "ok"}})
	})

	// API 路由组
	api := engine.Group("/api/v1")
	
	// 认证相关路由
	authHandler := handler.NewAuthHandler()
	
	// 登录和登出不需要认证 - 必须在认证中间件之前注册
	api.POST("/auth/login", authHandler.Login)
	api.POST("/auth/logout", authHandler.Logout)
	
	// 需要认证的 API 路由组
	// 注意：Gin 的 Use() 只会影响后续注册的路由，不会影响之前注册的路由
	var authenticated *gin.RouterGroup
	if !cfg.Server.DisableAuth {
		// 应用认证中间件到后续所有路由
		api.Use(middleware.Auth())
		authenticated = api
	} else {
		authenticated = api
	}
	
	// 需要认证的认证相关路由
	auth := authenticated.Group("/auth")
	{
		auth.GET("/me", authHandler.GetCurrentUser)
		auth.POST("/refresh", authHandler.RefreshToken)
		auth.POST("/change-password", authHandler.ChangePassword)
	}

	// 创建反向代理实例
	reverseProxy := proxy.NewReverseProxy(cfg)

	// 特殊处理的接口（需要在 Gateway 中实现业务逻辑）
	setupSpecialRoutes(api, cfg)

	// 动态路由：使用反向代理自动转发到后端服务
	// 注意：Gin 不允许在已有具体路径段的情况下注册通配符路由
	// 解决方案：使用 Engine 的 NoRoute 处理未匹配的路由
	engine.NoRoute(reverseProxy.Proxy)
}

// setupSpecialRoutes 设置需要特殊处理的接口
// 这些接口需要在 Gateway 中实现业务逻辑，不能直接透传
func setupSpecialRoutes(api *gin.RouterGroup, cfg *config.Config) {
	m1Handler := handler.NewM1Handler(cfg)

	// MQTT 配置管理：需要在 Gateway 中处理加密等逻辑
	mqtt := api.Group("/m1/mqtt")
	{
		mqtt.POST("/test", m1Handler.TestMqttConnection)
		mqtt.POST("/config", m1Handler.CreateMqttConfig)
		mqtt.PUT("/config/:id", m1Handler.UpdateMqttConfig)
		mqtt.GET("/config", m1Handler.GetMqttConfig)
	}

	// 数据查询（最新值）：需要调用 M1 Service 的内部接口
	data := api.Group("/m1/data")
	{
		data.GET("/latest", m1Handler.GetLatestValues)
		data.GET("/latest/:pointId", m1Handler.GetLatestValue)
	}

	// 注意：其他接口（如 assets, templates, mapping-rules 等）
	// 将通过反向代理自动转发到 M1 Service，无需在此注册
	// M3, M4, M5, M6 的所有接口也都通过反向代理自动转发
}


