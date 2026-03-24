package runtime

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/apache/arrow/go/v17/arrow"
	"github.com/apache/arrow/go/v17/arrow/array"
	"github.com/emqx/dataops-backend/internal/m1/datalayers"
	"github.com/emqx/dataops-backend/pkg/logger"
)

// LatestValue 最新值（v2.0：支持 UNS 架构）
type LatestValue struct {
	Time       time.Time   // 最后更新时间（毫秒精度）
	AssetID    string      // 设备 ID
	MetricPath string      // UNS 路径，如 "factory1.workshop1.device1.temp"
	PointName  string      // 点位名称
	DataType   int8        // 数据类型：1=bool, 2=int, 3=float, 4=string
	BoolVal    *bool       // 布尔值
	FloatVal   *float64    // 浮点值
	IntVal     *int64      // 整数值
	StringVal  *string     // 字符串值
	Quality    string      // 数据质量（如 "good", "bad"）
}

// LatestValueCache 最新值缓存（v2.0：按 metric_path 索引）
type LatestValueCache struct {
	// metric_path -> LatestValue
	cache sync.Map

	// asset_id -> []metric_path（用于快速查询设备所有点位）
	assetPaths sync.Map // map[string][]string

	mutex sync.RWMutex

	// Datalayers 客户端（用于启动时加载数据）
	dlClient *datalayers.Client
}

// NewLatestValueCache 创建新的最新值缓存
func NewLatestValueCache(dlClient *datalayers.Client) *LatestValueCache {
	return &LatestValueCache{
		assetPaths: sync.Map{},
		dlClient:   dlClient,
	}
}

// Update 更新单个点位最新值（v2.0：按 metric_path）
func (c *LatestValueCache) Update(latestValue *LatestValue) {
	// 更新点位值
	c.cache.Store(latestValue.MetricPath, *latestValue)

	// 更新设备的路径列表
	if latestValue.AssetID != "" {
		c.updateAssetPaths(latestValue.AssetID, latestValue.MetricPath)
	}
}

// UpdateBatch 批量更新（v2.0：适配新的 MeasurementValue 接口）
func (c *LatestValueCache) UpdateBatch(measurements []MeasurementValue) {
	for _, m := range measurements {
		latestValue := &LatestValue{
			Time:       m.GetTimestamp(),
			AssetID:    m.GetAssetID(),
			MetricPath: m.GetMetricPath(),
			DataType:   m.GetDataType(),
			Quality:    "good",
		}

		// 根据 dataType 获取值
		rawValue := m.GetValue()
		switch m.GetDataType() {
		case 1: // bool
			if ptr, ok := rawValue.(*bool); ok {
				latestValue.BoolVal = ptr
			}
		case 2: // int
			if ptr, ok := rawValue.(*int64); ok {
				latestValue.IntVal = ptr
			}
		case 3: // float
			if ptr, ok := rawValue.(*float64); ok {
				latestValue.FloatVal = ptr
			}
		case 4: // string
			if ptr, ok := rawValue.(*string); ok {
				latestValue.StringVal = ptr
			}
		}

		c.Update(latestValue)
	}
}

// updateAssetPaths 更新设备的路径列表
func (c *LatestValueCache) updateAssetPaths(assetID, metricPath string) {
	value, ok := c.assetPaths.Load(assetID)
	if !ok {
		c.assetPaths.Store(assetID, []string{metricPath})
		return
	}

	paths := value.([]string)
	// 检查是否已存在
	for _, p := range paths {
		if p == metricPath {
			return
		}
	}
	// 添加新路径
	c.assetPaths.Store(assetID, append(paths, metricPath))
}

// Get 获取单个点位最新值（v2.0：按 metric_path）
func (c *LatestValueCache) Get(metricPath string) (*LatestValue, bool) {
	value, ok := c.cache.Load(metricPath)
	if !ok {
		return nil, false
	}
	latest := value.(LatestValue)
	return &latest, true
}

// GetByAsset 获取设备所有点位最新值（v2.0：返回 metric_path 索引）
func (c *LatestValueCache) GetByAsset(assetID string) map[string]*LatestValue {
	result := make(map[string]*LatestValue)

	value, ok := c.assetPaths.Load(assetID)
	if !ok {
		return result
	}

	metricPaths := value.([]string)
	for _, metricPath := range metricPaths {
		if latest, ok := c.Get(metricPath); ok {
			result[metricPath] = latest
		}
	}

	return result
}

