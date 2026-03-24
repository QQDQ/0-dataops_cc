package runtime

import "time"

// MeasurementValue 测量值接口（v2.0：支持 UNS 架构）
type MeasurementValue interface {
	GetAssetID() string
	GetMetricPath() string // v2.0 新增
	GetValue() interface{}
	GetTimestamp() time.Time
	GetDataType() int8 // v2.0 优化：改为 int8
}

