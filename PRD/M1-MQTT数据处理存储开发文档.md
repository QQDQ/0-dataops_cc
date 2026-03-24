# M1 MQTT 数据处理存储 - 开发文档

> 版本：v1.0  
> 适用范围：M1 - 工业数据建模（UNS Engine）模块  
> 目标：详细记录 MQTT 测量数据处理与存储的完整实现逻辑

---

## 1. 功能概述

M1 的 Ingestion Engine 负责：
- 从 EMQX MQTT Broker 接收测量数据
- 解析 MQTT 消息（Topic + JSON Payload）
- 根据点位配置映射到对应的数据点
- 批量写入 Datalayers 时序库
- 更新内存中的最新值缓存（UNS Runtime）

---

## 2. 核心组件设计

### 2.1 MQTT 客户端管理 (`internal/m1/ingestion/mqtt_client.go`)

**职责**：
- 连接 EMQX Broker（配置从 PostgreSQL 读取）
- 订阅管理：根据启用的测量点位汇总 Topic 列表（≤ 1000 条）
- 消息接收：设置消息回调处理器
- 连接状态管理：重连、健康检查

**关键方法**：
- `NewMqttClient(cfg *MqttConfig)` - 创建客户端
- `Connect()` - 连接到 EMQX
- `SubscribeTopics(topics []string)` - 订阅 Topic 列表
- `SetMessageHandler(handler MessageHandler)` - 设置消息处理回调
- `TestConnection(cfg *MqttConfig)` - 测试连接（用于 API）
- `Start()` / `Stop()` - 启动/停止
- `RefreshSubscriptions(topics []string)` - 刷新订阅（点位变更时）

**TLS 证书处理**：
- 使用 `pkg/cert.GenTLSConfig()` 生成 TLS 配置
- 证书字段为 Base64 编码的字符串，需要解码后使用
- 如果 `ssl=true` 但未提供证书，使用系统默认 CA
- 如果 `insecureSkipVerify=true`，跳过证书验证
- 地址处理：如果地址不包含 `://` 且启用 SSL，自动添加 `ssl://` 前缀

**依赖**：
- `github.com/eclipse/paho.mqtt.golang` - MQTT 客户端库
- `pkg/cert` - TLS 证书处理包（参考参考项目实现）

---

### 2.2 Topic 映射索引 (`internal/m1/ingestion/topic_index.go`)

**职责**：
- 维护 Topic → 点位列表的映射
- 支持通配符 Topic 匹配（如 `factory/+/device/+/temp`）
- 点位元数据缓存

**数据结构**：
```go
type TopicIndex struct {
    // 精确匹配：topic -> []PointRef
    exactMap map[string][]PointRef
    
    // 通配符匹配：pattern -> []PointRef（使用 MQTT 通配符语法）
    wildcardPatterns []WildcardPattern
    
    // 点位元数据缓存：pointId -> PointMetadata
    pointMetadataCache map[string]*PointMetadata
    
    mutex sync.RWMutex
    
    // 点位变更通知 Channel（用于实时刷新）
    refreshChan chan struct{}
}

type PointRef struct {
    AssetID   string  // 设备节点 ID
    PointID   string  // 点位 ID
    PointName string
    PointType string  // "measurement"
    DataType  int8    // 运行时类型：1=bool, 2=int, 3=float, 4=string（仅支持此四种）
    JSONPath  string  // 从 Payload 提取值的路径（如 "$.tag1"）
}

type WildcardPattern struct {
    Pattern string      // MQTT 通配符模式（如 "factory/+/device/+/temp"）
    Points  []PointRef
}
```

**关键方法**：
- `BuildIndex()` - 从 PostgreSQL 加载所有启用的测量点位，构建索引
- `FindPointsByTopic(topic string)` - 根据 Topic 查找对应的点位列表（支持通配符匹配）
- `Refresh()` - 触发索引刷新（点位变更时调用）
- `refreshLoop()` - 后台协程：监听刷新信号，重新构建索引

**索引构建逻辑**：
1. 从 PostgreSQL `iot_points` 表查询所有 `type='measurement'` 且 `enabled=true` 的点位
2. 解析 `mapping` 字段（MQTT Topic），区分精确匹配和通配符
3. 构建 `exactMap` 和 `wildcardPatterns`
4. 缓存点位元数据（`pointMetadataCache`）

---

### 2.3 消息解析器 (`internal/m1/ingestion/parser.go`)

**职责**：
- 解析 MQTT 消息的 Payload（JSON）
- 根据 JSONPath 提取值
- 类型转换（根据 dataType）
- **优化**：同一 Topic 的多个点位，只解析一次 JSON

