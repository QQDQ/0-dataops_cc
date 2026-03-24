package m3

import (
	"fmt"
	"net"

	"github.com/emqx/dataops-backend/internal/m3/logic"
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
	// m3pb.RegisterM3ServiceServer(grpcServer, logicService)
	return &Server{
		config:     cfg,
		grpcServer: grpcServer,
		logic:      logicService,
	}
}

func (s *Server) Start() error {
	lis, err := net.Listen("tcp", ":8003")
	if err != nil {
		return err
	}
	logger.Infof("M3 Service listening on :8003")
	return s.grpcServer.Serve(lis)
}

