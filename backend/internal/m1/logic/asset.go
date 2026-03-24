package logic

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/emqx/dataops-backend/internal/m1/dal"
	"github.com/emqx/dataops-backend/internal/m1/model"
	"github.com/emqx/dataops-backend/pkg/logger"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// AssetService 资产管理服务
type AssetService struct {
	service *Service
}

// NewAssetService 创建资产管理服务
func NewAssetService(s *Service) *AssetService {
	return &AssetService{service: s}
}

// ListAssets 获取资产树（返回所有根节点及其子节点）
func (s *AssetService) ListAssets() ([]map[string]interface{}, error) {
	db := dal.DB()

	// 查询所有节点
	var nodes []model.AssetNode
	if err := db.Order("created_at ASC").Find(&nodes).Error; err != nil {
		return nil, fmt.Errorf("failed to query nodes: %w", err)
	}

	// 构建节点映射
	nodeMap := make(map[string]*model.AssetNode)
	for i := range nodes {
		nodeMap[nodes[i].ID] = &nodes[i]
	}

	// 构建树形结构
	var roots []map[string]interface{}
	for _, node := range nodes {
		if node.ParentID == nil || *node.ParentID == "" {
			// 根节点
			root := s.buildNodeTree(&node, nodeMap)
			roots = append(roots, root)
		}
	}

	return roots, nil
}

// GetAllDevicePaths 返回所有设备节点的 path（点号形式），用于缓存孤儿清理
func (s *AssetService) GetAllDevicePaths() []string {
	db := dal.DB()
	var nodes []model.AssetNode
	if err := db.Where("type = ?", "device").Select("path").Find(&nodes).Error; err != nil {
		return nil
	}
	out := make([]string, 0, len(nodes))
	for _, n := range nodes {
		out = append(out, strings.ReplaceAll(n.Path, "/", "."))
	}
	return out
}

// buildNodeTree 递归构建节点树
func (s *AssetService) buildNodeTree(node *model.AssetNode, nodeMap map[string]*model.AssetNode) map[string]interface{} {
	result := s.nodeToMap(node)

	// 如果是组节点，查找子节点
	if node.Type == "group" {
		// 先收集所有子节点
		var childNodes []*model.AssetNode
		for _, n := range nodeMap {
			if n.ParentID != nil && *n.ParentID == node.ID {
				childNodes = append(childNodes, n)
			}
		}

		// 按创建时间排序子节点（保持顺序稳定）
		// 使用冒泡排序确保按 created_at 升序排列
		for i := 0; i < len(childNodes); i++ {
			for j := i + 1; j < len(childNodes); j++ {
				if childNodes[i].CreatedAt.After(childNodes[j].CreatedAt) {
					childNodes[i], childNodes[j] = childNodes[j], childNodes[i]
				}
			}
		}

		// 递归构建子树
		var children []map[string]interface{}
		for _, childNode := range childNodes {
			child := s.buildNodeTree(childNode, nodeMap)
			children = append(children, child)
		}

		// 确保返回空数组而不是 nil
		if children == nil {
			result["children"] = []map[string]interface{}{}
		} else {
			result["children"] = children
		}
	} else {
		// 设备节点没有 children，统一返回空数组
		result["children"] = []map[string]interface{}{}
	}

	return result
}

// nodeToMap 将节点模型转换为前端需要的格式
func (s *AssetService) nodeToMap(node *model.AssetNode) map[string]interface{} {
	// 计算 devicePath（namespace 的点号分隔形式）
	devicePath := strings.ReplaceAll(node.Path, "/", ".")

	result := map[string]interface{}{
		"id":          node.ID,
		"type":        node.Type,
		"name":        node.Name,
		"alias":       node.Alias,
		"namespace":   node.Path,   // MQTT topic 路径（斜杠分隔）
		"devicePath":  devicePath,  // UNS 查询路径（点号分隔）
		"description": node.Description,
		"createdAt":   node.CreatedAt.UnixMilli(),
		"updatedAt":   node.UpdatedAt.UnixMilli(),
	}

	// 解析元数据
	var metadata map[string]string
	if node.Metadata != "" {
		if err := json.Unmarshal([]byte(node.Metadata), &metadata); err != nil {
			logger.Warnf("Failed to parse metadata for node %s: %v", node.ID, err)
			metadata = make(map[string]string)
		}
	} else {
		metadata = make(map[string]string)
	}
	result["metadata"] = metadata

	// 统一设置 children 字段为空数组
	// 注意：buildNodeTree 会覆盖这个值，但直接调用 nodeToMap 的地方（如 CreateGroup）需要这个字段
	result["children"] = []map[string]interface{}{}

	// 如果是设备节点，添加额外字段
	if node.Type == "device" {
		result["source"] = s.parseSource(node.Source)
		if strings.HasPrefix(node.Source, "template:") {
			result["templateId"] = strings.TrimPrefix(node.Source, "template:")
		}

		// MQTT 发布配置（仅设备节点）
		result["mqttPublishEnabled"] = node.MqttPublishEnabled
		result["mqttPublishInterval"] = node.MqttPublishInterval

		// 查询 IoT 数据点
		iotPoints, _ := s.getIotPoints(node.ID)
		result["iotData"] = iotPoints

		// 解析知识库标签
		var kbTags []string
		if node.KBTags != "" {
			if err := json.Unmarshal([]byte(node.KBTags), &kbTags); err != nil {
				logger.Warnf("Failed to parse kbTags for node %s: %v", node.ID, err)
				kbTags = []string{}
			}
		} else {
			kbTags = []string{}
		}
		result["kbTags"] = kbTags
	}

	return result
}

