package m1

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/emqx/dataops-backend/pkg/httpresponse"
	"github.com/emqx/dataops-backend/pkg/logger"
	"github.com/gin-gonic/gin"
)

// ginLogger 日志中间件（简化版，用于 M1 Service 内部 HTTP 服务器）
func ginLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)
		clientIP := c.ClientIP()
		method := c.Request.Method
		statusCode := c.Writer.Status()

		if raw != "" {
			path = path + "?" + raw
		}

		logger.WithFields(map[string]interface{}{
			"status":    statusCode,
			"latency":   latency.Milliseconds(),
			"client_ip": clientIP,
			"method":    method,
			"path":      path,
		}).Info("M1 HTTP Request")
	}
}

// StartHTTPServer 启动内部 HTTP 服务器（供 Gateway 调用）
func (s *Server) StartHTTPServer() error {
	// 创建内部 HTTP 服务器（用于 Gateway 调用）
	httpEngine := gin.New()
	httpEngine.Use(gin.Recovery())
	// 添加日志中间件
	httpEngine.Use(ginLogger())

	// 内部 API：获取最新值（供 Gateway 内部调用）
	internal := httpEngine.Group("/internal/v1")
	{
		internal.GET("/cache/latest/:assetId", s.getLatestValuesByAsset)
		internal.GET("/cache/latest/point/:pointId", s.getLatestValueByPoint)
	}

	// 外部 API：供 Gateway 反向代理转发
	// Gateway 会将 /api/v1/m1/* 转发为 /*（去掉 /api/v1/m1 前缀）
	api := httpEngine.Group("")
	{
		// MQTT 统计
		api.GET("/mqtt/stats", s.getMqttStats)
		
		// 资产管理
		api.GET("/assets", s.listAssets)
		api.GET("/assets/:id", s.getAsset)
		api.POST("/assets/groups", s.createGroup)
		api.POST("/assets/devices", s.createDevice)
		api.PUT("/assets/:id", s.updateAsset)
		api.DELETE("/assets/:id", s.deleteAsset)
		
		// 实时数据查询（M1任务-2）
		api.GET("/realtime/devices/*devicePath", s.getRealtimeDevice)
		api.GET("/realtime/groups/*groupPath", s.getRealtimeGroup)
		
		// 导入导出（M1任务-2）
		api.GET("/export/groups/*groupPath", s.exportGroup)
		api.GET("/export/devices/*devicePath", s.exportDevice)
		api.POST("/import", s.importRoot)
		api.POST("/import/groups/*groupPath", s.importGroup)
		
		// 模板管理
		api.GET("/templates", s.listTemplates)
		api.GET("/templates/:id", s.getTemplate)
		api.POST("/templates", s.createTemplate)
		api.PUT("/templates/:id", s.updateTemplate)
		api.DELETE("/templates/:id", s.deleteTemplate)
		api.POST("/templates/:id/create-device", s.createDeviceFromTemplate)
		
		// 映射规则管理
		api.GET("/mapping-rules", s.getMappingRules)
		api.POST("/mapping-rules", s.createMappingRule)
		api.PUT("/mapping-rules/:id", s.updateMappingRule)
		api.DELETE("/mapping-rules/:id", s.deleteMappingRule)
		api.POST("/validate/mapping", s.validateMapping)
	}

	// 内部 API：重新加载 MQTT 配置（供 Gateway 调用）
	internal.POST("/mqtt/reload", s.reloadMqttConfig)

	port := s.config.Server.Port + 10000 // 内部端口：8001 + 10000 = 18001
	addr := fmt.Sprintf("%s:%d", s.config.Server.Host, port)

	logger.Infof("M1 Internal HTTP Server listening on %s", addr)

	httpServer := &http.Server{
		Addr:    addr,
		Handler: httpEngine,
	}

	go func() {
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Errorf("Internal HTTP server error: %v", err)
		}
	}()

	return nil
}

