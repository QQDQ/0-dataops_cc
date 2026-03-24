package handler

import (
	"github.com/emqx/dataops-backend/pkg/config"
	"github.com/emqx/dataops-backend/pkg/httpresponse"
	"github.com/gin-gonic/gin"
)

// M1Handler M1 服务处理器
type M1Handler struct {
	config *config.Config
	// TODO: 添加 gRPC 客户端
}

// NewM1Handler 创建 M1 处理器
func NewM1Handler(cfg *config.Config) *M1Handler {
	return &M1Handler{
		config: cfg,
	}
}

// ListAssets 列出资产
func (h *M1Handler) ListAssets(c *gin.Context) {
	// TODO: 实现 gRPC 调用
	httpresponse.Succeed(c, gin.H{"message": "ListAssets - TODO"})
}

// GetAsset 获取资产
func (h *M1Handler) GetAsset(c *gin.Context) {
	// TODO: 实现 gRPC 调用
	httpresponse.Succeed(c, gin.H{"message": "GetAsset - TODO"})
}

// CreateAsset 创建资产
func (h *M1Handler) CreateAsset(c *gin.Context) {
	// TODO: 实现 gRPC 调用
	httpresponse.Succeed(c, gin.H{"message": "CreateAsset - TODO"})
}

// UpdateAsset 更新资产
func (h *M1Handler) UpdateAsset(c *gin.Context) {
	// TODO: 实现 gRPC 调用
	httpresponse.Succeed(c, gin.H{"message": "UpdateAsset - TODO"})
}

// DeleteAsset 删除资产
func (h *M1Handler) DeleteAsset(c *gin.Context) {
	// TODO: 实现 gRPC 调用
	httpresponse.Succeed(c, gin.H{"message": "DeleteAsset - TODO"})
}

// ListTemplates 列出模板
func (h *M1Handler) ListTemplates(c *gin.Context) {
	// TODO: 实现 gRPC 调用
	httpresponse.Succeed(c, gin.H{"message": "ListTemplates - TODO"})
}

// GetTemplate 获取模板
func (h *M1Handler) GetTemplate(c *gin.Context) {
	// TODO: 实现 gRPC 调用
	httpresponse.Succeed(c, gin.H{"message": "GetTemplate - TODO"})
}

// CreateTemplate 创建模板
func (h *M1Handler) CreateTemplate(c *gin.Context) {
	// TODO: 实现 gRPC 调用
	httpresponse.Succeed(c, gin.H{"message": "CreateTemplate - TODO"})
}

// UpdateTemplate 更新模板
func (h *M1Handler) UpdateTemplate(c *gin.Context) {
	// TODO: 实现 gRPC 调用
	httpresponse.Succeed(c, gin.H{"message": "UpdateTemplate - TODO"})
}

// DeleteTemplate 删除模板
func (h *M1Handler) DeleteTemplate(c *gin.Context) {
	// TODO: 实现 gRPC 调用
	httpresponse.Succeed(c, gin.H{"message": "DeleteTemplate - TODO"})
}

// CreateDeviceFromTemplate 从模板创建设备
func (h *M1Handler) CreateDeviceFromTemplate(c *gin.Context) {
	// TODO: 实现 gRPC 调用
	httpresponse.Succeed(c, gin.H{"message": "CreateDeviceFromTemplate - TODO"})
}

// GetMappingRules 获取映射规则
func (h *M1Handler) GetMappingRules(c *gin.Context) {
	// TODO: 实现 gRPC 调用
	httpresponse.Succeed(c, gin.H{"message": "GetMappingRules - TODO"})
}

// CreateMappingRule 创建映射规则
func (h *M1Handler) CreateMappingRule(c *gin.Context) {
	// TODO: 实现 gRPC 调用
	// 创建映射规则后，刷新 Topic 索引
	// h.refreshTopicIndex()
	httpresponse.Succeed(c, gin.H{"message": "CreateMappingRule - TODO"})
}

// UpdateMappingRule 更新映射规则
func (h *M1Handler) UpdateMappingRule(c *gin.Context) {
	// TODO: 实现 gRPC 调用
	// 更新映射规则后，刷新 Topic 索引
	// h.refreshTopicIndex()
	httpresponse.Succeed(c, gin.H{"message": "UpdateMappingRule - TODO"})
}

// DeleteMappingRule 删除映射规则
func (h *M1Handler) DeleteMappingRule(c *gin.Context) {
	// TODO: 实现 gRPC 调用
	// 删除映射规则后，刷新 Topic 索引
	// h.refreshTopicIndex()
	httpresponse.Succeed(c, gin.H{"message": "DeleteMappingRule - TODO"})
}

// refreshTopicIndex 刷新 Topic 索引（通过调用 M1 Service）
func (h *M1Handler) refreshTopicIndex() {
	// TODO: 通过 gRPC 调用 M1 Service 的 RefreshTopicIndex 方法
	// 临时方案：通过 HTTP 调用 M1 Service 的内部接口
	// 实际应该通过 gRPC 调用
}

