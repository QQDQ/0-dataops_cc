package handler

import (
	"fmt"
	"io"
	"net/http"

	"github.com/emqx/dataops-backend/internal/gateway/dal"
	"github.com/emqx/dataops-backend/internal/m1/ingestion"
	"github.com/emqx/dataops-backend/internal/m1/model"
	"github.com/emqx/dataops-backend/pkg/encrypt"
	"github.com/emqx/dataops-backend/pkg/httpresponse"
	"github.com/emqx/dataops-backend/pkg/logger"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// MqttTestRequest 测试连接请求
type MqttTestRequest struct {
	Host              string `json:"host" binding:"required"`
	Port              int    `json:"port" binding:"required"`
	Username          string `json:"username"`
	Password          string `json:"password"`
	ClientID         string `json:"clientId"`
	QoS               int    `json:"qos"`
	SSL               bool   `json:"ssl"`
	InsecureSkipVerify bool   `json:"insecureSkipVerify"`
	CertificationRaw  string `json:"certificationRaw"`
	PrivateKeyRaw     string `json:"privateKeyRaw"`
	RootCARaw         string `json:"rootCARaw"`
}

// MqttConfigRequest 创建/更新配置请求
type MqttConfigRequest struct {
	Name              string `json:"name" binding:"required"`
	Host              string `json:"host" binding:"required"`
	Port              int    `json:"port" binding:"required"`
	Username          string `json:"username"`
	Password          string `json:"password"`
	ClientID          string `json:"clientId"`
	QoS               int    `json:"qos"`
	SSL               bool   `json:"ssl"`
	InsecureSkipVerify bool   `json:"insecureSkipVerify"`
	CertificationRaw  string `json:"certificationRaw"`
	PrivateKeyRaw     string `json:"privateKeyRaw"`
	RootCARaw         string `json:"rootCARaw"`
}

// MqttConfigResponse 配置响应
type MqttConfigResponse struct {
	ID                string `json:"id"`
	Name              string `json:"name"`
	Host              string `json:"host"`
	Port              int    `json:"port"`
	Username          string `json:"username"`
	ClientID          string `json:"clientId"`
	QoS               int    `json:"qos"`
	SSL               bool   `json:"ssl"`
	InsecureSkipVerify bool   `json:"insecureSkipVerify"`
	HasCertification  bool   `json:"hasCertification"`
	HasPrivateKey     bool   `json:"hasPrivateKey"`
	HasRootCA         bool   `json:"hasRootCA"`
	Status            string `json:"status"`
	CreatedAt         string `json:"createdAt"`
	UpdatedAt         string `json:"updatedAt"`
}

// TestMqttConnection 测试 MQTT 连接
func (h *M1Handler) TestMqttConnection(c *gin.Context) {
	var req MqttTestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpresponse.Fail(c, httpresponse.CodeInvalidParams, err.Error())
		return
	}

	// 构建 MqttConfig
	cfg := &ingestion.MqttConfig{
		Host:              req.Host,
		Port:              req.Port,
		Username:          req.Username,
		Password:          req.Password,
		ClientID:          req.ClientID,
		QoS:               byte(req.QoS),
		SSL:               req.SSL,
		InsecureSkipVerify: req.InsecureSkipVerify,
		CertificationRaw:  req.CertificationRaw,
		PrivateKeyRaw:     req.PrivateKeyRaw,
		RootCARaw:         req.RootCARaw,
	}

	// 测试连接
	connected, latency, err := ingestion.TestConnection(cfg)
	if err != nil {
		httpresponse.Fail(c, httpresponse.CodeMQTTConnectionFailed, err.Error())
		return
	}

	httpresponse.Succeed(c, gin.H{
		"connected": connected,
		"latency":   latency,
	})
}