// getLatestValuesByAsset 获取设备所有点位最新值（内部接口）
func (s *Server) getLatestValuesByAsset(c *gin.Context) {
	assetID := c.Param("assetId")
	if assetID == "" {
		httpresponse.Fail(c, httpresponse.CodeInvalidParams, "assetId is required")
		return
	}

	if s.cache == nil {
		httpresponse.Fail(c, httpresponse.CodeInternalError, "Cache not available")
		return
	}

	values := s.cache.GetByAsset(assetID)
	result := make(map[string]interface{})
	for metricPath, latestValue := range values {
		// v2.0：根据 DataType 提取值
		var value interface{}
		switch latestValue.DataType {
		case 1: // bool
			if latestValue.BoolVal != nil {
				value = *latestValue.BoolVal
			}
		case 2: // int
			if latestValue.IntVal != nil {
				value = *latestValue.IntVal
			}
		case 3: // float
			if latestValue.FloatVal != nil {
				value = *latestValue.FloatVal
			}
		case 4: // string
			if latestValue.StringVal != nil {
				value = *latestValue.StringVal
			}
		}
		result[metricPath] = gin.H{
			"value":     value,
			"timestamp": latestValue.Time.UnixMilli(),
			"quality":   latestValue.Quality,
		}
	}

	httpresponse.Succeed(c, gin.H{
		"assetId": assetID,
		"values":  result,
	})
}

// getLatestValueByPoint 获取单个点位最新值（内部接口）
func (s *Server) getLatestValueByPoint(c *gin.Context) {
	pointID := c.Param("pointId")
	if pointID == "" {
		httpresponse.Fail(c, httpresponse.CodeInvalidParams, "pointId is required")
		return
	}

	if s.cache == nil {
		httpresponse.Fail(c, httpresponse.CodeInternalError, "Cache not available")
		return
	}

	latestValue, ok := s.cache.Get(pointID)
	if !ok {
		httpresponse.Fail(c, httpresponse.CodeResourceNotFound, "Point value not found")
		return
	}

	// v2.0：根据 DataType 提取值
	var value interface{}
	switch latestValue.DataType {
	case 1: // bool
		if latestValue.BoolVal != nil {
			value = *latestValue.BoolVal
		}
	case 2: // int
		if latestValue.IntVal != nil {
			value = *latestValue.IntVal
		}
	case 3: // float
		if latestValue.FloatVal != nil {
			value = *latestValue.FloatVal
		}
	case 4: // string
		if latestValue.StringVal != nil {
			value = *latestValue.StringVal
		}
	}

	httpresponse.Succeed(c, gin.H{
		"pointId":   pointID,
		"value":     value,
		"timestamp": latestValue.Time.UnixMilli(),
		"quality":   latestValue.Quality,
	})
}

// getMqttStats 获取 MQTT 运行状态与统计信息
func (s *Server) getMqttStats(c *gin.Context) {
	if s.engine == nil {
		httpresponse.Succeed(c, gin.H{
			"connected": false,
			"status":    "not_configured",
		})
		return
	}

	status := s.engine.GetMqttStatus()
	httpresponse.Succeed(c, status)
}

// reloadMqttConfig 重新加载 MQTT 配置
func (s *Server) reloadMqttConfig(c *gin.Context) {
	if s.engine == nil {
		httpresponse.Fail(c, httpresponse.CodeInternalError, "Ingestion engine not available")
		return
	}

	if err := s.engine.ReloadMqttConfig(); err != nil {
		logger.Errorf("Failed to reload MQTT config: %v", err)
		httpresponse.Fail(c, httpresponse.CodeInternalError, err.Error())
		return
	}

	httpresponse.Succeed(c, gin.H{
		"message": "MQTT configuration reloaded",
	})
}

// ==================== 资产管理接口 ====================
// 注意：没有独立的"资产节点"概念，只有两种节点类型：
// - 组节点（Group Node）：type = "group"，可包含子节点
// - 设备节点（Device Node）：type = "device"，不可包含子节点，是数据的最终载体

// listAssets 获取资产树（返回组节点和设备节点的树形结构）
func (s *Server) listAssets(c *gin.Context) {
	if s.logic == nil {
		httpresponse.Fail(c, httpresponse.CodeInternalError, "Logic service not available")
		return
	}

	assets, err := s.logic.GetAssetService().ListAssets()
	if err != nil {
		logger.Errorf("Failed to list assets: %v", err)
		httpresponse.Fail(c, httpresponse.CodeInternalError, err.Error())
		return
	}

	httpresponse.Succeed(c, assets)
}

