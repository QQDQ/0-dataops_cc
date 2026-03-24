package ingestion

import (
	"fmt"

	"github.com/emqx/dataops-backend/internal/m1/dal"
	"github.com/emqx/dataops-backend/internal/m1/datalayers"
	"github.com/emqx/dataops-backend/internal/m1/model"
	"github.com/emqx/dataops-backend/internal/m1/runtime"
	"github.com/emqx/dataops-backend/pkg/config"
	"github.com/emqx/dataops-backend/pkg/encrypt"
	"github.com/emqx/dataops-backend/pkg/logger"
)

// Engine Ingestion Engine（数据接入引擎）
type Engine struct {
	mqttClient    *MqttClient
	topicIndex    *TopicIndex
	parser        *Parser
	batchWriter   *BatchWriter
	cache         *runtime.LatestValueCache
	metrics       *WriterMetrics
	config        *config.Config
	publisher     *MqttPublisher // MQTT 定时发布器
}

// NewEngine 创建新的 Ingestion Engine
func NewEngine(cfg *config.Config, datalayersClient *datalayers.Client, cache *runtime.LatestValueCache) (*Engine, error) {
	metrics := NewWriterMetrics()
	topicIndex := NewTopicIndex()
	parser := NewParser(topicIndex, metrics)
	batchWriter := NewBatchWriter(datalayersClient, nil, metrics)

	engine := &Engine{
		topicIndex:  topicIndex,
		parser:      parser,
		batchWriter: batchWriter,
		cache:       cache,
		metrics:     metrics,
		config:      cfg,
	}

	return engine, nil
}

// Start 启动 Ingestion Engine
func (e *Engine) Start() error {
	// 1. 构建 Topic 索引
	if err := e.topicIndex.BuildIndex(); err != nil {
		return fmt.Errorf("failed to build topic index: %w", err)
	}
	e.topicIndex.Start() // 启动刷新协程

	// 2. 加载 MQTT 配置
	mqttConfig, err := e.loadMqttConfig()
	if err != nil {
		return fmt.Errorf("failed to load mqtt config: %w", err)
	}

	if mqttConfig == nil {
		logger.Warn("No MQTT configuration found, ingestion engine will not start")
		return nil // 没有配置，不启动
	}

	// 3. 创建并连接 MQTT 客户端
	mqttClient, err := NewMqttClient(mqttConfig)
	if err != nil {
		return fmt.Errorf("failed to create mqtt client: %w", err)
	}

	if err := mqttClient.Connect(); err != nil {
		return fmt.Errorf("failed to connect mqtt: %w", err)
	}

	e.mqttClient = mqttClient

	// 4. 设置消息处理回调
	mqttClient.SetMessageHandler(e.handleMessage)

	// 5. 订阅所有 Topic
	topics := e.topicIndex.GetAllTopics()
	if len(topics) > 0 {
		if err := mqttClient.SubscribeTopics(topics); err != nil {
			return fmt.Errorf("failed to subscribe topics: %w", err)
		}
		logger.Infof("Subscribed to %d topics", len(topics))
	}

	// 6. 启动批量写入器
	e.batchWriter.Start()

	// 7. 启动 MQTT 发布器（定时发布设备数据）
	e.publisher = NewMqttPublisher(e.mqttClient, e.cache)
	if err := e.publisher.Start(); err != nil {
		logger.Warnf("Failed to start MQTT publisher: %v (continuing anyway)", err)
	}

	logger.Info("Ingestion Engine started successfully")
	return nil
}

// Stop 停止 Ingestion Engine
func (e *Engine) Stop() {
	// 先停止发布器
	if e.publisher != nil {
		e.publisher.Stop()
	}
	if e.mqttClient != nil {
		e.mqttClient.Stop()
	}
	if e.batchWriter != nil {
		e.batchWriter.Stop()
	}
	logger.Info("Ingestion Engine stopped")
}

