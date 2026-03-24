package ingestion

import (
	"sync"
	"time"
)

// WriterMetrics 写入器监控指标
type WriterMetrics struct {
	// 消息接收
	MessagesReceived int64 // 接收到的 MQTT 消息数
	MessagesDropped  int64 // 丢弃的消息数（队列满、格式错误）

	// 数据写入
	MeasurementsWritten int64         // 写入的测量数据条数
	WriteErrors         int64         // 写入错误次数
	WriteLatency        time.Duration // 写入延迟（后续实现 P50/P95/P99）

	// 批量统计
	BatchCount   int64   // 批量写入次数
	AvgBatchSize float64 // 平均批量大小

	// 队列状态
	QueueLength    int64 // 当前队列长度
	MaxQueueLength int64 // 历史最大队列长度

	// 校验失败（按原因统计，便于排查某点无数据）
	PointsSkippedJsonPath     int64 // JSONPath 提取失败被跳过的点位数
	PointsSkippedConvert      int64 // 类型转换失败被跳过的点位数
	PointsSkippedTypeMismatch int64 // 类型断言不匹配被跳过的点位数
	PointsSkippedNull         int64 // 空值（null/缺失）被跳过的点位数

	mutex sync.RWMutex
}

// NewWriterMetrics 创建新的监控指标
func NewWriterMetrics() *WriterMetrics {
	return &WriterMetrics{}
}

// IncReceived 增加接收消息计数
func (m *WriterMetrics) IncReceived() {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	m.MessagesReceived++
}

// IncDropped 增加丢弃消息计数
func (m *WriterMetrics) IncDropped() {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	m.MessagesDropped++
}

// AddWritten 增加写入数据计数
func (m *WriterMetrics) AddWritten(count int) {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	m.MeasurementsWritten += int64(count)
	m.BatchCount++
	// 更新平均批量大小
	if m.BatchCount > 0 {
		m.AvgBatchSize = float64(m.MeasurementsWritten) / float64(m.BatchCount)
	}
}

// IncWriteErrors 增加写入错误计数
func (m *WriterMetrics) IncWriteErrors() {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	m.WriteErrors++
}

// SetQueueLength 设置队列长度
func (m *WriterMetrics) SetQueueLength(length int) {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	m.QueueLength = int64(length)
	if int64(length) > m.MaxQueueLength {
		m.MaxQueueLength = int64(length)
	}
}

// IncPointsSkippedJsonPath JSONPath 提取失败
func (m *WriterMetrics) IncPointsSkippedJsonPath() {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	m.PointsSkippedJsonPath++
}

// IncPointsSkippedConvert 类型转换失败
func (m *WriterMetrics) IncPointsSkippedConvert() {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	m.PointsSkippedConvert++
}

// IncPointsSkippedTypeMismatch 类型断言不匹配
func (m *WriterMetrics) IncPointsSkippedTypeMismatch() {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	m.PointsSkippedTypeMismatch++
}

// IncPointsSkippedNull 空值跳过
func (m *WriterMetrics) IncPointsSkippedNull() {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	m.PointsSkippedNull++
}

// GetMetrics 获取所有指标（用于 API 查询）
func (m *WriterMetrics) GetMetrics() map[string]interface{} {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	return map[string]interface{}{
		"messagesReceived":         m.MessagesReceived,
		"messagesDropped":          m.MessagesDropped,
		"measurementsWritten":      m.MeasurementsWritten,
		"writeErrors":              m.WriteErrors,
		"batchCount":               m.BatchCount,
		"avgBatchSize":             m.AvgBatchSize,
		"queueLength":              m.QueueLength,
		"maxQueueLength":           m.MaxQueueLength,
		"pointsSkippedJsonPath":     m.PointsSkippedJsonPath,
		"pointsSkippedConvert":     m.PointsSkippedConvert,
		"pointsSkippedTypeMismatch": m.PointsSkippedTypeMismatch,
		"pointsSkippedNull":        m.PointsSkippedNull,
	}
}

