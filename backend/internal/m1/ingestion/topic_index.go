package ingestion

import (
	"fmt"
	"strings"
	"sync"

	"github.com/emqx/dataops-backend/internal/m1/dal"
	"github.com/emqx/dataops-backend/internal/m1/model"
	"github.com/emqx/dataops-backend/pkg/logger"
)

// TopicIndex Topic 映射索引
type TopicIndex struct {
	// 精确匹配：topic -> []PointRef
	exactMap map[string][]PointRef

	// 通配符匹配：pattern -> []PointRef
	wildcardPatterns []WildcardPattern

	// 点位元数据缓存：pointId -> PointMetadata
	pointMetadataCache map[string]*PointMetadata

	mutex sync.RWMutex

	// 点位变更通知 Channel（用于实时刷新）
	refreshChan chan struct{}
}

// PointMetadata 点位元数据
type PointMetadata struct {
	AssetID   string
	PointID   string
	PointName string
	PointType string
	DataType  string
	JSONPath  string
}

// NewTopicIndex 创建新的 Topic 索引
func NewTopicIndex() *TopicIndex {
	return &TopicIndex{
		exactMap:           make(map[string][]PointRef),
		wildcardPatterns:   make([]WildcardPattern, 0),
		pointMetadataCache: make(map[string]*PointMetadata),
		refreshChan:        make(chan struct{}, 1),
	}
}

// convertDataTypeToInt8 将字符串类型的 DataType 转换为 int8（v2.0 辅助函数）
func convertDataTypeToInt8(dataType string) int8 {
	switch dataType {
	case "1":
		return 1 // bool
	case "2":
		return 2 // int
	case "3":
		return 3 // float
	case "4":
		return 4 // string
	default:
		logger.Warnf("Unknown data type: %s, defaulting to float(3)", dataType)
		return 3 // 默认为 float
	}
}

// BuildIndex 从 PostgreSQL 加载所有启用的测量点位，构建索引
// 注意：调用此方法前必须持有 mutex 锁
func (idx *TopicIndex) buildIndexInternal() error {

	// 清空现有索引
	idx.exactMap = make(map[string][]PointRef)
	idx.wildcardPatterns = make([]WildcardPattern, 0)
	idx.pointMetadataCache = make(map[string]*PointMetadata)

	// 查询所有启用的测量点位
	var points []model.IotPoint
	db := dal.DB()
	if err := db.Where("type = ? AND enabled = ? AND owner_type = ?", "measurement", true, "asset").
		Find(&points).Error; err != nil {
		return fmt.Errorf("failed to load iot points: %w", err)
	}

	// 查询资产节点信息（v2.0：获取 asset_id 和 path）
	type AssetInfo struct {
		ID   string
		Path string
	}
	assetInfoMap := make(map[string]*AssetInfo) // owner_id -> AssetInfo
	for _, point := range points {
		if point.OwnerType == "asset" {
			var asset model.AssetNode
			if err := db.Where("id = ? AND type = ?", point.OwnerID, "device").First(&asset).Error; err == nil {
				assetInfoMap[point.OwnerID] = &AssetInfo{
					ID:   asset.ID,
					Path: asset.Path,
				}
			}
		}
	}

	// 构建索引（v2.0：增加 MetricPath 构建）
	for _, point := range points {
		assetInfo := assetInfoMap[point.OwnerID]
		if assetInfo == nil {
			continue // 跳过无效的点位
		}

		// v2.0：构建 MetricPath（将 'factory1/workshop1/device1' 转换为 'factory1.workshop1.device1.temp'）
		metricPath := strings.ReplaceAll(assetInfo.Path, "/", ".") + "." + point.Name

		// v2.0：将 DataType 从字符串转换为 int8
		dataType := convertDataTypeToInt8(point.DataType)

		pointRef := PointRef{
			AssetID:    assetInfo.ID,
			AssetPath:  assetInfo.Path,
			PointName:  point.Name,
			PointType:  "measurement",
			DataType:   dataType,
			JSONPath:   point.PayloadPath,
			MetricPath: metricPath,
		}

		// 缓存点位元数据（保持字符串格式兼容现有代码）
		idx.pointMetadataCache[point.ID] = &PointMetadata{
			AssetID:   assetInfo.ID,
			PointID:   point.ID,
			PointName: point.Name,
			PointType: "measurement",
			DataType:  point.DataType, // 元数据缓存保持字符串格式
			JSONPath:  point.PayloadPath,
		}

		// 解析 Topic（mapping 字段）
		topic := point.Mapping
		if topic == "" {
			continue
		}

		// 判断是否为通配符 Topic
		if strings.Contains(topic, "+") || strings.Contains(topic, "#") {
			// 通配符 Topic
			pattern := WildcardPattern{
				Pattern: topic,
				Points:  []PointRef{pointRef},
			}
			// 检查是否已存在相同模式
			found := false
			for i, p := range idx.wildcardPatterns {
				if p.Pattern == topic {
					idx.wildcardPatterns[i].Points = append(idx.wildcardPatterns[i].Points, pointRef)
					found = true
					break
				}
			}
			if !found {
				idx.wildcardPatterns = append(idx.wildcardPatterns, pattern)
			}
		} else {
			// 精确匹配 Topic
			idx.exactMap[topic] = append(idx.exactMap[topic], pointRef)
		}
	}

	logger.Infof("Topic index built: %d exact topics, %d wildcard patterns, %d total points",
		len(idx.exactMap), len(idx.wildcardPatterns), len(idx.pointMetadataCache))
	return nil
}

