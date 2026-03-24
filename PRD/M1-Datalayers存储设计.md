# M1 Datalayers 时序数据存储设计

> 版本：v2.0  
> 适用范围：M1 - 工业数据建模（UNS Engine）模块  
> 目标：定义 M1 模块在 Datalayers 中的时序数据存储方案，支持 UNS（统一命名空间）架构，包括表结构、分区策略、索引设计和数据写入流程。

---

## 1. 设计原则

### 1.1 UNS (Unified Namespace) 架构

- **核心理念**：采用工业 4.0 标准的 UNS 架构，使用层级命名空间标识设备和测点
- **路径格式**：`factory1.workshop1.device1.temp`（使用点号分隔）
- **MQTT Topic**：`factory1/workshop1/device1`（使用斜杠分隔）
- **HTTP API**：`factory1.device1`（将 MQTT Topic 的 `/` 替换为 `.`）

### 1.2 存储分离原则

- **Datalayers**：仅存储时序数据（测量值和计算值），不存储元数据（tags、metadata）
- **PostgreSQL**：存储所有元数据和配置，包括：
  - 资产树结构（asset_nodes）
  - 设备模板（device_templates）
  - IoT 点位定义（iot_points）
  - MQTT Topic 映射规则
  - 点位元数据（量纲、单位、阈值等）
  - 设备标签（tags）和元数据（metadata）
  - 关系数据（asset_relationships）

### 1.3 三层数据架构

| 层级 | 存储位置 | 职责 | 查询延迟 |
|------|---------|------|----------|
| **元数据层** | PostgreSQL | 资产树、配置、tags、metadata | < 10ms |
| **实时状态层** | M1 内存缓存 | 设备最新状态（UNS 实时查询） | < 1ms |
| **历史数据层** | Datalayers | 时序数据（分析、可视化） | 10-100ms |

---

## 2. Datalayers 表结构设计

### 2.1 表名与数据库

- **数据库名**：`m1_dataops`（固定，首次启动时创建）
- **表名**：`m1_metrics`（v2.0 更名，更符合 UNS 语义）

### 2.2 表结构定义（最终版 v2.0）

```sql
CREATE TABLE IF NOT EXISTS m1_dataops.m1_metrics (
    time TIMESTAMP(3) NOT NULL,             -- 毫秒精度时间戳
    asset_id STRING NOT NULL,               -- 资产 ID（用于关联 PostgreSQL）
    metric_path STRING NOT NULL,            -- UNS 路径：factory1.workshop1.device1.temp
    point_name STRING NOT NULL,             -- 点位名称（冗余字段，用于查询优化）
    point_type STRING NOT NULL,             -- 点位类型：measurement / computed-formula / computed-window
    data_type INT8 NOT NULL,                -- 数据类型：1=bool, 2=int, 3=float, 4=string
    bool_val BOOLEAN,                       -- 布尔值（data_type=1 时使用）
    float_val DOUBLE,                       -- 浮点值（data_type=3 时使用）
    int_val INT64,                          -- 整数值（data_type=2 时使用）
    string_val STRING,                      -- 字符串值（data_type=4 时使用）
    timestamp key(time)
)
PARTITION BY HASH(asset_id, metric_path, point_name, point_type, data_type) PARTITIONS 8
ENGINE=TimeSeries
WITH (ttl='90d')
```

### 2.3 字段说明

| 字段名 | 类型 | 必填 | 说明 |
|--------|------|------|------|
| `time` | TIMESTAMP(3) | 是 | 时间戳（timestamp key），精度到**毫秒**（v2.0 优化） |
| `asset_id` | STRING | 是 | 资产 ID（对应 PostgreSQL 的 `asset_nodes.id`），用于关联元数据，不随设备重命名改变 |
| `metric_path` | STRING | 是 | **UNS 路径标识**（v2.0 新增），格式：`factory1.workshop1.device1.temp`，用于用户可读查询 |
| `point_name` | STRING | 是 | 点位名称（如 `temp`），冗余字段，用于 `GROUP BY` 查询优化 |
| `point_type` | STRING | 是 | 点位类型：`measurement`（测量点）/ `computed-formula`（公式计算点）/ `computed-window`（窗口聚合点），预留扩展 |
| `data_type` | INT8 | 是 | 数据类型（v2.0 优化为整数）：`1`=bool, `2`=int, `3`=float, `4`=string |
| `bool_val` | BOOLEAN | 否 | 布尔值（当 `data_type=1` 时使用，其他情况为 NULL） |
| `float_val` | DOUBLE | 否 | 浮点值（当 `data_type=3` 时使用，其他情况为 NULL） |
| `int_val` | INT64 | 否 | 整数值（当 `data_type=2` 时使用，其他情况为 NULL） |
| `string_val` | STRING | 否 | 字符串值（当 `data_type=4` 时使用，其他情况为 NULL） |

