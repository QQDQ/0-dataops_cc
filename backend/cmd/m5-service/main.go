package main

import (
	"fmt"
	"os"

	"github.com/emqx/dataops-backend/internal/m5"
	"github.com/emqx/dataops-backend/pkg/config"
	"github.com/emqx/dataops-backend/pkg/logger"
	"github.com/spf13/cobra"
)

var configFile string

func main() {
	rootCmd := &cobra.Command{
		Use:   "m5-service",
		Short: "M5 Service - Analytics & Visualization",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := config.Load(configFile); err != nil {
				return err
			}
			if err := logger.Initialize(logger.Options{Level: "info", Output: "console"}); err != nil {
				return err
			}
			server := m5.NewServer(config.Get())
			return server.Start()
		},
	}
	rootCmd.Flags().StringVarP(&configFile, "config", "c", "etc/m5-service.yaml", "config file")
	rootCmd.Execute()
}