// GetByPrefix 按 UNS 路径前缀查询（v2.0 新增）
// 示例：prefix = "factory1.workshop1" 会返回该车间下所有设备的所有测点
func (c *LatestValueCache) GetByPrefix(prefix string) map[string]*LatestValue {
	result := make(map[string]*LatestValue)

	c.cache.Range(func(key, value interface{}) bool {
		metricPath := key.(string)
		if strings.HasPrefix(metricPath, prefix) {
			latest := value.(LatestValue)
			result[metricPath] = &latest
		}
		return true
	})

	return result
}

// GetByPrefixAsMap 按 UNS 路径前缀查询，返回通用 map 格式（用于 API 响应）
func (c *LatestValueCache) GetByPrefixAsMap(prefix string) map[string]map[string]interface{} {
	result := make(map[string]map[string]interface{})

	c.cache.Range(func(key, value interface{}) bool {
		metricPath := key.(string)
		if strings.HasPrefix(metricPath, prefix) {
			latest := value.(LatestValue)
			// 提取值
			var val interface{}
			switch latest.DataType {
			case 1:
				if latest.BoolVal != nil {
					val = *latest.BoolVal
				}
			case 2:
				if latest.IntVal != nil {
					val = *latest.IntVal
				}
			case 3:
				if latest.FloatVal != nil {
					val = *latest.FloatVal
				}
			case 4:
				if latest.StringVal != nil {
					val = *latest.StringVal
				}
			}
			result[metricPath] = map[string]interface{}{
				"value":     val,
				"timestamp": latest.Time.UnixMilli(),
				"quality":   latest.Quality,
			}
		}
		return true
	})

	return result
}

// CleanupOrphaned 删除其设备路径不在 validDevicePaths 中的缓存条目（用于命名空间调整后的孤儿清理）
// validDevicePaths 为当前资产树中所有设备的 path（点号形式），如 "factory1.line1.device1"
func (c *LatestValueCache) CleanupOrphaned(validDevicePaths map[string]struct{}) {
	var toDelete []string
	c.cache.Range(func(key, value interface{}) bool {
		metricPath := key.(string)
		// metric_path 形如 "factory1.line1.device1.temp"，设备路径为去掉最后一段
		i := strings.LastIndex(metricPath, ".")
		if i <= 0 {
			return true
		}
		devicePath := metricPath[:i]
		if _, ok := validDevicePaths[devicePath]; !ok {
			toDelete = append(toDelete, metricPath)
		}
		return true
	})
	for _, metricPath := range toDelete {
		c.cache.Delete(metricPath)
	}
	if len(toDelete) > 0 {
		logger.Infof("Cache cleanup: removed %d orphaned entries (namespace no longer in asset tree)", len(toDelete))
	}
}