**关键方法**：
- `ParseMessage(topic string, payload []byte) ([]*Measurement, error)` - 解析消息：内部根据 topic 从 TopicIndex 查找点位列表，逐点提取并校验后返回测量数据列表；JSON 解析失败时返回 error，整条消息丢弃
- `ExtractValue(jsonData interface{}, jsonPath string, dataType string) (interface{}, error)` - 从 JSON 中按 JSONPath 提取值并按 dataType 转换

**处理流程**：
1. 解析 JSON Payload（失败则返回 error，Engine 丢弃整条消息并 IncDropped）
2. TopicIndex.FindPointsByTopic(topic) 获取该 Topic 对应的点位列表；若无匹配点位则返回 nil, nil
3. 遍历点位列表，对每个点位：
   - ExtractValue：JSONPath 提取 + convertValue 类型转换
   - 若提取/转换失败或 value 为 nil，该点位跳过（记录警告日志并更新校验失败指标）
   - 按 point.DataType 做类型断言，若不匹配则该点位跳过
   - 成功则构建 Measurement 并入列表
4. 返回所有成功提取的测量数据

#### 2.3.1 JSONPath 解析规范

**概述**：
IoT 点位通过 `jsonPath` 字段（对应数据库 `iot_points.payload_path`）指定从 MQTT Payload 中提取值的路径。系统使用 `github.com/PaesslerAG/jsonpath` 库实现 JSONPath 解析，支持标准 JSONPath 语法。

**JSONPath 基本语法**：

| 语法元素 | 说明 | 示例 |
|---------|------|------|
| `$` | 根元素，表示 JSON 数据的根节点 | `$` |
| `.` | 点运算符，用于访问子元素 | `$.device` |
| `[]` | 方括号运算符，用于访问数组元素或属性 | `$.device.sensors[0]` 或 `$.device['id']` |
| `*` | 通配符，匹配所有元素或属性 | `$.device.sensors[*]` |
| `..` | 递归下降运算符，递归搜索所有层级的属性 | `$..value` |
| `[?(<expression>)]` | 过滤器，用于筛选数组中的元素 | `$.sensors[?(@.type=='temperature')]` |

**支持的 JSONPath 示例**：

假设有以下 JSON Payload：
```json
{
  "device": {
    "id": "sensor001",
    "sensors": [
      {"type": "temperature", "value": 25.5},
      {"type": "humidity", "value": 60.0}
    ],
    "metadata": {
      "location": {
        "room": "301",
        "floor": 3
      }
    }
  },
  "timestamp": 1234567890,
  "status": "active"
}
```

| JSONPath | 提取的值 | 说明 | 适用场景 |
|---------|---------|------|---------|
| `$.device.id` | `"sensor001"` | 嵌套对象属性 | 提取设备 ID |
| `$.device.sensors[0].value` | `25.5` | 数组 + 嵌套对象 | 提取第一个传感器的值 |
| `$.device.sensors[*].value` | `[25.5, 60.0]` | 提取所有传感器的值 | **注意**：返回数组，需要单个值时使用索引 |
| `$..value` | `[25.5, 60.0]` | 递归查找所有 `value` 属性 | 查找所有层级的同名属性 |
| `$.device.metadata.location.room` | `"301"` | 深层嵌套 | 提取深层嵌套的属性值 |
| `$.timestamp` | `1234567890` | 根级别属性 | 提取根级别的简单属性 |
| `$.status` | `"active"` | 根级别字符串 | 提取根级别的字符串属性 |
| `$` | 整个 JSON 对象 | 返回根对象 | 特殊场景：需要整个对象时使用 |
| `$.device.sensors[?(@.type=='temperature')].value` | `[25.5]` | 过滤器表达式 | 根据条件筛选数组元素 |

**常用场景示例**：

1. **简单扁平结构**：
   ```json
   {"temperature": 25.5, "humidity": 60.0, "pressure": 1013.25}
   ```
   - `$.temperature` → `25.5`
   - `$.humidity` → `60.0`
   - `$.pressure` → `1013.25`

2. **嵌套对象结构**：
   ```json
   {"data": {"temp": 25.5, "hum": 60.0}, "ts": 1234567890}
   ```
   - `$.data.temp` → `25.5`
   - `$.data.hum` → `60.0`
   - `$.ts` → `1234567890`

3. **数组结构**：
   ```json
   {"sensors": [{"id": 1, "value": 25.5}, {"id": 2, "value": 60.0}]}
   ```
   - `$.sensors[0].value` → `25.5`（第一个传感器值）
   - `$.sensors[1].value` → `60.0`（第二个传感器值）
   - `$.sensors[*].value` → `[25.5, 60.0]`（所有传感器值，**返回数组**）

**类型转换规则**：