// ReloadMqttConfig 重新加载 MQTT 配置并重新连接
func (e *Engine) ReloadMqttConfig() error {
	logger.Info("Reloading MQTT configuration...")

	// 1. 停止旧的 MQTT 客户端
	if e.mqttClient != nil {
		logger.Info("Stopping old MQTT client...")
		e.mqttClient.Stop()
		e.mqttClient = nil
	}

	// 2. 重新加载配置
	mqttConfig, err := e.loadMqttConfig()
	if err != nil {
		return fmt.Errorf("failed to load mqtt config: %w", err)
	}

	if mqttConfig == nil {
		logger.Warn("No MQTT configuration found, MQTT client will remain disconnected")
		return nil // 没有配置，保持断开状态
	}

	// 3. 创建新的 MQTT 客户端
	mqttClient, err := NewMqttClient(mqttConfig)
	if err != nil {
		return fmt.Errorf("failed to create mqtt client: %w", err)
	}

	// 4. 连接 MQTT Broker
	if err := mqttClient.Connect(); err != nil {
		logger.Errorf("Failed to connect mqtt: %v", err)
		// 连接失败，但不返回错误，允许后续重试
		e.mqttClient = mqttClient // 保存客户端引用，以便后续重试
		return fmt.Errorf("failed to connect mqtt: %w", err)
	}

	e.mqttClient = mqttClient

	// 5. 设置消息处理回调
	mqttClient.SetMessageHandler(e.handleMessage)

	// 6. 重新订阅所有 Topic
	topics := e.topicIndex.GetAllTopics()
	if len(topics) > 0 {
		if err := mqttClient.SubscribeTopics(topics); err != nil {
			logger.Errorf("Failed to subscribe topics: %v", err)
			// 订阅失败不影响连接，记录日志即可
		} else {
			logger.Infof("Resubscribed to %d topics", len(topics))
		}
	}

	// 7. 更新发布器的 MQTT 客户端引用
	if e.publisher != nil {
		e.publisher.SetMqttClient(mqttClient)
	}

	logger.Info("MQTT configuration reloaded successfully")
	return nil
}

// handleMessage 处理 MQTT 消息
func (e *Engine) handleMessage(topic string, payload []byte) {
	e.metrics.IncReceived()
	logger.Debugf("Received MQTT message: topic=%s, payload=%s", topic, string(payload))

	// 解析消息
	measurements, err := e.parser.ParseMessage(topic, payload)
	if err != nil {
		logger.Warnf("Failed to parse message on topic %s: %v (payload: %s)", topic, err, string(payload))
		e.metrics.IncDropped()
		return
	}

	if len(measurements) == 0 {
		logger.Debugf("No measurements extracted from topic %s (payload: %s)", topic, string(payload))
		return // 没有匹配的点位
	}

	logger.Debugf("Extracted %d measurement(s) from topic %s", len(measurements), topic)
	for _, m := range measurements {
		var value interface{}
		switch {
		case m.BoolVal != nil:
			value = *m.BoolVal
		case m.IntVal != nil:
			value = *m.IntVal
		case m.FloatVal != nil:
			value = *m.FloatVal
		case m.StringVal != nil:
			value = *m.StringVal
		}
		logger.Debugf("  - Point: %s (assetId=%s, metricPath=%s, value=%v)", m.PointName, m.AssetID, m.MetricPath, value)
	}

	// 批量写入队列
	if err := e.batchWriter.WriteBatch(measurements); err != nil {
		logger.Warnf("Failed to write batch: %v", err)
		e.metrics.IncDropped()
		return
	}

	// 批量更新缓存
	measurementValues := make([]runtime.MeasurementValue, len(measurements))
	for i, m := range measurements {
		measurementValues[i] = m
	}
	e.cache.UpdateBatch(measurementValues)
	logger.Debugf("Successfully processed %d measurement(s) from topic %s", len(measurements), topic)
}

