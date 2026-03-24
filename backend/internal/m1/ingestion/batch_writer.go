package ingestion

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/emqx/dataops-backend/internal/m1/datalayers"
	"github.com/emqx/dataops-backend/pkg/logger"
)

// BatchWriterConfig 批量写入器配置
type BatchWriterConfig struct {
	BatchSize          int           // 批量大小，默认 1000
	BatchTimeout       time.Duration // 批量超时，固定 20ms
	MaxQueueSize       int           // 队列最大长度（条数），默认 10000
	HealthCheckInterval time.Duration // Datalayers 健康检查间隔，固定 15s
}

// DefaultBatchWriterConfig 默认配置
func DefaultBatchWriterConfig() *BatchWriterConfig {
	return &BatchWriterConfig{
		BatchSize:          1000,
		BatchTimeout:       20 * time.Millisecond,
		MaxQueueSize:       10000,
		HealthCheckInterval: 15 * time.Second,
	}
}

// BatchWriter 批量写入器
type BatchWriter struct {
	config           *BatchWriterConfig
	client           *datalayers.Client
	queue            chan *Measurement
	batchBuffer      []*Measurement
	batchMutex       sync.Mutex
	flushTicker      *time.Ticker
	healthTicker     *time.Ticker
	metrics          *WriterMetrics
	healthy          bool
	healthyMutex     sync.RWMutex
	stopChan         chan struct{}
}

// NewBatchWriter 创建新的批量写入器
func NewBatchWriter(client *datalayers.Client, config *BatchWriterConfig, metrics *WriterMetrics) *BatchWriter {
	if config == nil {
		config = DefaultBatchWriterConfig()
	}

	return &BatchWriter{
		config:      config,
		client:      client,
		queue:       make(chan *Measurement, config.MaxQueueSize),
		batchBuffer: make([]*Measurement, 0, config.BatchSize),
		metrics:     metrics,
		healthy:     true,
		stopChan:    make(chan struct{}),
	}
}

// Start 启动批量写入器
func (w *BatchWriter) Start() {
	w.flushTicker = time.NewTicker(w.config.BatchTimeout)
	w.healthTicker = time.NewTicker(w.config.HealthCheckInterval)

	go w.batchAggregator()
	go w.healthCheckLoop()
}

// Stop 停止批量写入器
func (w *BatchWriter) Stop() {
	close(w.stopChan)
	if w.flushTicker != nil {
		w.flushTicker.Stop()
	}
	if w.healthTicker != nil {
		w.healthTicker.Stop()
	}
	// 刷新剩余数据
	w.flush()
}

// Write 写入单个测量数据（异步，队列满则丢弃并告警）
func (w *BatchWriter) Write(m *Measurement) error {
	select {
	case w.queue <- m:
		w.metrics.IncReceived()
		w.metrics.SetQueueLength(len(w.queue))
		return nil
	default:
		// 队列满，丢弃并告警
		w.metrics.IncDropped()
		logger.Warnf("Batch queue full, dropping measurement: assetId=%s, metricPath=%s", m.AssetID, m.MetricPath)
		return fmt.Errorf("queue full")
	}
}

// WriteBatch 批量写入（用于同一 Topic 多数据点优化）
func (w *BatchWriter) WriteBatch(measurements []*Measurement) error {
	for _, m := range measurements {
		if err := w.Write(m); err != nil {
			// 部分写入失败，记录日志但继续
			logger.Warnf("Failed to write measurement to queue: %v", err)
		}
	}
	return nil
}

// batchAggregator 批量聚合协程
func (w *BatchWriter) batchAggregator() {
	for {
		select {
		case <-w.stopChan:
			return
		case m := <-w.queue:
			w.batchMutex.Lock()
			w.batchBuffer = append(w.batchBuffer, m)
			shouldFlush := len(w.batchBuffer) >= w.config.BatchSize
			w.batchMutex.Unlock()

			if shouldFlush {
				w.flush() // 立即刷新
			}
		case <-w.flushTicker.C:
			w.flush() // 定时刷新（20ms）
		}
	}
}

// flush 批量写入 Datalayers
func (w *BatchWriter) flush() {
	w.batchMutex.Lock()
	if len(w.batchBuffer) == 0 {
		w.batchMutex.Unlock()
		return
	}

	batch := make([]*Measurement, len(w.batchBuffer))
	copy(batch, w.batchBuffer)
	w.batchBuffer = w.batchBuffer[:0] // 清空
	w.batchMutex.Unlock()

	// 检查健康状态
	w.healthyMutex.RLock()
	healthy := w.healthy
	w.healthyMutex.RUnlock()

	if !healthy {
		logger.Warnf("Datalayers unhealthy, skipping batch write (%d measurements)", len(batch))
		return
	}

	// 写入 Datalayers
	startTime := time.Now()
	if err := w.writeToDatalayers(batch); err != nil {
		logger.Errorf("Failed to write batch (%d measurements): %v", len(batch), err)
		w.metrics.IncWriteErrors()
		// 写入失败时，设置 unhealthy（健康检查会恢复）
		w.healthyMutex.Lock()
		w.healthy = false
		w.healthyMutex.Unlock()
	} else {
		latency := time.Since(startTime)
		w.metrics.AddWritten(len(batch))
		w.metrics.WriteLatency = latency
		logger.Debugf("Successfully wrote batch: %d measurements, latency: %v", len(batch), latency)
	}

	w.metrics.SetQueueLength(len(w.queue))
}

