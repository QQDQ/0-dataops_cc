package ingestion

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/PaesslerAG/jsonpath"
	"github.com/emqx/dataops-backend/pkg/logger"
)

// Parser 消息解析器
type Parser struct {
	topicIndex *TopicIndex
	metrics    *WriterMetrics // 可选，用于校验失败计数
}

// NewParser 创建新的消息解析器；metrics 可为 nil（单测时不统计）
func NewParser(topicIndex *TopicIndex, metrics *WriterMetrics) *Parser {
	return &Parser{
		topicIndex: topicIndex,
		metrics:    metrics,
	}
}

// ParseMessage 解析 MQTT 消息，返回测量数据列表
func (p *Parser) ParseMessage(topic string, payload []byte) ([]*Measurement, error) {
	// 1. 解析 JSON Payload（失败则丢弃）
	var jsonData interface{}
	if err := json.Unmarshal(payload, &jsonData); err != nil {
		logger.Warnf("Invalid JSON payload on topic %s: %v", topic, err)
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}

	// 2. 查找 Topic 对应的点位列表
	points := p.topicIndex.FindPointsByTopic(topic)
	if len(points) == 0 {
		// 没有匹配的点位，记录警告日志（可能是配置问题）
		logger.Warnf("No points found for topic: %s (payload: %s)", topic, string(payload))
		return nil, nil
	}
	logger.Debugf("Found %d point(s) for topic %s", len(points), topic)

	// 3. 批量提取值（一次 JSON 解析，多个 JSONPath）
	measurements := make([]*Measurement, 0, len(points))
	timestamp := time.Now().Truncate(time.Millisecond) // 毫秒精度

	for _, point := range points {
		dataTypeStr := fmt.Sprintf("%d", point.DataType)
		// 先按 JSONPath 提取原始值
		raw, err := p.extractRaw(jsonData, point.JSONPath)
		if err != nil {
			logger.Warnf("Failed to extract value for point %s (JSONPath: %s): %v", point.PointName, point.JSONPath, err)
			if p.metrics != nil {
				p.metrics.IncPointsSkippedJsonPath()
			}
			continue
		}
		if raw == nil {
			if p.metrics != nil {
				p.metrics.IncPointsSkippedNull()
			}
			continue
		}
		// 再按 dataType 转换
		value, err := p.convertValue(raw, dataTypeStr)
		if err != nil {
			logger.Warnf("Failed to convert value for point %s (JSONPath: %s): %v", point.PointName, point.JSONPath, err)
			if p.metrics != nil {
				p.metrics.IncPointsSkippedConvert()
			}
			continue
		}
		if value == nil {
			if p.metrics != nil {
				p.metrics.IncPointsSkippedNull()
			}
			continue
		}

		// 构建 Measurement 对象
		measurement := &Measurement{
			Time:       timestamp,
			AssetID:    point.AssetID,
			MetricPath: point.MetricPath,
			PointName:  point.PointName,
			PointType:  point.PointType,
			DataType:   point.DataType,
		}

		// v2.0：根据 dataType（int8）设置对应字段
		switch point.DataType {
		case 1: // bool
			if b, ok := value.(bool); ok {
				measurement.BoolVal = &b
			} else {
				logger.Warnf("Type mismatch for point %s: expected bool, got %T", point.PointName, value)
				if p.metrics != nil {
					p.metrics.IncPointsSkippedTypeMismatch()
				}
				continue
			}
		case 2: // int
			if i, ok := value.(int64); ok {
				measurement.IntVal = &i
			} else if f, ok := value.(float64); ok {
				i := int64(f)
				measurement.IntVal = &i
			} else {
				logger.Warnf("Type mismatch for point %s: expected int, got %T", point.PointName, value)
				if p.metrics != nil {
					p.metrics.IncPointsSkippedTypeMismatch()
				}
				continue
			}
		case 3: // float
			if f, ok := value.(float64); ok {
				measurement.FloatVal = &f
			} else if i, ok := value.(int64); ok {
				f := float64(i)
				measurement.FloatVal = &f
			} else {
				logger.Warnf("Type mismatch for point %s: expected float, got %T", point.PointName, value)
				if p.metrics != nil {
					p.metrics.IncPointsSkippedTypeMismatch()
				}
				continue
			}
		case 4: // string
			if s, ok := value.(string); ok {
				measurement.StringVal = &s
			} else {
				s := fmt.Sprintf("%v", value)
				measurement.StringVal = &s
			}
		default:
			logger.Warnf("Unsupported data type %d for point %s", point.DataType, point.PointName)
			if p.metrics != nil {
				p.metrics.IncPointsSkippedTypeMismatch()
			}
			continue
		}

		measurements = append(measurements, measurement)
	}

	return measurements, nil
}

