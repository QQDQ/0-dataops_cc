package handler

import (
	"github.com/emqx/dataops-backend/pkg/config"
	"github.com/emqx/dataops-backend/pkg/httpresponse"
	"github.com/gin-gonic/gin"
)

// M4Handler M4 服务处理器
type M4Handler struct {
	config *config.Config
}

// NewM4Handler 创建 M4 处理器
func NewM4Handler(cfg *config.Config) *M4Handler {
	return &M4Handler{config: cfg}
}

func (h *M4Handler) ListRules(c *gin.Context) {
	httpresponse.Succeed(c, gin.H{"message": "ListRules - TODO"})
}

func (h *M4Handler) GetRule(c *gin.Context) {
	httpresponse.Succeed(c, gin.H{"message": "GetRule - TODO"})
}

func (h *M4Handler) CreateRule(c *gin.Context) {
	httpresponse.Succeed(c, gin.H{"message": "CreateRule - TODO"})
}

func (h *M4Handler) UpdateRule(c *gin.Context) {
	httpresponse.Succeed(c, gin.H{"message": "UpdateRule - TODO"})
}

func (h *M4Handler) DeleteRule(c *gin.Context) {
	httpresponse.Succeed(c, gin.H{"message": "DeleteRule - TODO"})
}

func (h *M4Handler) EnableRule(c *gin.Context) {
	httpresponse.Succeed(c, gin.H{"message": "EnableRule - TODO"})
}

func (h *M4Handler) DisableRule(c *gin.Context) {
	httpresponse.Succeed(c, gin.H{"message": "DisableRule - TODO"})
}

