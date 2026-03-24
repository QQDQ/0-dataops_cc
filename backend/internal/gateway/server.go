package gateway

import (
	"fmt"
	"net/http"

	"github.com/emqx/dataops-backend/internal/gateway/middleware"
	"github.com/emqx/dataops-backend/internal/gateway/router"
	"github.com/emqx/dataops-backend/pkg/config"
	"github.com/emqx/dataops-backend/pkg/logger"
	"github.com/gin-gonic/gin"
)

// Server Gateway 服务器
type Server struct {
	config *config.Config
	engine *gin.Engine
}

// NewServer 创建新的 Gateway 服务器
func NewServer(cfg *config.Config) *Server {
	if cfg.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	engine := gin.New()
	engine.Use(gin.Recovery())
	engine.Use(middleware.Logger())
	engine.Use(middleware.CORS())

	server := &Server{
		config: cfg,
		engine: engine,
	}

	// 设置路由
	router.SetupRoutes(engine, cfg)

	return server
}

// Start 启动服务器（实例方法）
func (s *Server) Start() error {
	port := s.config.Server.Port
	addr := fmt.Sprintf("%s:%d", s.config.Server.Host, port)

	logger.Infof("API Gateway listening on %s", addr)

	httpServer := &http.Server{
		Addr:    addr,
		Handler: s.engine,
	}

	return httpServer.ListenAndServe()
}