系统会根据点位配置的 `dataType` 自动进行类型转换：

| dataType | 类型 | 转换规则 | 示例 |
|---------|------|---------|------|
| `"1"` | Boolean | - `true`/`false` 直接使用<br>- 数字：非 0 为 `true`，0 为 `false`<br>- 字符串：`"true"`/`"false"` 解析为布尔值 | `1` → `true`, `0` → `false`, `"true"` → `true` |
| `"2"` | Integer | - 整数直接使用<br>- 浮点数截断为整数<br>- 字符串解析为整数 | `25.5` → `25`, `"123"` → `123` |
| `"3"` | Double | - 浮点数直接使用<br>- 整数转换为浮点数<br>- 字符串解析为浮点数 | `25` → `25.0`, `"25.5"` → `25.5` |
| `"4"` | String | - 字符串直接使用<br>- 其他类型转换为字符串 | `25.5` → `"25.5"`, `true` → `"true"` |

**注意事项**：

1. **JSONPath 格式兼容性**：
   - **标准格式**（推荐）：必须以 `$` 开头，如 `$.device.id`、`$.values.temp`
   - **兼容格式**：系统也支持不带 `$` 的写法，如 `device.id`、`values.temp`（自动等价于 `$.device.id`、`$.values.temp`）
   - 建议使用标准格式（带 `$`），但两种格式都能正常工作

2. **空 JSONPath 或 `$` 的特殊处理**：
   - 如果 `jsonPath` 为空字符串或 `"$"`，系统会返回整个 JSON 对象
   - 此时需要确保 `dataType` 为 `String`，系统会将整个对象序列化为 JSON 字符串

3. **数组返回值的处理**：
   - 使用 `[*]` 或 `..` 可能返回数组（如 `[]interface{}`）
   - 当前实现：若 JSONPath 返回数组，类型转换会失败，该点位被跳过，不做“取第一个元素”
   - 若点位期望单个值，应使用索引访问（如 `$.sensors[0].value`）

4. **类型转换失败**：
   - 如果 JSONPath 提取的值无法转换为目标类型，该点位的数据会被跳过
   - 系统会记录警告日志：`Failed to extract value for point X (JSONPath: Y)`

5. **空值处理**：
   - 如果 JSONPath 提取的值为 `null`，该点位的数据会被跳过
   - 系统不会写入 `null` 值到数据库

6. **性能优化**：
   - 同一 Topic 的多个点位共享一次 JSON 解析结果
   - 建议使用精确的 JSONPath（避免使用 `..` 递归搜索，除非必要）

**最佳实践**：

1. **优先使用精确路径**：
   - ✅ `$.device.temperature`（精确路径）
   - ⚠️ `$..temperature`（递归搜索，性能较差）

2. **避免深层嵌套**：
   - 如果可能，建议设备端发送扁平化的 JSON 结构
   - 深层嵌套会增加 JSONPath 复杂度

3. **数组访问使用索引**：
   - ✅ `$.sensors[0].value`（明确索引）
   - ⚠️ `$.sensors[*].value`（返回数组，需要额外处理）

4. **类型匹配**：
   - 确保 JSONPath 提取的值类型与 `dataType` 匹配或可转换
   - 例如：`$.temperature` 提取的值应该是数字类型，而不是字符串 `"25.5"`

5. **测试 JSONPath**：
   - 在配置点位前，建议使用在线 JSONPath 测试工具验证路径是否正确
   - 或使用 MQTT 测试连接功能验证数据提取

#### 2.3.2 数据类型与校验规则

**支持的数据类型（仅 4 种）**：

| 存储值 | 前端显示 | 说明 | 运行时 dataType (int8) |
|--------|----------|------|------------------------|
| "1" | Boolean | 布尔 | 1 |
| "2" | Integer | 整型 | 2 |
| "3" | Double | 浮点 | 3 |
| "4" | String | 字符串 | 4 |

- 前端配置 IoT 点位时仅提供上述四种选项（不提供 Struct 等）；数据库 `iot_points.data_type` 存 "1"～"4"，运行时 TopicIndex/Parser 使用 int8 的 1～4。
- 未知 dataType 在构建索引时会被默认为 3（Double），建议在创建/更新点位时校验仅允许 "1"～"4"。

**校验发生位置**：
- 校验无独立模块，在 `ParseMessage` 内完成：先 `ExtractValue`（JSONPath 提取 + `convertValue` 类型转换），再按 `point.DataType` 做类型断言并写入 `Measurement`。任一环节不通过则该点位被跳过。

