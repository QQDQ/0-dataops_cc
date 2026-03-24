package ingestion

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"time"

	"github.com/emqx/dataops-backend/internal/m1/dal"
	"github.com/emqx/dataops-backend/internal/m1/model"
	"github.com/emqx/dataops-backend/internal/m1/runtime"
	"github.com/emqx/dataops-backend/pkg/logger"
)

// DevicePublishConfig 设备发布配置
type DevicePublishConfig struct {
	DeviceID    string            // 设备 ID
	Namespace   string            // MQTT topic（斜杠分隔，如 factory1/device1）
	Interval    int               // 发布间隔（秒）
	Enabled     bool              // 是否启用
	Name        string            // 设备名称
	Alias       string            // 设备别名
	Description string            // 设备描述
	Metadata    map[string]string // 设备元数据
	Tags        []string          // 设备标签
}

// MqttPublisher MQTT 定时发布器
type MqttPublisher struct {
	mqttClient *MqttClient
	cache      *runtime.LatestValueCache

	// 设备定时器管理
	deviceTimers map[string]context.CancelFunc // deviceID -> cancelFunc
	timersMutex  sync.RWMutex

	// 设备配置缓存
	deviceConfigs map[string]*DevicePublishConfig // deviceID -> config
	configsMutex  sync.RWMutex

	// 控制
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

// NewMqttPublisher 创建新的 MQTT 发布器
func NewMqttPublisher(mqttClient *MqttClient, cache *runtime.LatestValueCache) *MqttPublisher {
	ctx, cancel := context.WithCancel(context.Background())
	return &MqttPublisher{
		mqttClient:    mqttClient,
		cache:         cache,
		deviceTimers:  make(map[string]context.CancelFunc),
		deviceConfigs: make(map[string]*DevicePublishConfig),
		ctx:           ctx,
		cancel:        cancel,
	}
}

// Start 启动发布器
func (p *MqttPublisher) Start() error {
	logger.Info("Starting MQTT Publisher...")

	// 加载所有启用发布的设备
	if err := p.loadDeviceConfigs(); err != nil {
		return err
	}

	// 为每个设备启动定时发布
	p.configsMutex.RLock()
	for deviceID, config := range p.deviceConfigs {
		if config.Enabled {
			p.startDevicePublisher(deviceID, config)
		}
	}
	p.configsMutex.RUnlock()

	logger.Infof("MQTT Publisher started with %d devices", len(p.deviceConfigs))
	return nil
}

// Stop 停止发布器
func (p *MqttPublisher) Stop() {
	logger.Info("Stopping MQTT Publisher...")
	p.cancel()

	// 停止所有设备定时器
	p.timersMutex.Lock()
	for _, cancelFunc := range p.deviceTimers {
		cancelFunc()
	}
	p.deviceTimers = make(map[string]context.CancelFunc)
	p.timersMutex.Unlock()

	p.wg.Wait()
	logger.Info("MQTT Publisher stopped")
}

// Refresh 刷新发布配置（设备增删改时调用）
func (p *MqttPublisher) Refresh() error {
	logger.Info("Refreshing MQTT Publisher configurations...")

	// 重新加载配置
	newConfigs, err := p.loadDeviceConfigsFromDB()
	if err != nil {
		return err
	}

	p.configsMutex.Lock()
	oldConfigs := p.deviceConfigs
	p.deviceConfigs = newConfigs
	p.configsMutex.Unlock()

	// 比较新旧配置，更新定时器
	p.timersMutex.Lock()
	defer p.timersMutex.Unlock()

	// 1. 停止已删除或已禁用的设备
	for deviceID, oldConfig := range oldConfigs {
		newConfig, exists := newConfigs[deviceID]
		if !exists || !newConfig.Enabled {
			if cancelFunc, ok := p.deviceTimers[deviceID]; ok {
				logger.Infof("Stopping publisher for device %s (deleted or disabled)", deviceID)
				cancelFunc()
				delete(p.deviceTimers, deviceID)
			}
		} else if oldConfig.Interval != newConfig.Interval {
			// 间隔变化，重启定时器
			if cancelFunc, ok := p.deviceTimers[deviceID]; ok {
				logger.Infof("Restarting publisher for device %s (interval changed: %d -> %d)",
					deviceID, oldConfig.Interval, newConfig.Interval)
				cancelFunc()
				delete(p.deviceTimers, deviceID)
			}
		}
	}

	// 2. 启动新增或需要重启的设备
	for deviceID, config := range newConfigs {
		if config.Enabled {
			if _, running := p.deviceTimers[deviceID]; !running {
				p.startDevicePublisherLocked(deviceID, config)
			}
		}
	}

	logger.Infof("MQTT Publisher refreshed: %d active devices", len(p.deviceTimers))
	return nil
}

// loadDeviceConfigs 从数据库加载设备配置
func (p *MqttPublisher) loadDeviceConfigs() error {
	configs, err := p.loadDeviceConfigsFromDB()
	if err != nil {
		return err
	}

	p.configsMutex.Lock()
	p.deviceConfigs = configs
	p.configsMutex.Unlock()

	return nil
}

// loadDeviceConfigsFromDB 从数据库读取设备配置
func (p *MqttPublisher) loadDeviceConfigsFromDB() (map[string]*DevicePublishConfig, error) {
	db := dal.DB()
	if db == nil {
		return nil, nil
	}

	var devices []model.AssetNode
	if err := db.Where("type = ?", "device").Find(&devices).Error; err != nil {
		logger.Errorf("Failed to load device configs: %v", err)
		return nil, err
	}

	configs := make(map[string]*DevicePublishConfig)
	for _, device := range devices {
		// 解析元数据
		metadata := make(map[string]string)
		if device.Metadata != "" {
			_ = json.Unmarshal([]byte(device.Metadata), &metadata)
		}

		// 解析标签：MQTT 上报使用知识库关联（KBTags），与前端「知识库关联」一致
		var tags []string
		if device.KBTags != "" {
			_ = json.Unmarshal([]byte(device.KBTags), &tags)
		}
		if tags == nil {
			tags = []string{}
		}

		configs[device.ID] = &DevicePublishConfig{
			DeviceID:    device.ID,
			Namespace:   device.Path,                 // 使用 Path 作为 MQTT topic
			Interval:    device.MqttPublishInterval,
			Enabled:     device.MqttPublishEnabled,
			Name:        device.Name,
			Alias:       device.Alias,
			Description: device.Description,
			Metadata:    metadata,
			Tags:        tags,
		}
	}

	logger.Debugf("Loaded %d device configs from database", len(configs))
	return configs, nil
}

// startDevicePublisher 启动单个设备的发布定时器
func (p *MqttPublisher) startDevicePublisher(deviceID string, config *DevicePublishConfig) {
	p.timersMutex.Lock()
	defer p.timersMutex.Unlock()
	p.startDevicePublisherLocked(deviceID, config)
}

// startDevicePublisherLocked 启动单个设备的发布定时器（已持有锁）
func (p *MqttPublisher) startDevicePublisherLocked(deviceID string, config *DevicePublishConfig) {
	// 如果已有定时器，先停止
	if cancelFunc, ok := p.deviceTimers[deviceID]; ok {
		cancelFunc()
	}

	// 创建设备专属的 context
	ctx, cancelFunc := context.WithCancel(p.ctx)
	p.deviceTimers[deviceID] = cancelFunc

	// 启动发布协程
	p.wg.Add(1)
	go p.publishLoop(ctx, deviceID, config)

	logger.Infof("Started publisher for device %s (namespace=%s, interval=%ds)",
		deviceID, config.Namespace, config.Interval)
}

// publishLoop 单个设备的发布循环
func (p *MqttPublisher) publishLoop(ctx context.Context, deviceID string, config *DevicePublishConfig) {
	defer p.wg.Done()

	// 发布间隔（最小 1 秒）
	interval := config.Interval
	if interval < 1 {
		interval = 10 // 默认 10 秒
	}
	ticker := time.NewTicker(time.Duration(interval) * time.Second)
	defer ticker.Stop()

	// 立即发布一次
	p.publishDeviceDataWithLatestConfig(deviceID)

	for {
		select {
		case <-ctx.Done():
			logger.Debugf("Publisher for device %s stopped", deviceID)
			return
		case <-ticker.C:
			// 每次发布时获取最新配置，确保设备信息更新后能及时反映
			p.publishDeviceDataWithLatestConfig(deviceID)
		}
	}
}

// publishDeviceDataWithLatestConfig 使用最新配置发布设备数据
func (p *MqttPublisher) publishDeviceDataWithLatestConfig(deviceID string) {
	// 从缓存获取最新配置
	p.configsMutex.RLock()
	config, exists := p.deviceConfigs[deviceID]
	p.configsMutex.RUnlock()

	if !exists || config == nil {
		logger.Debugf("Device %s config not found, skipping publish", deviceID)
		return
	}

	p.publishDeviceData(deviceID, config)
}

// publishDeviceData 发布单个设备的数据
func (p *MqttPublisher) publishDeviceData(deviceID string, config *DevicePublishConfig) {
	if p.mqttClient == nil || !p.mqttClient.IsConnected() {
		logger.Debugf("MQTT client not connected, skipping publish for device %s", deviceID)
		return
	}

	if config.Namespace == "" {
		logger.Warnf("Device %s has empty namespace, skipping publish", deviceID)
		return
	}

	// 将 namespace（斜杠分隔）转换为 devicePath（点号分隔）用于缓存查询
	devicePath := strings.ReplaceAll(config.Namespace, "/", ".")

	// 从缓存获取设备所有点位的最新值
	latestValues := p.cache.GetByPrefix(devicePath)
	if len(latestValues) == 0 {
		logger.Debugf("No data in cache for device %s (path=%s)", deviceID, devicePath)
		return
	}

	// 构建发布数据（传入完整的设备配置）
	payload := p.buildPayload(config, devicePath, latestValues)
	if payload == nil {
		return
	}

	// 序列化为 JSON
	jsonData, err := json.Marshal(payload)
	if err != nil {
		logger.Errorf("Failed to marshal payload for device %s: %v", deviceID, err)
		return
	}

	// 发布到 MQTT（使用 namespace 作为 topic）
	topic := config.Namespace
	token := p.mqttClient.Client.Publish(topic, QOS0, false, jsonData)
	if token.Wait() && token.Error() != nil {
		logger.Errorf("Failed to publish to topic %s: %v", topic, token.Error())
		return
	}

	logger.Debugf("Published data to topic %s: %d data points", topic, len(latestValues))
}

// buildPayload 构建发布数据（符合 PRD 文档格式）
func (p *MqttPublisher) buildPayload(config *DevicePublishConfig, devicePath string, latestValues map[string]*runtime.LatestValue) map[string]interface{} {
	// 构建 data 对象（key: 测点名称，value: 测点值）
	data := make(map[string]interface{})

	for metricPath, latest := range latestValues {
		// 提取点位名称（去掉设备路径前缀）
		pointName := metricPath
		if strings.HasPrefix(metricPath, devicePath+".") {
			pointName = metricPath[len(devicePath)+1:]
		}

		// 提取值
		var value interface{}
		switch latest.DataType {
		case 1: // bool
			if latest.BoolVal != nil {
				value = *latest.BoolVal
			}
		case 2: // int
			if latest.IntVal != nil {
				value = *latest.IntVal
			}
		case 3: // float
			if latest.FloatVal != nil {
				value = *latest.FloatVal
			}
		case 4: // string
			if latest.StringVal != nil {
				value = *latest.StringVal
			}
		}

		data[pointName] = value
	}

	if len(data) == 0 {
		return nil
	}

	// 构建完整 payload（符合 PRD 文档格式）
	payload := map[string]interface{}{
		"timestamp":   time.Now().UnixMilli(),
		"type":        "device",
		"name":        config.Name,
		"alias":       config.Alias,
		"namespace":   config.Namespace,
		"devicePath":  devicePath,
		"description": config.Description,
		"data":        data,
		"metadata":    config.Metadata,
		"tags":        config.Tags,
	}

	return payload
}

// SetMqttClient 设置 MQTT 客户端（用于延迟初始化）
func (p *MqttPublisher) SetMqttClient(client *MqttClient) {
	p.mqttClient = client
}

// GetActiveDeviceCount 获取活跃设备数量
func (p *MqttPublisher) GetActiveDeviceCount() int {
	p.timersMutex.RLock()
	defer p.timersMutex.RUnlock()
	return len(p.deviceTimers)
}
