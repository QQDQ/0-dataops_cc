package main

import (
	"fmt"
	"os"

	"github.com/emqx/dataops-backend/internal/m4"
	"github.com/emqx/dataops-backend/pkg/config"
	"github.com/emqx/dataops-backend/pkg/logger"
	"github.com/spf13/cobra"
)

var configFile string

func main() {
	rootCmd := &cobra.Command{
		Use:   "m4-service",
		Short: "M4 Service - Workflow Engine",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := config.Load(configFile); err != nil {
				return err
			}
			if err := logger.Initialize(logger.Options{Level: "info", Output: "console"}); err != nil {
				return err
			}
			server := m4.NewServer(config.Get())
			return server.Start()
		},
	}
	rootCmd.Flags().StringVarP(&configFile, "config", "c", "etc/m4-service.yaml", "config file")
	rootCmd.Execute()
}