**通过条件（需全部满足）**：
1. JSON 解析成功（整条消息级别）
2. 该 Topic 有匹配点位
3. JSONPath 提取成功且返回值非 nil
4. `convertValue` 返回 (v, nil) 且 v 非 nil
5. 与配置的 dataType 类型匹配（Boolean 需 bool，Integer 需 int64/float64，Double 需 float64/int64，String 任意并转为 string）

**不通过情形与处理**：

| 情形 | 处理 | 是否写库/缓存 |
|------|------|----------------|
| Payload 非合法 JSON | 返回 error，Engine 整条丢弃，IncDropped | 否 |
| Topic 无匹配点位 | 返回 nil, nil，不增加丢弃计数 | 否 |
| JSONPath 不存在或出错 | 该点位跳过，Warnf，IncPointsSkippedJsonPath | 否 |
| convertValue 失败（如非法字符串转 int） | 该点位跳过，Warnf，IncPointsSkippedConvert | 否 |
| 提取值为 null | 该点位跳过，IncPointsSkippedNull | 否 |
| 类型断言不匹配 | 该点位跳过，Warnf，IncPointsSkippedTypeMismatch | 否 |
| JSONPath 返回数组 | 转换失败，该点位跳过（不取首元素） | 否 |

**类型转换实现说明**：
- `convertToBool` / `convertToInt64` / `convertToFloat64` / `convertToString` 需按具体类型安全转换（避免 type switch 中错误断言导致 panic），支持 JSON 常见类型及字符串解析。

---

### 2.4 批量写入器 (`internal/m1/ingestion/batch_writer.go`)

**职责**：
- 批量聚合测量数据
- 定时/数量触发批量写入 Datalayers
- Datalayers 健康检查
- 监控指标收集

**配置项**：
```go
type BatchWriterConfig struct {
    BatchSize          int           // 批量大小，默认 1000
    BatchTimeout       time.Duration // 批量超时，固定 20ms
    MaxQueueSize       int           // 队列最大长度（条数），默认 10000
    HealthCheckInterval time.Duration // Datalayers 健康检查间隔，固定 15s
}
```

**数据结构**：
```go
type BatchWriter struct {
    config           *BatchWriterConfig
    datalayersClient *datalayers.Client
    queue            chan *Measurement  // 有界队列
    batchBuffer      []*Measurement     // 当前批次
    batchMutex       sync.Mutex
    flushTicker      *time.Ticker      // 定时刷新（20ms）
    healthTicker     *time.Ticker      // 健康检查（15s）
    metrics          *WriterMetrics    // 监控指标
    healthy          bool              // Datalayers 健康状态
    healthyMutex     sync.RWMutex
}
```

**关键方法**：
- `Write(m *Measurement)` - 写入单个测量数据（异步，队列满则丢弃并告警）
- `WriteBatch(measurements []*Measurement)` - 批量写入（用于同一 Topic 多数据点优化）
- `batchAggregator()` - 批量聚合协程（定时 20ms + 数量触发 1000 条）
- `flush()` - 批量写入 Datalayers
- `writeToDatalayers(measurements []*Measurement)` - 执行批量写入
- `healthCheck()` - Datalayers 健康检查（15 秒间隔）

**批量写入策略**：
1. **触发条件**（满足任一即写入）：
   - 批量大小达到 1000 条
   - 定时器触发（20ms，即使只有 1 条也写入）

2. **队列满策略**：
   - 队列满时丢弃消息，记录告警日志
   - 更新监控指标（`MessagesDropped`）

3. **写入失败处理**：
   - 记录错误日志
   - 不重试（避免阻塞）
   - 更新监控指标（`WriteErrors`）

4. **健康检查**：
   - 每 15 秒检查一次 Datalayers 连接
   - 失败时设置 `healthy=false`，暂停写入并告警
   - 恢复时设置 `healthy=true`，恢复写入

**时间戳处理**：
- 使用服务器时间（`time.Now()`）
- 精度统一为毫秒：`time.Now().Truncate(time.Millisecond)`
- 写入 Datalayers 时，时间戳字段为 `TIMESTAMP(9)`（纳秒精度），但实际值为毫秒

---

### 2.5 最新值缓存 (`internal/m1/runtime/cache.go`)

**职责**：
- 内存中维护所有点位的最新值
- 提供高性能查询接口
- 每个点位独立时间戳（因为可能不同步上报）

**数据结构**：
```go
type LatestValue struct {
    Value     interface{}   // 实际值（根据 DataType）
    Timestamp time.Time     // 该点位最后更新时间（毫秒精度）
    Quality   string        // 数据质量（可选，如 "good", "bad"）
}

type LatestValueCache struct {
    // pointId -> LatestValue
    cache sync.Map
    
    // assetId -> []pointId（用于快速查询设备所有点位）
    assetPoints sync.Map  // map[string][]string
    
    mutex sync.RWMutex
}
```