### 2.4 设计亮点（v2.0）

#### ✅ **双标识设计：asset_id + metric_path**

| 标识符 | 用途 | 特点 |
|--------|------|------|
| `asset_id` | 关联 PostgreSQL 获取元数据（tags、metadata） | UUID，稳定不变，不受设备重命名影响 |
| `metric_path` | UNS 路径查询，用户可读 | 层级命名空间，符合工业标准（ISA-95、Sparkplug B） |

**查询示例：**
```sql
-- 通过 UNS 路径查询（用户友好）
SELECT * FROM m1_metrics WHERE metric_path LIKE 'factory1.%';

-- 通过 asset_id 关联 PostgreSQL 获取 tags/metadata
SELECT m.*, a.tags, a.metadata 
FROM m1_metrics m 
JOIN asset_nodes a ON m.asset_id = a.id 
WHERE m.asset_id = 'uuid-123';
```

#### ✅ **重命名策略：使用新路径，历史数据自然过期**

- **设备/点位重命名后**：直接使用新的 `metric_path` 写入数据
- **历史数据**：保持原 `metric_path`，不迁移，等待 TTL 自动清理（90天）
- **查询策略**：只查询当前路径的数据，忽略改名前的历史数据
- **优点**：简化架构，无需维护历史映射表

### 2.5 分区策略（v2.0 优化）

```sql
PARTITION BY HASH(asset_id, metric_path, point_name, point_type, data_type) PARTITIONS 8
```

**分区键**：`asset_id, metric_path, point_name, point_type, data_type`（多字段组合哈希）

**分区数量**：8 个分区（v2.0 优化，扩展性更好）

**设计理由**：
- **细粒度分布**：多字段组合哈希确保数据更均匀分布，避免热点问题
- **精确定位**：相同 `asset_id + metric_path` 的数据会分布到同一分区，利于查询优化
- **负载均衡**：即使某个设备数据量很大，不同测点也会分散到不同分区
- **扩展性**：8 分区支持 10,000+ 设备规模，单设备 100+ 点位
- **后续扩展**：根据数据量可调整为 16、32 分区

**查询性能分析：**

| 查询场景 | 分区扫描 | 性能 |
|----------|----------|------|
| 按 `asset_id` 查询设备所有点位 | 多分区扫描（8分区） | 快速（分区数量少） |
| 按 `metric_path` 精确查询单个测点 | 1 分区精确命中 | 极快 |
| 按 `asset_id + point_name` 查询 | 1 分区精确命中 | 极快 |
| 时间范围查询（无其他条件） | 全表扫描（8分区） | 较慢（需添加过滤条件） |

**优势对比（v1.0 vs v2.0）：**

| 版本 | 分区键 | 分区数 | 数据分布 | 热点问题 |
|------|--------|--------|----------|----------|
| v1.0 | asset_id + point_id + data_type | 3 | 可能不均 | 存在风险 |
| v2.0 | asset_id + metric_path + point_name + point_type + data_type | 8 | 非常均匀 | 有效避免 |

### 2.6 TTL（数据保留时间）配置

- **默认值**：90 天（可在配置文件中修改）
- **配置位置**：M1 服务配置文件（`etc/m1-service.yaml`）
- **创建时机**：软件第一次启动时，M1 服务会自动创建数据库和表，TTL 使用配置文件中的值
- **热更新**：支持通过 `ALTER TABLE` 语句动态修改 TTL（后续可提供 API 接口）