// BuildIndex 从 PostgreSQL 加载所有启用的测量点位，构建索引（带锁）
func (idx *TopicIndex) BuildIndex() error {
	idx.mutex.Lock()
	defer idx.mutex.Unlock()
	return idx.buildIndexInternal()
}

// FindPointsByTopic 根据 Topic 查找对应的点位列表（支持通配符匹配）
func (idx *TopicIndex) FindPointsByTopic(topic string) []PointRef {
	idx.mutex.RLock()
	defer idx.mutex.RUnlock()

	var result []PointRef

	// 1. 精确匹配
	if points, ok := idx.exactMap[topic]; ok {
		result = append(result, points...)
	}

	// 2. 通配符匹配
	for _, pattern := range idx.wildcardPatterns {
		if matchTopic(pattern.Pattern, topic) {
			result = append(result, pattern.Points...)
		}
	}

	return result
}

// matchTopic 检查 Topic 是否匹配通配符模式
func matchTopic(pattern, topic string) bool {
	// 简单的通配符匹配实现
	// 支持 + (单级通配符) 和 # (多级通配符)
	patternParts := strings.Split(pattern, "/")
	topicParts := strings.Split(topic, "/")

	if len(patternParts) > len(topicParts) {
		return false
	}

	for i, part := range patternParts {
		if part == "#" {
			return true // 多级通配符匹配剩余所有
		}
		if i >= len(topicParts) {
			return false
		}
		if part != "+" && part != topicParts[i] {
			return false
		}
	}

	return len(patternParts) == len(topicParts)
}

// Refresh 触发索引刷新（点位变更时调用，异步）
func (idx *TopicIndex) Refresh() {
	select {
	case idx.refreshChan <- struct{}{}:
	default:
		// Channel 满，说明正在刷新，跳过
	}
}

// RefreshSync 同步刷新索引（等待刷新完成）
func (idx *TopicIndex) RefreshSync() error {
	idx.mutex.Lock()
	defer idx.mutex.Unlock()
	return idx.buildIndexInternal()
}

// refreshLoop 后台协程：监听刷新信号，重新构建索引
func (idx *TopicIndex) refreshLoop() {
	for range idx.refreshChan {
		if err := idx.BuildIndex(); err != nil {
			logger.Errorf("Failed to refresh topic index: %v", err)
		} else {
			logger.Info("Topic index refreshed successfully (async)")
		}
	}
}

// Start 启动索引刷新协程
func (idx *TopicIndex) Start() {
	go idx.refreshLoop()
}

// GetAllTopics 获取所有需要订阅的 Topic 列表
func (idx *TopicIndex) GetAllTopics() []string {
	idx.mutex.RLock()
	defer idx.mutex.RUnlock()

	topics := make([]string, 0)
	topicsSet := make(map[string]bool)

	// 添加精确匹配的 Topic
	for topic := range idx.exactMap {
		if !topicsSet[topic] {
			topics = append(topics, topic)
			topicsSet[topic] = true
		}
	}

	// 添加通配符 Topic
	for _, pattern := range idx.wildcardPatterns {
		if !topicsSet[pattern.Pattern] {
			topics = append(topics, pattern.Pattern)
			topicsSet[pattern.Pattern] = true
		}
	}

	return topics
}

// GetPointMetadata 获取点位元数据
func (idx *TopicIndex) GetPointMetadata(pointID string) (*PointMetadata, bool) {
	idx.mutex.RLock()
	defer idx.mutex.RUnlock()

	meta, ok := idx.pointMetadataCache[pointID]
	return meta, ok
}

