package ingestion

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/emqx/dataops-backend/pkg/cert"
	"github.com/emqx/dataops-backend/pkg/logger"
	mqtt "github.com/eclipse/paho.mqtt.golang"
)

const (
	QOS0 = iota
	QOS1
	QOS2
)

const (
	MaxReconnectInterval = 3 * time.Second
	ConnectTimeout       = 5 * time.Second
	ConnectRetryInterval = 3 * time.Second
)

// MessageHandler MQTT 消息处理函数类型
type MessageHandler func(topic string, payload []byte)

// MqttClient MQTT 客户端
type MqttClient struct {
	mqtt.Client
	config         *MqttConfig
	messageHandler MessageHandler
	connected      bool
	subscribedTopics map[string]bool
	topicsMutex    sync.RWMutex
}

// NewMqttClient 创建新的 MQTT 客户端
func NewMqttClient(cfg *MqttConfig) (*MqttClient, error) {
	if cfg.Host == "" {
		return nil, errors.New("invalid host for connecting mqtt")
	}

	// 构建地址
	address := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)
	if !strings.Contains(address, "://") {
		if cfg.SSL {
			address = "ssl://" + address
		} else {
			address = "tcp://" + address
		}
	}

	c := &MqttClient{
		config:          cfg,
		subscribedTopics: make(map[string]bool),
	}

	// 创建 MQTT 客户端选项
	opts := mqtt.NewClientOptions().AddBroker(address)
	opts.SetClientID(cfg.ClientID)
	if cfg.ClientID == "" {
		opts.SetClientID(fmt.Sprintf("m1-ingestion-%d", time.Now().UnixNano()))
	}
	opts.SetUsername(cfg.Username)
	opts.SetPassword(cfg.Password)
	opts.SetDefaultPublishHandler(c.defaultMessageHandler)
	opts.SetCleanSession(false)
	opts.SetConnectionLostHandler(c.connectionLostHandler)
	opts.SetOnConnectHandler(c.onConnectHandler)
	opts.SetMaxReconnectInterval(MaxReconnectInterval)
	opts.SetConnectRetryInterval(ConnectRetryInterval)
	opts.SetConnectRetry(true)

	// 配置 TLS
	if cfg.SSL {
		tlsConfig, err := cert.GenTLSConfig(&cert.TlsConfigurationOptions{
			SkipCertVerify:   cfg.InsecureSkipVerify,
			CertificationRaw: cfg.CertificationRaw,
			PrivateKeyRaw:    cfg.PrivateKeyRaw,
			RootCARaw:        cfg.RootCARaw,
		})
		if err != nil {
			return nil, fmt.Errorf("get tls config error: %w", err)
		}
		opts.SetTLSConfig(tlsConfig)
	}

	c.Client = mqtt.NewClient(opts)
	return c, nil
}

// Connect 连接到 MQTT Broker
func (c *MqttClient) Connect() error {
	token := c.Client.Connect()
	switch {
	case !token.WaitTimeout(ConnectTimeout):
		return fmt.Errorf("connect to mqtt timeout")
	case token.Error() != nil:
		return fmt.Errorf("connect to mqtt failed: %w", token.Error())
	}
	c.connected = true
	return nil
}

// TestConnection 测试连接（用于 API）
func TestConnection(cfg *MqttConfig) (bool, string, error) {
	client, err := NewMqttClient(cfg)
	if err != nil {
		return false, "", fmt.Errorf("failed to create client: %w", err)
	}
	defer client.Client.Disconnect(250)

	startTime := time.Now()
	if err := client.Connect(); err != nil {
		return false, "", err
	}
	latency := time.Since(startTime)

	return true, fmt.Sprintf("%dms", latency.Milliseconds()), nil
}

// SetMessageHandler 设置消息处理回调
func (c *MqttClient) SetMessageHandler(handler MessageHandler) {
	c.messageHandler = handler
}

