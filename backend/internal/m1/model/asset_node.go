package model

import (
	"time"

	"gorm.io/gorm"
)

// AssetNode 节点模型（用于存储组节点或设备节点）
// 注意：没有独立的"资产节点"概念，只有两种节点类型：
// - 组节点（Group Node）：Type = "group"，可包含子节点
// - 设备节点（Device Node）：Type = "device"，不可包含子节点，是数据的最终载体
type AssetNode struct {
	ID                  string    `gorm:"primaryKey;type:varchar(64)" json:"id"`
	ParentID            *string   `gorm:"type:varchar(64);index" json:"parentId,omitempty"`
	Type                string    `gorm:"type:varchar(16);not null" json:"type"` // "group" or "device"
	Name                string    `gorm:"type:varchar(64);not null" json:"name"`
	Alias               string    `gorm:"type:varchar(64)" json:"alias"`         // 别名，支持中文
	Description         string    `gorm:"type:text" json:"description"`          // 描述
	Path                string    `gorm:"type:varchar(512);index" json:"path"`   // 如 "PlantA/Line1/Robot3"
	Source              string    `gorm:"type:varchar(128)" json:"source"`       // "direct" or "template:{template_id}"
	Metadata            string    `gorm:"type:jsonb" json:"metadata"`            // JSON 格式的元数据
	KBTags              string    `gorm:"type:jsonb" json:"kbTags"`              // JSON 格式的知识库标签数组
	MqttPublishEnabled  bool      `gorm:"default:true" json:"mqttPublishEnabled"`   // 是否启用 MQTT 发布（仅设备节点有效）
	MqttPublishInterval int       `gorm:"default:10" json:"mqttPublishInterval"`    // MQTT 发布间隔（秒，仅设备节点有效）
	CreatedAt           time.Time `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt           time.Time `gorm:"autoUpdateTime" json:"updatedAt"`
}

// TableName 指定表名
func (AssetNode) TableName() string {
	return "asset_nodes"
}

// IotPoint IoT 数据点
type IotPoint struct {
	ID          string    `gorm:"primaryKey;type:varchar(64)" json:"id"`
	OwnerType   string    `gorm:"type:varchar(16);not null;index" json:"ownerType"` // "asset" or "template"
	OwnerID     string    `gorm:"type:varchar(64);not null;index:idx_owner" json:"ownerId"`
	Name        string    `gorm:"type:varchar(64);not null" json:"name"`
	Description string    `gorm:"type:text" json:"description"`                     // 描述
	Type        string    `gorm:"type:varchar(32);not null;index" json:"type"`      // "measurement" / "computed-formula" / "computed-window"
	DataType    string    `gorm:"type:varchar(8);not null" json:"dataType"`        // "1"=bool, "2"=int, "3"=float, "4"=string
	Mapping     string    `gorm:"type:varchar(512);index" json:"mapping"`           // MQTT Topic 或公式
	PayloadPath string    `gorm:"type:varchar(256)" json:"payloadPath"`            // JSONPath，如 "tag1" 或 "$.value.temp"
	Config      string    `gorm:"type:jsonb" json:"config"`                         // JSON 格式的配置（公式、窗口参数等）
	Enabled     bool      `gorm:"default:true;index" json:"enabled"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime" json:"updatedAt"`
}

// TableName 指定表名
func (IotPoint) TableName() string {
	return "iot_points"
}

// MqttConnection MQTT 连接配置
type MqttConnection struct {
	ID                string    `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	Name              string    `gorm:"type:varchar(64);not null" json:"name"`
	Host              string    `gorm:"type:varchar(256);not null" json:"host"`
	Port              int       `gorm:"not null" json:"port"`
	Username          string    `gorm:"type:varchar(128)" json:"username"`
	PasswordHash      string    `gorm:"type:varchar(512)" json:"-"` // 加密存储，不返回
	ClientID          string    `gorm:"type:varchar(128)" json:"clientId"`
	QoS               int       `gorm:"default:0" json:"qos"`
	SSL               bool      `gorm:"default:false" json:"ssl"`
	InsecureSkipVerify bool     `gorm:"default:false" json:"insecureSkipVerify"`
	CertificationHash string    `gorm:"type:text" json:"-"` // Base64 编码的证书，加密存储
	PrivateKeyHash    string    `gorm:"type:text" json:"-"` // Base64 编码的私钥，加密存储
	RootCAHash        string    `gorm:"type:text" json:"-"` // Base64 编码的 CA，加密存储
	Status            string    `gorm:"type:varchar(32);default:'disconnected'" json:"status"` // connected/disconnected/error
	CreatedAt         time.Time `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt         time.Time `gorm:"autoUpdateTime" json:"updatedAt"`
}

// TableName 指定表名
func (MqttConnection) TableName() string {
	return "mqtt_connections"
}

// BeforeCreate 创建前钩子
func (m *MqttConnection) BeforeCreate(tx *gorm.DB) error {
	if m.ID == "" {
		// 如果未设置 ID，使用 UUID（需要数据库支持 gen_random_uuid()）
		// 或者在这里生成 UUID
	}
	return nil
}

