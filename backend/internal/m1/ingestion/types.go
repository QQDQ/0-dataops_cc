package ingestion

import "time"

// Measurement 测量数据（v2.0：支持 UNS 架构）
type Measurement struct {
	Time       time.Time
	AssetID    string
	MetricPath string // v2.0 新增：UNS 路径，如 "factory1.workshop1.device1.temp"
	PointName  string
	PointType  string // "measurement" / "computed-formula" / "computed-window"
	DataType   int8   // v2.0 优化：1=bool, 2=int, 3=float, 4=string
	BoolVal    *bool
	FloatVal   *float64
	IntVal     *int64
	StringVal  *string
}

// GetAssetID 实现 MeasurementValue 接口
func (m *Measurement) GetAssetID() string {
	return m.AssetID
}

// GetMetricPath 获取 UNS 路径（v2.0 新增）
func (m *Measurement) GetMetricPath() string {
	return m.MetricPath
}

// GetValue 实现 MeasurementValue 接口（v2.0：适配 int8 类型）
func (m *Measurement) GetValue() interface{} {
	switch m.DataType {
	case 1: // bool
		return m.BoolVal
	case 2: // int
		return m.IntVal
	case 3: // float
		return m.FloatVal
	case 4: // string
		return m.StringVal
	default:
		return nil
	}
}

// GetTimestamp 实现 MeasurementValue 接口
func (m *Measurement) GetTimestamp() time.Time {
	return m.Time
}

// GetDataType 实现 MeasurementValue 接口（v2.0：返回 int8）
func (m *Measurement) GetDataType() int8 {
	return m.DataType
}

// PointRef 点位引用（用于 Topic 索引，v2.0）
type PointRef struct {
	AssetID    string // 设备节点 ID
	AssetPath  string // v2.0 新增：设备命名空间（如 "factory1/workshop1/device1"）
	PointName  string
	PointType  string // "measurement" / "computed-formula" / "computed-window"
	DataType   int8   // v2.0 优化：1=bool, 2=int, 3=float, 4=string
	JSONPath   string // 从 Payload 提取值的路径（如 "tag1" 或 "$.value.temp"）
	MetricPath string // v2.0 新增：预计算的 UNS 路径（如 "factory1.workshop1.device1.temp"）
}

// WildcardPattern 通配符模式
type WildcardPattern struct {
	Pattern string      // MQTT 通配符模式（如 "factory/+/device/+/temp"）
	Points  []PointRef
}

// MqttConfig MQTT 连接配置
type MqttConfig struct {
	ID              string
	Name            string
	Host            string
	Port            int
	Username        string
	Password        string
	ClientID        string
	QoS             byte
	SSL             bool
	InsecureSkipVerify bool   // 是否跳过证书验证
	CertificationRaw string   // Base64 编码的客户端证书
	PrivateKeyRaw    string   // Base64 编码的客户端私钥
	RootCARaw        string   // Base64 编码的 CA 根证书
}

