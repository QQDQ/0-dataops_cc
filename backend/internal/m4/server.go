package m4

import (
	"fmt"
	"net"

	"github.com/emqx/dataops-backend/internal/m4/logic"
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
	// m4pb.RegisterM4ServiceServer(grpcServer, logicService)
	return &Server{
		config:     cfg,
		grpcServer: grpcServer,
		logic:      logicService,
	}
}

func (s *Server) Start() error {
	lis, err := net.Listen("tcp", ":8004")
	if err != nil {
		return err
	}
	logger.Infof("M4 Service listening on :8004")
	return s.grpcServer.Serve(lis)
}

