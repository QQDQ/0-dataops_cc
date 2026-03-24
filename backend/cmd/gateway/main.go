package main

import (
	"fmt"
	"os"
	"time"

	"github.com/emqx/dataops-backend/internal/gateway"
	gatewayDal "github.com/emqx/dataops-backend/internal/gateway/dal"
	gatewayHandler "github.com/emqx/dataops-backend/internal/gateway/handler"
	"github.com/emqx/dataops-backend/pkg/config"
	"github.com/emqx/dataops-backend/pkg/encrypt"
	"github.com/emqx/dataops-backend/pkg/jwt"
	"github.com/emqx/dataops-backend/pkg/logger"
	"github.com/spf13/cobra"
)

var (
	configFile string
	version    = "dev"
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "gateway",
		Short: "API Gateway Service",
		RunE: func(cmd *cobra.Command, args []string) error {
			return run()
		},
	}

	rootCmd.Flags().StringVarP(&configFile, "config", "c", "etc/gateway.yaml", "config file path")

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	// 加载配置
	if err := config.Load(configFile); err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	cfg := config.Get()

	// 初始化日志
	if err := logger.Initialize(logger.Options{
		Level:      cfg.Log.Level,
		Output:     cfg.Log.Output,
		File:       cfg.Log.File,
		MaxSize:    cfg.Log.MaxSize,
		MaxBackups: cfg.Log.MaxBackups,
		MaxAge:     cfg.Log.MaxAge,
		Compress:   cfg.Log.Compress,
	}); err != nil {
		return fmt.Errorf("failed to initialize logger: %w", err)
	}

	// 初始化数据库
	if err := gatewayDal.Init(cfg); err != nil {
		return fmt.Errorf("failed to initialize database: %w", err)
	}
	defer gatewayDal.Close()

	// 初始化加密模块
	if err := encrypt.InitEncryption(cfg); err != nil {
		return fmt.Errorf("failed to initialize encryption: %w", err)
	}

	// 初始化 JWT
	expiration, err := time.ParseDuration(cfg.JWT.Expiration)
	if err != nil {
		// 默认 24 小时
		expiration = 24 * time.Hour
		logger.Warnf("Invalid JWT expiration format, using default 24h")
	}
	jwt.Initialize(jwt.Config{
		Secret:     cfg.JWT.Secret,
		Expiration: expiration,
	})

	// 初始化默认用户
	if err := gatewayHandler.InitDefaultUser(); err != nil {
		logger.Warnf("Failed to initialize default user: %v", err)
	}

	logger.Infof("Starting API Gateway v%s", version)

	// 启动服务
	server := gateway.NewServer(cfg)
	if err := server.Start(); err != nil {
		return fmt.Errorf("failed to start server: %w", err)
	}

	return nil
}