**配置文件示例**（`etc/m1-service.yaml`）：

```yaml
datalayers:
  host: "localhost"
  port: 8360
  username: "admin"
  password: "public"
  database: "m1_dataops"
  table: "m1_metrics"  # v2.0 表名
  ttl: "90d"           # 数据保留时间，支持格式：90d, 30d, 1y 等
```

---

## 3. 数据流与写入流程（v2.0）

### 3.1 数据流架构图

```
MQTT 消息 ──┐
HTTP API ──┤
           ├──> Parser 解析 ──┬──> 内存缓存（最新状态）──> UNS 实时查询
           │                  │
           │                  └──> BatchWriter 批量写入 ──> Datalayers（历史数据）
           │
           └──> PostgreSQL（元数据） ──> asset_id 映射 ──> 关联查询
```

### 3.2 写入时机

M1 的 Ingestion Engine 在以下场景会写入：

1. **测量点位数据**：从 MQTT 接收到测量点位数据后，解析并写入**内存 + Datalayers**
2. **计算点位数据**：从 EKuiper 接收到计算结果后，写入**内存 + Datalayers**
3. **HTTP API 数据**：接收 HTTP POST 数据后，解析并写入**内存 + Datalayers**

### 3.3 写入前数据准备

在写入 Datalayers 之前，M1 需要：

1. **构建 metric_path**（v2.0 新增）：
   - 从 PostgreSQL 查询 `asset_nodes` 表获取 `path` 字段（命名空间，如 `factory1/workshop1/device1`）
   - 拼接点位名称：`metric_path = asset.path.replace('/', '.') + '.' + point_name`
   - 示例：`factory1.workshop1.device1.temp`

2. **从 PostgreSQL 查询点位元数据**：
   - 根据 `asset_id` 和 `point_name`（或通过 MQTT Topic 映射找到对应的点位）
   - 查询 `iot_points` 表获取 `type`, `data_type` 等信息

3. **数据转换**：
   - 将 MQTT/HTTP Payload 中的值转换为对应的数据类型（根据 `data_type`）
   - 根据 `data_type` 选择写入 `bool_val` / `int_val` / `float_val` / `string_val`

### 3.4 批量写入策略

- **批量大小**：1000 条/批（v2.0 优化）
- **批量超时**：20ms（高频触发，保证实时性）
- **队列容量**：10,000 条（防止内存溢出）
- **健康检查**：15 秒间隔检查 Datalayers 连接状态
- **写入失败处理**：
  - 写入失败时，记录错误日志
  - 设置 Datalayers 为 `unhealthy`，暂停写入
  - 健康检查恢复后，自动恢复写入
  - 失败期间的数据会在队列满后丢弃（记录告警）

### 3.5 内存缓存（最新状态）- v2.0 核心特性

#### **缓存结构**

```go
// UNS Runtime 内存缓存（按 metric_path 索引）
type StateCache struct {
    sync.RWMutex
    states map[string]*LatestValue  // key: metric_path, value: 最新值
}

type LatestValue struct {
    Time       time.Time   // 最新更新时间
    AssetID    string
    MetricPath string      // factory1.device1.temp
    PointName  string
    DataType   int8
    BoolVal    *bool
    FloatVal   *float64
    IntVal     *int64
    StringVal  *string
}
```

#### **启动时从 Datalayers 加载最新状态**（v2.0 新增）

```go
func (s *StateCache) LoadLatestState() error {
    // 查询最近 1 小时的最新数据
    sql := `
        SELECT DISTINCT ON (metric_path) 
            time, asset_id, metric_path, point_name, data_type,
            bool_val, float_val, int_val, string_val
        FROM m1_metrics
        WHERE time > NOW() - INTERVAL '1 hour'
        ORDER BY metric_path, time DESC
    `
    
    records := queryDatalayers(sql)
    
    s.Lock()
    for _, r := range records {
        s.states[r.MetricPath] = &LatestValue{...}
    }
    s.Unlock()
    
    logger.Infof("Loaded %d latest states from Datalayers", len(records))
    return nil
}
```