// getAsset 获取单个节点（组节点或设备节点）
func (s *Server) getAsset(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		httpresponse.Fail(c, httpresponse.CodeInvalidParams, "id is required")
		return
	}

	if s.logic == nil {
		httpresponse.Fail(c, httpresponse.CodeInternalError, "Logic service not available")
		return
	}

	asset, err := s.logic.GetAssetService().GetAsset(id)
	if err != nil {
		logger.Errorf("Failed to get asset: %v", err)
		httpresponse.Fail(c, httpresponse.CodeResourceNotFound, err.Error())
		return
	}

	httpresponse.Succeed(c, asset)
}

// createGroup 创建组节点
func (s *Server) createGroup(c *gin.Context) {
	var req struct {
		Name        string            `json:"name" binding:"required"`
		Alias       string            `json:"alias"`
		Description string            `json:"description"`
		Metadata    map[string]string `json:"metadata"`
		ParentID    *string           `json:"parentId"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		httpresponse.Fail(c, httpresponse.CodeInvalidParams, err.Error())
		return
	}

	if s.logic == nil {
		httpresponse.Fail(c, httpresponse.CodeInternalError, "Logic service not available")
		return
	}

	group, err := s.logic.GetAssetService().CreateGroup(req.Name, req.Alias, req.Description, req.Metadata, req.ParentID)
	if err != nil {
		logger.Errorf("Failed to create group: %v", err)
		httpresponse.Fail(c, httpresponse.CodeInternalError, err.Error())
		return
	}

	httpresponse.Succeed(c, group)
}

// createDevice 创建设备节点
func (s *Server) createDevice(c *gin.Context) {
	var req struct {
		Name                string                   `json:"name" binding:"required"`
		Alias               string                   `json:"alias"`
		Description         string                   `json:"description"`
		Metadata            map[string]string        `json:"metadata"`
		ParentID            string                   `json:"parentId" binding:"required"`
		TemplateID          *string                  `json:"templateId"`
		IotData             []map[string]interface{} `json:"iotData"`
		KbTags              []string                 `json:"kbTags"`
		MqttPublishEnabled  *bool                    `json:"mqttPublishEnabled"`  // MQTT 发布开关（可选，默认 true）
		MqttPublishInterval *int                     `json:"mqttPublishInterval"` // MQTT 发布间隔（可选，默认 10 秒）
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Warnf("Invalid request body for createDevice: %v", err)
		httpresponse.Fail(c, httpresponse.CodeInvalidParams, err.Error())
		return
	}

	logger.Infof("Creating device: name=%s, parentId=%s, iotDataCount=%d", req.Name, req.ParentID, len(req.IotData))
	if len(req.IotData) > 0 {
		logger.Debugf("IoT data points: %+v", req.IotData)
	}

	if s.logic == nil {
		logger.Error("Logic service not available")
		httpresponse.Fail(c, httpresponse.CodeInternalError, "Logic service not available")
		return
	}

	device, err := s.logic.GetAssetService().CreateDevice(req.Name, req.Alias, req.Description, req.Metadata, req.ParentID, req.TemplateID, req.IotData, req.KbTags, req.MqttPublishEnabled, req.MqttPublishInterval)
	if err != nil {
		logger.Errorf("Failed to create device: %v", err)
		httpresponse.Fail(c, httpresponse.CodeInternalError, err.Error())
		return
	}

	// 检查返回的设备数据中的 IoT 数据点数量
	if iotData, ok := device["iotData"].([]map[string]interface{}); ok {
		logger.Infof("Device created successfully: id=%v, iotDataCount=%d", device["id"], len(iotData))
	} else if iotDataVal, exists := device["iotData"]; exists {
		logger.Warnf("Device created but iotData format unexpected: %T, value=%v", iotDataVal, iotDataVal)
	}

	// 刷新 Topic 索引
	s.logic.RefreshTopicIndex()

	httpresponse.Succeed(c, device)
}

// updateAsset 更新节点（组节点或设备节点）
func (s *Server) updateAsset(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		httpresponse.Fail(c, httpresponse.CodeInvalidParams, "id is required")
		return
	}

	var req struct {
		Name                *string                  `json:"name"`
		Alias               *string                  `json:"alias"`
		Description         *string                  `json:"description"`
		Metadata            map[string]string        `json:"metadata"`
		IotData             []map[string]interface{} `json:"iotData"`             // 仅设备节点
		KbTags              []string                 `json:"kbTags"`              // 仅设备节点
		MqttPublishEnabled  *bool                    `json:"mqttPublishEnabled"`  // MQTT 发布开关（仅设备节点）
		MqttPublishInterval *int                     `json:"mqttPublishInterval"` // MQTT 发布间隔（仅设备节点）
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Warnf("Invalid request body for updateAsset: %v", err)
		httpresponse.Fail(c, httpresponse.CodeInvalidParams, err.Error())
		return
	}

	logger.Infof("Updating asset: id=%s, iotDataCount=%d", id, len(req.IotData))

	if s.logic == nil {
		logger.Error("Logic service not available")
		httpresponse.Fail(c, httpresponse.CodeInternalError, "Logic service not available")
		return
	}

	asset, err := s.logic.GetAssetService().UpdateAsset(id, req.Name, req.Alias, req.Description, req.Metadata, req.IotData, req.KbTags, req.MqttPublishEnabled, req.MqttPublishInterval)
	if err != nil {
		logger.Errorf("Failed to update asset: %v", err)
		httpresponse.Fail(c, httpresponse.CodeInternalError, err.Error())
		return
	}

	// 检查返回的资产数据中的 IoT 数据点数量
	if iotData, ok := asset["iotData"].([]map[string]interface{}); ok {
		logger.Infof("Asset updated successfully: id=%s, iotDataCount=%d", id, len(iotData))
	}

	// 节点更新后刷新 Topic 索引（名称/path 变更会影响设备 path，需同步索引）
	s.logic.RefreshTopicIndex()

	httpresponse.Succeed(c, asset)
}

// deleteAsset 删除节点（组节点或设备节点）
func (s *Server) deleteAsset(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		httpresponse.Fail(c, httpresponse.CodeInvalidParams, "id is required")
		return
	}

	if s.logic == nil {
		httpresponse.Fail(c, httpresponse.CodeInternalError, "Logic service not available")
		return
	}

	if err := s.logic.GetAssetService().DeleteAsset(id); err != nil {
		logger.Errorf("Failed to delete asset: %v", err)
		httpresponse.Fail(c, httpresponse.CodeInternalError, err.Error())
		return
	}

	// 刷新 Topic 索引
	s.logic.RefreshTopicIndex()

	httpresponse.Succeed(c, nil)
}

// ==================== 模板管理接口 ====================

// listTemplates 获取模板列表
func (s *Server) listTemplates(c *gin.Context) {
	// 解析查询参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "100"))
	keyword := c.Query("keyword")

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 1000 {
		pageSize = 100
	}

	if s.logic == nil {
		httpresponse.Fail(c, httpresponse.CodeInternalError, "Logic service not available")
		return
	}

	templates, total, err := s.logic.GetTemplateService().ListTemplates(page, pageSize, keyword)
	if err != nil {
		logger.Errorf("Failed to list templates: %v", err)
		httpresponse.Fail(c, httpresponse.CodeInternalError, err.Error())
		return
	}

	httpresponse.Succeed(c, gin.H{
		"items":    templates,
		"total":    total,
		"page":     page,
		"pageSize": pageSize,
	})
}

// getTemplate 获取单个模板
func (s *Server) getTemplate(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		httpresponse.Fail(c, httpresponse.CodeInvalidParams, "id is required")
		return
	}

	if s.logic == nil {
		httpresponse.Fail(c, httpresponse.CodeInternalError, "Logic service not available")
		return
	}

	template, err := s.logic.GetTemplateService().GetTemplate(id)
	if err != nil {
		logger.Errorf("Failed to get template: %v", err)
		httpresponse.Fail(c, httpresponse.CodeResourceNotFound, err.Error())
		return
	}

	httpresponse.Succeed(c, template)
}

// createTemplate 创建模板
func (s *Server) createTemplate(c *gin.Context) {
	var req struct {
		Name        string                   `json:"name" binding:"required"`
		Description string                   `json:"description"`
		Metadata    []map[string]string      `json:"metadata"`
		IotData     []map[string]interface{} `json:"iotData"`
		KbTags      []string                 `json:"kbTags"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		httpresponse.Fail(c, httpresponse.CodeInvalidParams, err.Error())
		return
	}

	if s.logic == nil {
		httpresponse.Fail(c, httpresponse.CodeInternalError, "Logic service not available")
		return
	}

	template, err := s.logic.GetTemplateService().CreateTemplate(req.Name, req.Description, req.Metadata, req.IotData, req.KbTags)
	if err != nil {
		logger.Errorf("Failed to create template: %v", err)
		httpresponse.Fail(c, httpresponse.CodeInternalError, err.Error())
		return
	}

	httpresponse.Succeed(c, template)
}

