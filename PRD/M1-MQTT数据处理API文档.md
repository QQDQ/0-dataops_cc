# M1 MQTT 数据处理 - API 文档

> 版本：v1.0  
> 适用范围：M1 - 工业数据建模（UNS Engine）模块  
> 目标：定义 MQTT 配置管理和数据查询相关的 API 接口

---

## 1. API 基础信息

### 1.1 基础路径

所有 API 路径前缀：`/api/v1/m1`

### 1.2 统一响应格式

**成功响应**：
```json
{
  "code": 0,
  "message": "ok",
  "data": { ... },
  "timestamp": 1710000000000
}
```

**错误响应**：
```json
{
  "code": 1001,
  "message": "参数错误",
  "data": null,
  "timestamp": 1710000000000
}
```

### 1.3 错误码定义

| 错误码 | 说明 |
|--------|------|
| 0 | 成功 |
| 1001 | 参数错误 |
| 1002 | 资源不存在 |
| 1003 | 资源已存在 |
| 2001 | MQTT 连接失败 |
| 2002 | MQTT 配置无效 |
| 5000 | 内部服务器错误 |

---

## 2. MQTT 配置管理 API

### 2.1 测试 MQTT 连接

**接口**：`POST /api/v1/m1/mqtt/test`

**功能**：使用提供的配置测试与 EMQX Broker 的连接

**请求体**：
```json
{
  "host": "localhost",
  "port": 1883,
  "username": "admin",
  "password": "public",
  "clientId": "test-client",
  "qos": 0,
  "ssl": false,
  "insecureSkipVerify": false,
  "certificationRaw": "",
  "privateKeyRaw": "",
  "rootCARaw": ""
}
```

**字段说明**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `host` | string | 是 | MQTT Broker 地址或域名 |
| `port` | int | 是 | MQTT 端口（默认 1883） |
| `username` | string | 否 | 用户名（如果需要认证） |
| `password` | string | 否 | 密码（如果需要认证） |
| `clientId` | string | 否 | 客户端 ID（为空时由系统自动生成） |
| `qos` | int | 否 | QoS 级别（0/1/2，默认 0） |
| `ssl` | bool | 否 | 是否启用 SSL/TLS（默认 false） |
| `insecureSkipVerify` | bool | 否 | 是否跳过证书验证（默认 false，仅在 ssl=true 时有效） |
| `certificationRaw` | string | 否 | Base64 编码的客户端证书（PEM 格式，仅在 ssl=true 时有效） |
| `privateKeyRaw` | string | 否 | Base64 编码的客户端私钥（PEM 格式，仅在 ssl=true 时有效） |
| `rootCARaw` | string | 否 | Base64 编码的 CA 根证书（PEM 格式，仅在 ssl=true 时有效） |

**TLS 证书说明**：
- 所有证书字段均为 Base64 编码的字符串
- 如果 `ssl=true` 但未提供证书，将使用系统默认 CA 证书
- 如果 `insecureSkipVerify=true`，将跳过证书验证（不推荐生产环境使用）
- 客户端证书和私钥必须同时提供，否则忽略
- CA 根证书可选，如果未提供且 `insecureSkipVerify=false`，将使用系统默认 CA

**响应示例**：

**成功**：
```json
{
  "code": 0,
  "message": "连接成功",
  "data": {
    "connected": true,
    "latency": "10ms"
  },
  "timestamp": 1710000000000
}
```

**失败**：
```json
{
  "code": 2001,
  "message": "连接失败: connection refused",
  "data": {
    "connected": false,
    "error": "connection refused"
  },
  "timestamp": 1710000000000
}
```

---

### 2.2 创建 MQTT 配置

**接口**：`POST /api/v1/m1/mqtt/config`

**功能**：创建新的 MQTT 连接配置

**请求体**：
```json
{
  "name": "默认连接",
  "host": "localhost",
  "port": 1883,
  "username": "admin",
  "password": "public",
  "clientId": "m1-ingestion",
  "qos": 0,
  "ssl": false,
  "insecureSkipVerify": false,
  "certificationRaw": "",
  "privateKeyRaw": "",
  "rootCARaw": ""
}
```