// CreateMqttConfig 创建 MQTT 配置
func (h *M1Handler) CreateMqttConfig(c *gin.Context) {
	var req MqttConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpresponse.Fail(c, httpresponse.CodeInvalidParams, err.Error())
		return
	}

	db := dal.DB()

	// 检查是否已存在配置
	var existing model.MqttConnection
	if err := db.Where("status != ?", "deleted").First(&existing).Error; err == nil {
		httpresponse.Fail(c, httpresponse.CodeResourceExists, "MQTT configuration already exists")
		return
	}

	// 加密密码和证书
	passwordHash, err := encrypt.EncryptString(req.Password)
	if err != nil {
		logger.Errorf("Failed to encrypt password: %v", err)
		httpresponse.Fail(c, httpresponse.CodeInternalError, "Failed to encrypt password")
		return
	}

	certHash, err := encrypt.EncryptString(req.CertificationRaw)
	if err != nil {
		logger.Errorf("Failed to encrypt certification: %v", err)
		httpresponse.Fail(c, httpresponse.CodeInternalError, "Failed to encrypt certification")
		return
	}

	keyHash, err := encrypt.EncryptString(req.PrivateKeyRaw)
	if err != nil {
		logger.Errorf("Failed to encrypt private key: %v", err)
		httpresponse.Fail(c, httpresponse.CodeInternalError, "Failed to encrypt private key")
		return
	}

	caHash, err := encrypt.EncryptString(req.RootCARaw)
	if err != nil {
		logger.Errorf("Failed to encrypt root CA: %v", err)
		httpresponse.Fail(c, httpresponse.CodeInternalError, "Failed to encrypt root CA")
		return
	}

	// 创建配置
	conn := model.MqttConnection{
		ID:                uuid.New().String(),
		Name:              req.Name,
		Host:              req.Host,
		Port:              req.Port,
		Username:          req.Username,
		PasswordHash:      passwordHash,
		ClientID:          req.ClientID,
		QoS:               req.QoS,
		SSL:               req.SSL,
		InsecureSkipVerify: req.InsecureSkipVerify,
		CertificationHash: certHash,
		PrivateKeyHash:    keyHash,
		RootCAHash:        caHash,
		Status:            "disconnected",
	}

	if err := db.Create(&conn).Error; err != nil {
		logger.Errorf("Failed to create mqtt config: %v", err)
		httpresponse.Fail(c, httpresponse.CodeInternalError, "Failed to create configuration")
		return
	}

	// 通知 M1 Service 重新加载配置
	if err := h.reloadM1MqttConfig(); err != nil {
		logger.Warnf("Failed to reload M1 MQTT config: %v", err)
		// 不返回错误，配置已保存成功，只是重新加载失败
	}

	// 返回响应（不包含敏感信息）
	resp := buildMqttConfigResponse(&conn)
	httpresponse.Succeed(c, resp)
}