// updateTemplate 更新模板
func (s *Server) updateTemplate(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		httpresponse.Fail(c, httpresponse.CodeInvalidParams, "id is required")
		return
	}

	var req struct {
		Name        *string                  `json:"name"`
		Description *string                  `json:"description"`
		Metadata    []map[string]string      `json:"metadata"`
		IotData     []map[string]interface{} `json:"iotData"`
		KbTags      []string                 `json:"kbTags"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		httpresponse.Fail(c, httpresponse.CodeInvalidParams, err.Error())
		return
	}

	if s.logic == nil {
		httpresponse.Fail(c, httpresponse.CodeInternalError, "Logic service not available")
		return
	}

	template, err := s.logic.GetTemplateService().UpdateTemplate(id, req.Name, req.Description, req.Metadata, req.IotData, req.KbTags)
	if err != nil {
		logger.Errorf("Failed to update template: %v", err)
		httpresponse.Fail(c, httpresponse.CodeInternalError, err.Error())
		return
	}

	httpresponse.Succeed(c, template)
}

// deleteTemplate 删除模板
func (s *Server) deleteTemplate(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		httpresponse.Fail(c, httpresponse.CodeInvalidParams, "id is required")
		return
	}

	if s.logic == nil {
		httpresponse.Fail(c, httpresponse.CodeInternalError, "Logic service not available")
		return
	}

	if err := s.logic.GetTemplateService().DeleteTemplate(id); err != nil {
		logger.Errorf("Failed to delete template: %v", err)
		httpresponse.Fail(c, httpresponse.CodeInternalError, err.Error())
		return
	}

	httpresponse.Succeed(c, nil)
}

// createDeviceFromTemplate 从模板创建设备
func (s *Server) createDeviceFromTemplate(c *gin.Context) {
	templateID := c.Param("id")
	if templateID == "" {
		httpresponse.Fail(c, httpresponse.CodeInvalidParams, "template id is required")
		return
	}

	var req struct {
		Name     string `json:"name" binding:"required"`
		ParentID string `json:"parentId" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		httpresponse.Fail(c, httpresponse.CodeInvalidParams, err.Error())
		return
	}

	if s.logic == nil {
		httpresponse.Fail(c, httpresponse.CodeInternalError, "Logic service not available")
		return
	}

	device, err := s.logic.GetTemplateService().CreateDeviceFromTemplate(templateID, req.Name, req.ParentID)
	if err != nil {
		logger.Errorf("Failed to create device from template: %v", err)
		httpresponse.Fail(c, httpresponse.CodeInternalError, err.Error())
		return
	}

	// 刷新 Topic 索引
	s.logic.RefreshTopicIndex()

	httpresponse.Succeed(c, device)
}