#### **实时查询（内存，< 1ms）**

```go
// HTTP API: GET /api/v1/devices/factory1.device1/state
func (h *Handler) GetDeviceState(c *gin.Context) {
    namespace := c.Param("namespace")  // "factory1.device1"
    
    // 从内存查询以该命名空间开头的所有点位
    states := h.cache.GetByPrefix(namespace + ".")
    
    c.JSON(200, states)
}
```

### 3.6 写入示例（Go 伪代码 v2.0）

```go
// v2.0 数据结构
type Measurement struct {
    Time       time.Time
    AssetID    string
    MetricPath string    // v2.0 新增：factory1.device1.temp
    PointName  string
    PointType  string
    DataType   int8      // v2.0 优化：改为整数
    BoolVal    *bool
    FloatVal   *float64
    IntVal     *int64
    StringVal  *string
}

func (engine *Engine) handleMqttMessage(topic string, payload []byte) {
    // 1. 解析数据
    measurements := parseMqttPayload(topic, payload)
    
    // 2. 构建 metric_path
    for _, m := range measurements {
        asset := queryAssetByID(m.AssetID)
        m.MetricPath = strings.ReplaceAll(asset.Path, "/", ".") + "." + m.PointName
    }
    
    // 3. 写入内存缓存（同步，< 1ms）
    engine.cache.Update(measurements)
    
    // 4. 异步批量写入 Datalayers
    engine.batchWriter.WriteBatch(measurements)
}

func (w *BatchWriter) buildBatchInsertSQL(measurements []*Measurement) string {
    sql := fmt.Sprintf(
        "INSERT INTO %s.%s (time, asset_id, metric_path, point_name, point_type, data_type, bool_val, float_val, int_val, string_val) VALUES ",
        w.dbName, w.tableName)
    
    values := []string{}
    for _, m := range measurements {
        // 时间戳（毫秒精度，TIMESTAMP(3)）
        timeMs := m.Time.UnixMilli()
        
        // 根据 data_type 构建值（v2.0：整数类型）
        var boolVal, floatVal, intVal, stringVal = "NULL", "NULL", "NULL", "NULL"
        switch m.DataType {
        case 1: // bool
            if m.BoolVal != nil {
                boolVal = fmt.Sprintf("%t", *m.BoolVal)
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
                stringVal = fmt.Sprintf("'%s'", escapeSql(*m.StringVal))
            }
        }
        
        values = append(values, fmt.Sprintf(
            "(%d, '%s', '%s', '%s', '%s', %d, %s, %s, %s, %s)",
            timeMs, m.AssetID, m.MetricPath, m.PointName, m.PointType, m.DataType,
            boolVal, floatVal, intVal, stringVal))
    }
    
    return sql + strings.Join(values, ", ")
}
```

---

## 4. 数据查询场景（v2.0）

### 4.1 实时状态查询（内存缓存，< 1ms）

**场景 1：查询设备实时状态**

```http
GET /api/v1/devices/factory1.workshop1.device1/state

Response:
{
  "namespace": "factory1.workshop1.device1",
  "data": {
    "temp": {"value": 25.5, "type": "float", "time": 1707568800000},
    "humidity": {"value": 65.2, "type": "float", "time": 1707568800000},
    "running": {"value": true, "type": "bool", "time": 1707568801000}
  }
}
```

**场景 2：查询整个工厂实时状态**

```http
GET /api/v1/devices/factory1/state?recursive=true

Response:
{
  "factory1.workshop1.device1": {...},
  "factory1.workshop1.device2": {...},
  "factory1.workshop2.device1": {...}
}
```

### 4.2 历史数据查询（Datalayers，10-100ms）

**场景 1：查询单个测点历史趋势**

```sql
-- 查询温度历史数据
SELECT time, float_val AS value
FROM m1_metrics
WHERE metric_path = 'factory1.workshop1.device1.temp'
  AND time >= '2024-01-01 00:00:00'
  AND time <= '2024-01-02 00:00:00'
ORDER BY time ASC
```

**场景 2：查询设备所有测点历史数据**

