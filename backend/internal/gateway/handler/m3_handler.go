package handler

import (
	"github.com/emqx/dataops-backend/pkg/config"
	"github.com/emqx/dataops-backend/pkg/httpresponse"
	"github.com/gin-gonic/gin"
)

// M3Handler M3 服务处理器
type M3Handler struct {
	config *config.Config
}

// NewM3Handler 创建 M3 处理器
func NewM3Handler(cfg *config.Config) *M3Handler {
	return &M3Handler{config: cfg}
}

func (h *M3Handler) ListDocuments(c *gin.Context) {
	httpresponse.Succeed(c, gin.H{"message": "ListDocuments - TODO"})
}

func (h *M3Handler) GetDocument(c *gin.Context) {
	httpresponse.Succeed(c, gin.H{"message": "GetDocument - TODO"})
}

func (h *M3Handler) UploadDocument(c *gin.Context) {
	httpresponse.Succeed(c, gin.H{"message": "UploadDocument - TODO"})
}

func (h *M3Handler) DeleteDocument(c *gin.Context) {
	httpresponse.Succeed(c, gin.H{"message": "DeleteDocument - TODO"})
}

func (h *M3Handler) QueryTimeSeries(c *gin.Context) {
	httpresponse.Succeed(c, gin.H{"message": "QueryTimeSeries - TODO"})
}

func (h *M3Handler) QueryVectors(c *gin.Context) {
	httpresponse.Succeed(c, gin.H{"message": "QueryVectors - TODO"})
}

func (h *M3Handler) ListEvents(c *gin.Context) {
	httpresponse.Succeed(c, gin.H{"message": "ListEvents - TODO"})
}

func (h *M3Handler) GetEvent(c *gin.Context) {
	httpresponse.Succeed(c, gin.H{"message": "GetEvent - TODO"})
}

func (h *M3Handler) CreateEvent(c *gin.Context) {
	httpresponse.Succeed(c, gin.H{"message": "CreateEvent - TODO"})
}

func (h *M3Handler) ListDiagnosisReports(c *gin.Context) {
	httpresponse.Succeed(c, gin.H{"message": "ListDiagnosisReports - TODO"})
}

func (h *M3Handler) GetDiagnosisReport(c *gin.Context) {
	httpresponse.Succeed(c, gin.H{"message": "GetDiagnosisReport - TODO"})
}

func (h *M3Handler) SaveDiagnosisReport(c *gin.Context) {
	httpresponse.Succeed(c, gin.H{"message": "SaveDiagnosisReport - TODO"})
}