// parseSource 解析 source 字段
func (s *AssetService) parseSource(source string) string {
	if strings.HasPrefix(source, "template:") {
		return "template"
	}
	return "direct"
}

// GetAsset 获取单个节点
func (s *AssetService) GetAsset(id string) (map[string]interface{}, error) {
	db := dal.DB()

	var node model.AssetNode
	if err := db.Where("id = ?", id).First(&node).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("node not found: %w", err)
		}
		return nil, fmt.Errorf("failed to query node: %w", err)
	}

	// 构建节点树
	nodeMap := make(map[string]*model.AssetNode)
	var allNodes []model.AssetNode
	db.Find(&allNodes)
	for i := range allNodes {
		nodeMap[allNodes[i].ID] = &allNodes[i]
	}

	return s.buildNodeTree(&node, nodeMap), nil
}

// CreateGroup 创建组节点
func (s *AssetService) CreateGroup(name string, alias string, description string, metadata map[string]string, parentID *string) (map[string]interface{}, error) {
	db := dal.DB()

	// 1. 校验名称
	if err := validateNodeName(name); err != nil {
		return nil, err
	}

	// 2. 校验别名
	if err := validateAlias(alias); err != nil {
		return nil, err
	}

	// 3. 验证父节点（如果提供）
	if parentID != nil && *parentID != "" {
		var parent model.AssetNode
		if err := db.Where("id = ?", *parentID).First(&parent).Error; err != nil {
			return nil, fmt.Errorf("parent node not found: %w", err)
		}
		if parent.Type != "group" {
			return nil, fmt.Errorf("parent must be a group node")
		}
	}

	// 4. 检查同层级重名
	if err := s.checkSiblingNameUnique(db, name, parentID, ""); err != nil {
		return nil, err
	}

	// 生成 ID
	id := uuid.New().String()

	// 构建路径
	path := name
	if parentID != nil && *parentID != "" {
		var parent model.AssetNode
		db.Where("id = ?", *parentID).First(&parent)
		if parent.Path != "" {
			path = parent.Path + "/" + name
		}
	}

	// 序列化元数据
	metadataJSON, _ := json.Marshal(metadata)
	if metadata == nil {
		metadataJSON = []byte("{}")
	}

	node := model.AssetNode{
		ID:          id,
		ParentID:    parentID,
		Type:        "group",
		Name:        name,
		Alias:       alias,
		Description: description,
		Path:        path,
		Source:      "direct",
		Metadata:    string(metadataJSON),
		KBTags:      "[]", // 初始化为空数组
	}

	if err := db.Create(&node).Error; err != nil {
		return nil, fmt.Errorf("failed to create group node: %w", err)
	}

	return s.nodeToMap(&node), nil
}

// CreateDevice 创建设备节点
func (s *AssetService) CreateDevice(name string, alias string, description string, metadata map[string]string, parentID string, templateID *string, iotData []map[string]interface{}, kbTags []string, mqttPublishEnabled *bool, mqttPublishInterval *int) (map[string]interface{}, error) {
	db := dal.DB()

	// 1. 校验名称
	if err := validateNodeName(name); err != nil {
		return nil, err
	}

	// 2. 校验别名
	if err := validateAlias(alias); err != nil {
		return nil, err
	}

	// 3. 验证父节点
	var parent model.AssetNode
	if err := db.Where("id = ?", parentID).First(&parent).Error; err != nil {
		return nil, fmt.Errorf("parent node not found: %w", err)
	}
	if parent.Type != "group" {
		return nil, fmt.Errorf("parent must be a group node")
	}

	// 4. 检查同层级重名
	if err := s.checkSiblingNameUnique(db, name, &parentID, ""); err != nil {
		return nil, err
	}

	// 生成 ID
	id := uuid.New().String()

	// 构建路径
	path := parent.Path + "/" + name

	// 确定 source
	source := "direct"
	if templateID != nil && *templateID != "" {
		source = "template:" + *templateID
	}

	// 序列化元数据
	metadataJSON, _ := json.Marshal(metadata)
	if metadata == nil {
		metadataJSON = []byte("{}")
	}

	// 序列化知识库标签
	kbTagsJSON, _ := json.Marshal(kbTags)
	if kbTags == nil {
		kbTagsJSON = []byte("[]")
	}

	// MQTT 发布配置（默认值）
	mqttEnabled := true
	if mqttPublishEnabled != nil {
		mqttEnabled = *mqttPublishEnabled
	}
	mqttInterval := 10
	if mqttPublishInterval != nil {
		// 校验范围：1-3600 秒
		if *mqttPublishInterval >= 1 && *mqttPublishInterval <= 3600 {
			mqttInterval = *mqttPublishInterval
		}
	}

	node := model.AssetNode{
		ID:                  id,
		ParentID:            &parentID,
		Type:                "device",
		Name:                name,
		Alias:               alias,
		Description:         description,
		Path:                path,
		Source:              source,
		Metadata:            string(metadataJSON),
		KBTags:              string(kbTagsJSON),
		MqttPublishEnabled:  mqttEnabled,
		MqttPublishInterval: mqttInterval,
	}

	if err := db.Create(&node).Error; err != nil {
		return nil, fmt.Errorf("failed to create device node: %w", err)
	}

	// 创建 IoT 数据点
	if err := s.createIotPoints(id, iotData); err != nil {
		logger.Errorf("Failed to create IoT points for device %s: %v", id, err)
		// 不返回错误，允许设备创建成功但点位创建失败
		// 但记录错误日志以便排查问题
	}

	result := s.nodeToMap(&node)
	// 添加 IoT 数据点（重新查询确保获取最新数据）
	// nodeToMap 会自动从 node 对象读取 kbTags
	iotPoints, err := s.getIotPoints(id)
	if err != nil {
		logger.Warnf("Failed to get IoT points for device %s: %v", id, err)
		iotPoints = []map[string]interface{}{}
	}
	result["iotData"] = iotPoints

	return result, nil
}