```sql
-- 查询设备最近 1 小时的所有测点数据
SELECT time, metric_path, point_name, data_type,
       bool_val, float_val, int_val, string_val
FROM m1_metrics
WHERE asset_id = 'uuid-123'
  AND time >= NOW() - INTERVAL '1' HOUR
ORDER BY time DESC
```

**场景 3：UNS 路径模糊查询（查询整个车间）**

```sql
-- 查询整个车间的所有设备数据
SELECT time, metric_path, float_val
FROM m1_metrics
WHERE metric_path LIKE 'factory1.workshop1.%'
  AND time >= NOW() - INTERVAL '1' DAY
ORDER BY time DESC
LIMIT 1000
```

### 4.3 聚合分析查询

**场景 1：查询测点平均值（按小时）**

```sql
-- 查询温度每小时平均值
SELECT 
    DATE_TRUNC('hour', time) AS hour,
    AVG(float_val) AS avg_temp
FROM m1_metrics
WHERE metric_path = 'factory1.device1.temp'
  AND time >= NOW() - INTERVAL '7' DAY
GROUP BY hour
ORDER BY hour ASC
```

**场景 2：查询多个测点的最新值**

```sql
-- 查询设备所有测点的最新值（用于缓存初始化）
SELECT DISTINCT ON (metric_path)
    metric_path, point_name, data_type,
    bool_val, float_val, int_val, string_val, time
FROM m1_metrics
WHERE asset_id = 'uuid-123'
  AND time >= NOW() - INTERVAL '1' HOUR
ORDER BY metric_path, time DESC
```

### 4.4 关联查询（Datalayers + PostgreSQL）

**场景：查询历史数据并附带元数据**

```sql
-- 查询设备历史数据并附带 tags/metadata
SELECT 
    m.time, m.metric_path, m.float_val,
    a.name AS device_name,
    a.tags, a.metadata
FROM m1_metrics m
JOIN asset_nodes a ON m.asset_id = a.id
WHERE m.asset_id = 'uuid-123'
  AND m.time >= NOW() - INTERVAL '1' DAY
ORDER BY m.time DESC
LIMIT 1000
```

---

## 5. PostgreSQL 元数据存储（v2.0）

### 5.1 存储内容

PostgreSQL 中存储的元数据包括：

1. **资产树结构**（`asset_nodes` 表 v2.0）：
   - 资产 ID、名称、命名空间（`path` 字段，如 `factory1/workshop1/device1`）
   - 层级关系（`parent_id`）
   - **tags**（v2.0 新增）：JSON 数组，如 `["西门子", "电机ZX919"]`
   - **metadata**（v2.0 新增）：JSON 对象，如 `{"unit": "°C", "a": 1}`

2. **设备模板**（`device_templates` 表）：
   - 模板 ID、名称、描述、元数据、知识库标签

3. **IoT 点位定义**（`iot_points` 表 v2.0）：
   - 点位 ID、名称、类型、数据类型（存储为字符串 "1"/"2"/"3"/"4"）
   - **MQTT Topic 映射规则**（`mapping` 字段）
   - **JSON 路径**（`payload_path` 字段）
   - 点位元数据（量纲、单位、阈值等，存储在 `config` JSONB 字段中）

4. **关系数据**（`asset_relationships` 表）：
   - 资产与知识库、事件的关联关系

### 5.2 v2.0 新增字段（asset_nodes 表）

```sql
-- 为 asset_nodes 表新增字段（如果尚未添加）
ALTER TABLE asset_nodes ADD COLUMN IF NOT EXISTS tags JSONB;
ALTER TABLE asset_nodes ADD COLUMN IF NOT EXISTS metadata JSONB;

-- 示例数据
UPDATE asset_nodes SET
    tags = '["西门子", "电机ZX919"]'::jsonb,
    metadata = '{"unit": "°C", "precision": 2, "a": 1}'::jsonb
WHERE id = 'uuid-123';
```

### 5.3 元数据与 Datalayers 的关联（v2.0）

