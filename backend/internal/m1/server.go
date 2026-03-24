package m1

import (
	"fmt"
	"net"
	"time"

	"github.com/emqx/dataops-backend/internal/m1/dal"
	"github.com/emqx/dataops-backend/internal/m1/datalayers"
	"github.com/emqx/dataops-backend/internal/m1/ingestion"
	"github.com/emqx/dataops-backend/internal/m1/logic"
	"github.com/emqx/dataops-backend/internal/m1/runtime"
	"github.com/emqx/dataops-backend/pkg/config"
	"github.com/emqx/dataops-backend/pkg/logger"
	"google.golang.org/grpc"
)

// Server M1 服务服务器
type Server struct {
	config     *config.Config
	grpcServer *grpc.Server
	logic      *logic.Service
	engine     *ingestion.Engine
	cache      *runtime.LatestValueCache
}

// NewServer 创建新的 M1 服务器
func NewServer(cfg *config.Config) *Server {
	// 初始化数据库连接
	if err := dal.Init(cfg); err != nil {
		logger.Errorf("Failed to initialize database: %v", err)
		// 数据库连接失败，服务无法启动
		panic(fmt.Sprintf("Failed to initialize database: %v", err))
	}

	// 初始化 Datalayers 客户端（建库建表）
	datalayersClient, err := initDatalayers(cfg)
	if err != nil {
		logger.Errorf("Failed to initialize Datalayers: %v", err)
		// 注意：这里不返回错误，允许服务启动，但后续数据写入会失败
		// 可以根据业务需求决定是否阻止服务启动
	}

	// v2.0：创建最新值缓存（传入 Datalayers 客户端用于启动加载）
	cache := runtime.NewLatestValueCache(datalayersClient)

	// v2.0：从 Datalayers 加载最近 1 小时的最新状态到内存
	if datalayersClient != nil {
		if err := cache.LoadFromDatalayers(); err != nil {
			logger.Warnf("Failed to load latest state from Datalayers: %v (continuing anyway)", err)
		}
	}

	// 创建 Ingestion Engine
	var engine *ingestion.Engine
	if datalayersClient != nil {
		engine, err = ingestion.NewEngine(cfg, datalayersClient, cache)
		if err != nil {
			logger.Errorf("Failed to create ingestion engine: %v", err)
		} else {
			// 启动 Ingestion Engine
			if err := engine.Start(); err != nil {
				logger.Errorf("Failed to start ingestion engine: %v", err)
			} else {
				logger.Info("Ingestion Engine started successfully")
			}
		}
	}

	// 初始化业务逻辑层
	logicService := logic.NewService(cfg, engine, cache)

	// 创建 gRPC 服务器
	grpcServer := grpc.NewServer()

	// 注册服务（需要生成 proto 代码后）
	// m1pb.RegisterM1ServiceServer(grpcServer, logicService)

	return &Server{
		config:     cfg,
		grpcServer: grpcServer,
		logic:      logicService,
		engine:     engine,
		cache:      cache,
	}
}

// initDatalayers 初始化 Datalayers 数据库和表
func initDatalayers(cfg *config.Config) (*datalayers.Client, error) {
	datalayersCfg := cfg.Datalayers
	if datalayersCfg.Host == "" || datalayersCfg.Database == "" || datalayersCfg.Table == "" {
		return nil, fmt.Errorf("datalayers config is incomplete: host=%s, database=%s, table=%s",
			datalayersCfg.Host, datalayersCfg.Database, datalayersCfg.Table)
	}

	client, err := datalayers.NewClient(&datalayersCfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create datalayers client: %w", err)
	}

	logger.Infof("Datalayers initialized successfully: database=%s, table=%s", datalayersCfg.Database, datalayersCfg.Table)
	return client, nil
}

// Start 启动服务器
func (s *Server) Start() error {
	// 启动缓存孤儿清理定时任务（5 分钟），清理命名空间已不存在的缓存条目
	if s.logic != nil {
		s.logic.StartCacheCleanupTicker(5 * time.Minute)
	}

	// 启动内部 HTTP 服务器（供 Gateway 调用）
	if err := s.StartHTTPServer(); err != nil {
		logger.Errorf("Failed to start internal HTTP server: %v", err)
		// 不阻止服务启动
	}

	port := s.config.Server.Port
	if port == 0 {
		port = 8001 // 默认端口
	}
	addr := fmt.Sprintf("%s:%d", s.config.Server.Host, port)

	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("failed to listen: %w", err)
	}

	logger.Infof("M1 Service listening on %s", addr)

	if err := s.grpcServer.Serve(lis); err != nil {
		return fmt.Errorf("failed to serve: %w", err)
	}

	return nil
}

// Stop 停止服务器
func (s *Server) Stop() {
	// 停止 Ingestion Engine
	if s.engine != nil {
		s.engine.Stop()
	}

	// 停止 gRPC 服务器
	if s.grpcServer != nil {
		s.grpcServer.GracefulStop()
	}

	// 关闭数据库连接
	dal.Close()
}

// GetEngine 获取 Ingestion Engine（供外部访问）
func (s *Server) GetEngine() *ingestion.Engine {
	return s.engine
}

// GetCache 获取最新值缓存（供外部访问）
func (s *Server) GetCache() *runtime.LatestValueCache {
	return s.cache
}