// updateChildrenPath 递归更新子节点的路径
func (s *AssetService) updateChildrenPath(db *gorm.DB, parentID string, parentPath string) error {
	// 查询所有直接子节点
	var children []model.AssetNode
	if err := db.Where("parent_id = ?", parentID).Find(&children).Error; err != nil {
		return fmt.Errorf("failed to query children: %w", err)
	}

	// 递归更新每个子节点
	for _, child := range children {
		newPath := parentPath + "/" + child.Name
		
		// 更新子节点的路径
		if err := db.Model(&model.AssetNode{}).Where("id = ?", child.ID).Update("path", newPath).Error; err != nil {
			return fmt.Errorf("failed to update child path: %w", err)
		}

		// 如果子节点是组节点，递归更新其子节点
		if child.Type == "group" {
			if err := s.updateChildrenPath(db, child.ID, newPath); err != nil {
				return err
			}
		}
	}

	return nil
}

// UpdateAsset 更新节点。名称变更时：本节点 path（即 namespace）与所有子孙 path 在事务内级联更新；对外暴露的 devicePath = path 点号形式。
func (s *AssetService) UpdateAsset(id string, name *string, alias *string, description *string, metadata map[string]string, iotData []map[string]interface{}, kbTags []string, mqttPublishEnabled *bool, mqttPublishInterval *int) (map[string]interface{}, error) {
	db := dal.DB()

	var node model.AssetNode
	if err := db.Where("id = ?", id).First(&node).Error; err != nil {
		return nil, fmt.Errorf("node not found: %w", err)
	}

	// 更新字段
	updates := make(map[string]interface{})
	pathChanged := false
	var newPath string

	// 如果更新名称，需要校验
	if name != nil && *name != node.Name {
		if err := validateNodeName(*name); err != nil {
			return nil, err
		}

		// 检查同层级重名
		if err := s.checkSiblingNameUnique(db, *name, node.ParentID, id); err != nil {
			return nil, err
		}

		updates["name"] = *name
		pathChanged = true
		
		// 计算新路径
		if node.ParentID != nil && *node.ParentID != "" {
			var parent model.AssetNode
			db.Where("id = ?", *node.ParentID).First(&parent)
			newPath = parent.Path + "/" + *name
		} else {
			newPath = *name
		}
		updates["path"] = newPath
	}

	if alias != nil {
		if err := validateAlias(*alias); err != nil {
			return nil, err
		}
		updates["alias"] = *alias
	}

	if description != nil {
		updates["description"] = *description
	}
	if metadata != nil {
		metadataJSON, _ := json.Marshal(metadata)
		updates["metadata"] = string(metadataJSON)
	}

	// 如果是设备节点，更新知识库标签和 MQTT 配置
	if node.Type == "device" {
		if kbTags != nil {
			kbTagsJSON, _ := json.Marshal(kbTags)
			updates["kb_tags"] = string(kbTagsJSON)
		}

		// 更新 MQTT 发布配置
		if mqttPublishEnabled != nil {
			updates["mqtt_publish_enabled"] = *mqttPublishEnabled
		}
		if mqttPublishInterval != nil {
			// 校验范围：1-3600 秒
			if *mqttPublishInterval >= 1 && *mqttPublishInterval <= 3600 {
				updates["mqtt_publish_interval"] = *mqttPublishInterval
			}
		}
	}

	// 名称变更时在事务内更新本节点 path 并级联更新所有子孙 path
	if pathChanged {
		tx := db.Begin()
		defer func() {
			if r := recover(); r != nil {
				tx.Rollback()
			}
		}()
		if err := tx.Model(&node).Updates(updates).Error; err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("failed to update node: %w", err)
		}
		if err := s.updateChildrenPath(tx, id, newPath); err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("failed to update children path: %w", err)
		}
		if err := tx.Commit().Error; err != nil {
			return nil, fmt.Errorf("failed to commit: %w", err)
		}
	} else if len(updates) > 0 {
		if err := db.Model(&node).Updates(updates).Error; err != nil {
			return nil, fmt.Errorf("failed to update node: %w", err)
		}
	}

	// 如果是设备节点，更新 IoT 数据点
	if node.Type == "device" && iotData != nil {
		// 删除旧的 IoT 数据点
		if err := db.Where("owner_id = ? AND owner_type = ?", id, "asset").Delete(&model.IotPoint{}).Error; err != nil {
			logger.Warnf("Failed to delete old IoT points for device %s: %v", id, err)
		}

		// 创建新的 IoT 数据点
		if err := s.createIotPoints(id, iotData); err != nil {
			logger.Errorf("Failed to create IoT points for device %s: %v", id, err)
			// 不返回错误，允许节点更新成功但点位更新失败
		}
	}

	// 重新查询
	db.Where("id = ?", id).First(&node)

	// 如果是组节点，需要构建完整的树结构（包含 children）
	if node.Type == "group" {
		nodeMap := make(map[string]*model.AssetNode)
		var allNodes []model.AssetNode
		db.Find(&allNodes)
		for i := range allNodes {
			nodeMap[allNodes[i].ID] = &allNodes[i]
		}
		return s.buildNodeTree(&node, nodeMap), nil
	}

	// 设备节点：构建完整的数据结构（包含 IoT 数据点）
	// nodeToMap 会自动从数据库读取 kbTags
	result := s.nodeToMap(&node)
	iotPoints, err := s.getIotPoints(id)
	if err != nil {
		logger.Warnf("Failed to get IoT points for device %s: %v", id, err)
		iotPoints = []map[string]interface{}{}
	}
	result["iotData"] = iotPoints

	return result, nil
}