**关键方法**：
- `Update(pointId string, value interface{}, timestamp time.Time)` - 更新单个点位最新值
- `UpdateBatch(measurements []*Measurement)` - 批量更新（用于优化）
- `Get(pointId string)` - 获取单个点位最新值
- `GetByAsset(assetId string)` - 获取设备所有点位最新值
- `LoadFromDatalayers(assetId string)` - 从 Datalayers 加载最新值（服务启动时，可选）

**时间戳处理**：
- 每个点位保存独立的时间戳（因为一条 MQTT 消息可能只包含部分点位）
- 时间戳精度为毫秒

---

### 2.6 监控指标 (`internal/m1/ingestion/metrics.go`)

**职责**：
- 收集和暴露监控指标
- 支持 Prometheus 格式（后续集成）

**指标定义**：
```go
type WriterMetrics struct {
    // 消息接收
    MessagesReceived  int64  // 接收到的 MQTT 消息数
    MessagesDropped  int64  // 丢弃的消息数（队列满、JSON 解析错误等整条丢弃）
    
    // 数据写入
    MeasurementsWritten int64  // 写入的测量数据条数
    WriteErrors        int64  // 写入错误次数
    WriteLatency       time.Duration  // 写入延迟（P50/P95/P99，后续实现）
    
    // 批量统计
    BatchCount         int64  // 批量写入次数
    AvgBatchSize       float64 // 平均批量大小
    
    // 队列状态
    QueueLength        int64  // 当前队列长度
    MaxQueueLength     int64  // 历史最大队列长度
    
    // 校验失败（按原因统计，便于排查某点无数据）
    PointsSkippedJsonPath      int64  // JSONPath 提取失败被跳过的点位数
    PointsSkippedConvert       int64  // 类型转换失败被跳过的点位数
    PointsSkippedTypeMismatch  int64  // 类型断言不匹配被跳过的点位数
    PointsSkippedNull          int64  // 空值（null/缺失）被跳过的点位数
    
    mutex sync.RWMutex
}
```

**关键方法**：
- `IncReceived()` - 增加接收消息计数
- `IncDropped()` - 增加丢弃消息计数
- `AddWritten(count int)` - 增加写入数据计数
- `IncWriteErrors()` - 增加写入错误计数
- `SetQueueLength(length int)` - 设置队列长度
- `IncPointsSkippedJsonPath()` / `IncPointsSkippedConvert()` / `IncPointsSkippedTypeMismatch()` / `IncPointsSkippedNull()` - 增加对应校验失败计数
- `GetMetrics()` - 获取所有指标（用于 API 查询）

---

## 3. 数据流与处理流程

### 3.1 服务启动初始化

**实现位置**：`internal/m1/server.go` → `NewServer()`

```
1. 初始化数据库连接（PostgreSQL）
   - 调用 dal.Init(cfg)
   - 执行数据库迁移（创建表结构）
   - 如果失败，服务无法启动

2. 初始化 Datalayers 客户端
   - 创建 Datalayers 连接
   - 确保数据库和表存在（CREATE DATABASE IF NOT EXISTS / CREATE TABLE IF NOT EXISTS）
   - 设置表 TTL
   - 如果失败，记录警告但允许服务启动

3. 创建最新值缓存（LatestValueCache）
   - runtime.NewLatestValueCache()

4. 创建 Ingestion Engine
   - ingestion.NewEngine(cfg, datalayersClient, cache)
   - 如果 Datalayers 客户端创建失败，Engine 为 nil

5. 启动 Ingestion Engine
   - engine.Start()
   - 内部流程：
     a. 构建 Topic 索引（从 PostgreSQL 加载点位）
     b. 启动索引刷新协程
     c. 加载 MQTT 配置（从 PostgreSQL）
     d. 创建并连接 MQTT 客户端
     e. 订阅所有 Topic
     f. 启动批量写入器

6. 初始化业务逻辑层（Logic Service）
   - logic.NewService(cfg, engine, cache)
   - 保存 engine 和 cache 引用，供后续使用

7. 启动内部 HTTP 服务器（供 Gateway 调用）
   - 端口：gRPC 端口 + 10000（如 8001 + 10000 = 18001）
   - 提供内部接口：
     * GET /internal/v1/cache/latest/:assetId
     * GET /internal/v1/cache/latest/point/:pointId

8. 启动 gRPC 服务器
   - 监听配置的端口（默认 8001）
```

### 3.2 MQTT 消息接收与处理