| Datalayers 字段 | PostgreSQL 字段 | 说明 |
|----------------|----------------|------|
| `asset_id` | `asset_nodes.id` | 资产唯一标识（UUID） |
| `metric_path` | `asset_nodes.path + '.' + iot_points.name` | UNS 路径，运行时拼接 |
| `point_name` | `iot_points.name` | 点位名称 |
| `point_type` | `iot_points.type` | 点位类型 |
| `data_type` | `iot_points.data_type` | 数据类型（PG 存字符串，DL 写整数） |
| - | `asset_nodes.tags` | 设备标签（仅 PG） |
| - | `asset_nodes.metadata` | 设备元数据（仅 PG） |

**查询流程（v2.0）**：

1. **实时查询**：直接从内存缓存获取（按 `metric_path` 查询）
2. **历史查询**：
   - 从 Datalayers 查询时序数据（按 `asset_id` 或 `metric_path`）
   - 如需 tags/metadata，通过 `asset_id` JOIN `asset_nodes` 表
3. **UNS 查询**：按 `metric_path LIKE 'factory1.%'` 模糊查询

---

## 6. 初始化与配置

### 6.1 首次启动流程

1. **读取配置文件**（`etc/m1-service.yaml`）：
   - 读取 Datalayers 连接信息（host, port, user, password）
   - 读取 TTL 配置

2. **创建数据库**：
   ```sql
   CREATE DATABASE IF NOT EXISTS m1_dataops
   ```

3. **创建表**：
   - 使用配置文件中的 TTL 值创建 `m1_metrics` 表（v2.0 表名）
   - 如果表已存在，检查 TTL 是否与配置一致，不一致则更新

4. **验证连接**：
   - 执行测试查询，验证连接和表结构是否正确

### 6.2 配置热更新

- **TTL 更新**：支持通过 API 或配置文件更新 TTL
  ```sql
  ALTER TABLE m1_dataops.m1_metrics MODIFY OPTIONS ttl='180d';
  ```
- **分区数量调整**：需要重建表（后续版本可支持在线调整）

---

## 7. 性能优化建议

### 7.1 写入性能优化

1. **批量写入**：使用批量插入，减少网络往返
2. **异步写入**：写入操作异步执行，不阻塞数据接收
3. **本地缓存**：写入失败时，将数据缓存在本地队列，稍后重试

### 7.2 查询性能优化

1. **时间范围限制**：查询时尽量限制时间范围，避免全表扫描
2. **分区键过滤**：查询时尽量使用 `asset_id` 和 `metric_path` 作为过滤条件
3. **索引利用**：利用 Datalayers 的 timestamp key 索引和分区策略

### 7.3 存储优化

1. **NULL 值处理**：根据 `data_type` 只写入对应的值字段，其他字段保持 NULL
2. **数据压缩**：Datalayers 的 TimeSeries 引擎会自动压缩数据

---

## 8. 监控与运维

### 8.1 监控指标

建议监控以下指标：

1. **写入性能**：
   - 写入 QPS（每秒写入记录数）
   - 写入延迟（P50, P95, P99）
   - 写入失败率

2. **存储容量**：
   - 表大小（GB）
   - 数据条数
   - 分区大小分布

3. **查询性能**：
   - 查询延迟（P50, P95, P99）
   - 查询 QPS

### 8.2 运维操作

1. **数据清理**：通过 TTL 自动清理过期数据
2. **数据备份**：定期备份 Datalayers 数据（根据 Datalayers 的备份机制）
3. **性能调优**：根据监控数据调整分区数量、批量写入大小等参数

---

## 9. 后续扩展

### 9.1 可能的扩展方向

1. **多表设计**：如果单表性能不足，可以考虑按数据类型分表（类似 SparkplugB 方案）
2. **分区策略优化**：根据实际数据分布调整分区键和分区数量
3. **数据归档**：将历史数据归档到冷存储（如果 Datalayers 支持）
4. **数据质量字段**：如果需要，可以增加 `quality` 字段标识数据质量

### 9.2 兼容性考虑

- 表结构变更时，需要考虑向后兼容性
- 如果需要添加新字段，使用 `ALTER TABLE ADD COLUMN` 语句
- 如果需要修改字段类型，需要重建表或使用 Datalayers 的数据迁移工具

---