// ==================== 映射规则管理接口 ====================

// getMappingRules 获取映射规则
func (s *Server) getMappingRules(c *gin.Context) {
	// TODO: 实现业务逻辑
	httpresponse.Succeed(c, []interface{}{})
}

// createMappingRule 创建映射规则
func (s *Server) createMappingRule(c *gin.Context) {
	// TODO: 实现业务逻辑
	// 创建映射规则后，刷新 Topic 索引
	// s.logic.RefreshTopicIndex()
	httpresponse.Fail(c, httpresponse.CodeInternalError, "Not implemented yet")
}

// updateMappingRule 更新映射规则
func (s *Server) updateMappingRule(c *gin.Context) {
	// TODO: 实现业务逻辑
	// 更新映射规则后，刷新 Topic 索引
	// s.logic.RefreshTopicIndex()
	httpresponse.Fail(c, httpresponse.CodeInternalError, "Not implemented yet")
}

// deleteMappingRule 删除映射规则
func (s *Server) deleteMappingRule(c *gin.Context) {
	// TODO: 实现业务逻辑
	// 删除映射规则后，刷新 Topic 索引
	// s.logic.RefreshTopicIndex()
	httpresponse.Fail(c, httpresponse.CodeInternalError, "Not implemented yet")
}

// validateMapping 验证映射表达式
func (s *Server) validateMapping(c *gin.Context) {
	// TODO: 实现业务逻辑
	httpresponse.Fail(c, httpresponse.CodeInternalError, "Not implemented yet")
}