```
1. MQTT 消息到达 → MessageHandler 回调
   - Topic: "factory/z1/device-001/temp"
   - Payload: {"tag1": 10.5, "tag2": 20.3, "tag3": true}

2. 解析 JSON Payload
   - 如果解析失败（非 JSON 格式），丢弃并记录日志
   - 更新指标：MessagesDropped++

3. 查找 Topic 对应的点位列表
   - TopicIndex.FindPointsByTopic(topic)
   - 支持精确匹配和通配符匹配
   - 返回 []PointRef

4. 批量提取值（优化：一次 JSON 解析，多个 JSONPath）
   - 遍历点位列表
   - 对每个点位：
     * 使用 JSONPath 提取值（如 "tag1"）
     * 类型转换（根据 dataType）
     * 构建 Measurement 对象
   - 返回 []Measurement

5. 批量写入队列
   - BatchWriter.WriteBatch(measurements)
   - 如果队列满，丢弃并告警
   - 更新指标：MessagesReceived++

6. 更新最新值缓存
   - LatestValueCache.UpdateBatch(measurements)
   - 每个点位独立时间戳
```

### 3.3 批量写入 Datalayers

```
1. 批量聚合器触发
   - 定时触发：20ms（即使只有 1 条也写入）
   - 数量触发：达到 1000 条

2. 从队列中取出批量数据
   - 加锁，复制 batchBuffer
   - 清空 batchBuffer

3. 检查 Datalayers 健康状态
   - 如果 unhealthy，跳过写入，记录告警
   - 如果 healthy，继续写入

4. 构建批量 INSERT SQL
   - 时间戳统一为毫秒精度
   - 根据 dataType 填充对应字段（bool_val/float_val/int_val/string_val）

5. 执行批量写入 Datalayers
   - 使用 Datalayers Client 的批量写入方法
   - 记录写入延迟

6. 写入成功
   - 更新指标：MeasurementsWritten += count
   - 记录日志

7. 写入失败
   - 记录错误日志
   - 更新指标：WriteErrors++
   - 不重试
```

### 3.4 点位变更实时刷新

**实现位置**：
- `internal/m1/logic/service.go` → `RefreshTopicIndex()`
- `internal/m1/ingestion/engine.go` → `RefreshTopicIndex()`
- `internal/m1/ingestion/topic_index.go` → `Refresh()` / `refreshLoop()`

**流程**：
```
1. 点位 CRUD 操作（通过 API）
   - 更新 PostgreSQL 数据库
   - 调用 logic.Service.RefreshTopicIndex()

2. Logic Service 触发索引刷新
   - 调用 engine.RefreshTopicIndex()
   - 如果 engine 为 nil，跳过

3. Engine 触发索引刷新
   - 调用 topicIndex.Refresh()
   - 发送信号到 refreshChan（非阻塞）

4. TopicIndex 后台协程接收刷新信号
   - refreshLoop() 监听 refreshChan
   - 重新构建索引：
     * 从 PostgreSQL 重新加载点位
     * 重建 exactMap 和 wildcardPatterns
     * 更新 pointMetadataCache

5. 重新订阅 Topic（如果 MQTT 客户端已连接）
   - 汇总新的 Topic 列表
   - 调用 MQTT 客户端刷新订阅
   - 取消订阅不再使用的 Topic
   - 订阅新增的 Topic

**调用时机**：
- 创建映射规则后（CreateMappingRule）
- 更新映射规则后（UpdateMappingRule）
- 删除映射规则后（DeleteMappingRule）
- 点位启用/禁用后（UpdateIotPoint）
- 点位创建/删除后（CreateIotPoint / DeleteIotPoint）

**注意**：当前映射规则 CRUD API 还未完全实现，待实现后需要调用刷新方法。
```

### 3.5 Datalayers 健康检查

```
1. 健康检查协程（15 秒间隔）
   - healthCheck() 执行检查
   - 测试 Datalayers 连接（执行简单查询）

2. 检查成功
   - 设置 healthy = true
   - 如果之前 unhealthy，记录恢复日志

3. 检查失败
   - 设置 healthy = false
   - 记录告警日志
   - 暂停写入（BatchWriter 检查 healthy 状态）

4. 恢复后
   - 自动恢复写入
   - 记录恢复日志
```

---

## 4. 关键设计决策

### 4.1 同一 Topic 多数据点优化

**场景**：一条 MQTT 消息包含多个数据点
- Topic: `a/b/c`
- Payload: `{"tag1": 10.5, "tag2": 20.3, "tag3": true}`

**优化策略**：
1. **JSON 解析缓存**：同一 Topic 的消息，解析一次 JSON，复用给多个点位
2. **批量处理**：同一 Topic 的多个点位，批量构建 Measurement，减少遍历
3. **批量写入**：使用 `WriteBatch()` 方法，一次性写入队列