## 10. 版本对比与迁移（v1.0 → v2.0）

### 10.1 主要变更

| 变更项 | v1.0 | v2.0 | 理由 |
|--------|------|------|------|
| **表名** | `m1_timeseries` | `m1_metrics` | 更符合 UNS 语义 |
| **时间精度** | TIMESTAMP(9)（纳秒） | TIMESTAMP(3)（毫秒） | 毫秒精度足够，节省存储 |
| **唯一标识** | asset_id + point_id | asset_id + metric_path | 支持 UNS 路径查询 |
| **data_type** | STRING | INT8 | 性能优化 |
| **分区策略** | HASH(asset_id, point_id, data_type) 3分区 | HASH(asset_id, metric_path, point_name, point_type, data_type) 8分区 | 细粒度分布，避免热点 |
| **内存缓存** | 无 | 启动时从 DL 加载 | 实时查询性能 < 1ms |
| **元数据** | 无 | tags/metadata 存 PG | 支持 M1任务-2.md 需求 |

### 10.2 迁移策略

**选项 1：直接创建新表（推荐）**
- 创建新表 `m1_metrics`
- 旧表 `m1_timeseries` 保留，等待 TTL 自动清理
- 新数据写入 `m1_metrics`

**选项 2：数据迁移（可选）**
- 如需保留历史数据，使用 SQL 迁移：
  ```sql
  INSERT INTO m1_metrics (time, asset_id, metric_path, point_name, point_type, data_type, ...)
  SELECT 
      time, 
      asset_id, 
      CONCAT(asset_path, '.', point_name) AS metric_path,  -- 需 JOIN asset_nodes
      point_name, 
      point_type, 
      CAST(data_type AS INT8),  -- 字符串转整数
      ...
  FROM m1_timeseries
  ```

---

## 11. 总结（v2.0）

### 11.1 核心设计要点

1. ✅ **UNS 架构**：采用工业标准的统一命名空间（metric_path）
2. ✅ **三层架构**：PostgreSQL（元数据）+ 内存（实时）+ Datalayers（历史）
3. ✅ **双标识设计**：asset_id（稳定关联）+ metric_path（用户可读）
4. ✅ **性能优化**：INT8 data_type、8 分区、毫秒精度
5. ✅ **重命名策略**：新路径写入，历史数据自然过期
6. ✅ **内存缓存**：启动时加载，实时查询 < 1ms

### 11.2 与 M1 数据模型的映射（v2.0）

| M1 数据模型 | Datalayers 字段 | PostgreSQL 字段 |
|------------|----------------|-----------------|
| AssetNode.id | asset_id | asset_nodes.id |
| AssetNode.path | metric_path（拼接） | asset_nodes.path |
| IotPoint.name | point_name | iot_points.name |
| IotPoint.type | point_type | iot_points.type |
| IotPoint.dataType | data_type（转整数） | iot_points.data_type |
| Measurement.value | bool_val / float_val / int_val / string_val | - |
| Measurement.timestamp | time | - |
| AssetNode.tags | - | asset_nodes.tags (JSONB) |
| AssetNode.metadata | - | asset_nodes.metadata (JSONB) |

### 11.3 实施清单

- [x] 更新设计文档（v2.0）
- [x] 修改 Datalayers 表结构（创建 `m1_metrics` 表）
- [x] 修改 Go 代码数据类型（data_type STRING → int8）
- [x] 实现 metric_path 构建逻辑
- [x] 实现内存缓存加载逻辑（LoadFromDatalayers）
- [ ] 实现 HTTP API（参考 M1任务-2.md）
- [x] 更新 PostgreSQL schema（添加 tags/metadata 字段）
- [ ] 集成测试与性能验证

---

> **文档版本**：v2.0  
> **最后更新**：2026-02-10  
> **维护者**：EMQX DataOps Team  
> **变更日志**：  
> - v2.0.1 (2026-02-10): 文档与实现核对，修正 m1_timeseries→m1_metrics、配置文件名、分区策略、实施清单  
> - v2.0 (2026-02-10): 引入 UNS 架构、metric_path、内存缓存、性能优化  
> - v1.0 (2024): 初始版本

