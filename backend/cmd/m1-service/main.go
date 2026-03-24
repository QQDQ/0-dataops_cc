package main

import (
	"fmt"
	"os"

	"github.com/emqx/dataops-backend/internal/m1"
	"github.com/emqx/dataops-backend/pkg/config"
	"github.com/emqx/dataops-backend/pkg/encrypt"
	"github.com/emqx/dataops-backend/pkg/logger"
	"github.com/spf13/cobra"
)

var (
	configFile string
	version    = "dev"
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "m1-service",
		Short: "M1 Service - Industrial Data Modeling",
		RunE: func(cmd *cobra.Command, args []string) error {
			return run()
		},
	}

	rootCmd.Flags().StringVarP(&configFile, "config", "c", "etc/m1-service.yaml", "config file path")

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

	// 初始化加密模块
	if err := encrypt.InitEncryption(cfg); err != nil {
		return fmt.Errorf("failed to initialize encryption: %w", err)
	}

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

	logger.Infof("Starting M1 Service v%s", version)

	// 启动服务
	server := m1.NewServer(cfg)
	if err := server.Start(); err != nil {
		return fmt.Errorf("failed to start server: %w", err)
	}

	return nil
}