// DeleteAsset 删除节点（组节点会先递归删除所有子节点再删除自身）
func (s *AssetService) DeleteAsset(id string) error {
	db := dal.DB()

	var node model.AssetNode
	if err := db.Where("id = ?", id).First(&node).Error; err != nil {
		return fmt.Errorf("node not found: %w", err)
	}

	// 如果是组节点且有子节点，先递归删除所有子节点
	if node.Type == "group" {
		var children []model.AssetNode
		if err := db.Where("parent_id = ?", id).Find(&children).Error; err != nil {
			return fmt.Errorf("failed to list children: %w", err)
		}
		for _, child := range children {
			if err := s.DeleteAsset(child.ID); err != nil {
				return fmt.Errorf("failed to delete child %s: %w", child.Name, err)
			}
		}
	}

	// 删除该节点的 IoT 数据点
	db.Where("owner_id = ? AND owner_type = ?", id, "asset").Delete(&model.IotPoint{})

	// 删除节点
	if err := db.Delete(&node).Error; err != nil {
		return fmt.Errorf("failed to delete node: %w", err)
	}

	return nil
}

// getIotPoints 获取节点的 IoT 数据点
func (s *AssetService) getIotPoints(assetID string) ([]map[string]interface{}, error) {
	db := dal.DB()

	var points []model.IotPoint
	if err := db.Where("owner_id = ? AND owner_type = ?", assetID, "asset").Find(&points).Error; err != nil {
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

// createIotPoints 创建 IoT 数据点
func (s *AssetService) createIotPoints(assetID string, iotData []map[string]interface{}) error {
	db := dal.DB()

	if len(iotData) == 0 {
		return nil
	}

	for _, data := range iotData {
		name, ok := data["name"].(string)
		if !ok || name == "" {
			logger.Warnf("Invalid IoT point data: missing or empty name")
			continue
		}

		pointType, ok := data["type"].(string)
		if !ok || pointType == "" {
			logger.Warnf("Invalid IoT point data for %s: missing or empty type", name)
			continue
		}

		dataType, ok := data["dataType"].(string)
		if !ok || dataType == "" {
			logger.Warnf("Invalid IoT point data for %s: missing or empty dataType", name)
			continue
		}

		mapping, ok := data["mapping"].(string)
		if !ok || mapping == "" {
			logger.Warnf("Invalid IoT point data for %s: missing or empty mapping", name)
			continue
		}

		jsonPath, _ := data["jsonPath"].(string) // jsonPath 是可选的
		description, _ := data["description"].(string) // description 是可选的

		// 转换数据类型
		dbDataType := s.stringToDataType(dataType)
		// 检查转换是否成功：如果返回的是原始值且不是已知类型，说明转换失败
		if dbDataType == dataType && dataType != "1" && dataType != "2" && dataType != "3" && dataType != "4" {
			// 如果转换失败（返回原始值），说明是未知的数据类型
			logger.Warnf("Invalid IoT point data for %s: unknown dataType %s (expected: Boolean, Integer, Double, String)", name, dataType)
			continue
		}
		if dbDataType == "" {
			logger.Warnf("Invalid IoT point data for %s: empty dataType after conversion", name)
			continue
		}

		// Config 字段：PostgreSQL JSONB 不接受空字符串，使用空 JSON 对象 "{}" 或 NULL
		// 对于 measurement 类型，Config 可以为空，使用空 JSON 对象
		config := "{}"
		if pointType == "computed-formula" || pointType == "computed-window" {
			// 计算类型的数据点可能需要配置，这里暂时使用空 JSON 对象
			// 后续可以根据需要设置配置
		}

		point := model.IotPoint{
			ID:          uuid.New().String(),
			OwnerType:   "asset",
			OwnerID:     assetID,
			Name:        name,
			Description: description,
			Type:        pointType,
			DataType:    dbDataType,
			Mapping:     mapping,
			PayloadPath: jsonPath,
			Config:      config,
			Enabled:     true,
		}

		if err := db.Create(&point).Error; err != nil {
			logger.Errorf("Failed to create IoT point %s for asset %s: %v (point data: name=%s, type=%s, dataType=%s->%s, mapping=%s)", 
				name, assetID, err, name, pointType, dataType, dbDataType, mapping)
			return fmt.Errorf("failed to create IoT point %s: %w", name, err)
		}

		logger.Infof("Created IoT point %s (type=%s, dataType=%s->%s, mapping=%s) for asset %s", 
			name, pointType, dataType, dbDataType, mapping, assetID)
	}

	return nil
}

// dataTypeToString 数据类型转换（数据库存储 -> 前端显示）
func (s *AssetService) dataTypeToString(dt string) string {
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
func (s *AssetService) stringToDataType(dt string) string {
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

// ==================== 实时数据查询（M1任务-2） ====================

// LatestValueGetter 接口定义（避免循环依赖）
type LatestValueGetter interface {
	GetByPrefixAsMap(prefix string) map[string]map[string]interface{}
}

// GetRealtimeDevice 获取设备实时状态
func (s *AssetService) GetRealtimeDevice(devicePath string, cache LatestValueGetter) (map[string]interface{}, error) {
	db := dal.DB()

	// 将 devicePath (点号分隔) 转换为 namespace (斜杠分隔)
	namespace := strings.ReplaceAll(devicePath, ".", "/")

	// 查询设备节点
	var node model.AssetNode
	if err := db.Where("path = ? AND type = ?", namespace, "device").First(&node).Error; err != nil {
		return nil, fmt.Errorf("device not found: %s", devicePath)
	}

	// 构建响应
	result := s.buildRealtimeDeviceResponse(&node, cache)
	return result, nil
}

// GetRealtimeGroup 获取组节点实时状态（包含所有子孙节点）
func (s *AssetService) GetRealtimeGroup(groupPath string, cache LatestValueGetter, page, pageSize, depth int) (map[string]interface{}, int, error) {
	db := dal.DB()

	// 将 groupPath (点号分隔) 转换为 namespace (斜杠分隔)
	namespace := strings.ReplaceAll(groupPath, ".", "/")

	// 查询组节点
	var node model.AssetNode
	if err := db.Where("path = ? AND type = ?", namespace, "group").First(&node).Error; err != nil {
		return nil, 0, fmt.Errorf("group not found: %s", groupPath)
	}

	// 查询所有节点（用于构建树）
	var allNodes []model.AssetNode
	if err := db.Order("created_at ASC").Find(&allNodes).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to query nodes: %w", err)
	}

	// 构建节点映射
	nodeMap := make(map[string]*model.AssetNode)
	for i := range allNodes {
		nodeMap[allNodes[i].ID] = &allNodes[i]
	}

	// 构建响应（递归包含子节点）
	result := s.buildRealtimeGroupResponse(&node, nodeMap, cache, depth, 0)

	// 计算总节点数
	total := s.countNodes(result)

	return result, total, nil
}

// buildRealtimeDeviceResponse 构建设备实时数据响应
func (s *AssetService) buildRealtimeDeviceResponse(node *model.AssetNode, cache LatestValueGetter) map[string]interface{} {
	devicePath := strings.ReplaceAll(node.Path, "/", ".")

	result := map[string]interface{}{
		"type":        "device",
		"name":        node.Name,
		"alias":       node.Alias,
		"namespace":   node.Path,
		"devicePath":  devicePath,
		"description": node.Description,
	}

	// 解析元数据
	var metadata map[string]string
	if node.Metadata != "" {
		json.Unmarshal([]byte(node.Metadata), &metadata)
	}
	if metadata == nil {
		metadata = make(map[string]string)
	}
	result["metadata"] = metadata

	// 从缓存获取实时数据
	data := make(map[string]interface{})
	var timestamp int64 = 0

	if cache != nil {
		// 使用 devicePath 作为前缀查询缓存
		cachedValues := cache.GetByPrefixAsMap(devicePath)
		for metricPath, valMap := range cachedValues {
			// 提取点位名称（最后一个 . 之后的部分）
			parts := strings.Split(metricPath, ".")
			pointName := parts[len(parts)-1]
			data[pointName] = valMap["value"]
			// 使用最新的时间戳
			if ts, ok := valMap["timestamp"].(int64); ok && ts > timestamp {
				timestamp = ts
			}
		}
	}

	if timestamp == 0 {
		timestamp = time.Now().UnixMilli()
	}

	result["timestamp"] = timestamp
	result["data"] = data

	return result
}

// buildRealtimeGroupResponse 递归构建组节点实时数据响应
func (s *AssetService) buildRealtimeGroupResponse(node *model.AssetNode, nodeMap map[string]*model.AssetNode, cache LatestValueGetter, maxDepth, currentDepth int) map[string]interface{} {
	result := map[string]interface{}{
		"type":        node.Type,
		"name":        node.Name,
		"alias":       node.Alias,
		"namespace":   node.Path,
		"description": node.Description,
	}

	// 如果是设备节点，添加实时数据
	if node.Type == "device" {
		devicePath := strings.ReplaceAll(node.Path, "/", ".")
		result["devicePath"] = devicePath

		// 从缓存获取实时数据
		data := make(map[string]interface{})
		var timestamp int64 = 0

		if cache != nil {
			cachedValues := cache.GetByPrefixAsMap(devicePath)
			for metricPath, valMap := range cachedValues {
				parts := strings.Split(metricPath, ".")
				pointName := parts[len(parts)-1]
				data[pointName] = valMap["value"]
				if ts, ok := valMap["timestamp"].(int64); ok && ts > timestamp {
					timestamp = ts
				}
			}
		}

		if timestamp == 0 {
			timestamp = time.Now().UnixMilli()
		}

		result["timestamp"] = timestamp
		result["data"] = data
	}

	// 解析元数据
	var metadata map[string]string
	if node.Metadata != "" {
		json.Unmarshal([]byte(node.Metadata), &metadata)
	}
	if metadata == nil {
		metadata = make(map[string]string)
	}
	result["metadata"] = metadata

	// 构建子节点
	children := []map[string]interface{}{}
	if maxDepth == -1 || currentDepth < maxDepth {
		for _, n := range nodeMap {
			if n.ParentID != nil && *n.ParentID == node.ID {
				child := s.buildRealtimeGroupResponse(n, nodeMap, cache, maxDepth, currentDepth+1)
				children = append(children, child)
			}
		}
	}
	result["children"] = children

	return result
}

// countNodes 计算节点总数
func (s *AssetService) countNodes(node map[string]interface{}) int {
	count := 1
	if children, ok := node["children"].([]map[string]interface{}); ok {
		for _, child := range children {
			count += s.countNodes(child)
		}
	}
	return count
}

// ==================== 导入导出（M1任务-2） ====================

// ExportGroup 导出组节点（包含本节点）
func (s *AssetService) ExportGroup(groupPath string) (map[string]interface{}, error) {
	db := dal.DB()

	// 将 groupPath (点号分隔) 转换为 namespace (斜杠分隔)
	namespace := strings.ReplaceAll(groupPath, ".", "/")

	// 查询组节点
	var node model.AssetNode
	if err := db.Where("path = ? AND type = ?", namespace, "group").First(&node).Error; err != nil {
		return nil, fmt.Errorf("group not found: %s", groupPath)
	}

	// 查询所有节点
	var allNodes []model.AssetNode
	if err := db.Order("created_at ASC").Find(&allNodes).Error; err != nil {
		return nil, fmt.Errorf("failed to query nodes: %w", err)
	}

	// 构建节点映射
	nodeMap := make(map[string]*model.AssetNode)
	for i := range allNodes {
		nodeMap[allNodes[i].ID] = &allNodes[i]
	}

	// 递归构建导出数据
	result := s.buildExportNode(&node, nodeMap)
	return result, nil
}

// ExportDevice 导出设备节点（包含本节点和 iotPoints）
func (s *AssetService) ExportDevice(devicePath string, cache LatestValueGetter) (map[string]interface{}, error) {
	db := dal.DB()

	// 将 devicePath (点号分隔) 转换为 namespace (斜杠分隔)
	namespace := strings.ReplaceAll(devicePath, ".", "/")

	// 查询设备节点
	var node model.AssetNode
	if err := db.Where("path = ? AND type = ?", namespace, "device").First(&node).Error; err != nil {
		return nil, fmt.Errorf("device not found: %s", devicePath)
	}

	// 构建导出数据
	result := s.buildExportDevice(&node, cache)
	return result, nil
}

// buildExportNode 递归构建导出节点数据
func (s *AssetService) buildExportNode(node *model.AssetNode, nodeMap map[string]*model.AssetNode) map[string]interface{} {
	devicePath := strings.ReplaceAll(node.Path, "/", ".")

	result := map[string]interface{}{
		"type":        node.Type,
		"name":        node.Name,
		"alias":       node.Alias,
		"namespace":   node.Path,
		"devicePath":  devicePath,
		"description": node.Description,
	}

	// 解析元数据
	var metadata map[string]string
	if node.Metadata != "" {
		json.Unmarshal([]byte(node.Metadata), &metadata)
	}
	if metadata == nil {
		metadata = make(map[string]string)
	}
	result["metadata"] = metadata

	if node.Type == "device" {
		// 导出 IoT 数据点定义
		iotPoints, _ := s.getIotPoints(node.ID)
		result["iotPoints"] = iotPoints

		// 解析知识库标签
		var kbTags []string
		if node.KBTags != "" {
			json.Unmarshal([]byte(node.KBTags), &kbTags)
		}
		if kbTags == nil {
			kbTags = []string{}
		}
		result["kbTags"] = kbTags

		// MQTT 配置
		result["mqttPublishEnabled"] = node.MqttPublishEnabled
		result["mqttPublishInterval"] = node.MqttPublishInterval
	}

	// 构建子节点
	children := []map[string]interface{}{}
	for _, n := range nodeMap {
		if n.ParentID != nil && *n.ParentID == node.ID {
			child := s.buildExportNode(n, nodeMap)
			children = append(children, child)
		}
	}
	result["children"] = children

	return result
}

// buildExportDevice 构建设备导出数据（包含实时数据和 iotPoints）
func (s *AssetService) buildExportDevice(node *model.AssetNode, cache LatestValueGetter) map[string]interface{} {
	devicePath := strings.ReplaceAll(node.Path, "/", ".")

	result := map[string]interface{}{
		"type":        "device",
		"name":        node.Name,
		"alias":       node.Alias,
		"namespace":   node.Path,
		"devicePath":  devicePath,
		"description": node.Description,
	}

	// 解析元数据
	var metadata map[string]string
	if node.Metadata != "" {
		json.Unmarshal([]byte(node.Metadata), &metadata)
	}
	if metadata == nil {
		metadata = make(map[string]string)
	}
	result["metadata"] = metadata

	// 导出 IoT 数据点定义
	iotPoints, _ := s.getIotPoints(node.ID)
	result["iotPoints"] = iotPoints

	// 解析知识库标签
	var kbTags []string
	if node.KBTags != "" {
		json.Unmarshal([]byte(node.KBTags), &kbTags)
	}
	if kbTags == nil {
		kbTags = []string{}
	}
	result["kbTags"] = kbTags

	// MQTT 配置
	result["mqttPublishEnabled"] = node.MqttPublishEnabled
	result["mqttPublishInterval"] = node.MqttPublishInterval

	// 从缓存获取实时数据
	data := make(map[string]interface{})
	var timestamp int64 = 0

	if cache != nil {
		cachedValues := cache.GetByPrefixAsMap(devicePath)
		for metricPath, valMap := range cachedValues {
			parts := strings.Split(metricPath, ".")
			pointName := parts[len(parts)-1]
			data[pointName] = valMap["value"]
			if ts, ok := valMap["timestamp"].(int64); ok && ts > timestamp {
				timestamp = ts
			}
		}
	}

	if timestamp == 0 {
		timestamp = time.Now().UnixMilli()
	}

	result["timestamp"] = timestamp
	result["data"] = data

	return result
}

// ImportRoot 根级别导入（保留原 namespace）
func (s *AssetService) ImportRoot(data map[string]interface{}) (map[string]interface{}, error) {
	imported := 0
	updated := 0
	created := 0

	// 支持两种请求格式：1) { nodes: [ {...}, ... ] } 多个根节点；2) { name, type, children, ... } 单个根节点
	if nodes, ok := data["nodes"].([]interface{}); ok && len(nodes) > 0 {
		for _, n := range nodes {
			nodeMap, _ := n.(map[string]interface{})
			if nodeMap == nil {
				continue
			}
			if err := s.importNode(nodeMap, nil, "", &imported, &updated, &created); err != nil {
				return nil, err
			}
		}
	} else {
		// 单个根节点
		if err := s.importNode(data, nil, "", &imported, &updated, &created); err != nil {
			return nil, err
		}
	}

	return map[string]interface{}{
		"imported": imported,
		"updated":  updated,
		"created":  created,
	}, nil
}

// ImportGroup 组节点下导入（重新计算 namespace）
func (s *AssetService) ImportGroup(groupPath string, data map[string]interface{}) (map[string]interface{}, error) {
	db := dal.DB()

	// 将 groupPath (点号分隔) 转换为 namespace (斜杠分隔)
	namespace := strings.ReplaceAll(groupPath, ".", "/")

	// 查询目标组节点
	var parent model.AssetNode
	if err := db.Where("path = ? AND type = ?", namespace, "group").First(&parent).Error; err != nil {
		return nil, fmt.Errorf("group not found: %s", groupPath)
	}

	imported := 0
	updated := 0
	created := 0

	// 支持两种请求格式：1) { nodes: [ {...}, ... ] } 多个根节点；2) { name, type, children, ... } 单个根节点
	if nodes, ok := data["nodes"].([]interface{}); ok && len(nodes) > 0 {
		for _, n := range nodes {
			nodeMap, _ := n.(map[string]interface{})
			if nodeMap == nil {
				continue
			}
			if err := s.importNode(nodeMap, &parent.ID, namespace, &imported, &updated, &created); err != nil {
				return nil, err
			}
		}
	} else {
		// 单个根节点
		if err := s.importNode(data, &parent.ID, namespace, &imported, &updated, &created); err != nil {
			return nil, err
		}
	}

	return map[string]interface{}{
		"imported": imported,
		"updated":  updated,
		"created":  created,
	}, nil
}

// importNode 递归导入节点
func (s *AssetService) importNode(data map[string]interface{}, parentID *string, parentPath string, imported, updated, created *int) error {
	db := dal.DB()

	name, _ := data["name"].(string)
	if name == "" {
		return fmt.Errorf("node name is required")
	}

	nodeType, _ := data["type"].(string)
	if nodeType == "" {
		nodeType = "group" // 默认为组节点
	}

	// 计算新路径
	var newPath string
	if parentPath == "" {
		newPath = name
	} else {
		newPath = parentPath + "/" + name
	}

	// 检查节点是否已存在
	var existingNode model.AssetNode
	err := db.Where("path = ?", newPath).First(&existingNode).Error
	nodeExists := err == nil

	// 准备节点数据
	alias, _ := data["alias"].(string)
	description, _ := data["description"].(string)

	// 解析元数据
	var metadataJSON []byte
	if metadata, ok := data["metadata"].(map[string]interface{}); ok {
		metadataStr := make(map[string]string)
		for k, v := range metadata {
			if str, ok := v.(string); ok {
				metadataStr[k] = str
			}
		}
		metadataJSON, _ = json.Marshal(metadataStr)
	} else {
		metadataJSON = []byte("{}")
	}

	if nodeExists {
		// 更新现有节点
		updates := map[string]interface{}{
			"alias":       alias,
			"description": description,
			"metadata":    string(metadataJSON),
		}

		if nodeType == "device" {
			// 解析知识库标签
			var kbTagsJSON []byte
			if kbTags, ok := data["kbTags"].([]interface{}); ok {
				kbTagStrs := make([]string, 0, len(kbTags))
				for _, t := range kbTags {
					if str, ok := t.(string); ok {
						kbTagStrs = append(kbTagStrs, str)
					}
				}
				kbTagsJSON, _ = json.Marshal(kbTagStrs)
			} else {
				kbTagsJSON = []byte("[]")
			}
			updates["kb_tags"] = string(kbTagsJSON)

			// MQTT 配置
			if mqttEnabled, ok := data["mqttPublishEnabled"].(bool); ok {
				updates["mqtt_publish_enabled"] = mqttEnabled
			}
			if mqttInterval, ok := data["mqttPublishInterval"].(float64); ok {
				updates["mqtt_publish_interval"] = int(mqttInterval)
			}
		}

		if err := db.Model(&existingNode).Updates(updates).Error; err != nil {
			return fmt.Errorf("failed to update node %s: %w", name, err)
		}
		*updated++

		// 如果是设备节点，更新 IoT 数据点（兼容 iotPoints / iotData 两种导出格式）
		if nodeType == "device" {
			iotList := data["iotPoints"]
			if iotList == nil {
				iotList = data["iotData"]
			}
			if iotPoints, ok := iotList.([]interface{}); ok && len(iotPoints) > 0 {
				// 删除旧的 IoT 数据点
				db.Where("owner_id = ? AND owner_type = ?", existingNode.ID, "asset").Delete(&model.IotPoint{})

				// 创建新的 IoT 数据点
				iotData := make([]map[string]interface{}, 0, len(iotPoints))
				for _, p := range iotPoints {
					if pointMap, ok := p.(map[string]interface{}); ok {
						iotData = append(iotData, pointMap)
					}
				}
				s.createIotPoints(existingNode.ID, iotData)
			}
		}

		// 导入子节点
		if children, ok := data["children"].([]interface{}); ok {
			for _, child := range children {
				if childMap, ok := child.(map[string]interface{}); ok {
					if err := s.importNode(childMap, &existingNode.ID, newPath, imported, updated, created); err != nil {
						logger.Warnf("Failed to import child node: %v", err)
					}
				}
			}
		}
	} else {
		// 创建新节点
		id := uuid.New().String()

		node := model.AssetNode{
			ID:          id,
			ParentID:    parentID,
			Type:        nodeType,
			Name:        name,
			Alias:       alias,
			Description: description,
			Path:        newPath,
			Source:      "direct",
			Metadata:    string(metadataJSON),
			KBTags:      "[]",
		}

		if nodeType == "device" {
			// 解析知识库标签
			if kbTags, ok := data["kbTags"].([]interface{}); ok {
				kbTagStrs := make([]string, 0, len(kbTags))
				for _, t := range kbTags {
					if str, ok := t.(string); ok {
						kbTagStrs = append(kbTagStrs, str)
					}
				}
				kbTagsJSON, _ := json.Marshal(kbTagStrs)
				node.KBTags = string(kbTagsJSON)
			}

			// MQTT 配置
			node.MqttPublishEnabled = true
			node.MqttPublishInterval = 10
			if mqttEnabled, ok := data["mqttPublishEnabled"].(bool); ok {
				node.MqttPublishEnabled = mqttEnabled
			}
			if mqttInterval, ok := data["mqttPublishInterval"].(float64); ok {
				node.MqttPublishInterval = int(mqttInterval)
			}
		}

		if err := db.Create(&node).Error; err != nil {
			return fmt.Errorf("failed to create node %s: %w", name, err)
		}
		*created++

		// 如果是设备节点，创建 IoT 数据点（兼容 iotPoints / iotData 两种导出格式）
		if nodeType == "device" {
			iotList := data["iotPoints"]
			if iotList == nil {
				iotList = data["iotData"]
			}
			if iotPoints, ok := iotList.([]interface{}); ok && len(iotPoints) > 0 {
				iotData := make([]map[string]interface{}, 0, len(iotPoints))
				for _, p := range iotPoints {
					if pointMap, ok := p.(map[string]interface{}); ok {
						iotData = append(iotData, pointMap)
					}
				}
				s.createIotPoints(id, iotData)
			}
		}

		// 导入子节点
		if children, ok := data["children"].([]interface{}); ok {
			for _, child := range children {
				if childMap, ok := child.(map[string]interface{}); ok {
					if err := s.importNode(childMap, &id, newPath, imported, updated, created); err != nil {
						logger.Warnf("Failed to import child node: %v", err)
					}
				}
			}
		}
	}

	*imported++
	return nil
}