**字段说明**：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `name` | string | 是 | 配置名称 |
| `host` | string | 是 | MQTT Broker 地址或域名 |
| `port` | int | 是 | MQTT 端口 |
| `username` | string | 否 | 用户名 |
| `password` | string | 否 | 密码（存储时加密） |
| `clientId` | string | 否 | 客户端 ID（为空时由系统自动生成） |
| `qos` | int | 否 | QoS 级别（0/1/2，默认 0） |
| `ssl` | bool | 否 | 是否启用 SSL/TLS（默认 false） |
| `insecureSkipVerify` | bool | 否 | 是否跳过证书验证（默认 false，仅在 ssl=true 时有效） |
| `certificationRaw` | string | 否 | Base64 编码的客户端证书（PEM 格式，存储时加密，仅在 ssl=true 时有效） |
| `privateKeyRaw` | string | 否 | Base64 编码的客户端私钥（PEM 格式，存储时加密，仅在 ssl=true 时有效） |
| `rootCARaw` | string | 否 | Base64 编码的 CA 根证书（PEM 格式，存储时加密，仅在 ssl=true 时有效） |

**TLS 证书说明**：
- 所有证书字段均为 Base64 编码的字符串
- 证书和私钥在存储时会加密（不在响应中返回明文）
- 如果 `ssl=true` 但未提供证书，将使用系统默认 CA 证书
- 如果 `insecureSkipVerify=true`，将跳过证书验证（不推荐生产环境使用）

**响应示例**：

**成功**：
```json
{
  "code": 0,
  "message": "配置创建成功",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "默认连接",
    "host": "localhost",
    "port": 1883,
    "username": "admin",
    "clientId": "m1-ingestion",
    "qos": 0,
    "ssl": false,
    "insecureSkipVerify": false,
    "hasCertification": false,
    "hasPrivateKey": false,
    "hasRootCA": false,
    "status": "connected",
    "createdAt": "2024-01-01T00:00:00Z",
    "updatedAt": "2024-01-01T00:00:00Z"
  },
  "timestamp": 1710000000000
}
```

**注意**：
- 响应中不返回 `password`、`certificationRaw`、`privateKeyRaw`、`rootCARaw` 字段（安全考虑）
- 使用 `hasCertification`、`hasPrivateKey`、`hasRootCA` 布尔字段表示是否已配置证书

---

### 2.3 更新 MQTT 配置

**接口**：`PUT /api/v1/m1/mqtt/config/{id}`

**功能**：更新现有的 MQTT 连接配置

**路径参数**：

| 参数 | 类型 | 说明 |
|------|------|------|
| `id` | string | 配置 ID（UUID） |

**请求体**：同创建接口（所有字段可选，只更新提供的字段）

**响应示例**：

**成功**：
```json
{
  "code": 0,
  "message": "配置更新成功",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "默认连接（已更新）",
    "host": "localhost",
    "port": 1883,
    "username": "admin",
    "clientId": "m1-ingestion",
    "qos": 1,
    "ssl": false,
    "status": "connected",
    "createdAt": "2024-01-01T00:00:00Z",
    "updatedAt": "2024-01-01T00:01:00Z"
  },
  "timestamp": 1710000000000
}
```

**配置不存在**：
```json
{
  "code": 1002,
  "message": "配置不存在",
  "data": null,
  "timestamp": 1710000000000
}
```

---

### 2.4 获取 MQTT 配置

**接口**：`GET /api/v1/m1/mqtt/config`

**功能**：获取当前的 MQTT 连接配置（如果存在）

**响应示例**：

**成功**：
```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "默认连接",
    "host": "localhost",
    "port": 1883,
    "username": "admin",
    "clientId": "m1-ingestion",
    "qos": 0,
    "ssl": false,
    "insecureSkipVerify": false,
    "hasCertification": false,
    "hasPrivateKey": false,
    "hasRootCA": false,
    "status": "connected",
    "createdAt": "2024-01-01T00:00:00Z",
    "updatedAt": "2024-01-01T00:00:00Z"
  },
  "timestamp": 1710000000000
}
```

**无配置**：
```json
{
  "code": 1002,
  "message": "未找到配置",
  "data": null,
  "timestamp": 1710000000000
}
```

---

### 2.5 删除 MQTT 配置

**接口**：`DELETE /api/v1/m1/mqtt/config/{id}`

**功能**：删除 MQTT 连接配置（会断开当前连接）