// writeToDatalayers 执行批量写入
func (w *BatchWriter) writeToDatalayers(measurements []*Measurement) error {
	if len(measurements) == 0 {
		return nil
	}

	// 构建批量 INSERT SQL
	sql := w.buildBatchInsertSQL(measurements)
	if sql == "" {
		return fmt.Errorf("failed to build insert SQL")
	}

	// 执行 SQL（需要访问 client 的 execute 方法，但它是私有的）
	// 解决方案：在 datalayers.Client 中添加公开的 ExecuteSQL 方法
	_, err := w.client.ExecuteSQL(sql)
	if err != nil {
		return fmt.Errorf("failed to execute batch insert: %w", err)
	}

	return nil
}

// buildBatchInsertSQL 构建批量 INSERT SQL（v2.0：支持 UNS 架构）
func (w *BatchWriter) buildBatchInsertSQL(measurements []*Measurement) string {
	if len(measurements) == 0 {
		return ""
	}

	// 获取数据库和表名
	dbName := w.client.GetDatabase()
	tableName := w.client.GetTable()

	var builder strings.Builder
	// v2.0：新表结构，去掉 point_id，增加 metric_path
	builder.WriteString(fmt.Sprintf("INSERT INTO %s.%s (time, asset_id, metric_path, point_name, point_type, data_type, bool_val, float_val, int_val, string_val) VALUES ",
		dbName, tableName))

	values := make([]string, 0, len(measurements))
	for _, m := range measurements {
		// v2.0：时间戳精度改为毫秒（TIMESTAMP(3)）
		timeMs := m.Time.UnixMilli()

		// 根据 dataType 构建值（v2.0：int8 类型）
		var boolVal, floatVal, intVal, stringVal string = "NULL", "NULL", "NULL", "NULL"

		switch m.DataType {
		case 1: // bool
			if m.BoolVal != nil {
				if *m.BoolVal {
					boolVal = "true"
				} else {
					boolVal = "false"
				}
			}
		case 2: // int
			if m.IntVal != nil {
				intVal = fmt.Sprintf("%d", *m.IntVal)
			}
		case 3: // float
			if m.FloatVal != nil {
				floatVal = fmt.Sprintf("%.10f", *m.FloatVal)
			}
		case 4: // string
			if m.StringVal != nil {
				// SQL 转义
				escaped := strings.ReplaceAll(*m.StringVal, "'", "''")
				stringVal = fmt.Sprintf("'%s'", escaped)
			}
		}

		// 转义字符串字段
		assetID := strings.ReplaceAll(m.AssetID, "'", "''")
		metricPath := strings.ReplaceAll(m.MetricPath, "'", "''")
		pointName := strings.ReplaceAll(m.PointName, "'", "''")
		pointType := strings.ReplaceAll(m.PointType, "'", "''")

		// v2.0：data_type 改为整数类型
		values = append(values, fmt.Sprintf("(%d, '%s', '%s', '%s', '%s', %d, %s, %s, %s, %s)",
			timeMs, assetID, metricPath, pointName, pointType, m.DataType,
			boolVal, floatVal, intVal, stringVal))
	}

	if len(values) == 0 {
		return ""
	}

	builder.WriteString(strings.Join(values, ", "))
	return builder.String()
}

// healthCheckLoop 健康检查循环
func (w *BatchWriter) healthCheckLoop() {
	for {
		select {
		case <-w.stopChan:
			return
		case <-w.healthTicker.C:
			w.healthCheck()
		}
	}
}

// healthCheck 执行健康检查
func (w *BatchWriter) healthCheck() {
	// 检查客户端是否有效
	if !w.client.IsValid() {
		logger.Warnf("Datalayers client is invalid")
		w.healthyMutex.Lock()
		wasHealthy := w.healthy
		w.healthy = false
		w.healthyMutex.Unlock()

		if wasHealthy {
			logger.Error("Datalayers became unhealthy, pausing writes")
		}
		return
	}

	// 尝试执行一个简单查询（使用 HealthCheck 方法）
	err := w.client.HealthCheck()
	if err != nil {
		logger.Warnf("Datalayers health check failed: %v", err)
		w.healthyMutex.Lock()
		wasHealthy := w.healthy
		w.healthy = false
		w.healthyMutex.Unlock()

		if wasHealthy {
			logger.Error("Datalayers became unhealthy, pausing writes")
		}
	} else {
		w.healthyMutex.Lock()
		wasHealthy := w.healthy
		w.healthy = true
		w.healthyMutex.Unlock()

		if !wasHealthy {
			logger.Info("Datalayers recovered, resuming writes")
		}
	}
}

// IsHealthy 检查是否健康
func (w *BatchWriter) IsHealthy() bool {
	w.healthyMutex.RLock()
	defer w.healthyMutex.RUnlock()
	return w.healthy
}