// UpdateMqttConfig 更新 MQTT 配置
func (h *M1Handler) UpdateMqttConfig(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		httpresponse.Fail(c, httpresponse.CodeInvalidParams, "id is required")
		return
	}

	var req MqttConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpresponse.Fail(c, httpresponse.CodeInvalidParams, err.Error())
		return
	}

	db := dal.DB()

	// 查找配置
	var conn model.MqttConnection
	if err := db.Where("id = ? AND status != ?", id, "deleted").First(&conn).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			httpresponse.Fail(c, httpresponse.CodeResourceNotFound, "Configuration not found")
		} else {
			httpresponse.Fail(c, httpresponse.CodeInternalError, err.Error())
		}
		return
	}

	// 更新字段
	conn.Name = req.Name
	conn.Host = req.Host
	conn.Port = req.Port
	conn.Username = req.Username
	conn.ClientID = req.ClientID
	conn.QoS = req.QoS
	conn.SSL = req.SSL
	conn.InsecureSkipVerify = req.InsecureSkipVerify

	// 如果提供了新密码，加密并更新
	if req.Password != "" {
		passwordHash, err := encrypt.EncryptString(req.Password)
		if err != nil {
			logger.Errorf("Failed to encrypt password: %v", err)
			httpresponse.Fail(c, httpresponse.CodeInternalError, "Failed to encrypt password")
			return
		}
		conn.PasswordHash = passwordHash
	}

	// 如果提供了新证书，加密并更新
	if req.CertificationRaw != "" {
		certHash, err := encrypt.EncryptString(req.CertificationRaw)
		if err != nil {
			logger.Errorf("Failed to encrypt certification: %v", err)
			httpresponse.Fail(c, httpresponse.CodeInternalError, "Failed to encrypt certification")
			return
		}
		conn.CertificationHash = certHash
	}

	if req.PrivateKeyRaw != "" {
		keyHash, err := encrypt.EncryptString(req.PrivateKeyRaw)
		if err != nil {
			logger.Errorf("Failed to encrypt private key: %v", err)
			httpresponse.Fail(c, httpresponse.CodeInternalError, "Failed to encrypt private key")
			return
		}
		conn.PrivateKeyHash = keyHash
	}

	if req.RootCARaw != "" {
		caHash, err := encrypt.EncryptString(req.RootCARaw)
		if err != nil {
			logger.Errorf("Failed to encrypt root CA: %v", err)
			httpresponse.Fail(c, httpresponse.CodeInternalError, "Failed to encrypt root CA")
			return
		}
		conn.RootCAHash = caHash
	}

	if err := db.Save(&conn).Error; err != nil {
		logger.Errorf("Failed to update mqtt config: %v", err)
		httpresponse.Fail(c, httpresponse.CodeInternalError, "Failed to update configuration")
		return
	}

	// 通知 M1 Service 重新加载配置
	if err := h.reloadM1MqttConfig(); err != nil {
		logger.Warnf("Failed to reload M1 MQTT config: %v", err)
		// 不返回错误，配置已保存成功，只是重新加载失败
	}

	// 返回响应
	resp := buildMqttConfigResponse(&conn)
	httpresponse.Succeed(c, resp)
}

// GetMqttConfig 获取 MQTT 配置
func (h *M1Handler) GetMqttConfig(c *gin.Context) {
	db := dal.DB()

	var conn model.MqttConnection
	if err := db.Where("status != ?", "deleted").First(&conn).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			httpresponse.Fail(c, httpresponse.CodeResourceNotFound, "Configuration not found")
		} else {
			httpresponse.Fail(c, httpresponse.CodeInternalError, err.Error())
		}
		return
	}

	resp := buildMqttConfigResponse(&conn)
	httpresponse.Succeed(c, resp)
}

// reloadM1MqttConfig 通知 M1 Service 重新加载 MQTT 配置
func (h *M1Handler) reloadM1MqttConfig() error {
	m1ServiceAddr := h.config.Services.M1Service
	if m1ServiceAddr == "" {
		m1ServiceAddr = "localhost:8001"
	}

	// 内部 HTTP 端口 = gRPC 端口 + 10000
	internalPort := 18001
	url := fmt.Sprintf("http://localhost:%d/internal/v1/mqtt/reload", internalPort)

	req, err := http.NewRequest("POST", url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to call M1 service: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("M1 service returned error: %d, %s", resp.StatusCode, string(body))
	}

	logger.Infof("M1 MQTT config reloaded successfully: %s", string(body))
	return nil
}

// buildMqttConfigResponse 构建响应对象
func buildMqttConfigResponse(conn *model.MqttConnection) *MqttConfigResponse {
	return &MqttConfigResponse{
		ID:                conn.ID,
		Name:              conn.Name,
		Host:              conn.Host,
		Port:              conn.Port,
		Username:          conn.Username,
		ClientID:          conn.ClientID,
		QoS:               conn.QoS,
		SSL:               conn.SSL,
		InsecureSkipVerify: conn.InsecureSkipVerify,
		HasCertification:  conn.CertificationHash != "",
		HasPrivateKey:     conn.PrivateKeyHash != "",
		HasRootCA:         conn.RootCAHash != "",
		Status:            conn.Status,
		CreatedAt:         conn.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt:         conn.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}
}