**路径参数**：

| 参数 | 类型 | 说明 |
|------|------|------|
| `id` | string | 配置 ID（UUID） |

**响应示例**：

**成功**：
```json
{
  "code": 0,
  "message": "配置删除成功",
  "data": null,
  "timestamp": 1710000000000
}
```

---

## 3. 数据查询 API

### 3.1 获取设备所有点位最新值

**接口**：`GET /api/v1/m1/data/latest?assetId={assetId}`

**功能**：获取指定设备的所有点位最新值（从 UNS Runtime 缓存查询）

**查询参数**：

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `assetId` | string | 是 | 设备节点 ID |

**实现说明**：
- Gateway 通过内部 HTTP 接口调用 M1 Service（端口 18001）
- M1 Service 从 LatestValueCache 查询数据
- 后续将改为通过 gRPC 调用

**响应示例**：

**成功**：
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "assetId": "device-001",
    "values": {
      "point-001": {
        "value": 25.5,
        "timestamp": 1710000000000,
        "quality": "good"
      },
      "point-002": {
        "value": 1013.25,
        "timestamp": 1710000001000,
        "quality": "good"
      },
      "point-003": {
        "value": "running",
        "timestamp": 1710000002000,
        "quality": "good"
      }
    }
  },
  "timestamp": 1710000003000
}
```

**字段说明**：

| 字段 | 类型 | 说明 |
|------|------|------|
| `assetId` | string | 设备节点 ID |
| `values` | object | 点位值映射（pointId -> {value, timestamp, quality}） |
| `values[pointId].value` | any | 点位值（根据 dataType 类型不同） |
| `values[pointId].timestamp` | int64 | Unix 毫秒时间戳 |
| `values[pointId].quality` | string | 数据质量（默认 "good"） |

**设备不存在或暂无数据**：
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "assetId": "device-001",
    "values": {}
  },
  "timestamp": 1710000003000
}
```

**错误响应**：
```json
{
  "code": 1001,
  "message": "assetId is required",
  "data": null,
  "timestamp": 1710000000000
}
```

---

### 3.2 获取单个点位最新值

**接口**：`GET /api/v1/m1/data/latest/{pointId}`

**功能**：获取指定点位的最新值（从 UNS Runtime 缓存查询）

**路径参数**：

| 参数 | 类型 | 说明 |
|------|------|------|
| `pointId` | string | 点位 ID |

**实现说明**：
- Gateway 通过内部 HTTP 接口调用 M1 Service（端口 18001）
- M1 Service 从 LatestValueCache 查询数据
- 后续将改为通过 gRPC 调用

**响应示例**：