**实现**：
```go
// 在 Engine.handleMessage 中
measurements, err := parser.ParseMessage(topic, payload)
if err != nil {
    // JSON 解析失败，整条丢弃
    metrics.IncDropped()
    return
}
if len(measurements) == 0 {
    return  // 无匹配点位或全部跳过
}
// 批量写入与批量更新缓存
batchWriter.WriteBatch(measurements)
cache.UpdateBatch(measurementValues)
```
Parser 内部：解析一次 JSON，TopicIndex.FindPointsByTopic(topic) 获取点位列表，再逐点提取与校验，仅成功点位进入 measurements。

### 4.2 时间戳处理

- **来源**：服务器时间（`time.Now()`）
- **精度**：毫秒（`time.Now().Truncate(time.Millisecond)`）
- **存储**：Datalayers `TIMESTAMP(9)` 字段（纳秒精度），但实际值为毫秒
- **缓存**：每个点位独立时间戳（因为可能不同步上报）

### 4.3 队列满策略

- **策略**：丢弃并告警
- **实现**：使用有界 Channel，`select` 语句检测队列满
- **监控**：记录 `MessagesDropped` 指标

### 4.4 写入失败处理

- **策略**：记录日志，不重试
- **原因**：避免阻塞，保证实时性
- **监控**：记录 `WriteErrors` 指标

### 4.5 健康检查

- **间隔**：15 秒
- **失败处理**：暂停写入并告警
- **恢复处理**：自动恢复写入

---

## 5. 配置项

### 5.1 配置文件 (`etc/m1-service.yaml`)

```yaml
ingestion:
  mqtt:
    # MQTT 配置从 PostgreSQL 读取，这里不配置
    # 但可以配置默认值（用于测试）
  
  batch:
    size: 1000        # 批量大小
    timeout: "20ms"  # 批量超时（固定，不可配置）
    maxQueueSize: 10000  # 队列最大长度
  
  healthCheck:
    interval: "15s"  # Datalayers 健康检查间隔（固定，不可配置）
  
  cache:
    refreshInterval: "10s"  # 索引刷新间隔（点位变更时实时刷新，此配置用于定时全量刷新，可选）
```

### 5.2 数据库配置

**MQTT 配置表** (`mqtt_connections`)：
- `id` (PK, UUID)
- `name` (varchar)
- `host` (varchar)
- `port` (int)
- `username` (varchar)
- `password_hash` (varchar, 加密存储)
- `client_id` (varchar, 可空)
- `qos` (int, 0/1/2)
- `ssl` (bool)
- `insecure_skip_verify` (bool, 是否跳过证书验证)
- `certification_raw` (text, Base64 编码的客户端证书，加密存储)
- `private_key_raw` (text, Base64 编码的客户端私钥，加密存储)
- `root_ca_raw` (text, Base64 编码的 CA 根证书，加密存储)
- `status` (varchar: connected/disconnected/error)
- `created_at` / `updated_at`

**TLS 证书存储说明**：
- 所有证书字段（`certification_raw`、`private_key_raw`、`root_ca_raw`）在存储前进行加密
- 使用与密码相同的加密方式（如 AES 加密）
- 读取时解密，但 API 响应中不返回明文（使用 `hasCertification`、`hasPrivateKey`、`hasRootCA` 布尔字段表示是否已配置）

---

## 6. 错误处理与日志

### 6.1 错误类型

- **MQTT 连接错误**：记录错误日志，尝试重连
- **JSON 解析错误**：整条消息丢弃，IncDropped，记录警告日志
- **JSONPath 提取错误**：该点位跳过，IncPointsSkippedJsonPath，记录警告日志
- **类型转换错误**：该点位跳过，IncPointsSkippedConvert，记录警告日志
- **类型断言不匹配**：该点位跳过，IncPointsSkippedTypeMismatch，记录警告日志
- **空值（null/缺失）**：该点位跳过，IncPointsSkippedNull
- **队列满错误**：丢弃消息，IncDropped，记录告警日志
- **Datalayers 写入错误**：记录错误日志，不重试，IncWriteErrors
- **Datalayers 健康检查失败**：记录告警日志，暂停写入

### 6.2 日志级别

- **INFO**：正常操作（连接成功、批量写入成功）
- **WARN**：可恢复的错误（JSON 解析失败、队列满）
- **ERROR**：严重错误（Datalayers 写入失败、健康检查失败）

---

## 7. 性能优化

### 7.1 批量处理

- 批量写入：减少网络往返
- 批量更新缓存：减少锁竞争

### 7.2 内存优化

- 使用 `sync.Map` 减少锁竞争
- JSON 解析结果临时缓存（避免重复解析）

### 7.3 并发优化

- 消息接收异步处理（Channel）
- 批量写入独立协程
- 健康检查独立协程

