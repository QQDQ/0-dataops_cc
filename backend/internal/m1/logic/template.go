package logic

import (
	"encoding/json"
	"fmt"

	"github.com/emqx/dataops-backend/internal/m1/dal"
	"github.com/emqx/dataops-backend/internal/m1/model"
	"github.com/emqx/dataops-backend/pkg/logger"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// TemplateService 模板管理服务
type TemplateService struct {
	service *Service
}

// NewTemplateService 创建模板管理服务
func NewTemplateService(s *Service) *TemplateService {
	return &TemplateService{service: s}
}

// ListTemplates 获取模板列表（支持分页和搜索）
func (s *TemplateService) ListTemplates(page, pageSize int, keyword string) ([]map[string]interface{}, int64, error) {
	db := dal.DB()

	query := db.Model(&model.DeviceTemplate{})

	// 关键字搜索
	if keyword != "" {
		query = query.Where("name LIKE ?", "%"+keyword+"%")
	}

	// 总数
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count templates: %w", err)
	}

	// 分页查询
	var templates []model.DeviceTemplate
	offset := (page - 1) * pageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&templates).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to query templates: %w", err)
	}

	// 转换为前端格式
	result := make([]map[string]interface{}, 0, len(templates))
	for _, t := range templates {
		templateMap := s.templateToMap(&t)
		result = append(result, templateMap)
	}

	return result, total, nil
}

// GetTemplate 获取单个模板
func (s *TemplateService) GetTemplate(id string) (map[string]interface{}, error) {
	db := dal.DB()

	var template model.DeviceTemplate
	if err := db.Where("id = ?", id).First(&template).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("template not found: %w", err)
		}
		return nil, fmt.Errorf("failed to query template: %w", err)
	}

	return s.templateToMap(&template), nil
}

// CreateTemplate 创建模板
func (s *TemplateService) CreateTemplate(name string, description string, metadata []map[string]string, iotData []map[string]interface{}, kbTags []string) (map[string]interface{}, error) {
	db := dal.DB()

	// 检查名称是否已存在
	var existing model.DeviceTemplate
	if err := db.Where("name = ?", name).First(&existing).Error; err == nil {
		return nil, fmt.Errorf("template with name '%s' already exists", name)
	}

	// 序列化元数据
	metadataJSON, _ := json.Marshal(metadata)

	// 序列化知识库标签
	kbTagsJSON, _ := json.Marshal(kbTags)

	template := model.DeviceTemplate{
		ID:          uuid.New().String(),
		Name:        name,
		Description: description,
		Metadata:    string(metadataJSON),
		KBTags:      string(kbTagsJSON),
	}

	if err := db.Create(&template).Error; err != nil {
		return nil, fmt.Errorf("failed to create template: %w", err)
	}

	// 创建 IoT 数据点
	if err := s.createTemplateIotPoints(template.ID, iotData); err != nil {
		logger.Warnf("Failed to create template IoT points: %v", err)
		// 不返回错误，允许模板创建成功但点位创建失败
	}

	return s.templateToMap(&template), nil
}

// UpdateTemplate 更新模板
func (s *TemplateService) UpdateTemplate(id string, name *string, description *string, metadata []map[string]string, iotData []map[string]interface{}, kbTags []string) (map[string]interface{}, error) {
	db := dal.DB()

	var template model.DeviceTemplate
	if err := db.Where("id = ?", id).First(&template).Error; err != nil {
		return nil, fmt.Errorf("template not found: %w", err)
	}

	// 更新字段
	updates := make(map[string]interface{})
	if name != nil {
		// 检查名称是否冲突
		var existing model.DeviceTemplate
		if err := db.Where("name = ? AND id != ?", *name, id).First(&existing).Error; err == nil {
			return nil, fmt.Errorf("template with name '%s' already exists", *name)
		}
		updates["name"] = *name
	}
	if description != nil {
		updates["description"] = *description
	}
	if metadata != nil {
		metadataJSON, _ := json.Marshal(metadata)
		updates["metadata"] = string(metadataJSON)
	}
	if kbTags != nil {
		kbTagsJSON, _ := json.Marshal(kbTags)
		updates["kb_tags"] = string(kbTagsJSON)
	}

	if err := db.Model(&template).Updates(updates).Error; err != nil {
		return nil, fmt.Errorf("failed to update template: %w", err)
	}

	// 更新 IoT 数据点（删除旧的，创建新的）
	if iotData != nil {
		// 删除旧的 IoT 数据点
		db.Where("owner_id = ? AND owner_type = ?", id, "template").Delete(&model.IotPoint{})

		// 创建新的 IoT 数据点
		if err := s.createTemplateIotPoints(id, iotData); err != nil {
			logger.Warnf("Failed to update template IoT points: %v", err)
		}
	}

	// 重新查询
	db.Where("id = ?", id).First(&template)

	return s.templateToMap(&template), nil
}