// ==================== 实时数据查询接口（M1任务-2） ====================

// getRealtimeDevice 获取设备实时状态
// GET /realtime/devices/{devicePath}
func (s *Server) getRealtimeDevice(c *gin.Context) {
	devicePath := c.Param("devicePath")
	// 去掉开头的 /
	if len(devicePath) > 0 && devicePath[0] == '/' {
		devicePath = devicePath[1:]
	}
	if devicePath == "" {
		httpresponse.Fail(c, httpresponse.CodeInvalidParams, "devicePath is required")
		return
	}

	if s.logic == nil {
		httpresponse.Fail(c, httpresponse.CodeInternalError, "Logic service not available")
		return
	}

	// 获取设备实时数据
	result, err := s.logic.GetAssetService().GetRealtimeDevice(devicePath, s.cache)
	if err != nil {
		logger.Errorf("Failed to get realtime device: %v", err)
		httpresponse.Fail(c, httpresponse.CodeResourceNotFound, err.Error())
		return
	}

	httpresponse.Succeed(c, result)
}

// getRealtimeGroup 获取组节点实时状态
// GET /realtime/groups/{groupPath}
func (s *Server) getRealtimeGroup(c *gin.Context) {
	groupPath := c.Param("groupPath")
	// 去掉开头的 /
	if len(groupPath) > 0 && groupPath[0] == '/' {
		groupPath = groupPath[1:]
	}
	if groupPath == "" {
		httpresponse.Fail(c, httpresponse.CodeInvalidParams, "groupPath is required")
		return
	}

	// 解析分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "100"))
	depth, _ := strconv.Atoi(c.DefaultQuery("depth", "-1"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 1000 {
		pageSize = 100
	}

	if s.logic == nil {
		httpresponse.Fail(c, httpresponse.CodeInternalError, "Logic service not available")
		return
	}

	// 获取组节点实时数据
	result, total, err := s.logic.GetAssetService().GetRealtimeGroup(groupPath, s.cache, page, pageSize, depth)
	if err != nil {
		logger.Errorf("Failed to get realtime group: %v", err)
		httpresponse.Fail(c, httpresponse.CodeResourceNotFound, err.Error())
		return
	}

	// 使用带分页的响应格式
	httpresponse.SucceedWithPagination(c, result, page, pageSize, total)
}

// ==================== 导入导出接口（M1任务-2） ====================

// exportGroup 导出组节点
// GET /export/groups/{groupPath}
func (s *Server) exportGroup(c *gin.Context) {
	groupPath := c.Param("groupPath")
	// 去掉开头的 /
	if len(groupPath) > 0 && groupPath[0] == '/' {
		groupPath = groupPath[1:]
	}
	if groupPath == "" {
		httpresponse.Fail(c, httpresponse.CodeInvalidParams, "groupPath is required")
		return
	}

	if s.logic == nil {
		httpresponse.Fail(c, httpresponse.CodeInternalError, "Logic service not available")
		return
	}

	// 导出组节点
	result, err := s.logic.GetAssetService().ExportGroup(groupPath)
	if err != nil {
		logger.Errorf("Failed to export group: %v", err)
		httpresponse.Fail(c, httpresponse.CodeResourceNotFound, err.Error())
		return
	}

	httpresponse.Succeed(c, result)
}

// exportDevice 导出设备节点
// GET /export/devices/{devicePath}
func (s *Server) exportDevice(c *gin.Context) {
	devicePath := c.Param("devicePath")
	// 去掉开头的 /
	if len(devicePath) > 0 && devicePath[0] == '/' {
		devicePath = devicePath[1:]
	}
	if devicePath == "" {
		httpresponse.Fail(c, httpresponse.CodeInvalidParams, "devicePath is required")
		return
	}

	if s.logic == nil {
		httpresponse.Fail(c, httpresponse.CodeInternalError, "Logic service not available")
		return
	}

	// 导出设备节点
	result, err := s.logic.GetAssetService().ExportDevice(devicePath, s.cache)
	if err != nil {
		logger.Errorf("Failed to export device: %v", err)
		httpresponse.Fail(c, httpresponse.CodeResourceNotFound, err.Error())
		return
	}

	httpresponse.Succeed(c, result)
}

// importRoot 根级别导入
// POST /import
// 请求体支持：1) { "nodes": [ {...}, ... ] }  2) 根级别数组 [ {...}, ... ]
func (s *Server) importRoot(c *gin.Context) {
	var raw interface{}
	if err := c.ShouldBindJSON(&raw); err != nil {
		httpresponse.Fail(c, httpresponse.CodeInvalidParams, err.Error())
		return
	}

	if s.logic == nil {
		httpresponse.Fail(c, httpresponse.CodeInternalError, "Logic service not available")
		return
	}

	// 统一为 map[string]interface{}{ "nodes": []interface{} }
	var req map[string]interface{}
	switch v := raw.(type) {
	case map[string]interface{}:
		req = v
		if _, has := req["nodes"]; !has {
			// 若为单节点对象（含 name），包装为 nodes
			if _, hasName := req["name"]; hasName {
				req = map[string]interface{}{"nodes": []interface{}{v}}
			}
		}
	case []interface{}:
		req = map[string]interface{}{"nodes": v}
	default:
		httpresponse.Fail(c, httpresponse.CodeInvalidParams, "request body must be object with nodes array or array of nodes")
		return
	}

	// 根级别导入（保留原 namespace）
	result, err := s.logic.GetAssetService().ImportRoot(req)
	if err != nil {
		logger.Errorf("Failed to import root: %v", err)
		httpresponse.Fail(c, httpresponse.CodeInternalError, err.Error())
		return
	}

	// 刷新 Topic 索引
	s.logic.RefreshTopicIndex()

	httpresponse.Succeed(c, result)
}

// importGroup 组节点下导入
// POST /import/groups/{groupPath}
func (s *Server) importGroup(c *gin.Context) {
	groupPath := c.Param("groupPath")
	// 去掉开头的 /
	if len(groupPath) > 0 && groupPath[0] == '/' {
		groupPath = groupPath[1:]
	}
	if groupPath == "" {
		httpresponse.Fail(c, httpresponse.CodeInvalidParams, "groupPath is required")
		return
	}

	var req map[string]interface{}
	if err := c.ShouldBindJSON(&req); err != nil {
		httpresponse.Fail(c, httpresponse.CodeInvalidParams, err.Error())
		return
	}

	if s.logic == nil {
		httpresponse.Fail(c, httpresponse.CodeInternalError, "Logic service not available")
		return
	}

	// 组节点下导入（重新计算 namespace）
	result, err := s.logic.GetAssetService().ImportGroup(groupPath, req)
	if err != nil {
		logger.Errorf("Failed to import group: %v", err)
		// 区分"组不存在"错误和其他错误
		if strings.Contains(err.Error(), "not found") {
			httpresponse.Fail(c, httpresponse.CodeResourceNotFound, err.Error())
		} else {
			httpresponse.Fail(c, httpresponse.CodeInternalError, err.Error())
		}
		return
	}

	// 刷新 Topic 索引
	s.logic.RefreshTopicIndex()

	httpresponse.Succeed(c, result)
}

