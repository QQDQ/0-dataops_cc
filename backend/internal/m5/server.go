package m5

import (
	"fmt"
	"net"

	"github.com/emqx/dataops-backend/internal/m5/logic"
	"github.com/emqx/dataops-backend/pkg/config"
	"github.com/emqx/dataops-backend/pkg/logger"
	"google.golang.org/grpc"
)

type Server struct {
	config     *config.Config
	grpcServer *grpc.Server
	logic      *logic.Service
}

func NewServer(cfg *config.Config) *Server {
	logicService := logic.NewService(cfg)
	grpcServer := grpc.NewServer()
	// m5pb.RegisterM5ServiceServer(grpcServer, logicService)
	return &Server{
		config:     cfg,
		grpcServer: grpcServer,
		logic:      logicService,
	}
}

func (s *Server) Start() error {
	lis, err := net.Listen("tcp", ":8005")
	if err != nil {
		return err
	}
	logger.Infof("M5 Service listening on :8005")
	return s.grpcServer.Serve(lis)
}