**成功**：
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "pointId": "point-001",
    "value": 25.5,
    "timestamp": 1710000000000,
    "quality": "good"
  },
  "timestamp": 1710000001000
}
```

**字段说明**：

| 字段 | 类型 | 说明 |
|------|------|------|
| `pointId` | string | 点位 ID |
| `value` | any | 点位值（根据 dataType 类型不同） |
| `timestamp` | int64 | Unix 毫秒时间戳 |
| `quality` | string | 数据质量（默认 "good"） |

**点位不存在或暂无数据**：
```json
{
  "code": 1002,
  "message": "Point value not found",
  "data": null,
  "timestamp": 1710000000000
}
```

---

## 4. 监控指标 API

### 4.1 获取 Ingestion 监控指标

**接口**：`GET /api/v1/m1/ingestion/metrics`（待实现）

**功能**：获取数据接入的监控指标

**实现状态**：
- ✅ 已实现 `Engine.GetMetrics()` 方法
- ⏳ 待添加 Gateway API 路由和 Handler

**响应示例**：

**成功**：
```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "messagesReceived": 100000,
    "messagesDropped": 10,
    "measurementsWritten": 500000,
    "writeErrors": 5,
    "batchCount": 500,
    "avgBatchSize": 1000.0,
    "queueLength": 100,
    "maxQueueLength": 5000,
    "writeLatency": "5ms"
  },
  "timestamp": 1710000000000
}
```

**字段说明**：

| 字段 | 类型 | 说明 |
|------|------|------|
| `messagesReceived` | int64 | 接收到的 MQTT 消息数 |
| `messagesDropped` | int64 | 丢弃的消息数 |
| `measurementsWritten` | int64 | 写入的测量数据条数 |
| `writeErrors` | int64 | 写入错误次数 |
| `batchCount` | int64 | 批量写入次数 |
| `avgBatchSize` | float64 | 平均批量大小 |
| `queueLength` | int64 | 当前队列长度 |
| `maxQueueLength` | int64 | 历史最大队列长度 |
| `writeLatency` | string | 写入延迟（如 "5ms"） |

---

## 5. 状态查询 API

### 5.1 获取 MQTT 连接状态

**接口**：`GET /api/v1/m1/mqtt/status`（待实现）

**功能**：获取当前 MQTT 连接状态

**实现状态**：
- ✅ 已实现 `Engine.GetMqttStatus()` 方法
- ⏳ 待添加 Gateway API 路由和 Handler

**响应示例**：

**成功**：
```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "connected": true,
    "status": "connected",
    "subscribedTopics": 100
  },
  "timestamp": 1710000000000
}
```

**字段说明**：

| 字段 | 类型 | 说明 |
|------|------|------|
| `connected` | bool | 是否已连接 |
| `status` | string | 连接状态（connected/disconnected/error/not_configured） |
| `subscribedTopics` | int | 已订阅的 Topic 数量 |

---

## 6. 架构说明

### 6.1 Gateway 与 M1 Service 通信

**当前实现**：
- Gateway 通过内部 HTTP 接口调用 M1 Service
- M1 Service 内部 HTTP 服务器端口：gRPC 端口 + 10000（如 18001）
- 内部接口路径：`/internal/v1/cache/latest/:assetId` 和 `/internal/v1/cache/latest/point/:pointId`

**后续优化**：
- 改为通过 gRPC 调用（待 gRPC proto 定义后）
- 使用 gRPC 客户端连接池
- 提高性能和类型安全

### 6.2 数据查询流程

```
1. 客户端请求 Gateway API
   GET /api/v1/m1/data/latest?assetId=device-001

2. Gateway Handler 处理请求
   - 验证参数
   - 调用 M1 Service 内部接口

3. M1 Service 内部 HTTP 服务器
   - 从 LatestValueCache 查询数据
   - 返回 JSON 响应

4. Gateway 返回统一响应格式
   - 包装为统一响应结构
   - 返回给客户端
```

## 7. 注意事项

### 7.1 认证与权限

- 所有 API 需要 JWT 认证（通过 Gateway 中间件）
- 后续可扩展 RBAC 权限控制

### 7.2 时间戳格式

- API 响应中的时间戳统一为 Unix 毫秒时间戳（int64）
- 时间字符串使用 ISO 8601 格式（如 `2024-01-01T00:00:00Z`）

### 7.3 数据精度

- 时间戳精度：毫秒
- 浮点数精度：根据 Datalayers 存储精度（DOUBLE）

### 7.4 错误处理

- 所有错误都返回统一的错误响应格式
- 错误码遵循统一的错误码定义

### 7.5 点位变更刷新

- 点位 CRUD 操作后，会自动刷新 Topic 索引
- 刷新机制：通过 `logic.Service.RefreshTopicIndex()` 调用
- 刷新时机：创建/更新/删除映射规则、点位启用/禁用等操作后

---

---

## 8. 实现状态

### 8.1 已实现 API

✅ **MQTT 配置管理**：
- `POST /api/v1/m1/mqtt/test` - 测试连接
- `POST /api/v1/m1/mqtt/config` - 创建配置
- `PUT /api/v1/m1/mqtt/config/:id` - 更新配置
- `GET /api/v1/m1/mqtt/config` - 获取配置

✅ **数据查询**：
- `GET /api/v1/m1/data/latest?assetId={assetId}` - 获取设备所有点位最新值
- `GET /api/v1/m1/data/latest/:pointId` - 获取单个点位最新值

### 8.2 待实现 API

⏳ **监控与状态**：
- `GET /api/v1/m1/ingestion/metrics` - 获取监控指标
- `GET /api/v1/m1/mqtt/status` - 获取 MQTT 连接状态

⏳ **MQTT 配置管理**：
- `DELETE /api/v1/m1/mqtt/config/:id` - 删除配置

---

> **文档版本**：v1.1  
> **最后更新**：2024  
> **维护者**：EMQX DataOps Team