---

## 8. 架构集成

### 8.1 Ingestion Engine 集成到 M1 Server

**实现位置**：`internal/m1/server.go`

- **启动时**：
  - 创建 Datalayers 客户端
  - 创建最新值缓存
  - 创建并启动 Ingestion Engine
  - 启动内部 HTTP 服务器（供 Gateway 调用）

- **停止时**：
  - 停止 Ingestion Engine
  - 停止 gRPC 服务器
  - 关闭数据库连接

- **访问方法**：
  - `server.GetEngine()` - 获取 Engine 实例
  - `server.GetCache()` - 获取缓存实例

### 8.2 Gateway 与 M1 Service 通信

**当前实现**：Gateway 通过内部 HTTP 接口调用 M1 Service

- **M1 Service 内部 HTTP 服务器**：
  - 端口：gRPC 端口 + 10000（如 18001）
  - 路径：`/internal/v1/cache/latest/:assetId` 和 `/internal/v1/cache/latest/point/:pointId`

- **Gateway Handler**：
  - 通过 HTTP 调用 M1 Service 内部接口
  - 路径：`/api/v1/m1/data/latest` 和 `/api/v1/m1/data/latest/:pointId`

- **后续优化**：
  - 改为通过 gRPC 调用（待 gRPC proto 定义后）
  - 使用 gRPC 客户端连接池

### 8.3 数据查询 API 实现

**Gateway API**：
- `GET /api/v1/m1/data/latest?assetId={assetId}` - 获取设备所有点位最新值
- `GET /api/v1/m1/data/latest/:pointId` - 获取单个点位最新值

**实现流程**：
1. Gateway Handler 接收请求
2. 通过 HTTP 调用 M1 Service 内部接口
3. M1 Service 从 LatestValueCache 查询数据
4. 返回 JSON 响应

**响应格式**：
- 设备查询：`{assetId, values: {pointId: {value, timestamp, quality}}}`
- 点位查询：`{pointId, value, timestamp, quality}`

## 9. 后续扩展

### 9.1 Prometheus 指标集成

- 暴露 `/metrics` 端点
- 集成 Prometheus 客户端库
- 当前已实现 `GetMetrics()` 方法，待暴露为 HTTP 接口

### 9.2 数据质量字段

- ✅ 已在 `LatestValue` 中添加 `Quality` 字段
- 支持数据质量评估（如基于时间戳的 staleness）

### 9.3 写入重试机制（可选）

- 配置写入失败重试次数
- 使用退避策略

### 9.4 gRPC 接口定义

- 定义 M1 Service 的 gRPC proto 文件
- 实现 gRPC 服务方法
- Gateway 改为通过 gRPC 调用 M1 Service

---

## 10. 测试建议

### 10.1 单元测试

- Topic 索引构建与查询
- JSONPath 提取与类型转换（含 convertToBool/convertToInt64/convertToFloat64/convertToString 各类型与边界情况，避免断言 panic）
- 校验逻辑：通过/不通过条件与跳过原因
- 批量写入逻辑

### 10.2 集成测试

- MQTT 消息接收与处理
- Datalayers 批量写入
- 最新值缓存更新

### 10.3 性能测试

- 消息接收速率（QPS）
- 批量写入延迟（P50/P95/P99）
- 内存占用

---

## 11. 实现状态总结

### 11.1 已完成功能

✅ **核心组件**：
- Topic 索引（TopicIndex）- 支持精确匹配和通配符匹配
- 消息解析器（Parser）- JSONPath 提取和类型转换
- 批量写入器（BatchWriter）- 批量聚合和写入 Datalayers
- 最新值缓存（LatestValueCache）- 内存缓存最新值
- MQTT 客户端（MqttClient）- 支持 TLS 证书
- Ingestion Engine - 整合所有组件

✅ **集成**：
- Ingestion Engine 集成到 M1 Server
- 数据库迁移（自动创建表结构）
- 加密密钥配置（从配置文件读取）
- Gateway 与 M1 Service 通信（内部 HTTP 接口）

✅ **API**：
- MQTT 配置管理 API（测试连接、CRUD）
- 数据查询 API（最新值查询）

### 11.2 待实现功能

⏳ **API**：
- 监控指标 API（`GET /api/v1/m1/ingestion/metrics`）
- MQTT 状态查询 API（`GET /api/v1/m1/mqtt/status`）

⏳ **功能**：
- 点位 CRUD API（创建/更新/删除点位后调用索引刷新）
- gRPC 接口定义和实现
- Gateway 改为通过 gRPC 调用 M1 Service

---

> **文档版本**：v1.1  
> **最后更新**：2024  
> **维护者**：EMQX DataOps Team