// loadMqttConfig 从数据库加载 MQTT 配置
func (e *Engine) loadMqttConfig() (*MqttConfig, error) {
	db := dal.DB()
	var conn model.MqttConnection
	if err := db.Where("status != ?", "deleted").First(&conn).Error; err != nil {
		// 没有配置
		return nil, nil
	}

	// 解密密码和证书
	password, err := encrypt.DecryptString(conn.PasswordHash)
	if err != nil {
		logger.Errorf("Failed to decrypt password: %v", err)
		return nil, err
	}

	certificationRaw, _ := encrypt.DecryptString(conn.CertificationHash) // 证书可能为空
	privateKeyRaw, _ := encrypt.DecryptString(conn.PrivateKeyHash)      // 私钥可能为空
	rootCARaw, _ := encrypt.DecryptString(conn.RootCAHash)               // CA 可能为空

	return &MqttConfig{
		ID:                conn.ID,
		Name:              conn.Name,
		Host:              conn.Host,
		Port:              conn.Port,
		Username:          conn.Username,
		Password:          password,
		ClientID:          conn.ClientID,
		QoS:               byte(conn.QoS),
		SSL:               conn.SSL,
		InsecureSkipVerify: conn.InsecureSkipVerify,
		CertificationRaw:  certificationRaw,
		PrivateKeyRaw:     privateKeyRaw,
		RootCARaw:         rootCARaw,
	}, nil
}

// RefreshTopicIndex 刷新 Topic 索引（点位变更时调用）
func (e *Engine) RefreshTopicIndex() {
	// 同步刷新索引，确保刷新完成后再订阅
	if err := e.topicIndex.RefreshSync(); err != nil {
		logger.Errorf("Failed to refresh topic index: %v", err)
		return
	}
	// 获取索引统计信息（需要加锁）
	e.topicIndex.mutex.RLock()
	exactCount := len(e.topicIndex.exactMap)
	wildcardCount := len(e.topicIndex.wildcardPatterns)
	e.topicIndex.mutex.RUnlock()
	
	logger.Infof("Topic index refreshed: %d exact topics, %d wildcard patterns",
		exactCount, wildcardCount)

	// 如果 MQTT 客户端已连接，刷新订阅
	if e.mqttClient != nil && e.mqttClient.IsConnected() {
		topics := e.topicIndex.GetAllTopics()
		logger.Infof("Refreshing MQTT subscriptions: %d topics", len(topics))
		if len(topics) > 0 {
			for _, topic := range topics {
				logger.Debugf("  - Topic: %s", topic)
			}
		}
		if err := e.mqttClient.RefreshSubscriptions(topics); err != nil {
			logger.Errorf("Failed to refresh subscriptions: %v", err)
		} else {
			logger.Infof("MQTT subscriptions refreshed successfully: %d topics", len(e.mqttClient.GetSubscribedTopics()))
		}
	} else {
		logger.Warn("MQTT client not connected, skipping subscription refresh")
	}
}

// GetMetrics 获取监控指标
func (e *Engine) GetMetrics() map[string]interface{} {
	return e.metrics.GetMetrics()
}

// GetMqttStatus 获取 MQTT 连接状态
func (e *Engine) GetMqttStatus() map[string]interface{} {
	if e.mqttClient == nil {
		return map[string]interface{}{
			"connected": false,
			"status":    "not_configured",
		}
	}

	status := "disconnected"
	if e.mqttClient.IsConnected() {
		status = "connected"
	}

	result := map[string]interface{}{
		"connected":        e.mqttClient.IsConnected(),
		"status":           status,
		"subscribedTopics": len(e.mqttClient.GetSubscribedTopics()),
	}

	// 添加发布器状态
	if e.publisher != nil {
		result["publishingDevices"] = e.publisher.GetActiveDeviceCount()
	}

	return result
}

// RefreshPublisher 刷新 MQTT 发布器配置（设备增删改时调用）
func (e *Engine) RefreshPublisher() {
	if e.publisher != nil {
		if err := e.publisher.Refresh(); err != nil {
			logger.Errorf("Failed to refresh MQTT publisher: %v", err)
		}
	}
}

