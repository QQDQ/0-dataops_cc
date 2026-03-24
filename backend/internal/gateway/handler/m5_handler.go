package handler

import (
	"github.com/emqx/dataops-backend/pkg/config"
	"github.com/emqx/dataops-backend/pkg/httpresponse"
	"github.com/gin-gonic/gin"
)

// M5Handler M5 服务处理器
type M5Handler struct {
	config *config.Config
}

// NewM5Handler 创建 M5 处理器
func NewM5Handler(cfg *config.Config) *M5Handler {
	return &M5Handler{config: cfg}
}

func (h *M5Handler) QueryData(c *gin.Context) {
	httpresponse.Succeed(c, gin.H{"message": "QueryData - TODO"})
}

func (h *M5Handler) ListDashboards(c *gin.Context) {
	httpresponse.Succeed(c, gin.H{"message": "ListDashboards - TODO"})
}

func (h *M5Handler) GetDashboard(c *gin.Context) {
	httpresponse.Succeed(c, gin.H{"message": "GetDashboard - TODO"})
}

func (h *M5Handler) CreateDashboard(c *gin.Context) {
	httpresponse.Succeed(c, gin.H{"message": "CreateDashboard - TODO"})
}

func (h *M5Handler) UpdateDashboard(c *gin.Context) {
	httpresponse.Succeed(c, gin.H{"message": "UpdateDashboard - TODO"})
}

func (h *M5Handler) DeleteDashboard(c *gin.Context) {
	httpresponse.Succeed(c, gin.H{"message": "DeleteDashboard - TODO"})
}