// DeleteTemplate 删除模板
func (s *TemplateService) DeleteTemplate(id string) error {
	db := dal.DB()

	var template model.DeviceTemplate
	if err := db.Where("id = ?", id).First(&template).Error; err != nil {
		return fmt.Errorf("template not found: %w", err)
	}

	// 检查是否有设备使用此模板
	var count int64
	db.Model(&model.AssetNode{}).Where("source LIKE ?", "template:"+id+"%").Count(&count)
	if count > 0 {
		return fmt.Errorf("cannot delete template: %d device(s) are using this template", count)
	}

	// 删除 IoT 数据点
	db.Where("owner_id = ? AND owner_type = ?", id, "template").Delete(&model.IotPoint{})

	// 删除模板
	if err := db.Delete(&template).Error; err != nil {
		return fmt.Errorf("failed to delete template: %w", err)
	}

	return nil
}

// CreateDeviceFromTemplate 从模板创建设备
func (s *TemplateService) CreateDeviceFromTemplate(templateID string, name string, parentID string) (map[string]interface{}, error) {
	db := dal.DB()

	// 获取模板
	var template model.DeviceTemplate
	if err := db.Where("id = ?", templateID).First(&template).Error; err != nil {
		return nil, fmt.Errorf("template not found: %w", err)
	}

	// 验证父节点
	var parent model.AssetNode
	if err := db.Where("id = ?", parentID).First(&parent).Error; err != nil {
		return nil, fmt.Errorf("parent node not found: %w", err)
	}
	if parent.Type != "group" {
		return nil, fmt.Errorf("parent must be a group node")
	}

	// 解析模板元数据
	var templateMetadata []map[string]string
	if template.Metadata != "" {
		json.Unmarshal([]byte(template.Metadata), &templateMetadata)
	}

	// 转换为设备元数据
	deviceMetadata := make(map[string]string)
	for _, meta := range templateMetadata {
		deviceMetadata[meta["key"]] = meta["value"]
	}

	// 解析知识库标签
	var kbTags []string
	if template.KBTags != "" {
		json.Unmarshal([]byte(template.KBTags), &kbTags)
	}

	// 获取模板的 IoT 数据点
	var templatePoints []model.IotPoint
	db.Where("owner_id = ? AND owner_type = ?", templateID, "template").Find(&templatePoints)

	// 转换为前端格式
	iotData := make([]map[string]interface{}, 0, len(templatePoints))
	for _, point := range templatePoints {
		pointMap := map[string]interface{}{
			"name":    point.Name,
			"type":    point.Type,
			"dataType": s.dataTypeToString(point.DataType),
			"mapping": point.Mapping,
		}
		if point.PayloadPath != "" {
			pointMap["jsonPath"] = point.PayloadPath
		}
		iotData = append(iotData, pointMap)
	}

	// 使用 AssetService 创建设备（MQTT 配置使用默认值）
	assetService := NewAssetService(s.service)
	templateIDPtr := &templateID
	device, err := assetService.CreateDevice(name, "", template.Description, deviceMetadata, parentID, templateIDPtr, iotData, kbTags, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create device from template: %w", err)
	}

	return device, nil
}