// LoadFromDatalayers 从 Datalayers 加载最近 1 小时的最新数据（v2.0 启动时调用）
func (c *LatestValueCache) LoadFromDatalayers() error {
	if c.dlClient == nil {
		logger.Warn("Datalayers client is nil, skipping cache loading")
		return nil
	}

	logger.Info("Loading latest state from Datalayers...")

	// 查询最近 1 小时的最新数据（使用 DISTINCT ON 获取每个 metric_path 的最新记录）
	sql := fmt.Sprintf(`
		SELECT DISTINCT ON (metric_path) 
			time, asset_id, metric_path, point_name, data_type,
			bool_val, float_val, int_val, string_val
		FROM %s.%s
		WHERE time > NOW() - INTERVAL '1' HOUR
		ORDER BY metric_path, time DESC
	`, c.dlClient.GetDatabase(), c.dlClient.GetTable())

	records, err := c.dlClient.ExecuteSQL(sql)
	if err != nil {
		return fmt.Errorf("failed to query Datalayers: %w", err)
	}

	// 解析查询结果并填充缓存
	count := 0
	for _, record := range records {
		// 获取列索引（按查询顺序）
		// SELECT time, asset_id, metric_path, point_name, data_type, bool_val, float_val, int_val, string_val
		schema := record.Schema()
		colTime := findColumnIndex(schema, "time")
		colAssetID := findColumnIndex(schema, "asset_id")
		colMetricPath := findColumnIndex(schema, "metric_path")
		colPointName := findColumnIndex(schema, "point_name")
		colDataType := findColumnIndex(schema, "data_type")
		colBoolVal := findColumnIndex(schema, "bool_val")
		colFloatVal := findColumnIndex(schema, "float_val")
		colIntVal := findColumnIndex(schema, "int_val")
		colStringVal := findColumnIndex(schema, "string_val")

		// 遍历每行数据
		numRows := int(record.NumRows())
		for i := 0; i < numRows; i++ {
			latestValue := &LatestValue{
				Quality: "good",
			}

			// 解析时间戳
			if colTime >= 0 {
				latestValue.Time = getTimestampValue(record.Column(colTime), i)
			}

			// 解析字符串字段
			if colAssetID >= 0 {
				latestValue.AssetID = getStringValue(record.Column(colAssetID), i)
			}
			if colMetricPath >= 0 {
				latestValue.MetricPath = getStringValue(record.Column(colMetricPath), i)
			}
			if colPointName >= 0 {
				latestValue.PointName = getStringValue(record.Column(colPointName), i)
			}

			// 解析 data_type（INT8）
			if colDataType >= 0 {
				latestValue.DataType = getInt8Value(record.Column(colDataType), i)
			}

			// 解析值字段（根据 data_type）
			if colBoolVal >= 0 {
				if val, isNull := getBoolValue(record.Column(colBoolVal), i); !isNull {
					latestValue.BoolVal = &val
				}
			}
			if colFloatVal >= 0 {
				if val, isNull := getFloat64Value(record.Column(colFloatVal), i); !isNull {
					latestValue.FloatVal = &val
				}
			}
			if colIntVal >= 0 {
				if val, isNull := getInt64Value(record.Column(colIntVal), i); !isNull {
					latestValue.IntVal = &val
				}
			}
			if colStringVal >= 0 {
				val := getStringValue(record.Column(colStringVal), i)
				if val != "" {
					latestValue.StringVal = &val
				}
			}

			// 只缓存有 MetricPath 的数据
			if latestValue.MetricPath != "" {
				c.Update(latestValue)
				count++
			}
		}
		record.Release()
	}

	logger.Infof("Loaded %d latest states from Datalayers", count)
	return nil
}

// Arrow 列解析辅助函数

func findColumnIndex(schema *arrow.Schema, name string) int {
	for i, field := range schema.Fields() {
		if field.Name == name {
			return i
		}
	}
	return -1
}

func getTimestampValue(col arrow.Array, row int) time.Time {
	if col.IsNull(row) {
		return time.Time{}
	}
	switch arr := col.(type) {
	case *array.Timestamp:
		// TIMESTAMP(3) 是毫秒精度
		ts := arr.Value(row)
		return time.Unix(0, int64(ts)*1000000) // 毫秒转纳秒
	default:
		return time.Time{}
	}
}

func getStringValue(col arrow.Array, row int) string {
	if col.IsNull(row) {
		return ""
	}
	switch arr := col.(type) {
	case *array.String:
		return arr.Value(row)
	default:
		return ""
	}
}

func getInt8Value(col arrow.Array, row int) int8 {
	if col.IsNull(row) {
		return 0
	}
	switch arr := col.(type) {
	case *array.Int8:
		return arr.Value(row)
	default:
		return 0
	}
}

func getBoolValue(col arrow.Array, row int) (bool, bool) {
	if col.IsNull(row) {
		return false, true // 返回值，是否为 NULL
	}
	switch arr := col.(type) {
	case *array.Boolean:
		return arr.Value(row), false
	default:
		return false, true
	}
}

func getFloat64Value(col arrow.Array, row int) (float64, bool) {
	if col.IsNull(row) {
		return 0, true
	}
	switch arr := col.(type) {
	case *array.Float64:
		return arr.Value(row), false
	default:
		return 0, true
	}
}

func getInt64Value(col arrow.Array, row int) (int64, bool) {
	if col.IsNull(row) {
		return 0, true
	}
	switch arr := col.(type) {
	case *array.Int64:
		return arr.Value(row), false
	default:
		return 0, true
	}
}