// SubscribeTopics 订阅 Topic 列表
func (c *MqttClient) SubscribeTopics(topics []string) error {
	if !c.connected {
		return errors.New("mqtt client not connected")
	}

	c.topicsMutex.Lock()
	defer c.topicsMutex.Unlock()

	for _, topic := range topics {
		if c.subscribedTopics[topic] {
			continue // 已订阅，跳过
		}

		token := c.Client.Subscribe(topic, byte(c.config.QoS), c.messageHandlerWrapper)
		if token.Wait() && token.Error() != nil {
			logger.Errorf("Failed to subscribe topic %s: %v", topic, token.Error())
			return fmt.Errorf("failed to subscribe topic %s: %w", topic, token.Error())
		}

		c.subscribedTopics[topic] = true
		logger.Debugf("Subscribed to topic: %s", topic)
	}

	logger.Infof("Subscribed to %d topics", len(c.subscribedTopics))
	return nil
}

// RefreshSubscriptions 刷新订阅（点位变更时）
func (c *MqttClient) RefreshSubscriptions(topics []string) error {
	if !c.connected {
		return errors.New("mqtt client not connected")
	}

	c.topicsMutex.Lock()
	defer c.topicsMutex.Unlock()

	// 构建新的 Topic 集合
	newTopicsSet := make(map[string]bool)
	for _, topic := range topics {
		newTopicsSet[topic] = true
	}

	// 取消订阅不再需要的 Topic
	for topic := range c.subscribedTopics {
		if !newTopicsSet[topic] {
			token := c.Client.Unsubscribe(topic)
			if token.Wait() && token.Error() != nil {
				logger.Warnf("Failed to unsubscribe topic %s: %v", topic, token.Error())
			} else {
				delete(c.subscribedTopics, topic)
				logger.Debugf("Unsubscribed from topic: %s", topic)
			}
		}
	}

	// 订阅新的 Topic
	for _, topic := range topics {
		if !c.subscribedTopics[topic] {
			token := c.Client.Subscribe(topic, byte(c.config.QoS), c.messageHandlerWrapper)
			if token.Wait() && token.Error() != nil {
				logger.Errorf("Failed to subscribe topic %s: %v", topic, token.Error())
				continue
			}
			c.subscribedTopics[topic] = true
			logger.Debugf("Subscribed to topic: %s", topic)
		}
	}

	logger.Infof("Refreshed subscriptions: %d topics", len(c.subscribedTopics))
	return nil
}

// messageHandlerWrapper MQTT 消息处理包装器
func (c *MqttClient) messageHandlerWrapper(client mqtt.Client, msg mqtt.Message) {
	if c.messageHandler != nil {
		c.messageHandler(msg.Topic(), msg.Payload())
	}
}

// defaultMessageHandler 默认消息处理器
func (c *MqttClient) defaultMessageHandler(client mqtt.Client, msg mqtt.Message) {
	logger.Debugf("Received message on topic: %s", msg.Topic())
}

// onConnectHandler 连接成功回调
func (c *MqttClient) onConnectHandler(client mqtt.Client) {
	logger.Info("Connected to MQTT broker successfully")
	c.connected = true
}

// connectionLostHandler 连接丢失回调
func (c *MqttClient) connectionLostHandler(client mqtt.Client, err error) {
	logger.Errorf("Lost connection to MQTT broker: %v", err)
	c.connected = false
}

// Stop 停止客户端
func (c *MqttClient) Stop() {
	if c.Client != nil {
		c.topicsMutex.Lock()
		topics := make([]string, 0, len(c.subscribedTopics))
		for topic := range c.subscribedTopics {
			topics = append(topics, topic)
		}
		c.topicsMutex.Unlock()

		if len(topics) > 0 {
			c.Client.Unsubscribe(topics...)
		}
		c.Client.Disconnect(250)
		c.connected = false
	}
}

// IsConnected 检查是否已连接
func (c *MqttClient) IsConnected() bool {
	return c.connected && c.Client.IsConnected()
}

// GetSubscribedTopics 获取已订阅的 Topic 列表
func (c *MqttClient) GetSubscribedTopics() []string {
	c.topicsMutex.RLock()
	defer c.topicsMutex.RUnlock()

	topics := make([]string, 0, len(c.subscribedTopics))
	for topic := range c.subscribedTopics {
		topics = append(topics, topic)
	}
	return topics
}