// templateToMap 将模板模型转换为前端需要的格式
func (s *TemplateService) templateToMap(template *model.DeviceTemplate) map[string]interface{} {
	result := map[string]interface{}{
		"id":          template.ID,
		"name":        template.Name,
		"description": template.Description,
		"createdAt":   template.CreatedAt.UnixMilli(),
		"updatedAt":   template.UpdatedAt.UnixMilli(),
	}

	// 解析元数据
	var metadata []map[string]string
	if template.Metadata != "" {
		if err := json.Unmarshal([]byte(template.Metadata), &metadata); err != nil {
			logger.Warnf("Failed to parse metadata for template %s: %v", template.ID, err)
			metadata = []map[string]string{}
		}
	} else {
		metadata = []map[string]string{}
	}
	result["metadata"] = metadata

	// 解析知识库标签
	var kbTags []string
	if template.KBTags != "" {
		if err := json.Unmarshal([]byte(template.KBTags), &kbTags); err != nil {
			logger.Warnf("Failed to parse kbTags for template %s: %v", template.ID, err)
			kbTags = []string{}
		}
	} else {
		kbTags = []string{}
	}
	result["kbTags"] = kbTags

	// 查询 IoT 数据点
	iotPoints, _ := s.getTemplateIotPoints(template.ID)
	result["iotData"] = iotPoints

	return result
}

// getTemplateIotPoints 获取模板的 IoT 数据点
func (s *TemplateService) getTemplateIotPoints(templateID string) ([]map[string]interface{}, error) {
	db := dal.DB()

	var points []model.IotPoint
	if err := db.Where("owner_id = ? AND owner_type = ?", templateID, "template").Find(&points).Error; err != nil {
		return nil, err
	}

	result := make([]map[string]interface{}, 0, len(points))
	for _, point := range points {
		pointMap := map[string]interface{}{
			"name":     point.Name,
			"type":     point.Type,
			"dataType": s.dataTypeToString(point.DataType),
			"mapping":  point.Mapping,
		}
		if point.Description != "" {
			pointMap["description"] = point.Description
		}
		if point.PayloadPath != "" {
			pointMap["jsonPath"] = point.PayloadPath
		}
		result = append(result, pointMap)
	}

	return result, nil
}

// createTemplateIotPoints 创建模板的 IoT 数据点
func (s *TemplateService) createTemplateIotPoints(templateID string, iotData []map[string]interface{}) error {
	db := dal.DB()

	for _, data := range iotData {
		name, _ := data["name"].(string)
		pointType, _ := data["type"].(string)
		dataType, _ := data["dataType"].(string)
		mapping, _ := data["mapping"].(string)
		jsonPath, _ := data["jsonPath"].(string)
		description, _ := data["description"].(string) // description 是可选的

		// Config 字段：PostgreSQL JSONB 不接受空字符串，使用空 JSON 对象 "{}"
		config := "{}"

		point := model.IotPoint{
			ID:          uuid.New().String(),
			OwnerType:   "template",
			OwnerID:     templateID,
			Name:        name,
			Description: description,
			Type:        pointType,
			DataType:    s.stringToDataType(dataType),
			Mapping:     mapping,
			PayloadPath: jsonPath,
			Config:      config,
			Enabled:     true,
		}

		if err := db.Create(&point).Error; err != nil {
			logger.Warnf("Failed to create template IoT point %s: %v", name, err)
		}
	}

	return nil
}

// dataTypeToString 数据类型转换（数据库存储 -> 前端显示）
func (s *TemplateService) dataTypeToString(dt string) string {
	switch dt {
	case "1":
		return "Boolean"
	case "2":
		return "Integer"
	case "3":
		return "Double"
	case "4":
		return "String"
	default:
		return dt
	}
}

// stringToDataType 数据类型转换（前端显示 -> 数据库存储）
func (s *TemplateService) stringToDataType(dt string) string {
	switch dt {
	case "Boolean":
		return "1"
	case "Integer":
		return "2"
	case "Double":
		return "3"
	case "String":
		return "4"
	default:
		return dt
	}
}

