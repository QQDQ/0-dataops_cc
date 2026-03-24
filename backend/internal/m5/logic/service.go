package logic

import (
	"github.com/emqx/dataops-backend/pkg/config"
)

type Service struct {
	config *config.Config
}

func NewService(cfg *config.Config) *Service {
	return &Service{config: cfg}
}