// extractRaw 仅按 JSONPath 提取原始值，不做类型转换
func (p *Parser) extractRaw(jsonData interface{}, jsonPath string) (interface{}, error) {
	if jsonPath == "" || jsonPath == "$" {
		return jsonData, nil
	}
	value, err := jsonpath.Get(jsonPath, jsonData)
	if err != nil {
		return nil, fmt.Errorf("jsonpath get failed: %w", err)
	}
	return value, nil
}

// ExtractValue 从 JSON 中提取并转换值（兼容旧调用方）
func (p *Parser) ExtractValue(jsonData interface{}, jsonPath string, dataType string) (interface{}, error) {
	raw, err := p.extractRaw(jsonData, jsonPath)
	if err != nil {
		return nil, err
	}
	return p.convertValue(raw, dataType)
}

// convertValue 根据 dataType 转换值
func (p *Parser) convertValue(value interface{}, dataType string) (interface{}, error) {
	if value == nil {
		return nil, nil
	}

	switch dataType {
	case "1": // bool
		return convertToBool(value)
	case "2": // int
		return convertToInt64(value)
	case "3": // float
		return convertToFloat64(value)
	case "4": // string
		return convertToString(value)
	default:
		return value, nil // 返回原值
	}
}

// convertToBool 转换为 bool
func convertToBool(v interface{}) (bool, error) {
	switch val := v.(type) {
	case bool:
		return val, nil
	case string:
		return strconv.ParseBool(val)
	case int, int8, int16, int32, int64:
		return val != 0, nil
	case uint, uint8, uint16, uint32, uint64:
		return val != 0, nil
	case float32, float64:
		return val != 0, nil
	default:
		return false, fmt.Errorf("cannot convert %T to bool", v)
	}
}

// convertToInt64 转换为 int64（按具体类型安全转换，避免 type switch 多类型时断言 panic）
func convertToInt64(v interface{}) (int64, error) {
	switch val := v.(type) {
	case int64:
		return val, nil
	case int:
		return int64(val), nil
	case int8:
		return int64(val), nil
	case int16:
		return int64(val), nil
	case int32:
		return int64(val), nil
	case uint:
		return int64(val), nil
	case uint8:
		return int64(val), nil
	case uint16:
		return int64(val), nil
	case uint32:
		return int64(val), nil
	case uint64:
		return int64(val), nil
	case float32:
		return int64(val), nil
	case float64:
		return int64(val), nil
	case string:
		return strconv.ParseInt(val, 10, 64)
	default:
		return 0, fmt.Errorf("cannot convert %T to int64", v)
	}
}

// convertToFloat64 转换为 float64（按具体类型安全转换，避免 type switch 多类型时断言 panic）
func convertToFloat64(v interface{}) (float64, error) {
	switch val := v.(type) {
	case float64:
		return val, nil
	case float32:
		return float64(val), nil
	case int:
		return float64(val), nil
	case int8:
		return float64(val), nil
	case int16:
		return float64(val), nil
	case int32:
		return float64(val), nil
	case int64:
		return float64(val), nil
	case uint:
		return float64(val), nil
	case uint8:
		return float64(val), nil
	case uint16:
		return float64(val), nil
	case uint32:
		return float64(val), nil
	case uint64:
		return float64(val), nil
	case string:
		return strconv.ParseFloat(val, 64)
	default:
		return 0, fmt.Errorf("cannot convert %T to float64", v)
	}
}

// convertToString 转换为 string
func convertToString(v interface{}) (string, error) {
	switch val := v.(type) {
	case string:
		return val, nil
	default:
		return fmt.Sprintf("%v", val), nil
	}
}

